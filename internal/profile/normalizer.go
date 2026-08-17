package profile

import (
	"fmt"
	"strings"

	"github.com/example/anneal-envelope/internal/domain"
)

func Normalize(input domain.AnnealProfile) (domain.AnnealProfile, error) {
	profile := input
	profile.ID = strings.TrimSpace(profile.ID)
	profile.Alloy = strings.ToLower(strings.TrimSpace(profile.Alloy))
	profile.Operator = strings.TrimSpace(profile.Operator)
	if profile.ID == "" || profile.Alloy == "" || profile.Operator == "" || len(profile.Points) < 2 {
		return domain.AnnealProfile{}, fmt.Errorf("normalize profile: %v", domain.ErrInvalidProfile)
	}
	lastMinute := -1
	for _, point := range profile.Points {
		if point.Minute <= lastMinute || point.Minute < 0 || point.Celsius < 0 {
			return domain.AnnealProfile{}, fmt.Errorf("normalize profile points: %v", domain.ErrInvalidProfile)
		}
		lastMinute = point.Minute
	}
	profile.Points = append([]domain.RampPoint(nil), profile.Points...)
	return profile, nil
}
