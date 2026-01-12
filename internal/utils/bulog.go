package utils

import (
	"encoding/json"
	"os"
	"sync"
	"time"

	"github.com/WowoEngine/SawitDB-Go/internal/constant"
)

type LogEntry struct {
	Timestamp string            `json:"timestamp"`
	Level     constant.LogLevel `json:"level"`
	Message   interface{}       `json:"message"`
}

type Bulog struct {
	file          *os.File
	mu            sync.Mutex
	isWriteToFile bool
}

// NewLogger membuat logger JSON
func NewBulog(path string) (*Bulog, error) {

	filePath := path
	write := false
	if filePath != "" {
		file, err := os.OpenFile(
			filePath,
			os.O_APPEND|os.O_CREATE|os.O_WRONLY,
			0666,
		)
		if err == nil {
			write = true
		}
		return &Bulog{
			file:          file,
			isWriteToFile: write,
		}, nil
	}

	return &Bulog{
		file:          nil,
		isWriteToFile: write,
	}, nil
}

func (l *Bulog) log(level constant.LogLevel, message interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry := LogEntry{
		Level:     level,
		Message:   message,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	jsonData, _ := json.Marshal(entry)

	// write to file
	if l.isWriteToFile {
		l.file.Write(jsonData)
		l.file.Write([]byte("\n"))
	}

	os.Stdout.Write(jsonData)
	os.Stdout.Write([]byte("\n"))
}

func (l *Bulog) Kabarin(msg interface{}) {
	l.log(constant.LOG_INFO, msg)
}

func (l *Bulog) Awas(msg interface{}) {
	l.log(constant.LOG_WARN, msg)
}

func (l *Bulog) Kacau(msg interface{}) {
	l.log(constant.LOG_ERROR, msg)
}

func (l *Bulog) Dolog(msg interface{}) {
	l.log(constant.LOG_DEBUG, msg)
}
