package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// buildCLI compiles the command line tool so the tests can check its output
// and process exit status. The VM tests call the same code in process, where
// os.Exit cannot be observed.
func buildCLI(t *testing.T) string {
	t.Helper()

	name := "delatum"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)

	cmd := exec.Command("go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build delatum: %v\n%s", err, out)
	}
	return bin
}

// runCLI returns the output of the command and its process exit code.
func runCLI(t *testing.T, bin string, args ...string) (string, string, int) {
	t.Helper()

	cmd := exec.Command(bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err == nil {
		return stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("run %v: %v", args, err)
	}
	return stdout.String(), stderr.String(), exitErr.ExitCode()
}

func TestHelloWorldCLI(t *testing.T) {
	bin := buildCLI(t)

	stdout, stderr, code := runCLI(t, bin, "run", "hello.tw")
	if code != 0 {
		t.Fatalf("exit code is %d, want 0; stderr: %s", code, stderr)
	}
	if got, want := stdout, "Hello, world!\n"; got != want {
		t.Fatalf("output is %q, want %q", got, want)
	}
	if stderr != "" {
		t.Fatalf("unexpected stderr: %q", stderr)
	}
}

func TestCLIExitCodeFromHalt(t *testing.T) {
	bin := buildCLI(t)

	path := filepath.Join(t.TempDir(), "exit.tw")
	if err := os.WriteFile(path, []byte("halt 7\n"), 0644); err != nil {
		t.Fatal(err)
	}

	_, stderr, code := runCLI(t, bin, "run", path)
	if code != 7 {
		t.Fatalf("exit code is %d, want 7; stderr: %s", code, stderr)
	}
	if stderr != "" {
		t.Fatalf("unexpected stderr: %q", stderr)
	}
}

func TestBuiltCLIBuildsTwiSource(t *testing.T) {
	bin := buildCLI(t)

	dir := t.TempDir()
	src := filepath.Join(dir, "lib.twi")
	out := filepath.Join(dir, "lib.twb")
	if err := os.WriteFile(src, []byte("halt 0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, code := runCLI(t, bin, "build", src)
	if code != 0 {
		t.Fatalf("build exit code is %d, want 0; stderr: %s", code, stderr)
	}
	if got, want := stdout, "built: "+out+"\n"; got != want {
		t.Fatalf("build output is %q, want %q", got, want)
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("expected output file %s: %v", out, err)
	}
	if _, err := os.Stat(src + ".twb"); !os.IsNotExist(err) {
		t.Fatalf("unexpected double-extension output: %v", err)
	}
}

// TestBuiltCLIBuildsBytecode checks that build writes the TWORM header and
// the bytecode from Assemble, then runs the result through the direct
// bytecode path with a user argument.
func TestBuiltCLIBuildsBytecode(t *testing.T) {
	bin := buildCLI(t)

	dir := t.TempDir()
	src := filepath.Join(dir, "prog.tw")
	out := filepath.Join(dir, "prog.twb")
	// Print argc as a digit so the direct run also checks argument passing.
	program := "add @0 48 @1\nputc 1 @1\nhalt 7\n"
	if err := os.WriteFile(src, []byte(program), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, code := runCLI(t, bin, "build", src)
	if code != 0 {
		t.Fatalf("build exit code is %d, want 0; stderr: %s", code, stderr)
	}
	if got, want := stdout, "built: "+out+"\n"; got != want {
		t.Fatalf("build output is %q, want %q", got, want)
	}
	if stderr != "" {
		t.Fatalf("unexpected stderr from build: %q", stderr)
	}

	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	bytecode, err := Assemble(src)
	if err != nil {
		t.Fatalf("assemble %s: %v", src, err)
	}
	want := append([]byte("TWORM\x01"), bytecode...)
	if !bytes.Equal(got, want) {
		t.Fatalf("built bytecode does not match Assemble output")
	}

	stdout, stderr, code = runCLI(t, bin, out, "extra")
	if code != 7 {
		t.Fatalf("bytecode exit code is %d, want 7; stderr: %s", code, stderr)
	}
	if got, want := stdout, "2"; got != want {
		t.Fatalf("bytecode output is %q, want %q", got, want)
	}
	if stderr != "" {
		t.Fatalf("unexpected stderr from bytecode run: %q", stderr)
	}
}

func TestBuiltCLIRejectsInvalidBytecode(t *testing.T) {
	bin := buildCLI(t)
	dir := t.TempDir()

	cases := []struct {
		name    string
		data    string
		wantErr string
	}{
		{"bad magic", "not bytecode\n", "invalid bytecode file"},
		{"short header", "TWORM", "invalid bytecode file"},
		{"unsupported segment", "TWORM\x02", "unsupported segment number"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, strings.ReplaceAll(tc.name, " ", "_")+".twb")
			if err := os.WriteFile(path, []byte(tc.data), 0644); err != nil {
				t.Fatal(err)
			}

			_, stderr, code := runCLI(t, bin, path)
			if code != 1 {
				t.Fatalf("exit code is %d, want 1; stderr: %s", code, stderr)
			}
			if !strings.Contains(stderr, tc.wantErr) {
				t.Fatalf("stderr does not contain %q: %q", tc.wantErr, stderr)
			}
		})
	}
}

// TestCLIUsageWithoutArguments runs the tool with no arguments at all. It has
// to print the usage block on stderr and exit with status 1.
func TestCLIUsageWithoutArguments(t *testing.T) {
	bin := buildCLI(t)

	stdout, stderr, code := runCLI(t, bin)
	if code != 1 {
		t.Fatalf("exit code is %d, want 1; stderr: %s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("unexpected stdout: %q", stdout)
	}
	if !strings.HasPrefix(stderr, "usage:\n") {
		t.Fatalf("stderr does not start with the usage block: %q", stderr)
	}

	// Every command the switch in main accepts has to appear here, otherwise
	// there is no way to discover it.
	for _, line := range []string{
		"delatum run <file.tw> [args...]",
		"delatum build <file.tw>",
		"delatum doc [instruction]",
		"delatum self-install",
		"delatum install",
		"delatum uninstall",
		"delatum <file.twb> [args...]",
		"delatum <file.tw> [args...]",
	} {
		if !strings.Contains(stderr, line) {
			t.Fatalf("usage is missing %q:\n%s", line, stderr)
		}
	}
}

// TestCLIMissingSubcommandArgument covers the run and build commands when the
// file argument is absent. Both print a one line usage and exit with status 1.
func TestCLIMissingSubcommandArgument(t *testing.T) {
	bin := buildCLI(t)

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"run", []string{"run"}, "usage: delatum run <file.tw> [args...]"},
		{"build", []string{"build"}, "usage: delatum build <file.tw>"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := runCLI(t, bin, tc.args...)
			if code != 1 {
				t.Fatalf("exit code is %d, want 1; stderr: %s", code, stderr)
			}
			if stdout != "" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
			if !strings.Contains(stderr, tc.want) {
				t.Fatalf("stderr does not contain %q: %q", tc.want, stderr)
			}
		})
	}
}

