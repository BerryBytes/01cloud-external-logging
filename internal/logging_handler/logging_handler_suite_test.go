package logging_handler_test

import (
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"

	"testing"
)

func TestLoggingHandler(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "LoggingHandler Suite")
}
