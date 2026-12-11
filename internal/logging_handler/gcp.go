package logging_handler

import (
	"context"

	"github.com/berrybytes/01cloud-external-logging/helper"
	"github.com/berrybytes/01cloud-external-logging/helper/constants"
	"github.com/berrybytes/01cloud-external-logging/helper/logging_helper"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type GCPLogs struct {
	GCP *LoggingController
}

func NewGCPLogs(logs *LoggingController) *GCPLogs {
	return &GCPLogs{
		GCP: logs,
	}
}

func (data *GCPLogs) CreateOutput() error {
	loggingReq := data.GCP.LoggingReq
	client := data.GCP.DClient
	timeKey := helper.GetTimeKey(data.GCP.LoggingReq.AdditionalSetting)
	loggingRes := helper.GetGroupVersionResource("clusteroutputs")
	if loggingReq.Enabled {
		err := logging_helper.CreateGcpSecret(data.GCP.ClientSet, loggingReq.Namespace, loggingReq.GCPCredential.KeyFile)
		if err != nil {
			logrus.Info(err)
		}
	}
	loggingStore := logging_helper.GCPOutputCrd(loggingReq.Namespace, timeKey, loggingReq.GCPCredential)
	_, err := client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Get(context.TODO(), "output-"+loggingReq.Namespace, metav1.GetOptions{})
	if err == nil {
		if !loggingReq.Enabled {
			err = client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Delete(context.TODO(), "output-"+loggingReq.Namespace, metav1.DeleteOptions{})
			if err != nil {
				data.GCP.SendStatus(err.Error(), "Failed", false)
				logrus.Error("error while deleting flow :: ", err)
				return err
			}
		}
		_, err := client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Update(context.TODO(), loggingStore, metav1.UpdateOptions{})
		if err != nil {
			data.GCP.SendStatus(err.Error(), "Failed", false)
			logrus.Error("error while updating cluster output :: ", err)
			return err
		}
		return nil
	}
	_, err = client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Create(context.TODO(), loggingStore, metav1.CreateOptions{})
	if err != nil {
		data.GCP.SendStatus(err.Error(), "Failed", false)
		logrus.Error("error while creating cluster output :: ", err)
		return err
	}
	return nil
}
