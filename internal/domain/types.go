package domain

import "errors"

var (
	ErrUnknownAlloy   = errors.New("unknown alloy recipe")
	ErrInvalidProfile = errors.New("invalid anneal profile")
	ErrThermalJump    = errors.New("thermal ramp exceeds recipe limit")
	ErrExcessivePeak  = errors.New("profile peak exceeds recipe limit")
)

type RampPoint struct {
	Minute  int     `json:"minute"`
	Celsius float64 `json:"celsius"`
}

type AnnealProfile struct {
	ID       string      `json:"id"`
	Alloy    string      `json:"alloy"`
	Operator string      `json:"operator"`
	Points   []RampPoint `json:"points"`
}

type Recipe struct {
	Alloy            string
	MaxRisePerMinute float64
	MaxTemperature   float64
}

type Assessment struct {
	ProfileID    string  `json:"profile_id"`
	Alloy        string  `json:"alloy"`
	PeakCelsius  float64 `json:"peak_celsius"`
	TotalMinutes int     `json:"total_minutes"`
	Accepted     bool    `json:"accepted"`
}
