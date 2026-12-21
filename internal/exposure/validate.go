package exposure

import (
	"errors"
	"math"
)

var (
	ErrInvalidVolume     = errors.New("daily volume must be non-negative")
	ErrInvalidConfidence = errors.New("confidence score must be between 0 and 1")
)

func ValidateDailyVolume(v int) error {
	if v < 0 {
		return ErrInvalidVolume
	}
	return nil
}

func ClampConfidence(c float64) (float64, error) {
	if math.IsNaN(c) || math.IsInf(c, 0) {
		return 0, ErrInvalidConfidence
	}
	if c < 0 {
		return 0, nil
	}
	if c > 1 {
		return 1, nil
	}
	return math.Round(c*1000) / 1000, nil
}
