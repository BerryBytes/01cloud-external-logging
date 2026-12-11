package logging_helper

import (
	"context"
	"io"
	"os"

	"github.com/berrybytes/01cloud-external-logging/helper/constants"
	"github.com/berrybytes/01cloud-external-logging/internal/models"
	"github.com/sirupsen/logrus"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/kubernetes"
)

func LoggingCrd() *unstructured.Unstructured {
	logStore := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "logging.banzaicloud.io/v1beta1",
			"kind":       "Logging",
			"metadata": map[string]interface{}{
				"name": "logging",
			},
			"spec": map[string]interface{}{
				"fluentd":          map[string]interface{}{},
				"fluentbit":        map[string]interface{}{},
				"controlNamespace": constants.LoggingNamespace,
			},
		},
	}
	return logStore
}

func ClusterFlowCrd(ns string) *unstructured.Unstructured {
	logStore := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "logging.banzaicloud.io/v1beta1",
			"kind":       "ClusterFlow",
			"metadata": map[string]interface{}{
				"name": "flow-" + ns,
			},
			"spec": map[string]interface{}{
				"match": []map[string]interface{}{
					{
						"select": map[string]interface{}{
							"namespaces": []string{
								ns,
							},
						}},
				},
				"globalOutputRefs": []string{
					"output-" + ns,
				},
			},
		},
	}
	return logStore
}

func LokiOutputCrd(ns, timeKey string, loki models.LokiCredential) *unstructured.Unstructured {
	logStore := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "logging.banzaicloud.io/v1beta1",
			"kind":       "ClusterOutput",
			"metadata": map[string]interface{}{
				"name": "output-" + ns,
			},
			"spec": map[string]interface{}{
				"loki": map[string]interface{}{
					"url":                         loki.Host,
					"configure_kubernetes_labels": true,
					"tenant":                      loki.Tenant,
					"line_format":                 loki.LineFormat,
					"extract_kubernetes_labels":   loki.KubernetesLabels,
					"buffer": map[string]interface{}{
						"timekey":         timeKey,
						"timekey_wait":    "30s",
						"timekey_use_utc": true,
					},
				},
			},
		},
	}
	if lokiData, found, err := unstructured.NestedMap(logStore.Object, "spec", "loki"); found && err == nil {
		if loki.Labels.Key != "" {
			lokiData["labels"] = map[string]interface{}{
				loki.Labels.Key: loki.Labels.Value,
			}
		}

		if loki.ExtraLabels.Key != "" {
			lokiData["extra_labels"] = map[string]interface{}{
				loki.ExtraLabels.Key: loki.ExtraLabels.Value,
			}
		}

		if loki.LineFormat != "" {
			lokiData["line_format"] = loki.LineFormat
		}

		if loki.Username != "" {
			lokiData["username"] = map[string]interface{}{
				"value": loki.Username,
			}
		}
		if loki.Password != "" {
			lokiData["password"] = map[string]interface{}{
				"value": loki.Password,
			}
		}
		err := unstructured.SetNestedMap(logStore.Object, lokiData, "spec", "loki")
		if err != nil {
			logrus.Error(err)
		}
	}
	return logStore
}

func AwsOutputCrd(ns, timeKey string, S3Credential models.AwsCredential) *unstructured.Unstructured {
	if S3Credential.Path == "" {
		S3Credential.Path = "logging/${tag}/%Y/%m/%d/"
	}
	logStore := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "logging.banzaicloud.io/v1beta1",
			"kind":       "ClusterOutput",
			"metadata": map[string]interface{}{
				"name": "output-" + ns,
			},
			"spec": map[string]interface{}{
				"s3": map[string]interface{}{
					"aws_key_id": map[string]interface{}{
						"valueFrom": map[string]interface{}{
							"secretKeyRef": map[string]interface{}{
								"name": ns + "-secret",
								"key":  "aws_key_id",
							},
						},
					},
					"aws_sec_key": map[string]interface{}{
						"valueFrom": map[string]interface{}{
							"secretKeyRef": map[string]interface{}{
								"name": ns + "-secret",
								"key":  "aws_sec_key",
							},
						},
					},
					"s3_bucket": S3Credential.Bucket,
					"s3_region": S3Credential.Region,
					"path":      S3Credential.Path,
					"buffer": map[string]interface{}{
						"timekey":         timeKey,
						"timekey_wait":    "30s",
						"timekey_use_utc": true,
					},
				},
			},
		},
	}
	if s3Data, found, err := unstructured.NestedMap(logStore.Object, "spec", "s3"); found && err == nil {
		if S3Credential.Format != "" {
			s3Data["format"] = map[string]interface{}{
				"type": S3Credential.Format,
			}
		}
		err := unstructured.SetNestedMap(logStore.Object, s3Data, "spec", "s3")
		if err != nil {
			logrus.Error(err)
		}
	}
	return logStore
}

func ElasticOutputCrd(ns, timeKey string, elasticCredential models.ElasticCredential) *unstructured.Unstructured {
	logStore := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "logging.banzaicloud.io/v1beta1",
			"kind":       "ClusterOutput",
			"metadata": map[string]interface{}{
				"name": "output-" + ns,
			},
			"spec": map[string]interface{}{
				"elasticsearch": map[string]interface{}{
					"host":        elasticCredential.Host,
					"port":        elasticCredential.Port,
					"scheme":      elasticCredential.Scheme,
					"ssl_verify":  elasticCredential.SSLVerify,
					"ssl_version": "TLSv1_2",
					"user":        elasticCredential.User,
					"password": map[string]interface{}{
						"value": elasticCredential.Password,
					},
					"path": elasticCredential.Path,
					"buffer": map[string]interface{}{
						"timekey":         timeKey,
						"timekey_wait":    "30s",
						"timekey_use_utc": true,
					},
				},
			},
		},
	}
	return logStore
}

