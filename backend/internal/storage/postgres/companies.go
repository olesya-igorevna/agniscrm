package postgres

import (
	"context"
	"errors"
	"time"

	"agnis-crm/internal/entities"
)

type companyRow struct {
	ID        int64     `db:"id"`
	Name      string    `db:"name"`
	Website   string    `db:"website"`
	Phone     string    `db:"phone"`
	Comment   string    `db:"comment"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (r companyRow) toDomain() entities.Company {
	return entities.Company{ID: r.ID, Name: r.Name, Website: r.Website, Phone: r.Phone, Comment: r.Comment, CreatedAt: r.CreatedAt.UTC(), UpdatedAt: r.UpdatedAt.UTC()}
}

const companyColumns = `id, name, website, phone, comment, created_at, updated_at`

func (s *Store) ListCompanies(ctx context.Context) ([]entities.Company, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	var rows []companyRow
	if err := s.db.SelectContext(ctx, &rows, `SELECT `+companyColumns+` FROM companies ORDER BY id`); err != nil {
		return nil, companyDBError(ctx, err)
	}
	items := make([]entities.Company, 0, len(rows))
	for _, r := range rows {
		items = append(items, r.toDomain())
	}
	return items, nil
}
func (s *Store) GetCompany(ctx context.Context, id int64) (entities.Company, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	var row companyRow
	if err := s.db.GetContext(ctx, &row, `SELECT `+companyColumns+` FROM companies WHERE id=$1`, id); err != nil {
		return entities.Company{}, companyDBError(ctx, err)
	}
	return row.toDomain(), nil
}
func (s *Store) CreateCompany(ctx context.Context, in entities.CompanyInput) (entities.Company, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	var row companyRow
	err := s.db.GetContext(ctx, &row, `INSERT INTO companies(name,website,phone,comment) VALUES($1,$2,$3,$4) RETURNING `+companyColumns, in.Name, in.Website, in.Phone, in.Comment)
	if err != nil {
		return entities.Company{}, companyDBError(ctx, err)
	}
	return row.toDomain(), nil
}
func (s *Store) UpdateCompany(ctx context.Context, id int64, in entities.CompanyInput) (entities.Company, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	var row companyRow
	err := s.db.GetContext(ctx, &row, `UPDATE companies SET name=$1,website=$2,phone=$3,comment=$4,updated_at=now() WHERE id=$5 RETURNING `+companyColumns, in.Name, in.Website, in.Phone, in.Comment, id)
	if err != nil {
		return entities.Company{}, companyDBError(ctx, err)
	}
	return row.toDomain(), nil
}
func (s *Store) DeleteCompany(ctx context.Context, id int64) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	result, err := s.db.ExecContext(ctx, `DELETE FROM companies WHERE id=$1`, id)
	if err != nil {
		return companyDBError(ctx, err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return companyDBError(ctx, err)
	}
	if n == 0 {
		return entities.ErrNotFound
	}
	return nil
}

func companyDBError(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return entities.ErrTimeout
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return mapError(err)
}
