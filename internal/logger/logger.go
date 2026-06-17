package logger

import (
	"go.uber.org/zap"
)

// New creates a new Zap logger.
// In production, use zap.NewProduction() for JSON output.
// For development, use zap.NewDevelopment() for human-readable output.
func New() (*zap.Logger, error) {
	logger, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}
	return logger, nil
}
