package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if runtime.GOOS == "windows" {
		os.Exit(0) // the tests use /bin/sh
	}
	os.Exit(m.Run())
}

func sh(script string) Cmd {
	return Cmd{Path: "/bin/sh", Args: []string{"-c", script}}
}

func collect() (func(Line), func() []Line) {
	var mu sync.Mutex
	var lines []Line
	return func(l Line) {
			mu.Lock()
			defer mu.Unlock()
			lines = append(lines, l)
		}, func() []Line {
			mu.Lock()
			defer mu.Unlock()
			return append([]Line(nil), lines...)
		}
}

func TestRunCapturesStdoutAndStderr(t *testing.T) {
	onLine, lines := collect()
	res, err := Run(context.Background(), sh("echo out; echo err >&2"), onLine)
	if err != nil {
		t.Fatal(err)
	}
	if res.ExitCode != 0 {
		t.Errorf("ExitCode = %d", res.ExitCode)
	}
	// stdout and stderr are read concurrently, so their relative order is
	// not defined.
	got := lines()
	seen := map[string]string{}
	for _, l := range got {
		seen[l.Stream] = l.Text
	}
	if len(got) != 2 || seen["stdout"] != "out" || seen["stderr"] != "err" {
		t.Errorf("lines = %#v", got)
	}
	if !strings.Contains(res.Output, "out") || !strings.Contains(res.Output, "err") {
		t.Errorf("Output = %q", res.Output)
	}
}

func TestRunReportsExitCode(t *testing.T) {
	res, err := Run(context.Background(), sh("echo boom >&2; exit 3"), nil)
	if err != nil {
		t.Fatalf("non-zero exit must not be an error: %v", err)
	}
	if res.ExitCode != 3 {
		t.Errorf("ExitCode = %d", res.ExitCode)
	}
	if !strings.Contains(res.Output, "boom") {
		t.Errorf("Output = %q", res.Output)
	}
}

func TestRunMissingBinaryIsError(t *testing.T) {
	_, err := Run(context.Background(), Cmd{Path: "/nonexistent/inkdesk-binary"}, nil)
	if err == nil {
		t.Fatal("want error")
	}
	var se *StartError
	if !errors.As(err, &se) {
		t.Fatalf("err = %v, want *StartError", err)
	}
	if !se.NotFound() {
		t.Errorf("NotFound = false for %v", err)
	}
}

