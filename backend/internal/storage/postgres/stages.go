package postgres

import (
	"context"

	"agnis-crm/internal/entities"

	"github.com/jmoiron/sqlx"
)

func (s *Store) ListStages(ctx context.Context) ([]entities.Stage, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	var rows []stageRow
	if err := s.db.SelectContext(ctx, &rows, `SELECT `+stageColumns+` FROM stages ORDER BY position,id`); err != nil {
		return nil, pipelineError(ctx, err)
	}
	items := make([]entities.Stage, 0, len(rows))
	for _, r := range rows {
		items = append(items, r.toDomain())
	}
	return items, nil
}
func (s *Store) GetStage(ctx context.Context, id int64) (entities.Stage, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	var row stageRow
	if err := s.db.GetContext(ctx, &row, `SELECT `+stageColumns+` FROM stages WHERE id=$1`, id); err != nil {
		return entities.Stage{}, pipelineError(ctx, err)
	}
	return row.toDomain(), nil
}

// A transaction-level table lock serializes position changes, including empty funnels.
// Deal writes hold a row SHARE lock on the selected stage to stabilize its outcome.
func (s *Store) stageTx(ctx context.Context) (*sqlx.Tx, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `LOCK TABLE stages IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		tx.Rollback()
		return nil, err
	}
	return tx, nil
}

const maxStagePosition int64 = 2147483647

// Called under stageTx's lock, before SQL performs any increment.
func insertionPosition(ctx context.Context, tx *sqlx.Tx, requested *int, excludeID int64) (int, error) {
	var highest int64
	if err := tx.GetContext(ctx, &highest, `SELECT COALESCE(MAX(position)::bigint,0) FROM stages WHERE id<>$1`, excludeID); err != nil {
		return 0, err
	}
	target := highest + 1
	if requested != nil {
		target = int64(*requested)
	}
	if target < 1 || target > maxStagePosition || (highest == maxStagePosition && target <= highest) {
		return 0, pipelineValidation("position", "итоговые позиции этапов выходят за пределы INTEGER")
	}
	return int(target), nil
}

func (s *Store) CreateStage(ctx context.Context, in entities.StageInput) (entities.Stage, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	tx, err := s.stageTx(ctx)
	if err != nil {
		return entities.Stage{}, pipelineError(ctx, err)
	}
	defer tx.Rollback()
	position, err := insertionPosition(ctx, tx, in.Position, 0)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE stages SET position=position+1,updated_at=now() WHERE position >= $1`, position)
	}
	if err != nil {
		return entities.Stage{}, pipelineError(ctx, err)
	}
	var row stageRow
	err = tx.GetContext(ctx, &row, `INSERT INTO stages(name,position,outcome) VALUES($1,$2,$3) RETURNING `+stageColumns, in.Name, position, in.Outcome)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		return entities.Stage{}, pipelineError(ctx, err)
	}
	return row.toDomain(), nil
}
func (s *Store) UpdateStage(ctx context.Context, id int64, in entities.StageInput) (entities.Stage, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	tx, err := s.stageTx(ctx)
	if err != nil {
		return entities.Stage{}, pipelineError(ctx, err)
	}
	defer tx.Rollback()
	var old stageRow
	if err = tx.GetContext(ctx, &old, `SELECT `+stageColumns+` FROM stages WHERE id=$1 FOR UPDATE`, id); err != nil {
		return entities.Stage{}, pipelineError(ctx, err)
	}
	// Remove the old slot before inserting the stage at its new position.
	if _, err = tx.ExecContext(ctx, `UPDATE stages SET position=position-1,updated_at=now() WHERE position>$1 AND id<>$2`, old.Position, id); err != nil {
		return entities.Stage{}, pipelineError(ctx, err)
	}
	position, err := insertionPosition(ctx, tx, in.Position, id)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE stages SET position=position+1,updated_at=now() WHERE position >= $1 AND id<>$2`, position, id)
	}
	if err != nil {
		return entities.Stage{}, pipelineError(ctx, err)
	}
	var row stageRow
	err = tx.GetContext(ctx, &row, `UPDATE stages SET name=$1,position=$2,outcome=$3,updated_at=now() WHERE id=$4 RETURNING `+stageColumns, in.Name, position, in.Outcome, id)
	// Editing an outcome must not leave the attached deals' closed_at inconsistent.
	if err == nil && old.Outcome != in.Outcome {
		_, err = tx.ExecContext(ctx, `UPDATE deals SET closed_at=CASE WHEN $1='open' THEN NULL ELSE COALESCE(closed_at,now()) END,updated_at=now() WHERE stage_id=$2`, in.Outcome, id)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		return entities.Stage{}, pipelineError(ctx, err)
	}
	return row.toDomain(), nil
}
func (s *Store) DeleteStage(ctx context.Context, id int64) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	tx, err := s.stageTx(ctx)
	if err != nil {
		return pipelineError(ctx, err)
	}
	defer tx.Rollback()
	var position int
	err = tx.GetContext(ctx, &position, `DELETE FROM stages WHERE id=$1 RETURNING position`, id)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE stages SET position=position-1,updated_at=now() WHERE position>$1`, position)
	}
	if err == nil {
		err = tx.Commit()
	}
	return pipelineError(ctx, err)
}
