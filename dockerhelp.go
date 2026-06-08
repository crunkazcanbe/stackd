package main

import (
	"os/exec"
	"strings"
	"time"
)

// waitDocker blocks until the docker daemon answers, up to ~60s.
func waitDocker() {
	for i := 0; i < 30; i++ {
		if exec.Command("docker", "info").Run() == nil {
			return
		}
		time.Sleep(2 * time.Second)
	}
}

// containerRunning reports whether a container (by name) is running.
func containerRunning(name string) bool {
	return runOut("docker", "inspect", "-f", "{{.State.Running}}", name) == "true"
}

// stackContainers lists container names for a compose project; if alwaysOn,
// only those labelled sablier.enable=false (the 24/7 ones).
func stackContainers(stack string, alwaysOn bool) []string {
	out := runOut("docker", "ps", "-a",
		"--filter", "label=com.docker.compose.project="+stack,
		"--format", "{{.Names}}")
	var names []string
	for _, n := range strings.Fields(out) {
		if !alwaysOn {
			names = append(names, n)
			continue
		}
		if runOut("docker", "inspect", "-f", `{{index .Config.Labels "sablier.enable"}}`, n) == "false" {
			names = append(names, n)
		}
	}
	return names
}

// targetContainers resolves an entry to the container name(s) it covers.
func targetContainers(stack, svc string) []string {
	if svc != "" {
		return []string{svc}
	}
	return stackContainers(stack, true) // whole stack -> its always-on services
}
