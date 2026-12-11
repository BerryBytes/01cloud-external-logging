package logging_handler

import (
	"context"

	"github.com/berrybytes/01cloud-external-logging/helper"
	"github.com/berrybytes/01cloud-external-logging/helper/constants"
	"github.com/berrybytes/01cloud-external-logging/helper/logging_helper"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ElasticLogs struct {
	Elastic *LoggingController
}

func NewElasticLogs(logs *LoggingController) *ElasticLogs {
	return &ElasticLogs{
		Elastic: logs,
	}
}

func (data *ElasticLogs) CreateOutput() error {
	loggingReq := data.Elastic.LoggingReq
	client := data.Elastic.DClient
	timeKey := helper.GetTimeKey(data.Elastic.LoggingReq.AdditionalSetting)
	loggingRes := helper.GetGroupVersionResource("clusteroutputs")
	loggingStore := logging_helper.ElasticOutputCrd(loggingReq.Namespace, timeKey, loggingReq.ElasticCredential)
	_, err := client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Get(context.TODO(), "output-"+loggingReq.Namespace, metav1.GetOptions{})
	if err == nil {
		if !loggingReq.Enabled {
			err = client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Delete(context.TODO(), "output-"+loggingReq.Namespace, metav1.DeleteOptions{})
			if err != nil {
				data.Elastic.SendStatus(err.Error(), "Failed", false)
				logrus.Error("error while deleting flow :: ", err)
				return err
			}
		}
		_, err := client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Update(context.TODO(), loggingStore, metav1.UpdateOptions{})
		if err != nil {
			data.Elastic.SendStatus(err.Error(), "Failed", false)
			logrus.Error("error while updating cluster output :: ", err)
			return err
		}
		return nil
	}
	_, err = client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Create(context.TODO(), loggingStore, metav1.CreateOptions{})
	if err != nil {
		data.Elastic.SendStatus(err.Error(), "Failed", false)
		logrus.Error("error while creating cluster output :: ", err)
		return err
	}
	return nil
}
