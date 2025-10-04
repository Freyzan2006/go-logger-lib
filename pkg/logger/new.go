package logger

import (
	"fmt"
	"log"
	"os"
)

type loggerConfig struct {
	level       Level
	file        *os.File
	stdLogger   *log.Logger
	instanceID  string
	projectRoot string
	mode        Mode
}



// Создание логгера.
// filePath - путь к лог-файлу
// level - уровень логирования
// projectRoot - корневая директория проекта(для корректного отображения путей)
// mode - режим работы
func New(filePath string, level Level, projectRoot string, mode Mode) Logger {
	f, err := os.OpenFile(filePath + ".log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		panic(fmt.Sprintf("При открытии лог-файла: %v", err))
	}

	instanceID := fmt.Sprintf("%d", os.Getpid())

	return &loggerConfig{
		level:       level,
		file:        f,
		stdLogger:   log.New(f, "", 0),
		instanceID:  instanceID,
		projectRoot: projectRoot,
		mode:        mode,
	}
}
