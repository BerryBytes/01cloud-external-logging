package models

type LoggingResponse struct {
	EnvironmentId  uint   `json:"environment_id"`
	Namespace      string `json:"namespace"`
	Status_Message string `json:"message"`
	Reason         string `json:"reason"`
	Success        bool   `json:"success"`
}

type LoggingRequest struct {
	EnvironmentId     uint                   `json:"environment_id"`
	Namespace         string                 `json:"namespace"`
	Enabled           bool                   `json:"enabled"`
	KubeconfigPath    string                 `json:"kubeconfig_path"`
	Provider          string                 `json:"provider"`
	AwsCredential     AwsCredential          `json:"aws_credential"`
	ElasticCredential ElasticCredential      `json:"elastic_credential"`
	LokiCredential    LokiCredential         `json:"loki_credential"`
	KafkaCredential   KafkaCredential        `json:"kafka_credential"`
	GCPCredential     GCPCredential          `json:"gcp_credential"`
	AdditionalSetting map[string]interface{} `json:"additional_setting"`
}

type AwsCredential struct {
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	Region    string `json:"region"`
	Bucket    string `json:"bucket"`
	Path      string `json:"path"`
	Format    string `json:"format"`
	LogGroup  string `json:"log_group"`
	LogStream string `json:"log_stream"`
}

type ElasticCredential struct {
	Host      string `json:"host"`
	Port      string `json:"port"`
	User      string `json:"user"`
	Password  string `json:"password"`
	Scheme    string `json:"scheme"`
	Path      string `json:"path"`
	SSLVerify bool   `json:"ssl_verify"`
}

type LokiCredential struct {
	Host             string `json:"host"`
	Tenant           string `json:"tenant"`
	Labels           Label  `json:"labels"`
	ExtraLabels      Label  `json:"extra_labels"`
	Username         string `json:"username"`
	Password         string `json:"password"`
	LineFormat       string `json:"line_format"`
	KubernetesLabels bool   `json:"kubernetes_labels"`
}
type Label struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type KafkaCredential struct {
	Brokers      string `json:"host"`
	DefaultTopic string `json:"default_topic"`
	FormatType   string `json:"format_type"`
	SASLoverSSl  bool   `json:"sasl_over_ssl"`
	Username     string `json:"username"`
	Password     string `json:"password"`
}

type GCPCredential struct {
	Project string `json:"project"`
	Bucket  string `json:"bucket"`
	KeyFile string `json:"key_file"`
	Path    string `json:"path"`
	StoreAs string `json:"store_as"`
}
