package main

import (
	"flag"
	"os"
	"testing"
)

var update = flag.Bool("update", false, "rewrite docs/COMMANDS.md from 9vcs help")

const commandsDocPath = "../../docs/COMMANDS.md"

// commandsDoc is docs/COMMANDS.md: 9vcs help's text, so the published
// command reference is exactly what the binary prints.
func commandsDoc() string {
	return `# 9vcs commands

This is ` + "`9vcs help`" + `, the complete list of commands and flags. The
[README](../README.md) shows how they fit together, from working alone
to working with a team.

` + "```text\nusage: 9vcs [-C <path>] <command> [arguments]\n" + usageText + "```\n" + `
This file is generated from the help text: change the text in
` + "`cmd/9vcs/main.go`" + ` and run

` + "```\ngo test ./cmd/9vcs -run TestCommandsDocIsCurrent -update\n```\n"
}

func TestCommandsDocIsCurrent(t *testing.T) {
	want := commandsDoc()
	if *update {
		if err := os.WriteFile(commandsDocPath, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(commandsDocPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatal("docs/COMMANDS.md is out of date with 9vcs help: run go test ./cmd/9vcs -run TestCommandsDocIsCurrent -update")
	}
}
