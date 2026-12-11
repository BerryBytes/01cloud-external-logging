package main

import (
	"github.com/berrybytes/01cloud-external-logging/helper/constants"
	message_helper "github.com/berrybytes/01cloud-external-logging/helper/message"
	"github.com/berrybytes/01cloud-external-logging/internal/logging_handler"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		logrus.Fatalf("Error getting env, not coming through %v", err)
	}
	logrus.Info("external logging service is running...")
	messageBroker := message_helper.NewQueue().GetQueue()
	ch := make(chan bool)
	functionList := map[string]func(interface{}) error{
		constants.Logging: logging_handler.LoggingProcess,
	}
	for name, function := range functionList {
		go messageBroker.Subscribe(name, function)
	}
	<-ch
}
