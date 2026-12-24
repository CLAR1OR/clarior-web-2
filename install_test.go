package main

import (
	"os/exec"
	"strings"
	"testing"
)

// The publisher units must pass systemd's own checks (typos in keys,
// missing ExecStart target, bad time spans).
func TestPublisherUnitsVerify(t *testing.T) {
	if _, err := exec.LookPath("systemd-analyze"); err != nil {
		t.Skip("systemd-analyze not available")
	}
	out, err := exec.Command("systemd-analyze", "--user", "verify",
		"install/systemd/clarior-publish.service", "install/systemd/clarior-publish.timer").CombinedOutput()
	if err != nil || strings.Contains(string(out), "clarior-publish") {
		t.Errorf("systemd-analyze verify: %v\n%s", err, out)
	}
}
