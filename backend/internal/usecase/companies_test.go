package usecase

import (
	"errors"
	"strings"
	"testing"

	"agnis-crm/internal/entities"
)

func TestNormalizeCompany(t *testing.T) {
	cases := []struct {
		name  string
		in    entities.CompanyInput
		field string
	}{
		{"minimal", entities.CompanyInput{Name: "Компания"}, ""},
		{"valid", entities.CompanyInput{Name: " Компания ", Website: " https://example.com/path ", Phone: " +79991234567 ", Comment: " текст "}, ""},
		{"unicode boundary", entities.CompanyInput{Name: strings.Repeat("Я", 200)}, ""},
		{"empty name", entities.CompanyInput{Name: "  "}, "name"},
		{"long name", entities.CompanyInput{Name: strings.Repeat("Я", 201)}, "name"},
		{"relative website", entities.CompanyInput{Name: "Тест", Website: "example.com"}, "website"},
		{"wrong scheme", entities.CompanyInput{Name: "Тест", Website: "ftp://example.com"}, "website"},
		{"missing host", entities.CompanyInput{Name: "Тест", Website: "https://"}, "website"},
		{"bad port", entities.CompanyInput{Name: "Тест", Website: "https://example.com:bad"}, "website"},
		{"long website", entities.CompanyInput{Name: "Тест", Website: "https://example.com/" + strings.Repeat("a", 255)}, "website"},
		{"phone", entities.CompanyInput{Name: "Тест", Phone: "123"}, "phone"},
		{"long comment", entities.CompanyInput{Name: "Тест", Comment: strings.Repeat("Я", 2001)}, "comment"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeCompany(tc.in)
			if tc.field == "" {
				if err != nil {
					t.Fatal(err)
				}
				if got.Name != strings.TrimSpace(tc.in.Name) || got.Website != strings.TrimSpace(tc.in.Website) || got.Phone != strings.TrimSpace(tc.in.Phone) || got.Comment != strings.TrimSpace(tc.in.Comment) {
					t.Fatalf("not normalized: %+v", got)
				}
				return
			}
			var validation *entities.ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("want validation error, got %v", err)
			}
			for _, d := range validation.Details {
				if d.Field == tc.field {
					return
				}
			}
			t.Fatalf("missing field %s: %+v", tc.field, validation.Details)
		})
	}
}
