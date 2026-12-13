// Package run is the seam between sdktool and external commands (gh, git, the
// container engine, Spectral), so every caller can be tested with a fake.
package run

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Runner runs a command and returns its standard output.
type Runner interface {
	Run(name string, args []string) ([]byte, error)
}

// Exec runs real commands, in Dir when it is set.
type Exec struct {
	Dir string
}

// Run returns stdout; on failure the error carries stderr.
func (e Exec) Run(name string, args []string) ([]byte, error) {
	var out, errOut bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Dir = e.Dir
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return out.Bytes(), fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(errOut.String()))
	}
	return out.Bytes(), nil
}

type answer struct {
	out []byte
	err error
}

// Fake answers commands from a table keyed on the full command line.
type Fake struct {
	answers map[string]answer
	calls   []string
}

// NewFake returns an empty fake.
func NewFake() *Fake {
	return &Fake{answers: map[string]answer{}}
}

// On sets the answer for a command line such as "gh release view v0.1.0".
func (f *Fake) On(line string, out []byte, err error) {
	f.answers[line] = answer{out: out, err: err}
}

// Run looks the command line up and records it.
func (f *Fake) Run(name string, args []string) ([]byte, error) {
	line := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, line)
	a, ok := f.answers[line]
	if !ok {
		return nil, fmt.Errorf("unexpected command: %s", line)
	}
	return a.out, a.err
}

// Calls returns the command lines run so far, in order.
func (f *Fake) Calls() []string {
	return append([]string(nil), f.calls...)
}
