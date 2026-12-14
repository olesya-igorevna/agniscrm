package usecase

import (
	"context"
	"strings"
	"unicode/utf8"

	"agnis-crm/internal/domain"
)

type DealRepository interface {
	ListDeals(context.Context) ([]domain.Deal, error)
	GetDeal(context.Context, int64) (domain.Deal, error)
	CreateDeal(context.Context, domain.DealInput) (domain.Deal, error)
	UpdateDeal(context.Context, int64, domain.DealInput) (domain.Deal, error)
	DeleteDeal(context.Context, int64) error
	MoveDeal(context.Context, int64, int64) (domain.Deal, error)
}
type Deals struct{ store DealRepository }

func NewDeals(s DealRepository) *Deals                           { return &Deals{store: s} }
func (s *Deals) List(ctx context.Context) ([]domain.Deal, error) { return s.store.ListDeals(ctx) }
func (s *Deals) Get(ctx context.Context, id int64) (domain.Deal, error) {
	return s.store.GetDeal(ctx, id)
}
func (s *Deals) Delete(ctx context.Context, id int64) error { return s.store.DeleteDeal(ctx, id) }
func (s *Deals) Create(ctx context.Context, in domain.DealInput) (domain.Deal, error) {
	in, err := normalizeDeal(in)
	if err != nil {
		return domain.Deal{}, err
	}
	return s.store.CreateDeal(ctx, in)
}
func (s *Deals) Update(ctx context.Context, id int64, in domain.DealInput) (domain.Deal, error) {
	in, err := normalizeDeal(in)
	if err != nil {
		return domain.Deal{}, err
	}
	return s.store.UpdateDeal(ctx, id, in)
}
func (s *Deals) Move(ctx context.Context, id int64, in domain.DealMoveInput) (domain.Deal, error) {
	if in.StageID <= 0 {
		return domain.Deal{}, inputError("stage_id", "укажите положительный id этапа")
	}
	return s.store.MoveDeal(ctx, id, in.StageID)
}
func normalizeDeal(in domain.DealInput) (domain.DealInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	if in.OwnerID == nil {
		id := int64(1)
		in.OwnerID = &id
	}
	var details []domain.FieldError
	add := func(f, m string) { details = append(details, domain.FieldError{Field: f, Message: m}) }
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
		return in, &domain.ValidationError{Details: details}
	}
	return in, nil
}
