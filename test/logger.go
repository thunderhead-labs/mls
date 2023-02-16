package test

import (
	"testing"
  "runtime"
  "fmt"
)

type TestLogger struct {
	t *testing.T
}

func NewTestLogger(t *testing.T) *TestLogger {
	return &TestLogger{t: t}
}

func (l *TestLogger) Info(args ...interface{}) {
	l.t.Log(args...)
}

func (l *TestLogger) Debug(args ...interface{}) {
	l.t.Log(args...)
}

func (l *TestLogger) Error(args ...interface{}) {
	l.t.Error(args...)
}

func (l *TestLogger) Fatal(args ...interface{}) {
  // print the file and line number
  _, file, line, _ := runtime.Caller(1)
  fmt.Printf("Fatal error at %s:%d", file, line)

	l.t.Fatal(args...)
}

func (l *TestLogger) Send(args ...interface{}) {
	l.t.Log(args...)
}
