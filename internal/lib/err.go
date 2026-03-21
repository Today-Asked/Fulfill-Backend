package lib

import (
	"errors"
	"fmt"
	"log/slog"
)

func Wrap(err error, operation string, attrs ...slog.Attr) error {
	if err == nil {
		return nil
	}

	message := operation
	for _, attr := range attrs {
		message = fmt.Sprintf("%s %s=%s", message, attr.Key, attr.Value.String())
	}

	return fmt.Errorf("%s: %w", message, err)
}

func Is(err, target error) bool {
	return errors.Is(err, target)
}
