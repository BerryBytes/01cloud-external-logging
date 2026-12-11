# 01cloud-external-logging


## 1. Highlighted Features

The Logging operator module manages the log collectors and log forwarders of your logging infrastructure, and the routing rules that specify where you want to send your different log messages.

### 1.1. Centralized logging

Users can send their application logs to supported logging providers, ensuring all logs are centrally stored and accessible.Loggig module ensures that the logs of specific application is stored in the selected providers.

### 1.2. Provider support

The operator supports a variety of logging providers, making it flexible for users to choose the one that best suits their needs.

### 1.3. Storing logs to destination
External logger has the ability to collect the logs from the application and manage and transfer that logs to the source provided by the user.Users need to provide the required credentials for specific provider and logging operator does it all

### 1.4. Automatic setup and integration
External logger provides automatic setup and configuration of logging solutions like Fluentd, Elasticsearch, and Kibana.

### 1.5. Logging Operations

- **Selecting Output**: Users have the flexibility to choose their desired log output destinations and specify the necessary connection details to facilitate log transmission.

- **Creating external logger**: Users can send the logs to appropriate output by enabling logger.

- **Updating external logger**: Users can update the external logger if any changes need to be done in provided credentials by users.

- **Disabling external logger**: Users can disable external logger if they no longer needs to send their logs.

## 2. Limitations

### 2.1. Error handling

The Banzai Logging Operator manifest currently lacks robust error handling, as it readily accepts randomly generated or incorrect credentials without raising warnings or errors.

### 2.2. Time consuming

Sometimes it takes more time to store the logs in specific providers. 

