package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Logs пишет сообщения одновременно в консоль и в файл текущего запуска.
type Logs struct {
	mu   sync.Mutex
	file *os.File
}

// NewLogs создает отдельный файл лога с названием дата_время.
func NewLogs() (*Logs, error) {
	dir := "logs_report"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	name := time.Now().Format("2006-01-02_15-04-05") + ".log"
	file, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		return nil, err
	}

	return &Logs{file: file}, nil
}

func (l *Logs) Println(a ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	fmt.Println(a...)
	fmt.Fprintln(l.file, a...)
}

func (l *Logs) Printf(format string, a ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	fmt.Printf(format, a...)
	fmt.Fprintf(l.file, format, a...)
}

func (l *Logs) Close() error {
	return l.file.Close()
}
