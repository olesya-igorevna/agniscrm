package storage

import (
	"context"

	"agnis-crm/internal/entities"
)

// Companies are implemented on PostgreSQL; the stage-1 contact mock is unchanged.
func (s *Storage) ListCompanies(ctx context.Context) ([]entities.Company, error) {
	if s.pg == nil {
		return nil, entities.ErrUnavailable
	}
	return s.pg.ListCompanies(ctx)
}
func (s *Storage) GetCompany(ctx context.Context, id int64) (entities.Company, error) {
	if s.pg == nil {
		return entities.Company{}, entities.ErrUnavailable
	}
	return s.pg.GetCompany(ctx, id)
}
func (s *Storage) CreateCompany(ctx context.Context, in entities.CompanyInput) (entities.Company, error) {
	if s.pg == nil {
		return entities.Company{}, entities.ErrUnavailable
	}
	return s.pg.CreateCompany(ctx, in)
}
func (s *Storage) UpdateCompany(ctx context.Context, id int64, in entities.CompanyInput) (entities.Company, error) {
	if s.pg == nil {
		return entities.Company{}, entities.ErrUnavailable
	}
	return s.pg.UpdateCompany(ctx, id, in)
}
func (s *Storage) DeleteCompany(ctx context.Context, id int64) error {
	if s.pg == nil {
		return entities.ErrUnavailable
	}
	return s.pg.DeleteCompany(ctx, id)
}
