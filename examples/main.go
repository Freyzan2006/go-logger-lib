package main 

import "github.com/Freyzan2006/go-logger-lib/pkg/logger"

func main() {
	log := logger.New("logs.log", "debug", "internal", "dev")
	log.Debug("Debug message")
	log.Info("Info message")
	log.Warn("Warn message")
	log.Error("Error message")
	log.Fatal("Fatal message")
}
