package usecase

import (
	"context"
	"strings"
	"unicode/utf8"

	"agnis-crm/internal/entities"
)

type DealRepository interface {
	ListDeals(context.Context) ([]entities.Deal, error)
	GetDeal(context.Context, int64) (entities.Deal, error)
	CreateDeal(context.Context, entities.DealInput) (entities.Deal, error)
	UpdateDeal(context.Context, int64, entities.DealInput) (entities.Deal, error)
	DeleteDeal(context.Context, int64) error
	MoveDeal(context.Context, int64, int64) (entities.Deal, error)
}
type Deals struct{ store DealRepository }

func NewDeals(s DealRepository) *Deals                             { return &Deals{store: s} }
func (s *Deals) List(ctx context.Context) ([]entities.Deal, error) { return s.store.ListDeals(ctx) }
func (s *Deals) Get(ctx context.Context, id int64) (entities.Deal, error) {
	return s.store.GetDeal(ctx, id)
}
func (s *Deals) Delete(ctx context.Context, id int64) error { return s.store.DeleteDeal(ctx, id) }
func (s *Deals) Create(ctx context.Context, in entities.DealInput) (entities.Deal, error) {
	in, err := normalizeDeal(in)
	if err != nil {
		return entities.Deal{}, err
	}
	return s.store.CreateDeal(ctx, in)
}
func (s *Deals) Update(ctx context.Context, id int64, in entities.DealInput) (entities.Deal, error) {
	in, err := normalizeDeal(in)
	if err != nil {
		return entities.Deal{}, err
	}
	return s.store.UpdateDeal(ctx, id, in)
}
func (s *Deals) Move(ctx context.Context, id int64, in entities.DealMoveInput) (entities.Deal, error) {
	if in.StageID <= 0 {
		return entities.Deal{}, inputError("stage_id", "укажите положительный id этапа")
	}
	return s.store.MoveDeal(ctx, id, in.StageID)
}
func normalizeDeal(in entities.DealInput) (entities.DealInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	if in.OwnerID == nil {
		id := int64(1)
		in.OwnerID = &id
	}
	var details []entities.FieldError
	add := func(f, m string) { details = append(details, entities.FieldError{Field: f, Message: m}) }
	if n := utf8.RuneCountInString(in.Title); n < 1 || n > 200 {
		add("title", "название должно содержать 1–200 символов")
	}
	if utf8.RuneCountInString(in.Description) > 2000 {
		add("description", "допускается до 2000 символов")
	}
	if in.Amount < 0 {
		add("amount", "сумма не может быть отрицательной")
	}
	if in.ContactID <= 0 {
		add("contact_id", "укажите положительный id контакта")
	}
	if in.StageID != nil && *in.StageID <= 0 {
		add("stage_id", "укажите положительный id этапа")
	}
	if *in.OwnerID <= 0 {
		add("owner_id", "укажите положительный id пользователя")
	}
	if in.CompanyID != nil && *in.CompanyID <= 0 {
		add("company_id", "укажите положительный id компании")
	}
	if len(details) > 0 {
		return in, &entities.ValidationError{Details: details}
	}
	return in, nil
}
