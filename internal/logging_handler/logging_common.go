package logging_handler

import (
	"context"
	"encoding/json"

	"github.com/berrybytes/01cloud-external-logging/helper"
	"github.com/berrybytes/01cloud-external-logging/helper/constants"
	"github.com/berrybytes/01cloud-external-logging/helper/logging_helper"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

type CommonLogging struct {
	Log *LoggingController
}

func NewCommonLogging(log *LoggingController) *CommonLogging {
	return &CommonLogging{
		Log: log,
	}
}

func (data *CommonLogging) CreateLogging() error {
	loggingReq := data.Log.LoggingReq
	client := data.Log.DClient
	logrus.Info(loggingReq.Namespace)
	namespaceRes := helper.GetGroupVersionResource("namespaces")
	_, err := client.Resource(namespaceRes).Get(context.TODO(), constants.LoggingNamespace, metav1.GetOptions{})
	if err != nil {
		namespaceStore := logging_helper.NamespaceCrd(constants.LoggingNamespace)
		_, err := client.Resource(namespaceRes).Create(context.TODO(), namespaceStore, metav1.CreateOptions{})
		if err != nil {
			return err
		}
	}
	loggingRes := helper.GetGroupVersionResource("loggings")
	_, err = client.Resource(loggingRes).Get(context.TODO(), "logging", metav1.GetOptions{})
	if err != nil {
		loggingStore := logging_helper.LoggingCrd()
		_, err = client.Resource(loggingRes).Create(context.TODO(), loggingStore, metav1.CreateOptions{})
		if err != nil {
			data.Log.SendStatus(err.Error(), "Failed", false)
			logrus.Error("error while creating logging :: ", err)
			return err
		}
	}

	return nil
}

func (data *CommonLogging) CreateFlow() error {
	loggingReq := data.Log.LoggingReq
	client := data.Log.DClient
	loggingRes := helper.GetGroupVersionResource("clusterflows")
	loggingStore := logging_helper.ClusterFlowCrd(loggingReq.Namespace)
	_, err := client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Get(context.TODO(), "flow-"+loggingReq.Namespace, metav1.GetOptions{})
	if err == nil {
		if !data.Log.LoggingReq.Enabled {
			err = client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Delete(context.TODO(), "flow-"+loggingReq.Namespace, metav1.DeleteOptions{})
			if err != nil {
				data.Log.SendStatus(err.Error(), "Failed", false)
				logrus.Error("error while deleting flow :: ", err)
				return err
			}
		}
		var loggingStoreData *unstructured.Unstructured
		b, _ := json.Marshal(loggingStore)
		err = json.Unmarshal(b, &loggingStoreData)
		if err != nil {
			logrus.Info("parse error update ::", err)
		}
		_, err = client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Update(context.TODO(), loggingStoreData, metav1.UpdateOptions{})
		if err != nil {
			data.Log.SendStatus(err.Error(), "Failed", false)
			logrus.Error("error while updating flow :: ", err)
			return err
		}
	}
	var loggingStoreData *unstructured.Unstructured
	b, _ := json.Marshal(loggingStore)
	err = json.Unmarshal(b, &loggingStoreData)
	if err != nil {
		logrus.Info("parse error ::", err)
	}
	_, err = client.Resource(loggingRes).Namespace(constants.LoggingNamespace).Create(context.TODO(), loggingStoreData, metav1.CreateOptions{})
	if err != nil {
		data.Log.SendStatus(err.Error(), "Failed", false)
		logrus.Error("error while creating flow :: ", err)
		return err
	}
	return nil
}
