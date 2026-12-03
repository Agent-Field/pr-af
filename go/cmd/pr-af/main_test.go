package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Agent-Field/pr-af/go/internal/node"
)

func TestHandleArgs(t *testing.T) {
	cases := []struct {
		name   string
		args   []string
		exit   bool
		code   int
		stdout string
		stderr string
	}{
		{name: "no args starts the node", args: nil, exit: false},
		{name: "--help", args: []string{"--help"}, exit: true, code: 0, stdout: "Usage: pr-af"},
		{name: "-h", args: []string{"-h"}, exit: true, code: 0, stdout: "Usage: pr-af"},
		{name: "--version", args: []string{"--version"}, exit: true, code: 0, stdout: "pr-af " + node.Version},
		{name: "unknown flag", args: []string{"--port=9000"}, exit: true, code: 2, stderr: `unknown argument "--port=9000"`},
		{name: "unknown positional", args: []string{"serve"}, exit: true, code: 2, stderr: `unknown argument "serve"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, exit := handleArgs(tc.args, &stdout, &stderr)
			if exit != tc.exit || code != tc.code {
				t.Fatalf("handleArgs(%q) = (%d, %v), want (%d, %v)", tc.args, code, exit, tc.code, tc.exit)
			}
			if !strings.Contains(stdout.String(), tc.stdout) {
				t.Errorf("stdout = %q, want it to contain %q", stdout.String(), tc.stdout)
			}
			if !strings.Contains(stderr.String(), tc.stderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tc.stderr)
			}
			if tc.stdout == "" && stdout.Len() != 0 {
				t.Errorf("unexpected stdout %q", stdout.String())
			}
			if tc.stderr == "" && stderr.Len() != 0 {
				t.Errorf("unexpected stderr %q", stderr.String())
			}
		})
	}
}