func TestRunDoesNotUseAShell(t *testing.T) {
	dir := t.TempDir()
	res, err := Run(context.Background(), Cmd{
		Path: "/bin/sh",
		Args: []string{"-c", `printf '%s\n' "$1"`, "sh", "$HOME; rm -rf / && echo pwned"},
		Dir:  dir,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(res.Output) != "$HOME; rm -rf / && echo pwned" {
		t.Errorf("argument was interpreted: %q", res.Output)
	}
}

func TestRunUsesDirAndEnv(t *testing.T) {
	dir := t.TempDir()
	res, err := Run(context.Background(), Cmd{
		Path: "/bin/sh",
		Args: []string{"-c", "pwd; echo $INKDESK_TEST"},
		Dir:  dir,
		Env:  []string{"INKDESK_TEST=42"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	// pwd prints the physical path; t.TempDir may hand out a symlinked one.
	want, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Output, want) {
		t.Errorf("Dir not honoured: %q, want %q", res.Output, want)
	}
	if !strings.Contains(res.Output, "42") {
		t.Errorf("Env not passed: %q", res.Output)
	}
}

func TestRunInheritsEnvironment(t *testing.T) {
	t.Setenv("INKDESK_INHERITED", "yes")
	res, err := Run(context.Background(), sh("echo $INKDESK_INHERITED"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(res.Output) != "yes" {
		t.Errorf("Output = %q", res.Output)
	}
}

func TestRunLongLineIsNotSplit(t *testing.T) {
	long := strings.Repeat("x", 200000)
	onLine, lines := collect()
	_, err := Run(context.Background(), Cmd{Path: "/bin/sh", Args: []string{"-c", "printf '%s\\n' \"$1\"", "sh", long}}, onLine)
	if err != nil {
		t.Fatal(err)
	}
	got := lines()
	if len(got) != 1 || len(got[0].Text) != len(long) {
		t.Errorf("got %d lines, first of %d bytes", len(got), len(got[0].Text))
	}
}

func TestRunOutputIsCapped(t *testing.T) {
	res, err := Run(context.Background(), sh("yes inkdesk | head -c 2000000"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Output) > maxOutputBytes {
		t.Errorf("Output is %d bytes, want at most %d", len(res.Output), maxOutputBytes)
	}
	if !strings.HasSuffix(res.Output, "inkdesk\n") {
		t.Error("the tail of the output must be kept")
	}
}

func TestRunCancelKillsProcess(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	_, err := Run(ctx, sh("sleep 30"), nil)
	close(done)
	if err == nil {
		t.Fatal("want error on cancellation")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("took %v to cancel", elapsed)
	}
}

func TestRunTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err := Run(ctx, sh("sleep 30"), nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want DeadlineExceeded", err)
	}
}

func TestRunCancelKillsGrandchildren(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "alive")
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(300 * time.Millisecond)
		cancel()
	}()
	// The shell waits for a background child that keeps rewriting the file.
	script := "sh -c 'while :; do echo alive > " + marker + "; sleep 0.05; done' & wait"
	if _, err := Run(ctx, sh(script), nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	time.Sleep(300 * time.Millisecond)
	if _, err := os.Stat(marker); err == nil {
		if err := os.Remove(marker); err != nil {
			t.Fatal(err)
		}
		time.Sleep(300 * time.Millisecond)
		if _, err := os.Stat(marker); err == nil {
			t.Error("a grandchild process survived cancellation")
		}
	}
}

func TestStartStop(t *testing.T) {
	onLine, lines := collect()
	p, err := Start(sh("echo started; while :; do sleep 0.1; done"), onLine)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if len(lines()) > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if got := lines(); len(got) == 0 || got[0].Text != "started" {
		t.Fatalf("lines = %#v", got)
	}
	if p.Exited() {
		t.Error("process should be running")
	}

	stopped := make(chan error, 1)
	go func() { stopped <- p.Stop() }()
	select {
	case err := <-stopped:
		if err != nil {
			t.Errorf("Stop: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Stop did not return")
	}
	if !p.Exited() {
		t.Error("process should have exited")
	}
	if _, err := p.Wait(); err != nil {
		t.Errorf("Wait after Stop: %v", err)
	}
}

func TestStartProcessExitsByItself(t *testing.T) {
	p, err := Start(sh("exit 7"), nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := p.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if res.ExitCode != 7 {
		t.Errorf("ExitCode = %d", res.ExitCode)
	}
	if !p.Exited() {
		t.Error("Exited = false")
	}
	if err := p.Stop(); err != nil {
		t.Errorf("Stop on an exited process: %v", err)
	}
}

func TestStopIsSafeConcurrently(t *testing.T) {
	p, err := Start(sh("while :; do sleep 0.1; done"), nil)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = p.Stop()
		}()
	}
	wg.Wait()
	if !p.Exited() {
		t.Error("process should have exited")
	}
}

func TestFreePort(t *testing.T) {
	port, err := FreePort()
	if err != nil {
		t.Fatal(err)
	}
	if port < 1024 || port > 65535 {
		t.Errorf("port = %d", port)
	}
}

func TestRunKeepsOrderWithinAStream(t *testing.T) {
	onLine, lines := collect()
	if _, err := Run(context.Background(), sh("printf 'a\nb\nc\n'"), onLine); err != nil {
		t.Fatal(err)
	}
	got := lines()
	if len(got) != 3 || got[0].Text != "a" || got[1].Text != "b" || got[2].Text != "c" {
		t.Errorf("lines = %#v", got)
	}
}

func TestRunNoTrailingNewline(t *testing.T) {
	onLine, lines := collect()
	res, err := Run(context.Background(), sh("printf 'x'"), onLine)
	if err != nil {
		t.Fatal(err)
	}
	if got := lines(); len(got) != 1 || got[0].Text != "x" {
		t.Errorf("lines = %#v", got)
	}
	if res.Output != "x\n" {
		t.Errorf("Output = %q", res.Output)
	}
}

func TestRunOnLineIsNotCalledAfterReturn(t *testing.T) {
	var calls int
	var mu sync.Mutex
	_, err := Run(context.Background(), sh("for i in 1 2 3 4 5; do echo $i; done"), func(Line) {
		mu.Lock()
		calls++
		mu.Unlock()
	})
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	before := calls
	mu.Unlock()
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	after := calls
	mu.Unlock()
	if before != 5 || after != before {
		t.Errorf("calls before=%d after=%d, want 5 and no change", before, after)
	}
}

func TestRunSeparatesStreams(t *testing.T) {
	res, err := Run(context.Background(), sh("echo out; echo err >&2"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stdout != "out\n" || res.Stderr != "err\n" {
		t.Errorf("Stdout = %q, Stderr = %q", res.Stdout, res.Stderr)
	}
	if !strings.Contains(res.Output, "out") || !strings.Contains(res.Output, "err") {
		t.Errorf("Output = %q", res.Output)
	}
	if res.Truncated {
		t.Error("Truncated = true")
	}
}

func TestRunNotTruncatedWhenUnderCap(t *testing.T) {
	res, err := Run(context.Background(), sh("echo hi"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Truncated {
		t.Error("Truncated = true")
	}
}

func TestRunReportsTruncationAndHonoursMaxOutput(t *testing.T) {
	res, err := Run(context.Background(), Cmd{
		Path:      "/bin/sh",
		Args:      []string{"-c", "yes inkdesk | head -c 200000"},
		MaxOutput: 4096,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Truncated {
		t.Error("Truncated = false")
	}
	if len(res.Stdout) > 4096 || len(res.Output) > 4096 {
		t.Errorf("Stdout = %d bytes, Output = %d bytes", len(res.Stdout), len(res.Output))
	}
	if !strings.HasSuffix(res.Stdout, "inkdesk\n") {
		t.Error("the tail of stdout must be kept")
	}
}

func TestStartSeparatesStreams(t *testing.T) {
	p, err := Start(sh("echo out; echo err >&2; exit 0"), nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := p.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if res.Stdout != "out\n" || res.Stderr != "err\n" {
		t.Errorf("Stdout = %q, Stderr = %q", res.Stdout, res.Stderr)
	}
}

func TestRunWritesStdin(t *testing.T) {
	res, err := Run(context.Background(), Cmd{
		Path:  "/bin/sh",
		Args:  []string{"-c", "cat"},
		Stdin: "hello\n世界\n",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stdout != "hello\n世界\n" {
		t.Errorf("Stdout = %q", res.Stdout)
	}
}

func TestRunWithoutStdinSeesEOF(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := Run(ctx, sh("cat; echo done"), nil)
	if err != nil {
		t.Fatalf("a command reading stdin must not block: %v", err)
	}
	if res.Stdout != "done\n" {
		t.Errorf("Stdout = %q", res.Stdout)
	}
}

func TestStartWritesStdin(t *testing.T) {
	p, err := Start(Cmd{Path: "/bin/sh", Args: []string{"-c", "cat"}, Stdin: "from stdin\n"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := p.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if res.Stdout != "from stdin\n" {
		t.Errorf("Stdout = %q", res.Stdout)
	}
}

func TestRunEnvOverridesExistingVariable(t *testing.T) {
	t.Setenv("INKDESK_OVERRIDE", "old")
	res, err := Run(context.Background(), Cmd{
		Path: "/bin/sh",
		Args: []string{"-c", "echo $INKDESK_OVERRIDE"},
		Env:  []string{"INKDESK_OVERRIDE=new"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(res.Stdout) != "new" {
		t.Errorf("Stdout = %q, want new", res.Stdout)
	}
}

func TestRunEnvKeepsOtherVariables(t *testing.T) {
	t.Setenv("INKDESK_KEEP", "kept")
	res, err := Run(context.Background(), Cmd{
		Path: "/bin/sh",
		Args: []string{"-c", "echo $INKDESK_KEEP $INKDESK_NEW"},
		Env:  []string{"INKDESK_NEW=added"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(res.Stdout) != "kept added" {
		t.Errorf("Stdout = %q", res.Stdout)
	}
}
