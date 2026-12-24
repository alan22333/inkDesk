// Package runner runs external commands without a shell, streams their
// output line by line, and makes sure nothing is left running when a command
// is cancelled or stopped.
package runner

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// maxOutputBytes caps how much of each stream a Result keeps. The most
// recent output is kept, because the end of a log is what explains a failure.
const maxOutputBytes = 1 << 20

// killGrace is how long a process gets to exit after SIGTERM before it is
// killed outright.
const killGrace = 2 * time.Second

// Stream names for Line.
const (
	StreamStdout = "stdout"
	StreamStderr = "stderr"
)

// Cmd describes a command. It is executed directly, never through a shell,
// so arguments are passed verbatim.
type Cmd struct {
	Path string   // executable; looked up in PATH when it has no separator
	Args []string // arguments, without the program name
	Dir  string   // working directory; the caller's when empty
	Env  []string // extra "KEY=value" entries, added to the environment

	// Stdin is written to the command's standard input. The command sees
	// end of input once the text is written; with no Stdin it gets an empty
	// input.
	Stdin string

	// MaxOutput caps how many bytes of each stream are kept. Zero means the
	// default cap.
	MaxOutput int
}

// Line is one line of output.
type Line struct {
	Stream string
	Text   string
}

// Result is the outcome of a finished command.
type Result struct {
	ExitCode  int
	Output    string // stdout and stderr interleaved, tail-capped
	Stdout    string // tail-capped
	Stderr    string // tail-capped
	Truncated bool   // some output was dropped because of the cap
	Killed    bool   // the process was stopped by Stop or a cancelled context
}

// StartError reports that a command could not be started.
type StartError struct {
	Path string
	Err  error
}

func (e *StartError) Error() string {
	return fmt.Sprintf("cannot start %s: %v", e.Path, e.Err)
}

func (e *StartError) Unwrap() error { return e.Err }

// NotFound reports whether the executable does not exist.
func (e *StartError) NotFound() bool {
	return errors.Is(e.Err, exec.ErrNotFound) || errors.Is(e.Err, fs.ErrNotExist)
}

// Run starts a command, waits for it, and returns its result. A non-zero
// exit code is reported in the Result, not as an error; an error means the
// command could not be started or was cancelled. onLine, when not nil, is
// called from another goroutine for every line of output, and never after
// Run returns.
func Run(ctx context.Context, c Cmd, onLine func(Line)) (*Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p, err := Start(c, onLine)
	if err != nil {
		return nil, err
	}
	finished := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = p.Stop()
		case <-finished:
		}
	}()
	res, err := p.Wait()
	close(finished)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return res, ctxErr
	}
	return res, err
}

// mergeEnv returns the process environment with overrides applied. Entries
// later in overrides win over earlier ones and over the inherited
// environment.
func mergeEnv(overrides []string) []string {
	if len(overrides) == 0 {
		return nil
	}
	env := os.Environ()
	for _, kv := range overrides {
		key, _, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		found := false
		for i, existing := range env {
			if k, _, _ := strings.Cut(existing, "="); k == key {
				env[i] = kv
				found = true
				break
			}
		}
		if !found {
			env = append(env, kv)
		}
	}
	return env
}

// Process is a running command.
type Process struct {
	cmd    *exec.Cmd
	onLine func(Line)
	out    *tailBuffer // both streams, in arrival order
	stdout *tailBuffer
	stderr *tailBuffer
	wg     sync.WaitGroup
	done   chan struct{}

	mu      sync.Mutex
	stopped bool
	killed  bool

	res *Result
	err error
}

