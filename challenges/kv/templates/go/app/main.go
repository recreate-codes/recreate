package main

import (
	"fmt"
	_ "net" // you'll need this in stage 1
)

func main() {
	fmt.Println("Server starting")
	// Stage 1: bind to a port.
	// 1. Listen on TCP port 6379 (net.Listen("tcp", "0.0.0.0:6379"))
	// 2. Accept one client
	// 3. Keep the process alive
	//
	// Read the stage on the site, then run `recreate test`.
}
