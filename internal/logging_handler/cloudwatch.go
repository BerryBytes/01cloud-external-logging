package logging_handler

import (
	"context"

	"github.com/berrybytes/01cloud-external-logging/helper"
	"github.com/berrybytes/01cloud-external-logging/helper/constants"
	"github.com/berrybytes/01cloud-external-logging/helper/logging_helper"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type CloudWatchLogs struct {
	CloudWatch *LoggingController
}

func NewCloudWatchLogs(logs *LoggingController) *CloudWatchLogs {
	return &CloudWatchLogs{
		CloudWatch: logs,
	}
}

func (data *CloudWatchLogs) CreateOutput() error {
	loggingReq := data.CloudWatch.LoggingReq
	client := data.CloudWatch.DClient
	timeKey := helper.GetTimeKey(data.CloudWatch.LoggingReq.AdditionalSetting)
	loggingRes := helper.GetGroupVersionResource("clusteroutputs")
	loggingStore := logging_helper.CloudWatchOutputCrd(loggingReq.Namespace, timeKey, loggingReq.AwsCredential)
	_, err := client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Get(context.TODO(), "output-"+loggingReq.Namespace, metav1.GetOptions{})
	if err == nil {
		if !loggingReq.Enabled {
			err = client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Delete(context.TODO(), "output-"+loggingReq.Namespace, metav1.DeleteOptions{})
			if err != nil {
				data.CloudWatch.SendStatus(err.Error(), "Failed", false)
				logrus.Error("error while deleting flow :: ", err)
				return err
			}
		}
		_, err := client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Update(context.TODO(), loggingStore, metav1.UpdateOptions{})
		if err != nil {
			data.CloudWatch.SendStatus(err.Error(), "Failed", false)
			logrus.Error("error while updating cluster output :: ", err)
			return err
		}
		return nil
	}
	_, err = client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Create(context.TODO(), loggingStore, metav1.CreateOptions{})
	if err != nil {
		data.CloudWatch.SendStatus(err.Error(), "Failed", false)
		logrus.Error("error while creating cluster output :: ", err)
		return err
	}
	return nil
}
