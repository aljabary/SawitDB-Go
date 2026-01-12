package constant

const (
	CDC_ADAPTER string = "CDC_ADAPTER"
	CDC_PATH    string = "CDC_FILE_PATH"
)

const (
	LOG_PATH string = "LOG_PATH"
)

type LogLevel string

const (
	LOG_INFO  LogLevel = "INFO"
	LOG_WARN  LogLevel = "WARN"
	LOG_ERROR LogLevel = "ERROR"
	LOG_DEBUG LogLevel = "DEBUG"
)
