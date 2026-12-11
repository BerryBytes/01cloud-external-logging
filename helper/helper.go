package helper

import (
	"encoding/json"

	"github.com/berrybytes/01cloud-external-logging/helper/constants"
	"github.com/berrybytes/01cloud-external-logging/internal/models"
	"github.com/sirupsen/logrus"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func GetLoggingRequest(data interface{}) *models.LoggingRequest {
	externalRequest := models.LoggingRequest{}
	dataByte := data.([]byte)
	err := json.Unmarshal(dataByte, &externalRequest)
	if err != nil {
		logrus.Error("external request unmarshalling error :: ", err)
		return nil
	}
	return &externalRequest
}

func GetTimeKey(data map[string]interface{}) string {
	if data != nil {
		logrus.Info("additional setting ::", data)
		if key, ok := data["timekey"]; ok {
			return key.(string)
		}
	}
	logrus.Info("time key added")
	return "1m"
}

func GetGroupVersionResource(resource string) schema.GroupVersionResource {
	if res, ok := constants.API_RESOURCES[resource]; ok {
		return schema.GroupVersionResource{Group: res[0], Version: res[1], Resource: resource}
	}
	return schema.GroupVersionResource{}
}
