package logging_handler

import (
	"github.com/berrybytes/01cloud-external-logging/helper/message"
	ws "github.com/berrybytes/01cloud-external-logging/helper/websocket"
	"github.com/berrybytes/01cloud-external-logging/internal/models"
	store "github.com/berrybytes/01cloud-store"
	fakestore "github.com/berrybytes/01cloud-store/fake"
	"github.com/sirupsen/logrus"
	"k8s.io/apimachinery/pkg/runtime"
	dfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"
)

type Repo struct {
	Logs *LoggingController
}

func NewRepo(input *models.LoggingRequest) (LoggingCollectionInterface, error) {
	logs := &LoggingController{
		WsConn:        ws.New(input.EnvironmentId),
		MessageBroker: message.NewQueue(),
		StoreClient:   store.NewStore(),
		LoggingReq:    *input,
	}
	err := logs.GetConfig(input.KubeconfigPath)
	if err != nil {
		return nil, err
	}
	return &Repo{
		Logs: logs,
	}, nil
}

type LoggingCollectionInterface interface {
	Provider() ProviderInterface
	Common() CommonInterface
}

type ProviderInterface interface {
	CreateOutput() error
}
type CommonInterface interface {
	CreateLogging() error
	CreateFlow() error
}

func (r *Repo) Provider() ProviderInterface {
	if r == nil {
		logrus.Error("repo is nil")
		return nil
	}
	if r.Logs.LoggingReq.Provider == "loki" {
		return NewLokiLogs(r.Logs)
	}
	if r.Logs.LoggingReq.Provider == "s3" {
		return NewAwsLogs(r.Logs)
	}
	if r.Logs.LoggingReq.Provider == "elastic" {
		return NewElasticLogs(r.Logs)
	}
	if r.Logs.LoggingReq.Provider == "cloudwatch" {
		return NewCloudWatchLogs(r.Logs)
	}
	if r.Logs.LoggingReq.Provider == "gcp" {
		return NewGCPLogs(r.Logs)
	}
	if r.Logs.LoggingReq.Provider == "kafka" {
		return NewKafkaLogs(r.Logs)
	}
	return nil
}

func (r *Repo) Common() CommonInterface {
	if r == nil {
		logrus.Error("repo is nil")
		return nil
	}
	return NewCommonLogging(r.Logs)
}

func NewFakeRepo() (*Repo, error) {
	esc := &LoggingController{
		WsConn:        ws.NewMock(),
		MessageBroker: message.NewQueue(),
		StoreClient:   fakestore.NewFakeStore(),
		LoggingReq:    models.LoggingRequest{},
		ClientSet:     fake.NewSimpleClientset(),
		DClient:       dfake.NewSimpleDynamicClient(&runtime.Scheme{}),
	}
	return &Repo{
		Logs: esc,
	}, nil
}
