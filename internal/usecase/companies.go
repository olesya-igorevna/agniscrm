package usecase

import (
	"context"
	"net/url"
	"strings"
	"unicode/utf8"

	"agnis-crm/internal/domain"
)

type CompanyRepository interface {
	ListCompanies(context.Context) ([]domain.Company, error)
	GetCompany(context.Context, int64) (domain.Company, error)
	CreateCompany(context.Context, domain.CompanyInput) (domain.Company, error)
	UpdateCompany(context.Context, int64, domain.CompanyInput) (domain.Company, error)
	DeleteCompany(context.Context, int64) error
}

type Companies struct{ store CompanyRepository }

func NewCompanies(store CompanyRepository) *Companies { return &Companies{store: store} }
func (s *Companies) List(ctx context.Context) ([]domain.Company, error) {
	return s.store.ListCompanies(ctx)
}
func (s *Companies) Get(ctx context.Context, id int64) (domain.Company, error) {
	return s.store.GetCompany(ctx, id)
}
func (s *Companies) Delete(ctx context.Context, id int64) error {
	return s.store.DeleteCompany(ctx, id)
}
func (s *Companies) Create(ctx context.Context, in domain.CompanyInput) (domain.Company, error) {
	in, err := normalizeCompany(in)
	if err != nil {
		return domain.Company{}, err
	}
	return s.store.CreateCompany(ctx, in)
}
func (s *Companies) Update(ctx context.Context, id int64, in domain.CompanyInput) (domain.Company, error) {
	in, err := normalizeCompany(in)
	if err != nil {
		return domain.Company{}, err
	}
	return s.store.UpdateCompany(ctx, id, in)
}
func normalizeCompany(in domain.CompanyInput) (domain.CompanyInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Website = strings.TrimSpace(in.Website)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Comment = strings.TrimSpace(in.Comment)
	var details []domain.FieldError
	add := func(field, message string) {
		details = append(details, domain.FieldError{Field: field, Message: message})
	}
	if n := utf8.RuneCountInString(in.Name); n < 1 || n > 200 {
		add("name", "название должно содержать 1–200 символов")
	}
	if in.Website != "" {
		u, err := url.Parse(in.Website)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || strings.ContainsAny(in.Website, " \t\r\n") || utf8.RuneCountInString(in.Website) > 255 {
			add("website", "укажите URL с http:// или https:// длиной до 255 символов")
		}
	}
	if in.Phone != "" && !phonePattern.MatchString(in.Phone) {
		add("phone", "ожидается + и от 10 до 15 цифр")
	}
	if utf8.RuneCountInString(in.Comment) > 2000 {
		add("comment", "допускается не более 2000 символов")
	}
	if len(details) > 0 {
		return in, &domain.ValidationError{Details: details}
	}
	return in, nil
}
