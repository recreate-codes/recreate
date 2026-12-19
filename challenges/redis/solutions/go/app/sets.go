package main

import (
	"fmt"
	"math"
	"math/bits"
	"sort"
	"strconv"
	"strings"
)

// ---- Sorted sets ----

func formatScore(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// sortedMembers returns members by score, then by name.
func sortedMembers(z map[string]float64) []string {
	ms := make([]string, 0, len(z))
	for m := range z {
		ms = append(ms, m)
	}
	sort.Slice(ms, func(i, j int) bool {
		if z[ms[i]] != z[ms[j]] {
			return z[ms[i]] < z[ms[j]]
		}
		return ms[i] < ms[j]
	})
	return ms
}

func (s *server) zsetFor(k string, create bool) (*item, []byte) {
	it, e := s.typed(k, "zset")
	if e != nil || it != nil || !create {
		return it, e
	}
	it = &item{kind: "zset", zset: map[string]float64{}}
	s.db[k] = it
	return it, nil
}

func cmdZadd(s *server, args []string) []byte {
	if len(args) < 4 || len(args)%2 != 0 {
		return errArgs(args[0])
	}
	for i := 2; i < len(args); i += 2 {
		if _, err := strconv.ParseFloat(args[i], 64); err != nil {
			return errReply("ERR value is not a valid float")
		}
	}
	it, e := s.zsetFor(args[1], true)
	if e != nil {
		return e
	}
	added := 0
	for i := 2; i < len(args); i += 2 {
		score, _ := strconv.ParseFloat(args[i], 64)
		if _, exists := it.zset[args[i+1]]; !exists {
			added++
		}
		it.zset[args[i+1]] = score
	}
	s.touch(args[1])
	return integer(int64(added))
}

func cmdZrank(s *server, args []string) []byte {
	if len(args) != 3 {
		return errArgs(args[0])
	}
	it, e := s.zsetFor(args[1], false)
	if e != nil {
		return e
	}
	if it == nil {
		return nullBulk
	}
	for i, m := range sortedMembers(it.zset) {
		if m == args[2] {
			return integer(int64(i))
		}
	}
	return nullBulk
}

func cmdZrange(s *server, args []string) []byte {
	if len(args) != 4 {
		return errArgs(args[0])
	}
	it, e := s.zsetFor(args[1], false)
	if e != nil {
		return e
	}
	if it == nil {
		return bulks()
	}
	ms := sortedMembers(it.zset)
	a, b, valid := listRange(len(ms), args[2], args[3])
	if !valid {
		return errNotInt
	}
	return bulks(ms[a:b]...)
}

func cmdZcard(s *server, args []string) []byte {
	it, e := s.zsetFor(args[1], false)
	if e != nil {
		return e
	}
	if it == nil {
		return integer(0)
	}
	return integer(int64(len(it.zset)))
}

func cmdZscore(s *server, args []string) []byte {
	if len(args) != 3 {
		return errArgs(args[0])
	}
	it, e := s.zsetFor(args[1], false)
	if e != nil {
		return e
	}
	if it == nil {
		return nullBulk
	}
	score, found := it.zset[args[2]]
	if !found {
		return nullBulk
	}
	return bulk(formatScore(score))
}

func cmdZrem(s *server, args []string) []byte {
	it, e := s.zsetFor(args[1], false)
	if e != nil {
		return e
	}
	if it == nil {
		return integer(0)
	}
	n := 0
	for _, m := range args[2:] {
		if _, found := it.zset[m]; found {
			delete(it.zset, m)
			n++
		}
	}
	if len(it.zset) == 0 {
		delete(s.db, args[1])
	}
	if n > 0 {
		s.touch(args[1])
	}
	return integer(int64(n))
}

// ---- Geospatial ----

const (
	latMin = -85.05112878
	latMax = 85.05112878
	lonMin = -180.0
	lonMax = 180.0
	earthR = 6372797.560856
)

func spread(v uint32) uint64 {
	x := uint64(v)
	x = (x | x<<16) & 0x0000FFFF0000FFFF
	x = (x | x<<8) & 0x00FF00FF00FF00FF
	x = (x | x<<4) & 0x0F0F0F0F0F0F0F0F
	x = (x | x<<2) & 0x3333333333333333
	x = (x | x<<1) & 0x5555555555555555
	return x
}

func squash(x uint64) uint32 {
	x &= 0x5555555555555555
	x = (x | x>>1) & 0x3333333333333333
	x = (x | x>>2) & 0x0F0F0F0F0F0F0F0F
	x = (x | x>>4) & 0x00FF00FF00FF00FF
	x = (x | x>>8) & 0x0000FFFF0000FFFF
	x = (x | x>>16) & 0x00000000FFFFFFFF
	return uint32(x)
}

// geoEncode interleaves 26 bits of latitude (even bits) and longitude (odd bits).
func geoEncode(lon, lat float64) uint64 {
	ilat := uint32((lat - latMin) / (latMax - latMin) * (1 << 26))
	ilon := uint32((lon - lonMin) / (lonMax - lonMin) * (1 << 26))
	return spread(ilat) | spread(ilon)<<1
}

// geoDecode returns the centre of the cell a score stands for.
func geoDecode(score uint64) (lon, lat float64) {
	ilat, ilon := squash(score), squash(score>>1)
	latStep := (latMax - latMin) / (1 << 26)
	lonStep := (lonMax - lonMin) / (1 << 26)
	lat = latMin + (float64(ilat)+0.5)*latStep
	lon = lonMin + (float64(ilon)+0.5)*lonStep
	return math.Max(lonMin, math.Min(lonMax, lon)), math.Max(latMin, math.Min(latMax, lat))
}

func distance(lon1, lat1, lon2, lat2 float64) float64 {
	r := math.Pi / 180
	u := math.Sin((lat2 - lat1) * r / 2)
	v := math.Sin((lon2 - lon1) * r / 2)
	return 2 * earthR * math.Asin(math.Sqrt(u*u+math.Cos(lat1*r)*math.Cos(lat2*r)*v*v))
}

func cmdGeoadd(s *server, args []string) []byte {
	if len(args) < 5 || (len(args)-2)%3 != 0 {
		return errArgs(args[0])
	}
	zargs := []string{"ZADD", args[1]}
	for i := 2; i < len(args); i += 3 {
		lon, err1 := strconv.ParseFloat(args[i], 64)
		lat, err2 := strconv.ParseFloat(args[i+1], 64)
		if err1 != nil || err2 != nil {
			return errReply("ERR value is not a valid float")
		}
		if lon < lonMin || lon > lonMax || lat < latMin || lat > latMax {
			return errReply(fmt.Sprintf("ERR invalid longitude,latitude pair %f,%f", lon, lat))
		}
		zargs = append(zargs, strconv.FormatUint(geoEncode(lon, lat), 10), args[i+2])
	}
	return cmdZadd(s, zargs)
}

func cmdGeopos(s *server, args []string) []byte {
	it, e := s.zsetFor(args[1], false)
	if e != nil {
		return e
	}
	var out [][]byte
	for _, m := range args[2:] {
		score, found := 0.0, false
		if it != nil {
			score, found = it.zset[m]
		}
		if !found {
			out = append(out, nullArray)
			continue
		}
		lon, lat := geoDecode(uint64(score))
		out = append(out, bulks(formatScore(lon), formatScore(lat)))
	}
	return array(out...)
}

var units = map[string]float64{"m": 1, "km": 1000, "mi": 1609.34, "ft": 0.3048}

func cmdGeodist(s *server, args []string) []byte {
	if len(args) < 4 {
		return errArgs(args[0])
	}
	unit := 1.0
	if len(args) > 4 {
		u, found := units[strings.ToLower(args[4])]
		if !found {
			return errReply("ERR unsupported unit provided. please use M, KM, FT, MI")
		}
		unit = u
	}
	it, e := s.zsetFor(args[1], false)
	if e != nil {
		return e
	}
	if it == nil {
		return nullBulk
	}
	a, okA := it.zset[args[2]]
	b, okB := it.zset[args[3]]
	if !okA || !okB {
		return nullBulk
	}
	lon1, lat1 := geoDecode(uint64(a))
	lon2, lat2 := geoDecode(uint64(b))
	return bulk(fmt.Sprintf("%.4f", distance(lon1, lat1, lon2, lat2)/unit))
}

// cmdGeosearch supports GEOSEARCH key FROMLONLAT lon lat BYRADIUS r unit.
func cmdGeosearch(s *server, args []string) []byte {
	if len(args) != 8 || !strings.EqualFold(args[2], "FROMLONLAT") || !strings.EqualFold(args[5], "BYRADIUS") {
		return errSyntax
	}
	lon, err1 := strconv.ParseFloat(args[3], 64)
	lat, err2 := strconv.ParseFloat(args[4], 64)
	radius, err3 := strconv.ParseFloat(args[6], 64)
	unit, found := units[strings.ToLower(args[7])]
	if err1 != nil || err2 != nil || err3 != nil || !found {
		return errSyntax
	}
	it, e := s.zsetFor(args[1], false)
	if e != nil {
		return e
	}
	var out []string
	if it != nil {
		for _, m := range sortedMembers(it.zset) {
			mlon, mlat := geoDecode(uint64(it.zset[m]))
			if distance(lon, lat, mlon, mlat) <= radius*unit {
				out = append(out, m)
			}
		}
	}
	return bulks(out...)
}

// ---- Bitmaps ----

// bitmapFor returns the string bytes at k, or an error for other types.
func (s *server) bitmapFor(k string) ([]byte, *item, []byte) {
	it, e := s.typed(k, "string")
	if e != nil {
		return nil, nil, e
	}
	if it == nil {
		return nil, nil, nil
	}
	return []byte(it.str), it, nil
}

func parseOffset(arg string) (int, bool) {
	n, err := strconv.Atoi(arg)
	return n, err == nil && n >= 0 && n < 1<<32
}

func cmdSetbit(s *server, args []string) []byte {
	if len(args) != 4 {
		return errArgs(args[0])
	}
	off, valid := parseOffset(args[2])
	if !valid {
		return errReply("ERR bit offset is not an integer or out of range")
	}
	if args[3] != "0" && args[3] != "1" {
		return errReply("ERR bit is not an integer or out of range")
	}
	b, it, e := s.bitmapFor(args[1])
	if e != nil {
		return e
	}
	if it == nil {
		it = &item{kind: "string"}
		s.db[args[1]] = it
	}
	for len(b) <= off/8 {
		b = append(b, 0)
	}
	mask := byte(0x80) >> (off % 8)
	old := int64(0)
	if b[off/8]&mask != 0 {
		old = 1
	}
	if args[3] == "1" {
		b[off/8] |= mask
	} else {
		b[off/8] &^= mask
	}
	it.str = string(b)
	s.touch(args[1])
	return integer(old)
}

func cmdGetbit(s *server, args []string) []byte {
	if len(args) != 3 {
		return errArgs(args[0])
	}
	off, valid := parseOffset(args[2])
	if !valid {
		return errReply("ERR bit offset is not an integer or out of range")
	}
	b, _, e := s.bitmapFor(args[1])
	if e != nil {
		return e
	}
	if off/8 >= len(b) || b[off/8]&(byte(0x80)>>(off%8)) == 0 {
		return integer(0)
	}
	return integer(1)
}

func cmdStrlen(s *server, args []string) []byte {
	b, _, e := s.bitmapFor(args[1])
	if e != nil {
		return e
	}
	return integer(int64(len(b)))
}

func cmdBitcount(s *server, args []string) []byte {
	if len(args) != 2 && len(args) != 4 {
		return errSyntax
	}
	b, _, e := s.bitmapFor(args[1])
	if e != nil {
		return e
	}
	if len(args) == 4 {
		a, z, valid := listRange(len(b), args[2], args[3])
		if !valid {
			return errNotInt
		}
		b = b[a:z]
	}
	n := 0
	for _, x := range b {
		n += bits.OnesCount8(x)
	}
	return integer(int64(n))
}

func cmdBitop(s *server, args []string) []byte {
	if len(args) < 4 {
		return errArgs(args[0])
	}
	op := strings.ToUpper(args[1])
	if op != "AND" && op != "OR" {
		return errSyntax
	}
	var srcs [][]byte
	longest := 0
	for _, k := range args[3:] {
		b, _, e := s.bitmapFor(k)
		if e != nil {
			return e
		}
		srcs = append(srcs, b)
		longest = max(longest, len(b))
	}
	out := make([]byte, longest)
	for i := range out {
		var acc byte
		for j, b := range srcs {
			var x byte
			if i < len(b) {
				x = b[i]
			}
			if j == 0 {
				acc = x
			} else if op == "AND" {
				acc &= x
			} else {
				acc |= x
			}
		}
		out[i] = acc
	}
	if longest == 0 {
		delete(s.db, args[2])
	} else {
		s.db[args[2]] = &item{kind: "string", str: string(out)}
	}
	s.touch(args[2])
	return integer(int64(longest))
}
