package evaluator

import (
	"fmt"

	"github.com/example/anneal-envelope/internal/domain"
)

func Assess(profile domain.AnnealProfile, recipe domain.Recipe) (domain.Assessment, error) {
	peak := profile.Points[0].Celsius
	for index := 1; index < len(profile.Points); index++ {
		previous := profile.Points[index-1]
		current := profile.Points[index]
		rise := (current.Celsius - previous.Celsius) / float64(current.Minute-previous.Minute)
		if rise > recipe.MaxRisePerMinute {
			return domain.Assessment{}, fmt.Errorf("evaluate ramp at minute %d: %v", current.Minute, domain.ErrThermalJump)
		}
		if current.Celsius > peak {
			peak = current.Celsius
		}
	}
	if peak > recipe.MaxTemperature {
		return domain.Assessment{}, fmt.Errorf("evaluate peak %.1f: %v", peak, domain.ErrExcessivePeak)
	}
	last := profile.Points[len(profile.Points)-1]
	return domain.Assessment{
		ProfileID:    profile.ID,
		Alloy:        profile.Alloy,
		PeakCelsius:  peak,
		TotalMinutes: last.Minute,
		Accepted:     true,
	}, nil
}
