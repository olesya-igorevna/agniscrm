package usecase

import (
	"context"
	"strings"
	"unicode/utf8"

	"agnis-crm/internal/entities"
)

type StageRepository interface {
	ListStages(context.Context) ([]entities.Stage, error)
	GetStage(context.Context, int64) (entities.Stage, error)
	CreateStage(context.Context, entities.StageInput) (entities.Stage, error)
	UpdateStage(context.Context, int64, entities.StageInput) (entities.Stage, error)
	DeleteStage(context.Context, int64) error
}
type Stages struct{ store StageRepository }

func NewStages(s StageRepository) *Stages                            { return &Stages{store: s} }
func (s *Stages) List(ctx context.Context) ([]entities.Stage, error) { return s.store.ListStages(ctx) }
func (s *Stages) Get(ctx context.Context, id int64) (entities.Stage, error) {
	return s.store.GetStage(ctx, id)
}
func (s *Stages) Delete(ctx context.Context, id int64) error { return s.store.DeleteStage(ctx, id) }
func (s *Stages) Create(ctx context.Context, in entities.StageInput) (entities.Stage, error) {
	in, err := normalizeStage(in)
	if err != nil {
		return entities.Stage{}, err
	}
	return s.store.CreateStage(ctx, in)
}
func (s *Stages) Update(ctx context.Context, id int64, in entities.StageInput) (entities.Stage, error) {
	in, err := normalizeStage(in)
	if err != nil {
		return entities.Stage{}, err
	}
	return s.store.UpdateStage(ctx, id, in)
}
func normalizeStage(in entities.StageInput) (entities.StageInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Outcome = strings.TrimSpace(in.Outcome)
	if in.Outcome == "" {
		in.Outcome = entities.OutcomeOpen
	}
	var details []entities.FieldError
	if n := utf8.RuneCountInString(in.Name); n < 1 || n > 50 {
		details = append(details, entities.FieldError{Field: "name", Message: "название должно содержать 1–50 символов"})
	}
	if in.Position != nil && (*in.Position < 1 || int64(*in.Position) > 2147483647) {
		details = append(details, entities.FieldError{Field: "position", Message: "позиция должна быть от 1 до 2147483647"})
	}
	if in.Outcome != entities.OutcomeOpen && in.Outcome != entities.OutcomeWon && in.Outcome != entities.OutcomeLost {
		details = append(details, entities.FieldError{Field: "outcome", Message: "ожидается open, won или lost"})
	}
	if len(details) > 0 {
		return in, &entities.ValidationError{Details: details}
	}
	return in, nil
}
func inputError(field, message string) error {
	return &entities.ValidationError{Details: []entities.FieldError{{Field: field, Message: message}}}
}
