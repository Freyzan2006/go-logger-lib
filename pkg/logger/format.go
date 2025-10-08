package logger 

import (
	"fmt"
	"runtime"
	"time"
)

import (
	"path/filepath"
	"strings"
)




// Форматирование логов
func (l *loggerConfig) commonFormatLog(level string, msg string, file string, line int) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")

	var formatted string;
	switch l.mode {
	case ModeDev:
		formatted = fmt.Sprintf(
			"[PID:%s] [%s] [%-5s] [%s] %s (%s:%d)",
			l.instanceID, l.mode, level, timestamp, msg, file, line,
		)
	case ModeProd:
		formatted = fmt.Sprintf(
			"[PID:%s] [%s] [%-5s] [%s] %s",
			l.instanceID, l.mode, level, timestamp, msg,
		)
	}
	return formatted
}

// общий метод логирования
func (l *loggerConfig) log(level string, color string, v ...interface{}) {
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		file = "unknown"
		line = 0
	} else {
		// делаем путь относительным к projectRoot
		if idx := strings.Index(file, l.projectRoot); idx != -1 {
			file = file[idx+len(l.projectRoot)+1:] // обрежем всё до "internal/..."
		} else {
			file = filepath.Base(file) // fallback: только имя файла
		}
	}

	msg := fmt.Sprint(v...)
	// timestamp := time.Now().Format("2006-01-02 15:04:05")


	// var formatted string;
	// switch l.mode {
	// case ModeDev:
	// 	formatted = fmt.Sprintf(
	// 		"[PID:%s] [%s] [%-5s] [%s] %s (%s:%d)",
	// 		l.instanceID, l.mode, level, timestamp, msg, file, line,
	// 	)
	// case ModeProd:
	// 	formatted = fmt.Sprintf(
	// 		"[PID:%s] [%s] [%-5s] [%s] %s",
	// 		l.instanceID, l.mode, level, timestamp, msg,
	// 	)
	// }

	formatted := l.commonFormatLog(level, msg, file, line);


	// Печать в консоль с цветом
	fmt.Println(color + formatted + colorReset)

	// Печать в файл без цвета
	l.stdLogger.Println(formatted)
}


func (l *loggerConfig) logf(level string, color string, format string, v ...interface{}) {
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		file = "unknown"
		line = 0
	} else {
		// делаем путь относительным к projectRoot
		if idx := strings.Index(file, l.projectRoot); idx != -1 {
			file = file[idx+len(l.projectRoot)+1:] // обрежем всё до "internal/..."
		} else {
			file = filepath.Base(file) // fallback: только имя файла
		}
	}

	msg := fmt.Sprintf(format, v...)
	formatted := l.commonFormatLog(level, msg, file, line);

	// Цветная печать в консоль
	fmt.Println(color + formatted + colorReset)

	// Запись в файл без цвета
	l.stdLogger.Println(formatted)
}