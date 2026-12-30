// Package integration_test tests butze's packages working together on a real
// filesystem. External tools are replaced by fakes, so it needs neither nix nor
// libvirt.
package integration_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestIntegration(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Integration Suite", Label("integration"))
}
