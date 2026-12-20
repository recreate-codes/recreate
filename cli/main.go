// Command recreate is the re:Create command-line tool.
//
//	recreate init <challenge> [--language <language>] [directory]
//	recreate test
//	recreate submit
//	recreate update
package main

import (
	"fmt"
	"os"
)

// Set at build time with -ldflags "-X main.version=... -X main.repo=... -X main.siteURL=...".
var (
	version = "dev"
	repo    = "OWNER/recreate"
	siteURL = "http://localhost:4321"
)

const usage = `re:Create — build real systems from scratch.

Usage:
  recreate init <challenge> [--language <lang>] [dir]   start a new project
  recreate test                                        test your code (run inside a project)
  recreate submit                                      save your code for the stage you passed (Pro)
  recreate login                                       save your progress online
  recreate logout                                      forget the login on this computer
  recreate whoami                                      show who you're logged in as
  recreate update [--check]                            get the latest version of recreate

Example:
  recreate init kv                    asks which language
  recreate init kv --language python
  cd recreate-kv-python
  recreate test
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	removeOldExecutable()
	var err error
	switch os.Args[1] {
	case "init":
		err = runInit(os.Args[2:])
	case "test":
		var passed bool
		passed, err = runTest()
		if err == nil && !passed {
			os.Exit(1)
		}
	case "submit":
		err = runSubmit(os.Args[2:])
	case "login":
		err = runLogin(os.Args[2:])
	case "logout":
		err = runLogout()
	case "whoami":
		err = runWhoami()
	case "update", "upgrade":
		err = runUpdate(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Println("recreate", version)
	case "help", "--help", "-h":
		fmt.Print(usage)
	default:
		fmt.Printf("Unknown command %q.\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// releaseURL is where init downloads templates and testers from.
// RECREATE_RELEASE_URL overrides it, for local development.
func releaseURL() string {
	if u := os.Getenv("RECREATE_RELEASE_URL"); u != "" {
		return u
	}
	return "https://github.com/" + repo + "/releases/latest/download"
}

func site() string {
	if u := os.Getenv("RECREATE_SITE_URL"); u != "" {
		return u
	}
	return siteURL
}
