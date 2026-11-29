package account_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

func TestAccount(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Account CLI Suite")
}

var shiftbellBinary string

var _ = SynchronizedBeforeSuite(func() []byte {
	path, err := gexec.Build("github.com/bpsoos/shiftbell/cmd/root")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(gexec.CleanupBuildArtifacts)
	return []byte(path)
}, func(path []byte) {
	shiftbellBinary = string(path)
})
