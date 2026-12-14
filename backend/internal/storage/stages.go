package storage

import (
	"context"

	"agnis-crm/internal/entities"
)

func (s *Storage) ListStages(ctx context.Context) ([]entities.Stage, error) {
	if s.pg == nil {
		return nil, entities.ErrUnavailable
	}
	return s.pg.ListStages(ctx)
}
func (s *Storage) GetStage(ctx context.Context, id int64) (entities.Stage, error) {
	if s.pg == nil {
		return entities.Stage{}, entities.ErrUnavailable
	}
	return s.pg.GetStage(ctx, id)
}
func (s *Storage) CreateStage(ctx context.Context, in entities.StageInput) (entities.Stage, error) {
	if s.pg == nil {
		return entities.Stage{}, entities.ErrUnavailable
	}
	return s.pg.CreateStage(ctx, in)
}
func (s *Storage) UpdateStage(ctx context.Context, id int64, in entities.StageInput) (entities.Stage, error) {
	if s.pg == nil {
		return entities.Stage{}, entities.ErrUnavailable
	}
	return s.pg.UpdateStage(ctx, id, in)
}
func (s *Storage) DeleteStage(ctx context.Context, id int64) error {
	if s.pg == nil {
		return entities.ErrUnavailable
	}
	return s.pg.DeleteStage(ctx, id)
}
