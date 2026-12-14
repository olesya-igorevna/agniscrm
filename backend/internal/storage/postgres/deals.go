package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"agnis-crm/internal/entities"

	"github.com/jmoiron/sqlx"
)

func (s *Store) ListDeals(ctx context.Context) ([]entities.Deal, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	var rows []dealRow
	if err := s.db.SelectContext(ctx, &rows, `SELECT `+dealColumns+` FROM deals ORDER BY id`); err != nil {
		return nil, pipelineError(ctx, err)
	}
	items := make([]entities.Deal, 0, len(rows))
	for _, r := range rows {
		items = append(items, r.toDomain())
	}
	return items, nil
}
func (s *Store) GetDeal(ctx context.Context, id int64) (entities.Deal, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	var row dealRow
	if err := s.db.GetContext(ctx, &row, `SELECT `+dealColumns+` FROM deals WHERE id=$1`, id); err != nil {
		return entities.Deal{}, pipelineError(ctx, err)
	}
	return row.toDomain(), nil
}
func selectedStage(ctx context.Context, tx *sqlx.Tx, id *int64) (stageRow, error) {
	// Keep the first-stage default stable while another transaction reorders stages.
	// Multiple deal writes can hold this lock together; stage edits wait for commit.
	if _, err := tx.ExecContext(ctx, `LOCK TABLE stages IN SHARE MODE`); err != nil {
		return stageRow{}, err
	}

	var row stageRow
	var err error
	if id == nil {
		err = tx.GetContext(ctx, &row, `SELECT `+stageColumns+` FROM stages ORDER BY position,id LIMIT 1 FOR SHARE`)
	} else {
		err = tx.GetContext(ctx, &row, `SELECT `+stageColumns+` FROM stages WHERE id=$1 FOR SHARE`, *id)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return row, pipelineValidation("stage_id", "этап не найден")
	}
	return row, err
}
func closeTime(stage stageRow, old *dealRow) *time.Time {
	if stage.Outcome == entities.OutcomeOpen {
		return nil
	}
	if old != nil && old.StageID == stage.ID && old.ClosedAt != nil {
		return old.ClosedAt
	}
	now := time.Now().UTC()
	return &now
}
func (s *Store) writeDeal(ctx context.Context, id *int64, in entities.DealInput) (entities.Deal, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return entities.Deal{}, pipelineError(ctx, err)
	}
	defer tx.Rollback()
	stage, err := selectedStage(ctx, tx, in.StageID)
	if err != nil {
		return entities.Deal{}, dealWriteError(ctx, err)
	}
	var contact struct {
		CompanyID *int64 `db:"company_id"`
	}
	err = tx.GetContext(ctx, &contact, `SELECT company_id FROM contacts WHERE id=$1 FOR SHARE`, in.ContactID)
	if errors.Is(err, sql.ErrNoRows) {
		return entities.Deal{}, pipelineValidation("contact_id", "контакт не найден")
	}
	if err != nil {
		return entities.Deal{}, pipelineError(ctx, err)
	}
	if in.CompanyID == nil && !in.CompanyIDProvided {
		in.CompanyID = contact.CompanyID
	}
	owner := int64(1)
	if in.OwnerID != nil {
		owner = *in.OwnerID
	}
	var old *dealRow
	if id != nil {
		old = &dealRow{}
		if err = tx.GetContext(ctx, old, `SELECT `+dealColumns+` FROM deals WHERE id=$1 FOR UPDATE`, *id); err != nil {
			return entities.Deal{}, pipelineError(ctx, err)
		}
	}
	closed := closeTime(stage, old)
	var row dealRow
	args := []any{in.Title, in.Amount, in.ContactID, in.CompanyID, stage.ID, owner, in.Description, closed}
	if id == nil {
		err = tx.GetContext(ctx, &row, `INSERT INTO deals(title,amount,contact_id,company_id,stage_id,owner_id,description,closed_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING `+dealColumns, args...)
	} else {
		args = append(args, *id)
		err = tx.GetContext(ctx, &row, `UPDATE deals SET title=$1,amount=$2,contact_id=$3,company_id=$4,stage_id=$5,owner_id=$6,description=$7,closed_at=$8,updated_at=now() WHERE id=$9 RETURNING `+dealColumns, args...)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		return entities.Deal{}, dealWriteError(ctx, err)
	}
	return row.toDomain(), nil
}
func dealWriteError(ctx context.Context, err error) error {
	var validation *entities.ValidationError
	if errors.As(err, &validation) {
		return err
	}
	if ctx.Err() != nil {
		return pipelineError(ctx, err)
	}
	return referenceError(err)
}
func (s *Store) CreateDeal(ctx context.Context, in entities.DealInput) (entities.Deal, error) {
	return s.writeDeal(ctx, nil, in)
}
func (s *Store) UpdateDeal(ctx context.Context, id int64, in entities.DealInput) (entities.Deal, error) {
	return s.writeDeal(ctx, &id, in)
}
func (s *Store) MoveDeal(ctx context.Context, id, stageID int64) (entities.Deal, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return entities.Deal{}, pipelineError(ctx, err)
	}
	defer tx.Rollback()
	stage, err := selectedStage(ctx, tx, &stageID)
	if err != nil {
		return entities.Deal{}, dealWriteError(ctx, err)
	}
	var old dealRow
	if err = tx.GetContext(ctx, &old, `SELECT `+dealColumns+` FROM deals WHERE id=$1 FOR UPDATE`, id); err != nil {
		return entities.Deal{}, pipelineError(ctx, err)
	}
	var row dealRow
	err = tx.GetContext(ctx, &row, `UPDATE deals SET stage_id=$1,closed_at=$2,updated_at=now() WHERE id=$3 RETURNING `+dealColumns, stageID, closeTime(stage, &old), id)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		return entities.Deal{}, pipelineError(ctx, err)
	}
	return row.toDomain(), nil
}
func (s *Store) DeleteDeal(ctx context.Context, id int64) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	result, err := s.db.ExecContext(ctx, `DELETE FROM deals WHERE id=$1`, id)
	if err != nil {
		return pipelineError(ctx, err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return pipelineError(ctx, err)
	}
	if n == 0 {
		return entities.ErrNotFound
	}
	return nil
}
