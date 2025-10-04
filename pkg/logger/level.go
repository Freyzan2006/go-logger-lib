package logger 

import (
	"os"
)

// Реализация интерфейса
func (l *loggerConfig) Debug(v ...interface{}) { l.log(string(LevelDebug), colorGreen, v...) }
func (l *loggerConfig) Info(v ...interface{})  { l.log(string(LevelInfo), colorBlue, v...) }
func (l *loggerConfig) Warn(v ...interface{})  { l.log(string(LevelWarn), colorYellow, v...) }
func (l *loggerConfig) Error(v ...interface{}) { l.log(string(LevelError), colorRed, v...) }
func (l *loggerConfig) Fatal(v ...interface{}) {
	l.log(string(LevelFatal), colorRed, v...)
	os.Exit(1)
}


func (l *loggerConfig) Infof(format string, v ...interface{})  { l.logf(string(LevelInfo), colorBlue, format, v...) }
func (l *loggerConfig) Debugf(format string, v ...interface{}) { l.logf(string(LevelDebug), colorGreen, format, v...) }
func (l *loggerConfig) Warnf(format string, v ...interface{})  { l.logf(string(LevelWarn), colorYellow, format, v...) }
func (l *loggerConfig) Errorf(format string, v ...interface{}) { l.logf(string(LevelError), colorRed, format, v...) }
func (l *loggerConfig) Fatalf(format string, v ...interface{}) {
	l.logf("FATAL", colorRed, format, v...)
	os.Exit(1)
}

func (l *loggerConfig) Printf(format string, v ...interface{}) { l.logf(string(l.level), colorBlue, format, v...) }