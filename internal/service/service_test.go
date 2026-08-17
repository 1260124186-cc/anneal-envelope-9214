package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/example/anneal-envelope/internal/audit"
	"github.com/example/anneal-envelope/internal/domain"
	"github.com/example/anneal-envelope/internal/recipe"
	"github.com/example/anneal-envelope/internal/service"
)

func newService() *service.Service {
	return service.New(recipe.NewCatalog(), audit.NewLedger())
}

func validProfile() domain.AnnealProfile {
	return domain.AnnealProfile{
		ID:       "run-42",
		Alloy:    "TI-6AL-4V",
		Operator: "lab-a",
		Points: []domain.RampPoint{
			{Minute: 0, Celsius: 40},
			{Minute: 20, Celsius: 260},
			{Minute: 60, Celsius: 760},
		},
	}
}

func TestAssessRecordsAcceptedProfile(t *testing.T) {
	svc := newService()
	assessment, err := svc.Assess(context.Background(), validProfile())
	if err != nil {
		t.Fatalf("Assess() error = %v", err)
	}
	if !assessment.Accepted || assessment.PeakCelsius != 760 || assessment.TotalMinutes != 60 {
		t.Fatalf("unexpected assessment: %#v", assessment)
	}
	if history := svc.History(); len(history) != 1 || history[0].ProfileID != "run-42" {
		t.Fatalf("history = %#v, want one accepted profile", history)
	}
}

func TestFailureChainRetainsThermalCauses(t *testing.T) {
	cases := []struct {
		name    string
		profile domain.AnnealProfile
		target  error
	}{
		{
			name: "unknown alloy",
			profile: domain.AnnealProfile{
				ID: "unknown", Alloy: "cu", Operator: "lab-a",
				Points: []domain.RampPoint{{Minute: 0, Celsius: 20}, {Minute: 10, Celsius: 120}},
			},
			target: domain.ErrUnknownAlloy,
		},
		{
			name: "invalid sequence",
			profile: domain.AnnealProfile{
				ID: "invalid", Alloy: "in718", Operator: "lab-a",
				Points: []domain.RampPoint{{Minute: 10, Celsius: 20}, {Minute: 10, Celsius: 120}},
			},
			target: domain.ErrInvalidProfile,
		},
		{
			name: "thermal jump",
			profile: domain.AnnealProfile{
				ID: "jump", Alloy: "in718", Operator: "lab-a",
				Points: []domain.RampPoint{{Minute: 0, Celsius: 20}, {Minute: 5, Celsius: 120}},
			},
			target: domain.ErrThermalJump,
		},
		{
			name: "excessive peak",
			profile: domain.AnnealProfile{
				ID: "peak", Alloy: "ti-6al-4v", Operator: "lab-a",
				Points: []domain.RampPoint{{Minute: 0, Celsius: 20}, {Minute: 100, Celsius: 990}},
			},
			target: domain.ErrExcessivePeak,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newService().Assess(context.Background(), tc.profile)
			if !errors.Is(err, tc.target) {
				t.Fatalf("errors.Is(%v, %v) = false", err, tc.target)
			}
		})
	}
}
