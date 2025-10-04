package main 

import "github.com/Freyzan2006/go-logger-lib/pkg/logger"

func main() {
	log := logger.New("logs", logger.LevelDebug, "internal", logger.ModeDev)
	log.Printf("Printf message")
	log.Debug("Debug message")
	log.Info("Info message")
	log.Warn("Warn message")
	log.Error("Error message")
	log.Fatal("Fatal message")
	
}
