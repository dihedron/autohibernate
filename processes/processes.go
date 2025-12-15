package processes

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Process struct {
	Name        string
	PID         int
	CommandLine []string
	Path        string
}

func (p *Process) String() string {
	return fmt.Sprintf("%s (%s)", p.Name, p.Path)
}

type Option func(*Process)

func WithPID() Option {
	return func(p *Process) {
		pid, err := strconv.Atoi(p.Name)
		if err != nil {
			slog.Error("not a number", "entry", p.Name)
			return
		}
		p.PID = pid
	}
}

func WithCommandLine() Option {
	return func(p *Process) {
		path := filepath.Join("/proc", strconv.Itoa(p.PID), "cmdline")
		content, err := os.ReadFile(path)
		if err != nil {
			slog.Error("cannot read command line", "error", err)
			return
		}
		slog.Debug("command line", "content", string(content))
		p.CommandLine = strings.Split(string(content), " ")
	}
}

func ListProcesses(options ...Option) ([]*Process, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		slog.Error("cannot read /proc", "error", err)
		return nil, err
	}
	var processes []*Process
	for _, entry := range entries {
		if !entry.IsDir() {
			slog.Debug("not a directory", "entry", entry.Name())
			continue
		}
		process := &Process{
			Name: entry.Name(),
			Path: filepath.Join("/proc", entry.Name()),
		}
		for _, option := range options {
			option(process)
		}
		processes = append(processes, process)
	}
	return processes, nil
}
