package logging_handler

import (
	"context"

	"github.com/berrybytes/01cloud-external-logging/helper"
	"github.com/berrybytes/01cloud-external-logging/helper/constants"
	"github.com/berrybytes/01cloud-external-logging/helper/logging_helper"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type AwsLogs struct {
	Aws *LoggingController
}

func NewAwsLogs(logs *LoggingController) *AwsLogs {
	return &AwsLogs{
		Aws: logs,
	}
}

func (data *AwsLogs) CreateOutput() error {
	loggingReq := data.Aws.LoggingReq
	client := data.Aws.DClient
	timeKey := helper.GetTimeKey(data.Aws.LoggingReq.AdditionalSetting)
	loggingRes := helper.GetGroupVersionResource("clusteroutputs")
	if loggingReq.Enabled {
		err := logging_helper.CreateAwsSecret(data.Aws.ClientSet, loggingReq.Namespace, loggingReq.AwsCredential)
		if err != nil {
			logrus.Error(err)
		}
	}
	loggingStore := logging_helper.AwsOutputCrd(loggingReq.Namespace, timeKey, loggingReq.AwsCredential)
	_, err := client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Get(context.TODO(), "output-"+loggingReq.Namespace, metav1.GetOptions{})
	if err == nil {
		if !loggingReq.Enabled {
			err = client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Delete(context.TODO(), "output-"+loggingReq.Namespace, metav1.DeleteOptions{})
			if err != nil {
				data.Aws.SendStatus(err.Error(), "Failed", false)
				logrus.Error("error while deleting flow :: ", err)
				return err
			}
		}
		_, err := client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Update(context.TODO(), loggingStore, metav1.UpdateOptions{})
		if err != nil {
			data.Aws.SendStatus(err.Error(), "Failed", false)
			logrus.Error("error while updating cluster output :: ", err)
			return err
		}
		return nil
	}
	_, err = client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Create(context.TODO(), loggingStore, metav1.CreateOptions{})
	if err != nil {
		data.Aws.SendStatus(err.Error(), "Failed", false)
		logrus.Error("error while creating cluster output :: ", err)
		return err
	}
	return nil
}