func CloudWatchOutputCrd(ns, timeKey string, S3Credential models.AwsCredential) *unstructured.Unstructured {
	if S3Credential.LogGroup == "" {
		S3Credential.LogGroup = "operator-log-group"
	}
	if S3Credential.LogStream == "" {
		S3Credential.LogStream = "operator-log-stream"
	}
	logStore := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "logging.banzaicloud.io/v1beta1",
			"kind":       "ClusterOutput",
			"metadata": map[string]interface{}{
				"name": "output-" + ns,
			},
			"spec": map[string]interface{}{
				"cloudwatch": map[string]interface{}{
					"aws_key_id": map[string]interface{}{
						"value": S3Credential.AccessKey,
					},
					"aws_sec_key": map[string]interface{}{
						"value": S3Credential.SecretKey,
					},
					"log_group_name":     S3Credential.LogGroup,
					"log_stream_name":    S3Credential.LogStream,
					"region":             S3Credential.Region,
					"auto_create_stream": true,
					"buffer": map[string]interface{}{
						"timekey":         timeKey,
						"timekey_wait":    "30s",
						"timekey_use_utc": true,
					},
				},
			},
		},
	}
	if s3Data, found, err := unstructured.NestedMap(logStore.Object, "spec", "cloudwatch"); found && err == nil {
		if S3Credential.Format != "" {
			s3Data["format"] = map[string]interface{}{
				"type": S3Credential.Format,
			}
		}
		err := unstructured.SetNestedMap(logStore.Object, s3Data, "spec", "cloudwatch")
		if err != nil {
			logrus.Error(err)
		}
	}
	return logStore
}

func GCPOutputCrd(ns, timeKey string, gcp models.GCPCredential) *unstructured.Unstructured {
	if gcp.Path == "" {
		gcp.Path = "logging/${tag}/%Y/%m/%d/"
	}
	logStore := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "logging.banzaicloud.io/v1beta1",
			"kind":       "ClusterOutput",
			"metadata": map[string]interface{}{
				"name": "output-" + ns,
			},
			"spec": map[string]interface{}{
				"gcs": map[string]interface{}{
					"project": gcp.Project,
					"bucket":  gcp.Bucket,
					"credentials_json": map[string]interface{}{
						"valueFrom": map[string]interface{}{
							"secretKeyRef": map[string]interface{}{
								"name": ns + "-secret",
								"key":  "sa.json",
							},
						},
					},
					"path":     gcp.Path,
					"store_as": gcp.StoreAs,
					"buffer": map[string]interface{}{
						"timekey":         timeKey,
						"timekey_wait":    "30s",
						"timekey_use_utc": true,
					},
				},
			},
		},
	}
	return logStore
}

func KafkaOutputCrd(ns, timeKey string, kafka models.KafkaCredential) *unstructured.Unstructured {
	logStore := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "logging.banzaicloud.io/v1beta1",
			"kind":       "ClusterOutput",
			"metadata": map[string]interface{}{
				"name": "output-" + ns,
			},
			"spec": map[string]interface{}{
				"kafka": map[string]interface{}{
					"brokers":       kafka.Brokers,
					"default_topic": kafka.DefaultTopic,
					"sasl_over_ssl": kafka.SASLoverSSl,
					"buffer": map[string]interface{}{
						"tags":            kafka.DefaultTopic,
						"timekey":         timeKey,
						"timekey_wait":    "30s",
						"timekey_use_utc": true,
					},
				},
			},
		},
	}
	return logStore
}

func NamespaceCrd(ns string) *unstructured.Unstructured {
	namespaceStore := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Namespace",
			"metadata": map[string]interface{}{
				"name": ns,
			},
		},
	}
	return namespaceStore

}

func CreateGcpSecret(client kubernetes.Interface, namespace, keyfile string) error {
	file, err := os.Open(keyfile)
	if err != nil {
		return err
	}
	fileData, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	secretData := make(map[string][]byte)
	secretData["sa.json"] = fileData
	err = CreateSecret(client, namespace, secretData)
	if err != nil {
		return err
	}
	return nil
}

func CreateAwsSecret(client kubernetes.Interface, namespace string, S3Credential models.AwsCredential) error {
	secretData := make(map[string][]byte)
	secretData["aws_key_id"] = []byte(S3Credential.AccessKey)
	secretData["aws_sec_key"] = []byte(S3Credential.SecretKey)
	err := CreateSecret(client, namespace, secretData)
	if err != nil {
		return err
	}
	return nil
}

func CreateSecret(client kubernetes.Interface, namespace string, secretData map[string][]byte) error {
	ctx := context.Background()
	secret := &v1.Secret{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "v1",
			Kind:       "Secret",
		},
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{
				"logging.banzaicloud.io/default": "watched",
			},
			Name:      namespace + "-secret",
			Namespace: constants.LoggingNamespace,
		},
		Data: secretData,
		Type: "Opaque",
	}
	_, err := client.CoreV1().Secrets(constants.LoggingNamespace).Get(ctx, namespace+"-secret", metav1.GetOptions{})
	if err == nil {
		_, err = client.CoreV1().Secrets(constants.LoggingNamespace).Update(ctx, secret, metav1.UpdateOptions{})
		if err != nil {
			return err
		}
	}
	_, err = client.CoreV1().Secrets(constants.LoggingNamespace).Create(ctx, secret, metav1.CreateOptions{})
	if err != nil {
		return err
	}
	return nil
}
