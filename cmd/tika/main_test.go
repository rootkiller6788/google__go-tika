/*
Copyright 2026 Google Inc. All rights reserved.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestMain re-executes the test binary as the tika CLI when the
// GO_TIKA_CLI_TEST environment variable is set, so tests can exercise the
// error paths in main() that end in log.Fatalf.
func TestMain(m *testing.M) {
	if os.Getenv("GO_TIKA_CLI_TEST") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// runCLI runs this binary as the tika command with the given arguments and
// returns its combined output and exit code.
func runCLI(t *testing.T, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), "GO_TIKA_CLI_TEST=1")
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("running %v: %v", args, err)
		}
		code = exitErr.ExitCode()
	}
	return string(out), code
}

func TestMainMissingFilename(t *testing.T) {
	out, code := runCLI(t, "-server_url", "http://localhost:9998", "parse")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; output: %q", code, out)
	}
	if want := "error: you must provide an input filename"; !strings.Contains(out, want) {
		t.Errorf("output = %q, want it to contain %q", out, want)
	}
}

func TestMainOpenFileError(t *testing.T) {
	out, code := runCLI(t, "-server_url", "http://localhost:9998", "-filename", "/nonexistent/nope.txt", "parse")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; output: %q", code, out)
	}
	if want := "error opening file"; !strings.Contains(out, want) {
		t.Errorf("output = %q, want it to contain %q", out, want)
	}
}

func TestMainServerError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	f, err := os.CreateTemp("", "go-tika-test-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("test content")
	f.Close()
	defer os.Remove(f.Name())

	out, code := runCLI(t, "-server_url", ts.URL, "-filename", f.Name(), "parse")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; output: %q", code, out)
	}
	if want := "tika error: response code 500"; !strings.Contains(out, want) {
		t.Errorf("output = %q, want it to contain %q", out, want)
	}
}
