package usecase

import (
	"errors"
	"strings"
	"testing"

	"agnis-crm/internal/domain"
)

func TestNormalizeCompany(t *testing.T) {
	cases := []struct {
		name  string
		in    domain.CompanyInput
		field string
	}{
		{"minimal", domain.CompanyInput{Name: "Компания"}, ""},
		{"valid", domain.CompanyInput{Name: " Компания ", Website: " https://example.com/path ", Phone: " +79991234567 ", Comment: " текст "}, ""},
		{"unicode boundary", domain.CompanyInput{Name: strings.Repeat("Я", 200)}, ""},
		{"empty name", domain.CompanyInput{Name: "  "}, "name"},
		{"long name", domain.CompanyInput{Name: strings.Repeat("Я", 201)}, "name"},
		{"relative website", domain.CompanyInput{Name: "Тест", Website: "example.com"}, "website"},
		{"wrong scheme", domain.CompanyInput{Name: "Тест", Website: "ftp://example.com"}, "website"},
		{"missing host", domain.CompanyInput{Name: "Тест", Website: "https://"}, "website"},
		{"bad port", domain.CompanyInput{Name: "Тест", Website: "https://example.com:bad"}, "website"},
		{"long website", domain.CompanyInput{Name: "Тест", Website: "https://example.com/" + strings.Repeat("a", 255)}, "website"},
		{"phone", domain.CompanyInput{Name: "Тест", Phone: "123"}, "phone"},
		{"long comment", domain.CompanyInput{Name: "Тест", Comment: strings.Repeat("Я", 2001)}, "comment"},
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
			var validation *domain.ValidationError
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
