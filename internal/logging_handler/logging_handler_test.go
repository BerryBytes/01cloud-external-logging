package logging_handler_test

import (
	. "github.com/berrybytes/01cloud-external-logging/internal/logging_handler"
	"github.com/berrybytes/01cloud-external-logging/internal/models"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe("AWS", func() {
	log, _ := NewFakeRepo()
	log.Logs.LoggingReq.Provider = "s3"

	Context("Create cluster output for aws", func() {
		It("created cluster output", func() {
			err := LoggingProcessController(log)
			Expect(err).NotTo(HaveOccurred())
		})
		It("create namespace error", func() {
			log.Logs.LoggingReq.Namespace = ""
			aws := models.AwsCredential{}
			log.Logs.LoggingReq.AwsCredential = aws
			err := LoggingProcessController(log)
			Expect(err).To(HaveOccurred())
		})
	})

})

var _ = Describe("GCP", func() {
	log, _ := NewFakeRepo()
	log.Logs.LoggingReq.Provider = "gcp"
	Context("Create cluster output for gcp", func() {
		It("created cluster output", func() {
			err := LoggingProcessController(log)
			Expect(err).NotTo(HaveOccurred())
		})
		It("create namespace error", func() {
			log.Logs.LoggingReq.Namespace = ""
			err := LoggingProcessController(log)
			Expect(err).To(HaveOccurred())
		})

	})

})

var _ = Describe("Cloudwatch", func() {
	log, _ := NewFakeRepo()
	log.Logs.LoggingReq.Provider = "cloudwatch"
	Context("Create cluster output for cloudwatch", func() {
		It("created cluster output", func() {
			err := LoggingProcessController(log)
			Expect(err).NotTo(HaveOccurred())
		})
		It("create namespace error", func() {
			log.Logs.LoggingReq.Namespace = ""
			err := LoggingProcessController(log)
			Expect(err).To(HaveOccurred())
		})

	})

})

var _ = Describe("Elastic", func() {
	log, _ := NewFakeRepo()
	log.Logs.LoggingReq.Provider = "elastic"
	Context("Create cluster output for elastic", func() {
		It("created cluster output", func() {
			err := LoggingProcessController(log)
			Expect(err).NotTo(HaveOccurred())

		})
		It("create namespace error", func() {
			log.Logs.LoggingReq.Namespace = ""
			err := LoggingProcessController(log)
			Expect(err).To(HaveOccurred())
		})

	})

})

var _ = Describe("Loki", func() {
	log, _ := NewFakeRepo()
	log.Logs.LoggingReq.Provider = "loki"
	Context("Create cluster output for loki", func() {
		It("created cluster output", func() {
			err := LoggingProcessController(log)
			Expect(err).NotTo(HaveOccurred())
		})
		It("create namespace error", func() {
			log.Logs.LoggingReq.Namespace = ""
			err := LoggingProcessController(log)
			Expect(err).To(HaveOccurred())
		})

	})

})

var _ = Describe("Config", func() {
	log, _ := NewFakeRepo()
	log.Logs.LoggingReq.Provider = "loki"
	kubeconfigpath := "data"
	Context("Create config issue", func() {
		It("kubeconfig path not correct", func() {
			err := log.Logs.GetConfig(kubeconfigpath)
			Expect(err).To(HaveOccurred())
		})
		It("kubeconfig path empty", func() {
			err := log.Logs.GetConfig("")
			Expect(err).To(HaveOccurred())
		})

	})

})
