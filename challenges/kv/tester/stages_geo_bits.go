package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
)

// ---- Geospatial ----

type place struct {
	name     string
	lon, lat float64
}

var places = []place{
	{"Paris", 2.2944692, 48.8584625},
	{"London", -0.0884948, 51.506479},
	{"Munich", 11.5030378, 48.164271},
	{"Bangkok", 100.5252585, 13.7220006},
	{"NewYork", -74.0060152, 40.7127281},
	{"Sydney", 151.2092955, -33.8688197},
	{"Tokyo", 139.6503106, 35.6764225},
	{"Reykjavik", -21.8174392, 64.1265206},
}

func f(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }

const (
	geoLatMin = -85.05112878
	geoLatMax = 85.05112878
	geoLonMin = -180.0
	geoLonMax = 180.0
	geoStep   = 26
	earthR    = 6372797.560856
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

// geoScore is the 52-bit geohash Redis stores as a sorted set score:
// latitude bits in the even positions, longitude bits in the odd ones.
func geoScore(lon, lat float64) uint64 {
	latOff := (lat - geoLatMin) / (geoLatMax - geoLatMin)
	lonOff := (lon - geoLonMin) / (geoLonMax - geoLonMin)
	ilat := uint32(latOff * (1 << geoStep))
	ilon := uint32(lonOff * (1 << geoStep))
	return spread(ilat) | spread(ilon)<<1
}

// geoDecode turns a score back into the centre of its cell.
func geoDecode(score uint64) (lon, lat float64) {
	ilat := squash(score)
	ilon := squash(score >> 1)
	latScale := geoLatMax - geoLatMin
	lonScale := geoLonMax - geoLonMin
	latMin := geoLatMin + float64(ilat)/(1<<geoStep)*latScale
	latMax := geoLatMin + float64(ilat+1)/(1<<geoStep)*latScale
	lonMin := geoLonMin + float64(ilon)/(1<<geoStep)*lonScale
	lonMax := geoLonMin + float64(ilon+1)/(1<<geoStep)*lonScale
	lon = math.Max(geoLonMin, math.Min(geoLonMax, (lonMin+lonMax)/2))
	lat = math.Max(geoLatMin, math.Min(geoLatMax, (latMin+latMax)/2))
	return lon, lat
}

func haversine(lon1, lat1, lon2, lat2 float64) float64 {
	r := math.Pi / 180
	lat1r, lat2r := lat1*r, lat2*r
	u := math.Sin((lat2r - lat1r) / 2)
	v := math.Sin((lon2*r - lon1*r) / 2)
	return 2 * earthR * math.Asin(math.Sqrt(u*u+math.Cos(lat1r)*math.Cos(lat2r)*v*v))
}

// stored is where a place really ends up once Redis has encoded it.
func stored(p place) (lon, lat float64) { return geoDecode(geoScore(p.lon, p.lat)) }

func pickPlaces(n int) []place {
	out := make([]place, n)
	for i, j := range rand.Perm(len(places))[:n] {
		out[i] = places[j]
	}
	return out
}

func geoadd(c *client, k string, ps ...place) error {
	for _, p := range ps {
		if err := c.expect(integer(1), "GEOADD", k, f(p.lon), f(p.lat), p.name); err != nil {
			return err
		}
	}
	return nil
}

func stageGeoadd(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return geoadd(c, key("places"), pickPlaces(1)...)
}

func stageGeoValidate(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("places")
	bad := []struct {
		lon, lat string
		word     string
	}{
		{"200", "10", "longitude"},
		{"-180.5", "0", "longitude"},
		{"10", "86", "latitude"},
		{"0", "-85.06", "latitude"},
	}
	for _, b := range bad {
		args := []string{"GEOADD", k, b.lon, b.lat, "nowhere"}
		err := c.check(func(v value) error {
			if v.kind != '-' || !strings.HasPrefix(v.str, "ERR") || !containsFold(v.str, b.word) {
				return fmt.Errorf("expected an error starting with ERR that mentions %q, got %s", b.word, v)
			}
			return nil
		}, args...)
		if err != nil {
			return err
		}
	}
	// The limits themselves are allowed.
	if err := c.expect(integer(1), "GEOADD", k, "180", "85.05112878", "corner1"); err != nil {
		return err
	}
	return c.expect(integer(1), "GEOADD", k, "-180", "-85.05112878", "corner2")
}

func names(ps []place) []string {
	var out []string
	for _, p := range ps {
		out = append(out, p.name)
	}
	return out
}

func stageGeoStore(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("places")
	ps := pickPlaces(3)
	if err := geoadd(c, k, ps...); err != nil {
		return err
	}
	if err := c.expect(integer(3), "ZCARD", k); err != nil {
		return err
	}
	return c.expectSet(names(ps), "ZRANGE", k, "0", "-1")
}

func stageGeoScore(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("places")
	ps := pickPlaces(4)
	if err := geoadd(c, k, ps...); err != nil {
		return err
	}
	for _, p := range ps {
		if err := c.expect(bulkv(strconv.FormatUint(geoScore(p.lon, p.lat), 10)), "ZSCORE", k, p.name); err != nil {
			return err
		}
	}
	// Members come back in score order now.
	sorted := append([]place{}, ps...)
	sort.Slice(sorted, func(i, j int) bool {
		return geoScore(sorted[i].lon, sorted[i].lat) < geoScore(sorted[j].lon, sorted[j].lat)
	})
	return c.expect(bulks(names(sorted)...), "ZRANGE", k, "0", "-1")
}

func parseFloat(v value) (float64, error) {
	if v.kind != '$' || v.null {
		return 0, fmt.Errorf("expected a number as a bulk string, got %s", v)
	}
	x, err := strconv.ParseFloat(v.str, 64)
	if err != nil {
		return 0, fmt.Errorf("expected a number as a bulk string, got %q", v.str)
	}
	return x, nil
}

// checkPos checks one GEOPOS element. With want nil, any two numbers pass.
func checkPos(v value, want *[2]float64) error {
	if v.kind != '*' || v.null || len(v.arr) != 2 {
		return fmt.Errorf("expected [longitude, latitude], got %s", v.short())
	}
	for i, name := range []string{"longitude", "latitude"} {
		x, err := parseFloat(v.arr[i])
		if err != nil {
			return fmt.Errorf("%s: %v", name, err)
		}
		if want != nil && math.Abs(x-want[i]) > 1e-6 {
			return fmt.Errorf("expected %s %s (to 6 decimal places), got %s", name, f(want[i]), v.arr[i].str)
		}
	}
	return nil
}

func checkGeopos(want []*[2]float64) func(value) error {
	return func(v value) error {
		if v.kind != '*' || v.null || len(v.arr) != len(want) {
			return fmt.Errorf("expected an array of %d elements, got %s", len(want), v)
		}
		for i, w := range want {
			e := v.arr[i]
			if w == nil {
				if !e.equal(nullArray()) {
					return fmt.Errorf("element %d: expected a null array (*-1) for a missing place, got %s", i+1, e.short())
				}
				continue
			}
			if err := checkPos(e, w); err != nil {
				return fmt.Errorf("element %d: %v", i+1, err)
			}
		}
		return nil
	}
}

func stageGeopos(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("places")
	ps := pickPlaces(2)
	if err := geoadd(c, k, ps...); err != nil {
		return err
	}
	if err := c.check(checkGeopos([]*[2]float64{nil}), "GEOPOS", k, "Atlantis"); err != nil {
		return err
	}
	shape := func(n int, missingAt int) func(value) error {
		return func(v value) error {
			if v.kind != '*' || v.null || len(v.arr) != n {
				return fmt.Errorf("expected an array of %d elements, got %s", n, v)
			}
			for i, e := range v.arr {
				if i == missingAt {
					if !e.equal(nullArray()) {
						return fmt.Errorf("element %d: expected a null array (*-1) for a missing place, got %s", i+1, e.short())
					}
					continue
				}
				if err := checkPos(e, nil); err != nil {
					return fmt.Errorf("element %d: %v", i+1, err)
				}
			}
			return nil
		}
	}
	if err := c.check(shape(3, 1), "GEOPOS", k, ps[0].name, "Atlantis", ps[1].name); err != nil {
		return err
	}
	return c.check(checkGeopos([]*[2]float64{nil, nil}), "GEOPOS", "missing:"+k, ps[0].name, ps[1].name)
}

func stageGeoDecode(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("places")
	ps := pickPlaces(3)
	// Add the first with ZADD and a raw score, the rest with GEOADD.
	score := geoScore(ps[0].lon, ps[0].lat)
	if err := c.expect(integer(1), "ZADD", k, strconv.FormatUint(score, 10), ps[0].name); err != nil {
		return err
	}
	if err := geoadd(c, k, ps[1:]...); err != nil {
		return err
	}
	var want []*[2]float64
	args := []string{"GEOPOS", k}
	for _, p := range ps {
		lon, lat := stored(p)
		want = append(want, &[2]float64{lon, lat})
		args = append(args, p.name)
	}
	return c.check(checkGeopos(want), args...)
}

func stageGeodist(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("places")
	ps := pickPlaces(3)
	if err := geoadd(c, k, ps...); err != nil {
		return err
	}
	for _, pair := range [][2]place{{ps[0], ps[1]}, {ps[1], ps[2]}, {ps[2], ps[0]}} {
		lon1, lat1 := stored(pair[0])
		lon2, lat2 := stored(pair[1])
		want := haversine(lon1, lat1, lon2, lat2)
		err := c.check(func(v value) error {
			got, err := parseFloat(v)
			if err != nil {
				return err
			}
			if math.Abs(got-want) > 0.001 {
				return fmt.Errorf("expected about %.4f metres, got %s", want, v.str)
			}
			return nil
		}, "GEODIST", k, pair[0].name, pair[1].name)
		if err != nil {
			return err
		}
	}
	return c.expect(nullBulk(), "GEODIST", k, ps[0].name, "Atlantis")
}

func stageGeosearch(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("places")
	if err := geoadd(c, k, places...); err != nil {
		return err
	}
	unit := map[string]float64{"m": 1, "km": 1000, "mi": 1609.34, "ft": 0.3048}
	searches := []struct {
		from   place
		radius string
		unit   string
	}{
		{places[0], "50", "m"},
		{places[0], "400", "km"},
		{places[0], "1000", "km"},
		{places[0], "500", "mi"},
		{place{"", 2, 48}, "100", "m"},
		{places[3], "6000", "km"},
	}
	for _, s := range searches {
		r, _ := strconv.ParseFloat(s.radius, 64)
		r *= unit[s.unit]
		want := []string{}
		for _, p := range places {
			lon, lat := stored(p)
			if haversine(s.from.lon, s.from.lat, lon, lat) <= r {
				want = append(want, p.name)
			}
		}
		if err := c.expectSet(want, "GEOSEARCH", k, "FROMLONLAT", f(s.from.lon), f(s.from.lat), "BYRADIUS", s.radius, s.unit); err != nil {
			return err
		}
	}
	return nil
}

// ---- Bitmaps ----

func stageSetbit(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("bits")
	if err := c.expect(integer(0), "SETBIT", k, "3", "1"); err != nil {
		return err
	}
	// SETBIT replies with the bit's old value.
	if err := c.expect(integer(1), "SETBIT", k, "3", "0"); err != nil {
		return err
	}
	return c.expect(integer(0), "SETBIT", k, "5", "1")
}

func stageGetbit(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("bits")
	if err := c.expect(integer(0), "SETBIT", k, "2", "1"); err != nil {
		return err
	}
	if err := c.expect(integer(1), "GETBIT", k, "2"); err != nil {
		return err
	}
	if err := c.expect(integer(0), "GETBIT", k, "3"); err != nil {
		return err
	}
	if err := c.expect(integer(0), "GETBIT", k, "100"); err != nil {
		return err
	}
	return c.expect(integer(0), "GETBIT", "missing:"+k, "2")
}

func stageGetbitString(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("text")
	// "A" is 0x41, 01000001 in binary.
	if err := c.expect(okv, "SET", k, "A"); err != nil {
		return err
	}
	for i, want := range []int64{0, 1, 0, 0, 0, 0, 0, 1} {
		if err := c.expect(integer(want), "GETBIT", k, strconv.Itoa(i)); err != nil {
			return err
		}
	}
	return nil
}

func stageGetBitmap(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("bits")
	// Bit 1 is the second-highest bit of the first byte: 01000000 = "@".
	if err := c.expect(integer(0), "SETBIT", k, "1", "1"); err != nil {
		return err
	}
	if err := c.expect(bulkv("@"), "GET", k); err != nil {
		return err
	}
	k2 := key("bits")
	// 01100001 = "a"
	for _, b := range []string{"1", "2", "7"} {
		if err := c.expect(integer(0), "SETBIT", k2, b, "1"); err != nil {
			return err
		}
	}
	return c.expect(bulkv("a"), "GET", k2)
}

func stageGrowBitmap(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("bits")
	if err := c.expect(integer(0), "SETBIT", k, "1", "1"); err != nil {
		return err
	}
	if err := c.expect(integer(1), "STRLEN", k); err != nil {
		return err
	}
	if err := c.expect(integer(0), "SETBIT", k, "10", "1"); err != nil {
		return err
	}
	if err := c.expect(integer(1), "GETBIT", k, "10"); err != nil {
		return err
	}
	if err := c.expect(integer(2), "STRLEN", k); err != nil {
		return err
	}
	// The new byte is filled with zeros: 01000000 00100000.
	if err := c.expect(bulkv("@ "), "GET", k); err != nil {
		return err
	}
	if err := c.expect(integer(0), "SETBIT", k, "31", "0"); err != nil {
		return err
	}
	if err := c.expect(integer(4), "STRLEN", k); err != nil {
		return err
	}
	return c.expect(integer(0), "STRLEN", "missing:"+k)
}

func stageBitcount(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("bits")
	for _, b := range []string{"1", "10", "11", "30"} {
		if err := c.expect(integer(0), "SETBIT", k, b, "1"); err != nil {
			return err
		}
	}
	cases := []struct {
		args []string
		want int64
	}{
		{nil, 4},
		{[]string{"0", "0"}, 1},
		{[]string{"1", "1"}, 2},
		{[]string{"0", "1"}, 3},
		{[]string{"1", "100"}, 3},
		{[]string{"2", "1"}, 0},
		{[]string{"9", "10"}, 0},
	}
	for _, tc := range cases {
		if err := c.expect(integer(tc.want), append([]string{"BITCOUNT", k}, tc.args...)...); err != nil {
			return err
		}
	}
	if err := c.expect(okv, "SET", "text:"+k, "foobar"); err != nil {
		return err
	}
	if err := c.expect(integer(26), "BITCOUNT", "text:"+k); err != nil {
		return err
	}
	return c.expect(integer(0), "BITCOUNT", "missing:"+k)
}

func setBits(c *client, k string, bits ...string) error {
	for _, b := range bits {
		if err := c.expect(integer(0), "SETBIT", k, b, "1"); err != nil {
			return err
		}
	}
	return nil
}

func expectBits(c *client, k string, want map[string]int64) error {
	ks := make([]string, 0, len(want))
	for b := range want {
		ks = append(ks, b)
	}
	sort.Strings(ks)
	for _, b := range ks {
		if err := c.expect(integer(want[b]), "GETBIT", k, b); err != nil {
			return err
		}
	}
	return nil
}

func stageBitopAnd(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	a, b, dest := key("a"), key("b"), key("dest")
	if err := setBits(c, a, "0", "4"); err != nil {
		return err
	}
	if err := setBits(c, b, "0", "6"); err != nil {
		return err
	}
	// BITOP replies with the length of the result in bytes.
	if err := c.expect(integer(1), "BITOP", "AND", dest, a, b); err != nil {
		return err
	}
	return expectBits(c, dest, map[string]int64{"0": 1, "4": 0, "6": 0})
}

func stageBitopAndLengths(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	a, b, dest := key("a"), key("b"), key("dest")
	if err := setBits(c, a, "1", "10"); err != nil {
		return err
	}
	if err := setBits(c, b, "1"); err != nil {
		return err
	}
	if err := c.expect(integer(2), "BITOP", "AND", dest, a, b); err != nil {
		return err
	}
	if err := expectBits(c, dest, map[string]int64{"1": 1, "10": 0}); err != nil {
		return err
	}
	if err := c.expect(integer(2), "STRLEN", dest); err != nil {
		return err
	}
	// A missing key counts as all zeros.
	if err := c.expect(integer(2), "BITOP", "AND", dest, a, "missing:"+a); err != nil {
		return err
	}
	return c.expect(integer(0), "BITCOUNT", dest)
}

func stageBitopOr(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	a, b, dest := key("a"), key("b"), key("dest")
	if err := setBits(c, a, "0", "4"); err != nil {
		return err
	}
	if err := setBits(c, b, "0", "6"); err != nil {
		return err
	}
	if err := c.expect(integer(1), "BITOP", "OR", dest, a, b); err != nil {
		return err
	}
	if err := expectBits(c, dest, map[string]int64{"0": 1, "4": 1, "6": 1, "5": 0}); err != nil {
		return err
	}
	c3, c4, dest2 := key("c"), key("d"), key("dest")
	if err := setBits(c, c3, "1", "10"); err != nil {
		return err
	}
	if err := setBits(c, c4, "1"); err != nil {
		return err
	}
	if err := c.expect(integer(2), "BITOP", "OR", dest2, c3, c4, "missing:"+c3); err != nil {
		return err
	}
	return expectBits(c, dest2, map[string]int64{"1": 1, "10": 1, "9": 0})
}
