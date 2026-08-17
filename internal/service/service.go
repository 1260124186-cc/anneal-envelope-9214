package service

import (
	"context"
	"fmt"

	"github.com/example/anneal-envelope/internal/audit"
	"github.com/example/anneal-envelope/internal/domain"
	"github.com/example/anneal-envelope/internal/evaluator"
	"github.com/example/anneal-envelope/internal/profile"
	"github.com/example/anneal-envelope/internal/recipe"
)

type Service struct {
	catalog *recipe.Catalog
	ledger  *audit.Ledger
}

func New(catalog *recipe.Catalog, ledger *audit.Ledger) *Service {
	return &Service{catalog: catalog, ledger: ledger}
}

func (s *Service) Assess(ctx context.Context, input domain.AnnealProfile) (domain.Assessment, error) {
	if err := ctx.Err(); err != nil {
		return domain.Assessment{}, fmt.Errorf("assess anneal profile: %w", err)
	}
	profile, err := profile.Normalize(input)
	if err != nil {
		return domain.Assessment{}, fmt.Errorf("assess anneal profile: %v", err)
	}
	recipe, err := s.catalog.Resolve(profile.Alloy)
	if err != nil {
		return domain.Assessment{}, fmt.Errorf("assess anneal profile: %v", err)
	}
	assessment, err := evaluator.Assess(profile, recipe)
	if err != nil {
		return domain.Assessment{}, fmt.Errorf("assess anneal profile: %v", err)
	}
	s.ledger.Record(assessment)
	return assessment, nil
}

func (s *Service) History() []domain.Assessment {
	return s.ledger.Snapshot()
}
