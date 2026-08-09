package main

import "testing"

func TestParseCommand(t *testing.T) {
	t.Parallel()

	for _, command := range []string{"up", "status", "version"} {
		command := command
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			got, err := parseCommand([]string{command})
			if err != nil {
				t.Fatalf("parseCommand(%q): %v", command, err)
			}
			if got != command {
				t.Fatalf("parseCommand(%q) = %q, want %q", command, got, command)
			}
		})
	}
}

func TestParseCommandRejectsRollbackCommands(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{{}, {"down"}, {"redo"}, {"reset"}, {"up", "down"}} {
		args := args
		t.Run(testName(args), func(t *testing.T) {
			t.Parallel()
			if _, err := parseCommand(args); err == nil {
				t.Fatalf("parseCommand(%q) unexpectedly succeeded", args)
			}
		})
	}
}

func testName(args []string) string {
	if len(args) == 0 {
		return "empty"
	}
	name := args[0]
	for _, arg := range args[1:] {
		name += "_" + arg
	}
	return name
}
