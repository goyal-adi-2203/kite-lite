package utils

import "time"

func FormatTime(value *time.Time) *string {
	if value == nil {
		return nil
	}

	res := value.UTC().Format(time.RFC3339Nano)
	return &res
}