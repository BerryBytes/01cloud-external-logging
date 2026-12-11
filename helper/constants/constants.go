package constants

const (
	Logging          = "external-logging"
	LoggingNamespace = "zerone-logging"
)

var API_RESOURCES = map[string][]string{
	"clusteroutputs": {"logging.banzaicloud.io", "v1beta1", "ClusterOutput"},
	"clusterflows":   {"logging.banzaicloud.io", "v1beta1", "ClusterFlow"},
	"loggings":       {"logging.banzaicloud.io", "v1beta1", "Logging"},
	"namespaces":     {"", "v1", "Namespace"},
}
