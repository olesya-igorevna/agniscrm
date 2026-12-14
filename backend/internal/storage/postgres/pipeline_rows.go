package postgres

import (
	"context"
	"errors"
	"time"

	"agnis-crm/internal/entities"
)

type stageRow struct {
	ID        int64     `db:"id"`
	Name      string    `db:"name"`
	Position  int       `db:"position"`
	Outcome   string    `db:"outcome"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

const stageColumns = `id, name, position, outcome, created_at, updated_at`

func (r stageRow) toDomain() entities.Stage {
	r.CreatedAt = r.CreatedAt.UTC()
	r.UpdatedAt = r.UpdatedAt.UTC()
	return entities.Stage{ID: r.ID, Name: r.Name, Position: r.Position, Outcome: r.Outcome, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

type dealRow struct {
	ID          int64      `db:"id"`
	Title       string     `db:"title"`
	Amount      int64      `db:"amount"`
	ContactID   int64      `db:"contact_id"`
	CompanyID   *int64     `db:"company_id"`
	StageID     int64      `db:"stage_id"`
	OwnerID     int64      `db:"owner_id"`
	Description string     `db:"description"`
	ClosedAt    *time.Time `db:"closed_at"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
}

const dealColumns = `id, title, amount, contact_id, company_id, stage_id, owner_id, description, closed_at, created_at, updated_at`

func (r dealRow) toDomain() entities.Deal {
	r.CreatedAt = r.CreatedAt.UTC()
	r.UpdatedAt = r.UpdatedAt.UTC()
	if r.ClosedAt != nil {
		v := r.ClosedAt.UTC()
		r.ClosedAt = &v
	}
	return entities.Deal{ID: r.ID, Title: r.Title, Amount: r.Amount, ContactID: r.ContactID, CompanyID: r.CompanyID, StageID: r.StageID, OwnerID: r.OwnerID, Description: r.Description, ClosedAt: r.ClosedAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

func pipelineError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	var validation *entities.ValidationError
	if errors.As(err, &validation) {
		return err
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return entities.ErrTimeout
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return mapError(err)
}
func pipelineValidation(field, message string) error {
	return &entities.ValidationError{Details: []entities.FieldError{{Field: field, Message: message}}}
}
