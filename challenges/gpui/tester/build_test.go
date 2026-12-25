package main

import (
	"strings"
	"testing"
)

// Rust refuses a file with a doc comment that has nothing after it. That
// happens when every line of an item has a tag and its doc comment has none.
func TestDocCommentsHaveAnItemAtEveryStage(t *testing.T) {
	files, err := checkFiles.ReadDir("checks")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		data, err := checkFiles.ReadFile("checks/" + f.Name())
		if err != nil {
			t.Fatal(err)
		}
		for form := 1; form <= len(stages); form++ {
			// An app's own stage and later ones are the only ones that compile it.
			if n := firstStage(f.Name()); form < n {
				continue
			}
			open := false
			for line := range strings.SplitSeq(source(string(data), form, false), "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "///") {
					open = true
				} else if line != "" && !strings.HasPrefix(line, "//") {
					open = false
				}
			}
			if open {
				t.Errorf("%s at stage %d ends with a doc comment that has nothing after it", f.Name(), form)
			}
		}
	}
}

// firstStage returns the first stage that compiles a file from checks/.
func firstStage(name string) int {
	for i, s := range stages {
		if s.Slug+".rs" == name {
			return i + 1
		}
	}
	switch name {
	case "counters.rs":
		return viewStage
	case "list.rs":
		return listStage
	}
	return 1
}
