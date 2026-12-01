package storage

import (
	"context"

	"agnis-crm/internal/domain"
)

func (s *Storage) ListDeals(ctx context.Context) ([]domain.Deal, error) {
	if s.pg == nil {
		return nil, domain.ErrUnavailable
	}
	return s.pg.ListDeals(ctx)
}
func (s *Storage) GetDeal(ctx context.Context, id int64) (domain.Deal, error) {
	if s.pg == nil {
		return domain.Deal{}, domain.ErrUnavailable
	}
	return s.pg.GetDeal(ctx, id)
}
func (s *Storage) CreateDeal(ctx context.Context, in domain.DealInput) (domain.Deal, error) {
	if s.pg == nil {
		return domain.Deal{}, domain.ErrUnavailable
	}
	return s.pg.CreateDeal(ctx, in)
}
func (s *Storage) UpdateDeal(ctx context.Context, id int64, in domain.DealInput) (domain.Deal, error) {
	if s.pg == nil {
		return domain.Deal{}, domain.ErrUnavailable
	}
	return s.pg.UpdateDeal(ctx, id, in)
}
func (s *Storage) DeleteDeal(ctx context.Context, id int64) error {
	if s.pg == nil {
		return domain.ErrUnavailable
	}
	return s.pg.DeleteDeal(ctx, id)
}
func (s *Storage) MoveDeal(ctx context.Context, id, stageID int64) (domain.Deal, error) {
	if s.pg == nil {
		return domain.Deal{}, domain.ErrUnavailable
	}
	return s.pg.MoveDeal(ctx, id, stageID)
}
