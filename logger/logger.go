package logger

import (
	"io"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Init configures zerolog with pretty console output for dev.
func Init() zerolog.Logger {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	output := zerolog.ConsoleWriter{Out: os.Stdout}
	return zerolog.New(output).With().Timestamp().Logger()
}

// Default returns the global logger.
func Default() zerolog.Logger {
	return log.Logger
}

// SetGlobal sets the global zerolog logger.
func SetGlobal(l zerolog.Logger) {
	log.Logger = l
}

// SetOutput sets output for the given logger (e.g. for testing).
func SetOutput(l *zerolog.Logger, w io.Writer) {
	*l = l.Output(w)
}
