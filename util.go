package main

import (
	"os"
	"os/exec"
	"strings"
)

func hasFlag(args []string, f string) bool {
	for _, a := range args {
		if a == f {
			return true
		}
	}
	return false
}

// splitEntry turns "net_1/pihole" -> ("net_1","pihole"); "net_2" -> ("net_2","").
func splitEntry(e string) (string, string) {
	e = strings.TrimSpace(e)
	if i := strings.Index(e, "/"); i >= 0 {
		return e[:i], e[i+1:]
	}
	return e, ""
}

// run executes a command, streaming output to stdout/stderr.
func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// runOut executes a command and returns trimmed stdout ("" on error).
func runOut(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// upArgs builds `up <stack> [service] [mode]` for the stacks program.
func upArgs(stack, svc, mode string) []string {
	a := []string{"up", stack}
	if svc != "" {
		a = append(a, svc)
	}
	if mode != "" {
		a = append(a, mode)
	}
	return a
}
