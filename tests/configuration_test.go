//go:build e2e

package tests

import "testing"

func TestConfigurationIsInstalledAndHealthy(t *testing.T) {
	kubectl(t, "wait", "configuration/darplane", "--for=condition=Installed", "--timeout=5m")
	kubectl(t, "wait", "configuration/darplane", "--for=condition=Healthy", "--timeout=5m")
}
