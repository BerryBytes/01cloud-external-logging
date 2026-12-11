package logging_handler

import (
	"github.com/sirupsen/logrus"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (esController *LoggingController) SendStatus(msg string, status string, success bool) {
	typ := "Normal"
	if !success {
		typ = "Error"
	}
	event := GetEvents(esController.LoggingReq.Namespace, msg, typ, status)
	esController.WsConn.EmitEvents(esController.LoggingReq.EnvironmentId, event)
	go func() {
		err := esController.StoreClient.Event().StoreEventData(event)
		if err != nil {
			logrus.Error(err)
		}
	}()
}

func GetEvents(ns string, msg string, typ string, reason string) *v1.Event {
	event := v1.Event{
		ObjectMeta: metav1.ObjectMeta{
			CreationTimestamp: metav1.Now(),
			Name:              "external-logging-" + ns,
			Namespace:         ns,
		},
		InvolvedObject: v1.ObjectReference{
			Kind:      "Logging",
			Namespace: ns,
			Name:      "external-logging-" + ns,
		},
		Message: msg,
		Type:    typ,
		Reason:  reason,
	}
	return &event
}
