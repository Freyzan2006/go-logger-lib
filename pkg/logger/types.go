package logger

type Level string
type Mode string

const (
	LevelDebug Level = "DEBUG"
	LevelInfo  Level = "INFO"
	LevelWarn  Level = "WARN"
	LevelError Level = "ERROR"
	LevelFatal Level = "FATAL"
	LevelDefault Level = "INFO"
)

const (
	ModeDev  Mode = "dev"
	ModeProd Mode = "prod"
)


// Цвета ANSI для консоли
var (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[36m"
	colorGreen  = "\033[32m"
)
