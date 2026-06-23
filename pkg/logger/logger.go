package logger

import (
	"context"
	"fmt"
	"log"
)

type Field struct {
	Key   string
	Value any
}

type Logger struct {
	fields []Field
}

func New() *Logger {
	return &Logger{}
}

func (l *Logger) With(_ context.Context, key string, value any) *Logger {
	next := &Logger{fields: make([]Field, len(l.fields), len(l.fields)+1)}
	copy(next.fields, l.fields)
	next.fields = append(next.fields, Field{Key: key, Value: value})
	return next
}

func (l *Logger) Info(_ context.Context, msg string, _ ...Field) {
	log.Println(l.format(msg))
}

func (l *Logger) Error(_ context.Context, msg string, err error, _ ...Field) {
	log.Println(l.format(fmt.Sprintf("%s: %v", msg, err)))
}

func (l *Logger) Debug(_ context.Context, msg string, _ ...Field) {
	log.Println(l.format(msg))
}

func (l *Logger) format(msg string) string {
	if len(l.fields) == 0 {
		return msg
	}
	return fmt.Sprintf("%s %v", msg, l.fields)
}
