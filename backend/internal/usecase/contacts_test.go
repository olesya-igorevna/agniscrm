package usecase

import (
	"errors"
	"strings"
	"testing"

	"agnis-crm/internal/entities"
)

func TestNormalizeContactDefaultsAndTags(t *testing.T) {
	got, err := normalizeContact(entities.ContactInput{FirstName: "  Арина  ", Telegram: " test_user ", Tags: []string{" новый ", "новый", "лид"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.FirstName != "Арина" || got.Telegram != "@test_user" || got.OwnerID == nil || *got.OwnerID != 1 || strings.Join(got.Tags, ",") != "новый,лид" {
		t.Fatalf("unexpected contact: %+v", got)
	}
	got, err = normalizeContact(entities.ContactInput{FirstName: "Тест", Email: "test@example.com"})
	if err != nil || got.Tags == nil || len(got.Tags) != 0 {
		t.Fatalf("empty tags must be []: %+v %v", got, err)
	}
}

func TestNormalizeContactValidationDetails(t *testing.T) {
	zero := int64(0)
	_, err := normalizeContact(entities.ContactInput{FirstName: " ", LastName: strings.Repeat("Я", 101), Comment: strings.Repeat("Я", 2001), Phone: "123", Email: "bad", Telegram: "ab", OwnerID: &zero, CompanyID: &zero, Tags: []string{" "}})
	var validation *entities.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("expected validation error, got %v", err)
	}
	want := []string{"first_name", "last_name", "comment", "phone", "email", "telegram", "owner_id", "company_id", "tags"}
	if len(validation.Details) != len(want) {
		t.Fatalf("unexpected errors: %+v", validation.Details)
	}
	for i, field := range want {
		if validation.Details[i].Field != field {
			t.Fatalf("unexpected details order: %+v", validation.Details)
		}
	}
}
