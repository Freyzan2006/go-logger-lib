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

