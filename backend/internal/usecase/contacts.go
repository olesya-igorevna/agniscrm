package usecase

import (
	"context"
	"net/mail"
	"regexp"
	"strings"

	"agnis-crm/internal/entities"
	"agnis-crm/internal/utils"
)

type ContactRepository interface {
	ListContacts(ctx context.Context) ([]entities.Contact, error)
	GetContact(ctx context.Context, id int64) (entities.Contact, error)
	CreateContact(ctx context.Context, in entities.ContactInput) (entities.Contact, error)
	UpdateContact(ctx context.Context, id int64, in entities.ContactInput) (entities.Contact, error)
	DeleteContact(ctx context.Context, id int64) error
}

type Contacts struct{ store ContactRepository }

func NewContacts(store ContactRepository) *Contacts { return &Contacts{store: store} }

func (s *Contacts) List(ctx context.Context) ([]entities.Contact, error) {
	return s.store.ListContacts(ctx)
}

func (s *Contacts) Get(ctx context.Context, id int64) (entities.Contact, error) {
	return s.store.GetContact(ctx, id)
}

func (s *Contacts) Delete(ctx context.Context, id int64) error {
	return s.store.DeleteContact(ctx, id)
}

func (s *Contacts) Create(ctx context.Context, in entities.ContactInput) (entities.Contact, error) {
	in, err := normalizeContact(in)
	if err != nil {
		return entities.Contact{}, err
	}
	return s.store.CreateContact(ctx, in)
}

func (s *Contacts) Update(ctx context.Context, id int64, in entities.ContactInput) (entities.Contact, error) {
	in, err := normalizeContact(in)
	if err != nil {
		return entities.Contact{}, err
	}
	return s.store.UpdateContact(ctx, id, in)
}

var phonePattern = regexp.MustCompile(`^\+[0-9]{10,15}$`)
var telegramPattern = regexp.MustCompile(`^@[A-Za-z0-9_]{5,32}$`)

func normalizeContact(in entities.ContactInput) (entities.ContactInput, error) {
	in = trimContactStrings(in)
	in = applyContactDefaults(in)
	details := validateContactLengths(in)
	details = append(details, validateContactChannels(in)...)
	details = append(details, validateContactReferences(in)...)
	tags, tagErrors := normalizeContactTags(in.Tags)
	in.Tags = tags
	details = append(details, tagErrors...)
	if len(details) > 0 {
		return in, &entities.ValidationError{Details: details}
	}
	return in, nil
}

func trimContactStrings(in entities.ContactInput) entities.ContactInput {
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Email = strings.TrimSpace(in.Email)
	in.Telegram = strings.TrimSpace(in.Telegram)
	in.Comment = strings.TrimSpace(in.Comment)
	return in
}

func applyContactDefaults(in entities.ContactInput) entities.ContactInput {
	if in.OwnerID == nil {
		id := int64(1)
		in.OwnerID = &id
	}
	if in.Telegram != "" && !strings.HasPrefix(in.Telegram, "@") {
		in.Telegram = "@" + in.Telegram
	}
	return in
}

func validateContactLengths(in entities.ContactInput) []entities.FieldError {
	var details []entities.FieldError
	for _, check := range []struct {
		field, value string
		min, max     int
	}{
		{"first_name", in.FirstName, 1, 100},
		{"last_name", in.LastName, 0, 100},
		{"comment", in.Comment, 0, 2000},
	} {
		if err := utils.Length(check.field, check.value, check.min, check.max); err != nil {
			details = append(details, *err)
		}
	}
	return details
}

func validateContactChannels(in entities.ContactInput) []entities.FieldError {
	var details []entities.FieldError
	if in.Phone == "" && in.Email == "" && in.Telegram == "" {
		details = append(details, entities.FieldError{Field: "contacts", Message: "укажите телефон, email или Telegram"})
	}
	if in.Phone != "" && !phonePattern.MatchString(in.Phone) {
		details = append(details, entities.FieldError{Field: "phone", Message: "ожидается + и от 10 до 15 цифр"})
	}
	if in.Email != "" {
		address, err := mail.ParseAddress(in.Email)
		if err != nil || address.Address != in.Email || utils.Length("email", in.Email, 0, 254) != nil {
			details = append(details, entities.FieldError{Field: "email", Message: "некорректный email"})
		}
	}
	if in.Telegram != "" && !telegramPattern.MatchString(in.Telegram) {
		details = append(details, entities.FieldError{Field: "telegram", Message: "ожидается @ и 5–32 символа: латиница, цифры, подчёркивание"})
	}
	return details
}

func validateContactReferences(in entities.ContactInput) []entities.FieldError {
	var details []entities.FieldError
	if *in.OwnerID <= 0 {
		details = append(details, entities.FieldError{Field: "owner_id", Message: "идентификатор должен быть положительным"})
	}
	if in.CompanyID != nil && *in.CompanyID <= 0 {
		details = append(details, entities.FieldError{Field: "company_id", Message: "идентификатор должен быть положительным"})
	}
	return details
}

func normalizeContactTags(input []string) ([]string, []entities.FieldError) {
	var details []entities.FieldError
	if len(input) > 10 {
		details = append(details, entities.FieldError{Field: "tags", Message: "допускается не более 10 тегов"})
	}
	tags := make([]string, 0, len(input))
	seen := make(map[string]bool)
	for _, tag := range input {
		tag = strings.TrimSpace(tag)
		if utils.Length("tags", tag, 1, 30) != nil {
			details = append(details, entities.FieldError{Field: "tags", Message: "каждый тег должен содержать 1–30 символов"})
		}
		if !seen[tag] {
			tags = append(tags, tag)
			seen[tag] = true
		}
	}
	return tags, details
}
