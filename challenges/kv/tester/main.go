// Command tester checks a learner's Redis server, stage by stage.
//
// It runs inside the learner's Docker container. The project folder is
// mounted at /app (override with RECREATE_APP_DIR). RECREATE_STAGE says how
// many stages to run: every stage from 1 up to that number runs, so later work
// can't break earlier stages. Exit code 0 means every stage passed.
//
// RECREATE_ONLY=<n> runs just stage n, which is handy while writing a stage.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

type stage struct {
	Slug   string `json:"slug"`
	Title  string `json:"title"`
	Module string `json:"module"`
	run    func(h *harness) error
}

const (
	modBase   = "Base"
	modLists  = "Lists"
	modStream = "Streams"
	modTx     = "Transactions"
	modWatch  = "Optimistic locking"
	modPubSub = "Pub/Sub"
	modZSet   = "Sorted sets"
	modGeo    = "Geospatial"
	modBits   = "Bitmaps"
	modAuth   = "Authentication"
	modRDB    = "RDB persistence"
	modAOF    = "AOF persistence"
	modRepl   = "Replication"
)

var stages = []stage{
	// Base
	{"bind-to-a-port", "Bind to a port", modBase, stageBind},
	{"respond-to-ping", "Respond to PING", modBase, stagePing},
	{"respond-to-many-pings", "Respond to many PINGs", modBase, stageManyPings},
	{"concurrent-clients", "Handle concurrent clients", modBase, stageConcurrentClients},
	{"echo", "The ECHO command", modBase, stageEcho},
	{"set-and-get", "The SET and GET commands", modBase, stageSetGet},
	{"expiry", "Expiry", modBase, stageExpiry},

	// Lists
	{"create-a-list", "Create a list", modLists, stageCreateList},
	{"append-an-element", "Append an element", modLists, stageAppendElement},
	{"append-many-elements", "Append many elements", modLists, stageAppendMany},
	{"lrange", "List elements (positive indexes)", modLists, stageLrangePositive},
	{"lrange-negative", "List elements (negative indexes)", modLists, stageLrangeNegative},
	{"lpush", "Prepend elements", modLists, stageLpush},
	{"llen", "List length", modLists, stageLlen},
	{"lpop", "Remove an element", modLists, stageLpop},
	{"lpop-many", "Remove many elements", modLists, stageLpopMany},
	{"blpop", "Blocking pop", modLists, stageBlpop},
	{"blpop-timeout", "Blocking pop with a timeout", modLists, stageBlpopTimeout},

	// Streams
	{"type", "The TYPE command", modStream, stageType},
	{"create-a-stream", "Create a stream", modStream, stageXadd},
	{"validate-entry-ids", "Validate entry IDs", modStream, stageXaddValidate},
	{"partial-auto-ids", "Partly generated IDs", modStream, stageXaddPartialAuto},
	{"full-auto-ids", "Fully generated IDs", modStream, stageXaddFullAuto},
	{"xrange", "Query a range of entries", modStream, stageXrange},
	{"xrange-minus", "Query from the start with -", modStream, stageXrangeMinus},
	{"xrange-plus", "Query to the end with +", modStream, stageXrangePlus},
	{"xread", "Read one stream with XREAD", modStream, stageXread},
	{"xread-many", "Read many streams with XREAD", modStream, stageXreadMany},
	{"xread-block", "Blocking reads", modStream, stageXreadBlock},
	{"xread-block-forever", "Blocking reads with no timeout", modStream, stageXreadBlockForever},
	{"xread-block-dollar", "Blocking reads for new entries with $", modStream, stageXreadDollar},

	// Transactions
	{"incr", "The INCR command", modTx, stageIncr},
	{"incr-missing", "INCR on a missing key", modTx, stageIncrMissing},
	{"incr-not-a-number", "INCR on a value that isn't a number", modTx, stageIncrNaN},
	{"multi", "The MULTI command", modTx, stageMulti},
	{"exec", "The EXEC command", modTx, stageExec},
	{"empty-transaction", "An empty transaction", modTx, stageEmptyTx},
	{"queue-commands", "Queue commands", modTx, stageQueue},
	{"run-a-transaction", "Run a transaction", modTx, stageRunTx},
	{"discard", "The DISCARD command", modTx, stageDiscard},
	{"errors-in-transactions", "Errors inside a transaction", modTx, stageTxErrors},
	{"many-transactions", "Many transactions at once", modTx, stageManyTx},

	// Optimistic locking
	{"watch", "The WATCH command", modWatch, stageWatch},
	{"watch-inside-multi", "WATCH inside a transaction", modWatch, stageWatchInMulti},
	{"watch-changes", "Notice changed keys", modWatch, stageWatchChanges},
	{"watch-many-keys", "Watch many keys", modWatch, stageWatchMany},
	{"watch-missing-keys", "Watch missing keys", modWatch, stageWatchMissing},
	{"unwatch", "The UNWATCH command", modWatch, stageUnwatch},
	{"unwatch-on-exec", "Forget watches after EXEC", modWatch, stageUnwatchOnExec},
	{"unwatch-on-discard", "Forget watches after DISCARD", modWatch, stageUnwatchOnDiscard},

	// Pub/Sub
	{"subscribe", "Subscribe to a channel", modPubSub, stageSubscribe},
	{"subscribe-many", "Subscribe to many channels", modPubSub, stageSubscribeMany},
	{"subscribed-mode", "Subscribed mode", modPubSub, stageSubscribedMode},
	{"ping-while-subscribed", "PING while subscribed", modPubSub, stageSubscribedPing},
	{"publish", "Publish a message", modPubSub, stagePublish},
	{"deliver-messages", "Deliver messages", modPubSub, stageDeliver},
	{"unsubscribe", "Unsubscribe", modPubSub, stageUnsubscribe},

	// Sorted sets
	{"zadd", "Create a sorted set", modZSet, stageZadd},
	{"zadd-members", "Add and update members", modZSet, stageZaddMembers},
	{"zrank", "A member's rank", modZSet, stageZrank},
	{"zrange", "List members", modZSet, stageZrange},
	{"zrange-negative", "List members with negative indexes", modZSet, stageZrangeNegative},
	{"zcard", "Count members", modZSet, stageZcard},
	{"zscore", "A member's score", modZSet, stageZscore},
	{"zrem", "Remove a member", modZSet, stageZrem},

	// Geospatial
	{"geoadd", "Respond to GEOADD", modGeo, stageGeoadd},
	{"validate-coordinates", "Validate coordinates", modGeo, stageGeoValidate},
	{"store-a-location", "Store a location", modGeo, stageGeoStore},
	{"location-score", "Work out a location's score", modGeo, stageGeoScore},
	{"geopos", "Respond to GEOPOS", modGeo, stageGeopos},
	{"decode-coordinates", "Decode coordinates", modGeo, stageGeoDecode},
	{"geodist", "Distance between places", modGeo, stageGeodist},
	{"geosearch", "Search within a radius", modGeo, stageGeosearch},

	// Bitmaps
	{"setbit", "Set a bit", modBits, stageSetbit},
	{"getbit", "Read a bit", modBits, stageGetbit},
	{"getbit-on-strings", "Read a string as bits", modBits, stageGetbitString},
	{"get-a-bitmap", "Read bits as a string", modBits, stageGetBitmap},
	{"grow-a-bitmap", "Grow a bitmap", modBits, stageGrowBitmap},
	{"bitcount", "Count set bits", modBits, stageBitcount},
	{"bitop-and", "AND two bitmaps", modBits, stageBitopAnd},
	{"bitop-and-lengths", "AND bitmaps of different lengths", modBits, stageBitopAndLengths},
	{"bitop-or", "OR bitmaps", modBits, stageBitopOr},

	// Authentication
	{"acl-whoami", "Respond to ACL WHOAMI", modAuth, stageWhoami},
	{"acl-getuser", "Respond to ACL GETUSER", modAuth, stageGetuser},
	{"nopass-flag", "The nopass flag", modAuth, stageNopass},
	{"passwords", "The passwords property", modAuth, stagePasswords},
	{"set-a-password", "Set a password", modAuth, stageSetPassword},
	{"auth", "The AUTH command", modAuth, stageAuth},
	{"require-auth", "Require a password", modAuth, stageRequireAuth},
	{"log-in", "Log in with AUTH", modAuth, stageLogIn},

	// RDB persistence
	{"rdb-config", "RDB file settings", modRDB, stageRDBConfig},
	{"rdb-read-a-key", "Read a key", modRDB, stageRDBKey},
	{"rdb-read-a-value", "Read a string value", modRDB, stageRDBValue},
	{"rdb-read-many-keys", "Read many keys", modRDB, stageRDBKeys},
	{"rdb-read-many-values", "Read many values", modRDB, stageRDBValues},
	{"rdb-expiry", "Read values with an expiry", modRDB, stageRDBExpiry},

	// AOF persistence
	{"aof-defaults", "Default AOF settings", modAOF, stageAOFDefaults},
	{"aof-flags", "AOF settings from flags", modAOF, stageAOFFlags},
	{"aof-directory", "Create the append-only directory", modAOF, stageAOFDir},
	{"aof-file", "Create the append-only file", modAOF, stageAOFFile},
	{"aof-manifest", "Create the manifest", modAOF, stageAOFManifest},
	{"aof-write-one", "Log a write", modAOF, stageAOFWriteOne},
	{"aof-write-many", "Log many writes", modAOF, stageAOFWriteMany},
	{"aof-only-writes", "Log only writes", modAOF, stageAOFOnlyWrites},
	{"aof-replay-one", "Replay a write", modAOF, stageAOFReplayOne},
	{"aof-replay-many", "Replay many writes", modAOF, stageAOFReplayMany},

	// Replication
	{"custom-port", "Listen on another port", modRepl, stageCustomPort},
	{"info", "The INFO command", modRepl, stageInfo},
	{"info-on-a-replica", "INFO on a replica", modRepl, stageInfoReplica},
	{"replication-id", "Replication ID and offset", modRepl, stageReplID},
	{"handshake-ping", "Handshake: PING the master", modRepl, stageHandshakePing},
	{"handshake-replconf", "Handshake: REPLCONF", modRepl, stageHandshakeReplconf},
	{"handshake-psync", "Handshake: PSYNC", modRepl, stageHandshakePsync},
	{"accept-replconf", "Accept REPLCONF", modRepl, stageAcceptReplconf},
	{"accept-psync", "Accept PSYNC", modRepl, stageAcceptPsync},
	{"send-an-rdb", "Send an empty RDB file", modRepl, stageSendRDB},
	{"propagate-to-a-replica", "Send writes to a replica", modRepl, stagePropagateOne},
	{"propagate-to-many-replicas", "Send writes to many replicas", modRepl, stagePropagateMany},
	{"apply-replicated-writes", "Apply writes from the master", modRepl, stageReplicaApplies},
	{"ack-with-no-writes", "ACK with no writes", modRepl, stageAckZero},
	{"ack-with-writes", "ACK after writes", modRepl, stageAckWrites},
	{"wait-no-replicas", "WAIT with no replicas", modRepl, stageWaitNoReplicas},
	{"wait-no-writes", "WAIT with no writes", modRepl, stageWaitNoWrites},
	{"wait-for-acks", "WAIT for acknowledgements", modRepl, stageWaitAcks},
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--list-json" {
		out, _ := json.MarshalIndent(stages, "", "  ")
		fmt.Println(string(out))
		return
	}

	from, upTo := 1, len(stages)
	if v := os.Getenv("RECREATE_STAGE"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > len(stages) {
			fmt.Printf("RECREATE_STAGE must be a number from 1 to %d, got %q\n", len(stages), v)
			os.Exit(2)
		}
		upTo = n
	}
	if v := os.Getenv("RECREATE_ONLY"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > len(stages) {
			fmt.Printf("RECREATE_ONLY must be a number from 1 to %d, got %q\n", len(stages), v)
			os.Exit(2)
		}
		from, upTo = n, n
	}

	appDir := os.Getenv("RECREATE_APP_DIR")
	if appDir == "" {
		appDir = "/app"
	}

	if err := build(appDir); err != nil {
		fmt.Printf("[build] failed: %v\n", err)
		os.Exit(1)
	}

	for i := from - 1; i < upTo; i++ {
		s := stages[i]
		h := newHarness(appDir, i+1)
		h.logf("%s / %s", s.Module, s.Title)
		err := s.run(h)
		h.stop()
		if err != nil {
			h.logf("failed: %v", err)
			os.Exit(1)
		}
		h.logf("passed")
	}
}
