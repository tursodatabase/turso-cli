package cmd

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestRootCommandWithoutLogin(t *testing.T) {
	const childEnv = "TURSO_TEST_ROOT_COMMAND_CHILD"
	if os.Getenv(childEnv) == "1" {
		rootCmd.SetArgs(os.Args[3:])
		Execute()
		os.Exit(0)
	}

	for _, tc := range []struct {
		name     string
		args     []string
		exitCode int
	}{
		{name: "requires login", args: []string{"auth", "whoami"}, exitCode: 1},
		{name: "works without login", args: []string{"completion", "bash"}, exitCode: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"-test.run=^TestRootCommandWithoutLogin$", "--", "-c", t.TempDir()}
			child := exec.CommandContext(t.Context(), os.Args[0], append(args, tc.args...)...)
			child.Env = append(os.Environ(), childEnv+"=1", ENV_ACCESS_TOKEN+"=")
			var stdout, stderr bytes.Buffer
			child.Stdout, child.Stderr = &stdout, &stderr
			err := child.Run()
			if code := child.ProcessState.ExitCode(); code != tc.exitCode {
				t.Fatalf("exit code = %d, want %d (%v); stdout = %q, stderr = %q", code, tc.exitCode, err, stdout.String(), stderr.String())
			}

			if tc.exitCode == 0 {
				if stdout.Len() == 0 || stderr.Len() != 0 {
					t.Fatalf("expected completion on stdout only; stdout = %q, stderr = %q", stdout.String(), stderr.String())
				}
			} else if stdout.Len() != 0 || !strings.Contains(stderr.String(), "turso auth login") {
				t.Fatalf("expected login guidance on stderr only; stdout = %q, stderr = %q", stdout.String(), stderr.String())
			}
		})
	}
}
