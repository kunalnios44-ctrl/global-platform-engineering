package main

import (
	"os"
	"testing"
)

func TestRunCommands(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want int
	}{
		{name: "version", args: []string{"version"}},
		{name: "status", args: []string{"status"}},
		{name: "help", args: []string{"help"}},
		{name: "unknown", args: []string{"unknown"}, want: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := run(tc.args, os.Stdout, os.Stderr); got != tc.want {
				t.Fatalf("run() = %d, want %d", got, tc.want)
			}
		})
	}
}