// TestCLIUnknownCommand checks that a token which is neither a command nor a
// runnable file is rejected with a message and the usage block.
func TestCLIUnknownCommand(t *testing.T) {
	bin := buildCLI(t)

	// A directory exists on disk but is not a program, so it falls through to
	// the same unknown command path.
	dir := t.TempDir()

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"not a file", []string{"frobnicate"}, `delatum: unknown command "frobnicate"`},
		{"directory", []string{dir}, "unknown command"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := runCLI(t, bin, tc.args...)
			if code != 1 {
				t.Fatalf("exit code is %d, want 1; stderr: %s", code, stderr)
			}
			if stdout != "" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
			if !strings.Contains(stderr, tc.want) {
				t.Fatalf("stderr does not contain %q: %q", tc.want, stderr)
			}
			if !strings.Contains(stderr, "usage:") {
				t.Fatalf("stderr is missing the usage block: %q", stderr)
			}
		})
	}
}

func TestCLIDocListsAllInstructions(t *testing.T) {
	bin := buildCLI(t)

	stdout, stderr, code := runCLI(t, bin, "doc")
	if code != 0 {
		t.Fatalf("exit code is %d, want 0; stderr: %s", code, stderr)
	}
	if stderr != "" {
		t.Fatalf("unexpected stderr: %q", stderr)
	}

	for name := range opcodeMap {
		if _, ok := instructions[name]; !ok {
			t.Fatalf("opcode %q is implemented but missing from doc instructions", name)
		}
		if !strings.Contains(stdout, name) {
			t.Fatalf("doc output does not mention instruction %q", name)
		}
	}
	for name := range instructions {
		if _, ok := opcodeMap[name]; !ok {
			t.Fatalf("doc lists instruction %q but the assembler has no such opcode", name)
		}
	}

	for name, d := range directives {
		if !strings.Contains(stdout, name) {
			t.Fatalf("doc output does not mention directive %q", name)
		}
		if !strings.Contains(stdout, d.Syntax) {
			t.Fatalf("doc output does not mention syntax for directive %q", name)
		}
	}

	for _, section := range []string{
		"DELATUM INSTRUCTION SET",
		"DIRECTIVES",
		"OPERAND FORMS",
		"CONVENTIONS (BY EXAMPLE PROGRAMS)",
	} {
		if !strings.Contains(stdout, section) {
			t.Fatalf("doc output missing section %q", section)
		}
	}
}

func TestCLIDocForEachInstruction(t *testing.T) {
	bin := buildCLI(t)

	names := make([]string, 0, len(instructions)+len(directives))
	for name := range instructions {
		names = append(names, name)
	}
	for name := range directives {
		names = append(names, name)
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			stdout, stderr, code := runCLI(t, bin, "doc", name)
			if code != 0 {
				t.Fatalf("exit code is %d, want 0; stderr: %s", code, stderr)
			}
			if stderr != "" {
				t.Fatalf("unexpected stderr: %q", stderr)
			}

			want := instructions[name]
			if d, ok := directives[name]; ok {
				want = d
			}
			if !strings.Contains(stdout, "Syntax:   "+want.Syntax) {
				t.Fatalf("doc output missing syntax for %q: %q", name, stdout)
			}
			if !strings.Contains(stdout, "Summary:  "+want.Summary) {
				t.Fatalf("doc output missing summary for %q: %q", name, stdout)
			}
			for _, line := range strings.Split(want.Example, "\n") {
				if !strings.Contains(stdout, "  "+line) {
					t.Fatalf("doc output missing example line for %q: %q", name, line)
				}
			}
		})
	}
}

func TestCLIDocUnknownInstruction(t *testing.T) {
	bin := buildCLI(t)

	stdout, stderr, code := runCLI(t, bin, "doc", "nope")
	if code != 1 {
		t.Fatalf("exit code is %d, want 1; stderr: %s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("unexpected stdout: %q", stdout)
	}
	if !strings.Contains(stderr, `doc: unknown instruction "nope"`) {
		t.Fatalf("stderr missing unknown instruction message: %q", stderr)
	}
}
