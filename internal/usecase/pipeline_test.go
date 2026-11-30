package usecase

import (
	"errors"
	"strings"
	"testing"

	"agnis-crm/internal/domain"
)

func TestNormalizeStage(t *testing.T) {
	zero := 0
	negative := -1
	cases := []struct {
		in    domain.StageInput
		field string
	}{
		{domain.StageInput{Name: "  Тест  "}, ""},
		{domain.StageInput{Name: strings.Repeat("Я", 50)}, ""},
		{domain.StageInput{Name: " "}, "name"},
		{domain.StageInput{Name: strings.Repeat("Я", 51)}, "name"},
		{domain.StageInput{Name: "Тест", Position: &zero}, "position"},
		{domain.StageInput{Name: "Тест", Position: &negative}, "position"},
		{domain.StageInput{Name: "Тест", Outcome: "invalid"}, "outcome"},
	}
	for _, tc := range cases {
		got, err := normalizeStage(tc.in)
		if tc.field == "" {
			if err != nil || got.Name != strings.TrimSpace(tc.in.Name) || got.Outcome != "open" {
				t.Fatalf("bad normalized stage: %+v %v", got, err)
			}
		} else {
			assertPipelineField(t, err, tc.field)
		}
	}
}
func TestNormalizeDeal(t *testing.T) {
	zero := int64(0)
	cases := []struct {
		in    domain.DealInput
		field string
	}{
		{domain.DealInput{Title: " Тест ", ContactID: 1}, ""},
		{domain.DealInput{Title: strings.Repeat("Я", 200), ContactID: 1}, ""},
		{domain.DealInput{Title: " ", ContactID: 1}, "title"},
		{domain.DealInput{Title: strings.Repeat("Я", 201), ContactID: 1}, "title"},
		{domain.DealInput{Title: "Тест", ContactID: 1, Amount: -1}, "amount"},
		{domain.DealInput{Title: "Тест"}, "contact_id"},
		{domain.DealInput{Title: "Тест", ContactID: 1, StageID: &zero}, "stage_id"},
		{domain.DealInput{Title: "Тест", ContactID: 1, OwnerID: &zero}, "owner_id"},
		{domain.DealInput{Title: "Тест", ContactID: 1, CompanyID: &zero}, "company_id"},
		{domain.DealInput{Title: "Тест", ContactID: 1, Description: strings.Repeat("Я", 2001)}, "description"},
	}
	for _, tc := range cases {
		got, err := normalizeDeal(tc.in)
		if tc.field == "" {
			if err != nil || got.Title != strings.TrimSpace(tc.in.Title) || got.OwnerID == nil || *got.OwnerID != 1 {
				t.Fatalf("bad normalized deal: %+v %v", got, err)
			}
		} else {
			assertPipelineField(t, err, tc.field)
		}
	}
}
func assertPipelineField(t *testing.T, err error, field string) {
	t.Helper()
	var validation *domain.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("expected validation error, got %v", err)
	}
	for _, d := range validation.Details {
		if d.Field == field {
			return
		}
	}
	t.Fatalf("missing field %s: %+v", field, validation.Details)
}
