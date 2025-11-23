package command

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// Command abstracts a long-running command, handling output capture and clean
// termination automatically.
type Command struct {
	name   string
	cmd    *exec.Cmd
	cancel context.CancelFunc
}

func (c *Command) runPipe(r io.ReadCloser, t string) {
	for {
		buff := make([]byte, 4096)
		n, err := r.Read(buff)
		if n > 0 {
			fmt.Fprintf(
				os.Stdout,
				"[%s:%s] %s\n",
				c.name,
				t,
				string(buff[:n]),
			)
		}
		if err != nil {
			return
		}
	}
}

// New creates a new Command instance. The name argument is used for writing
// to stdout/stderr and args contains the full command line.
func New(name string, args ...string) (*Command, error) {

	// Create the context for the command
	ctx, cancel := context.WithCancel(context.Background())

	// Setup the command
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 5 * time.Second

	// Redirect stdout
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, err
	}

	// Redirect stderr
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return nil, err
	}

	// Create the Command
	c := &Command{
		name:   name,
		cmd:    cmd,
		cancel: cancel,
	}

	// Launch the goroutines for collecting output
	go c.runPipe(stdoutPipe, "o")
	go c.runPipe(stderrPipe, "e")

	return c, nil
}

// Close stops the command and waits for it to complete.
func (c *Command) Close() {
	c.cancel()
	c.cmd.Wait()
}
