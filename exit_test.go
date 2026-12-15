package cargs

import (
	"os"
	"os/exec"
	"testing"
)

type Empty struct{}

func runExiting(t *testing.T, name string) string {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^"+name+"$")
	cmd.Env = append(os.Environ(), "CARGS_TEST_EXIT=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("expected exit code 0, got %v", err)
	}
	return string(out)
}

func TestHelp(t *testing.T) {
	if os.Getenv("CARGS_TEST_EXIT") == "1" {
		_, _, _ = Parse[Empty]("help", &Input{Args: []string{"-h"}})
		return
	}
	if out := runExiting(t, "TestHelp"); out != "help\n" {
		t.Errorf(`expected "help\n", got "%s"`, out)
	}
}

func TestVersion(t *testing.T) {
	if os.Getenv("CARGS_TEST_EXIT") == "1" {
		_, _, _ = Parse[Empty]("", &Input{Version: "0.0.1", Args: []string{"-V"}})
		return
	}
	if out := runExiting(t, "TestVersion"); out != "0.0.1\n" {
		t.Errorf(`expected "0.0.1\n", got "%s"`, out)
	}
}