// Start runs a command in the background. Output is delivered to onLine as
// it arrives. Callers must call Wait or Stop.
func Start(c Cmd, onLine func(Line)) (*Process, error) {
	if strings.TrimSpace(c.Path) == "" {
		return nil, &StartError{Path: c.Path, Err: errors.New("no executable")}
	}
	cmd := exec.Command(c.Path, c.Args...)
	cmd.Dir = c.Dir
	cmd.Env = mergeEnv(c.Env)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, &StartError{Path: c.Path, Err: err}
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, &StartError{Path: c.Path, Err: err}
	}
	cmd.Stdin = strings.NewReader(c.Stdin)
	configureProcess(cmd)
	if err := cmd.Start(); err != nil {
		return nil, &StartError{Path: c.Path, Err: err}
	}

	limit := c.MaxOutput
	if limit <= 0 {
		limit = maxOutputBytes
	}
	p := &Process{
		cmd:    cmd,
		onLine: onLine,
		out:    newTailBuffer(limit),
		stdout: newTailBuffer(limit),
		stderr: newTailBuffer(limit),
		done:   make(chan struct{}),
	}
	p.wg.Add(2)
	go p.read(stdout, StreamStdout)
	go p.read(stderr, StreamStderr)
	go p.finish()
	return p, nil
}

func (p *Process) read(r io.Reader, stream string) {
	defer p.wg.Done()
	br := bufio.NewReader(r)
	for {
		line, err := br.ReadString('\n')
		if len(line) > 0 {
			text := strings.TrimRight(line, "\r\n")
			p.out.add(text)
			if stream == StreamStdout {
				p.stdout.add(text)
			} else {
				p.stderr.add(text)
			}
			if p.onLine != nil {
				p.onLine(Line{Stream: stream, Text: text})
			}
		}
		if err != nil {
			return
		}
	}
}

// finish waits for the output readers and then for the process itself.
func (p *Process) finish() {
	p.wg.Wait()
	waitErr := p.cmd.Wait()

	p.mu.Lock()
	killed := p.killed
	p.mu.Unlock()

	res := &Result{ExitCode: 0, Killed: killed}
	if waitErr != nil {
		var ee *exec.ExitError
		if errors.As(waitErr, &ee) {
			res.ExitCode = ee.ExitCode()
		} else {
			res.ExitCode = -1
			p.err = waitErr
		}
	}
	res.Output = p.out.String()
	res.Stdout = p.stdout.String()
	res.Stderr = p.stderr.String()
	res.Truncated = p.out.dropped() || p.stdout.dropped() || p.stderr.dropped()
	p.res = res
	close(p.done)
}

// Wait blocks until the process has exited and returns its result.
func (p *Process) Wait() (*Result, error) {
	<-p.done
	return p.res, p.err
}

// Exited reports whether the process has finished.
func (p *Process) Exited() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

// Stop asks the process and everything it started to exit, and returns once
// they have. It is safe to call from several goroutines and on a process
// that has already exited.
func (p *Process) Stop() error {
	if p.Exited() {
		return nil
	}
	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		<-p.done
		return nil
	}
	p.stopped, p.killed = true, true
	err := terminate(p.cmd)
	p.mu.Unlock()

	go func() {
		select {
		case <-p.done:
		case <-time.After(killGrace):
			_ = kill(p.cmd)
		}
	}()
	<-p.done
	return err
}

// FreePort returns a TCP port that was free on the loopback interface a
// moment ago.
func FreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// tailBuffer keeps the most recent lines up to a byte limit.
type tailBuffer struct {
	mu    sync.Mutex
	lines []string
	size  int
	limit int
	lost  int // lines dropped to stay within limit
}

func newTailBuffer(limit int) *tailBuffer {
	return &tailBuffer{limit: limit}
}

func (b *tailBuffer) add(s string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lines = append(b.lines, s)
	b.size += len(s) + 1
	for b.size > b.limit && len(b.lines) > 1 {
		b.size -= len(b.lines[0]) + 1
		b.lines = b.lines[1:]
		b.lost++
	}
}

// dropped reports whether any line was discarded.
func (b *tailBuffer) dropped() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lost > 0
}

func (b *tailBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.lines) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.Grow(b.size)
	for _, l := range b.lines {
		sb.WriteString(l)
		sb.WriteByte('\n')
	}
	return sb.String()
}
