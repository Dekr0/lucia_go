package log

import "log/slog"

// Log an error and return the original error
func LogErrorReturn(logger *slog.Logger, msg string, err error) error {
	slog.Error(msg, "error", err)	

	return err
}

func Error(logger *slog.Logger, msg string, err error) {
	slog.Error(msg, "error", err)
}
