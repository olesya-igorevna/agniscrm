package usecase

import (
	"context"
	"strings"
	"unicode/utf8"

	"agnis-crm/internal/domain"
)

type StageRepository interface {
	ListStages(context.Context) ([]domain.Stage, error)
	GetStage(context.Context, int64) (domain.Stage, error)
	CreateStage(context.Context, domain.StageInput) (domain.Stage, error)
	UpdateStage(context.Context, int64, domain.StageInput) (domain.Stage, error)
	DeleteStage(context.Context, int64) error
}
type Stages struct{ store StageRepository }

func NewStages(s StageRepository) *Stages                          { return &Stages{store: s} }
func (s *Stages) List(ctx context.Context) ([]domain.Stage, error) { return s.store.ListStages(ctx) }
func (s *Stages) Get(ctx context.Context, id int64) (domain.Stage, error) {
	return s.store.GetStage(ctx, id)
}
func (s *Stages) Delete(ctx context.Context, id int64) error { return s.store.DeleteStage(ctx, id) }
func (s *Stages) Create(ctx context.Context, in domain.StageInput) (domain.Stage, error) {
	in, err := normalizeStage(in)
	if err != nil {
		return domain.Stage{}, err
	}
	return s.store.CreateStage(ctx, in)
}
func (s *Stages) Update(ctx context.Context, id int64, in domain.StageInput) (domain.Stage, error) {
	in, err := normalizeStage(in)
	if err != nil {
		return domain.Stage{}, err
	}
	return s.store.UpdateStage(ctx, id, in)
}
func normalizeStage(in domain.StageInput) (domain.StageInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Outcome = strings.TrimSpace(in.Outcome)
	if in.Outcome == "" {
		in.Outcome = domain.OutcomeOpen
	}
	var details []domain.FieldError
	if n := utf8.RuneCountInString(in.Name); n < 1 || n > 50 {
		details = append(details, domain.FieldError{Field: "name", Message: "название должно содержать 1–50 символов"})
	}
	if in.Position != nil && (*in.Position < 1 || int64(*in.Position) > 2147483646) {
		details = append(details, domain.FieldError{Field: "position", Message: "позиция должна быть от 1 до 2147483646"})
	}
	if in.Outcome != domain.OutcomeOpen && in.Outcome != domain.OutcomeWon && in.Outcome != domain.OutcomeLost {
		details = append(details, domain.FieldError{Field: "outcome", Message: "ожидается open, won или lost"})
	}
	if len(details) > 0 {
		return in, &domain.ValidationError{Details: details}
	}
	return in, nil
}
func inputError(field, message string) error {
	return &domain.ValidationError{Details: []domain.FieldError{{Field: field, Message: message}}}
}
