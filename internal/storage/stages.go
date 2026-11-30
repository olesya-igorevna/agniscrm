package storage

import (
	"context"

	"agnis-crm/internal/domain"
)

func (s *Storage) ListStages(ctx context.Context) ([]domain.Stage, error) {
	if s.pg == nil {
		return nil, domain.ErrUnavailable
	}
	return s.pg.ListStages(ctx)
}
func (s *Storage) GetStage(ctx context.Context, id int64) (domain.Stage, error) {
	if s.pg == nil {
		return domain.Stage{}, domain.ErrUnavailable
	}
	return s.pg.GetStage(ctx, id)
}
func (s *Storage) CreateStage(ctx context.Context, in domain.StageInput) (domain.Stage, error) {
	if s.pg == nil {
		return domain.Stage{}, domain.ErrUnavailable
	}
	return s.pg.CreateStage(ctx, in)
}
func (s *Storage) UpdateStage(ctx context.Context, id int64, in domain.StageInput) (domain.Stage, error) {
	if s.pg == nil {
		return domain.Stage{}, domain.ErrUnavailable
	}
	return s.pg.UpdateStage(ctx, id, in)
}
func (s *Storage) DeleteStage(ctx context.Context, id int64) error {
	if s.pg == nil {
		return domain.ErrUnavailable
	}
	return s.pg.DeleteStage(ctx, id)
}
