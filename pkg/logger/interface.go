package logger 

type Logger interface {
	Debug(v ...interface{})
	Info(v ...interface{})
	Warn(v ...interface{})
	Error(v ...interface{})
	Fatal(v ...interface{})

	// логирование с args & уровнем DEBUG
	Debugf(format string, v ...interface{})
	// логирование с args & уровнем INFO
	Infof(format string, v ...interface{})
	// логирование с args & уровнем WARN
	Warnf(format string, v ...interface{})
	// логирование с args & уровнем ERROR
	Errorf(format string, v ...interface{})
	// логирование с args & уровнем FATAL(выкидывает панику)
	Fatalf(format string, v ...interface{})

	// Обычный printf с default логером
	Printf(format string, v ...interface{})
}