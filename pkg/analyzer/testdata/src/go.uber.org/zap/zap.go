package zap

type Logger struct{}

type SugarLogger struct{}

type Field struct {
	Key   string
	Value interface{}
}

var sugarLogger SugarLogger
var logger Logger

func NewProduction() (*Logger, error) {
	return &logger, nil
}

func (l *Logger) Info(msg string, fields ...Field) {}

func (l *Logger) Error(msg string, fields ...Field) {}

func (l *Logger) Warn(msg string, fields ...Field) {}

func (l *Logger) Sync() error {
	return nil
}

func (l *Logger) Sugar() *SugarLogger {
	return &sugarLogger
}

func (s *SugarLogger) Info(args ...interface{}) {}

func (s *SugarLogger) Error(args ...interface{}) {}

func (s *SugarLogger) Infow(msg string, keysAndValues ...interface{}) {}

func String(key string, val string) Field {
	return Field{Key: key, Value: val}
}

func Int(key string, val int) Field {
	return Field{Key: key, Value: val}
}

func Bool(key string, val bool) Field {
	return Field{Key: key, Value: val}
}

func Any(key string, val interface{}) Field {
	return Field{Key: key, Value: val}
}

type Level int8

const (
	DebugLevel Level = iota - 1
	InfoLevel
	WarnLevel
	ErrorLevel
	DPanicLevel
	PanicLevel
	FatalLevel
)

func A(v interface{}) Field {
	return Field{Value: v}
}

var L = &logger

func S() *SugarLogger {
	return &sugarLogger
}
