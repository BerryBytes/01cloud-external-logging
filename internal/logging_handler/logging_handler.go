package logging_handler

import (
	"errors"
	"fmt"
	"os"

	"github.com/berrybytes/01cloud-external-logging/helper"
	"github.com/berrybytes/01cloud-external-logging/helper/message"
	ws "github.com/berrybytes/01cloud-external-logging/helper/websocket"
	"github.com/berrybytes/01cloud-external-logging/internal/models"
	store "github.com/berrybytes/01cloud-store"
	"github.com/sirupsen/logrus"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type LoggingController struct {
	WsConn        *ws.WsController
	MessageBroker *message.Queue
	StoreClient   store.StoreInterface
	ClientSet     kubernetes.Interface
	DClient       dynamic.Interface
	LoggingReq    models.LoggingRequest
}

func (logController *LoggingController) GetConfig(KubeConfigFile string) error {
	config, clientSet, err := logController.InitCluster(KubeConfigFile)
	if err != nil {
		return err
	}
	logController.ClientSet = clientSet
	client, _ := dynamic.NewForConfig(config)
	logController.DClient = client
	return nil
}

func (logController *LoggingController) InitCluster(kubeConfigPath string) (*rest.Config, *kubernetes.Clientset, error) {
	if kubeConfigPath != "" {
		if _, err := os.Stat(kubeConfigPath); err != nil {
			return nil, nil, fmt.Errorf("cluster config not exits. %s", kubeConfigPath)
		}
	}
	config, err := clientcmd.BuildConfigFromFlags("", kubeConfigPath)
	if err != nil {
		return nil, nil, err
	}
	client, err := kubernetes.NewForConfig(config)
	return config, client, err
}
func LoggingProcess(i interface{}) error {
	req := helper.GetLoggingRequest(i)
	if req == nil {
		return errors.New("logging request is nil")
	}
	logrus.Info("req logging ::", req)
	repo, err := NewRepo(req)
	if err != nil {
		return err
	}
	logrus.Info("repo logging ::", repo)
	err = LoggingProcessController(repo)
	if err != nil {
		return err
	}
	return nil
}

func LoggingProcessController(repo LoggingCollectionInterface) error {
	err := repo.Common().CreateLogging()
	if err != nil {
		return err
	}
	err = repo.Provider().CreateOutput()
	if err != nil {
		return err
	}
	err = repo.Common().CreateFlow()
	if err != nil {
		return err
	}
	return nil
}
