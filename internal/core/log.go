package core

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Logger struct {
	json bool
}

func NewLogger(jsonMode bool) *Logger {
	return &Logger{json: jsonMode}
}

func (l *Logger) Info(topic, msg string) {
	l.emit("info", topic, msg, nil)
}

func (l *Logger) Warn(topic, msg string) {
	l.emit("warn", topic, msg, nil)
}

func (l *Logger) Error(topic, msg string) {
	l.emit("error", topic, msg, nil)
}

func (l *Logger) emit(level, topic, msg string, fields map[string]any) {
	if l.json {
		m := map[string]any{
			"ts":    time.Now().UTC().Format(time.RFC3339Nano),
			"level": level,
			"topic": topic,
			"msg":   msg,
		}
		for k, v := range fields {
			m[k] = v
		}
		b, _ := json.Marshal(m)
		fmt.Fprintln(os.Stdout, string(b))
		return
	}
	fmt.Fprintf(os.Stdout, "[%s] %-5s %-18s %s\n", time.Now().Format("15:04:05"), level, topic, msg)
}
