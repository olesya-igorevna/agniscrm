package usecase

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"agnis-crm/internal/entities"
)

func TestNormalizeStage(t *testing.T) {
	zero := 0
	negative := -1
	cases := []struct {
		in    entities.StageInput
		field string
	}{
		{entities.StageInput{Name: "  Тест  "}, ""},
		{entities.StageInput{Name: strings.Repeat("Я", 50)}, ""},
		{entities.StageInput{Name: " "}, "name"},
		{entities.StageInput{Name: strings.Repeat("Я", 51)}, "name"},
		{entities.StageInput{Name: "Тест", Position: &zero}, "position"},
		{entities.StageInput{Name: "Тест", Position: &negative}, "position"},
		{entities.StageInput{Name: "Тест", Outcome: "invalid"}, "outcome"},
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
		in    entities.DealInput
		field string
	}{
		{entities.DealInput{Title: " Тест ", ContactID: 1}, ""},
		{entities.DealInput{Title: strings.Repeat("Я", 200), ContactID: 1}, ""},
		{entities.DealInput{Title: " ", ContactID: 1}, "title"},
		{entities.DealInput{Title: strings.Repeat("Я", 201), ContactID: 1}, "title"},
		{entities.DealInput{Title: "Тест", ContactID: 1, Amount: -1}, "amount"},
		{entities.DealInput{Title: "Тест"}, "contact_id"},
		{entities.DealInput{Title: "Тест", ContactID: 1, StageID: &zero}, "stage_id"},
		{entities.DealInput{Title: "Тест", ContactID: 1, OwnerID: &zero}, "owner_id"},
		{entities.DealInput{Title: "Тест", ContactID: 1, CompanyID: &zero}, "company_id"},
		{entities.DealInput{Title: "Тест", ContactID: 1, Description: strings.Repeat("Я", 2001)}, "description"},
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
	var validation *entities.ValidationError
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

func TestDealCompanyJSONPresence(t *testing.T) {
	for _, tc := range []struct {
		body     string
		provided bool
		id       int64
	}{
		{`{"title":"Test","contact_id":1}`, false, 0},
		{`{"title":"Test","contact_id":1,"company_id":null}`, true, 0},
		{`{"title":"Test","contact_id":1,"company_id":2}`, true, 2},
	} {
		var in entities.DealInput
		if err := json.Unmarshal([]byte(tc.body), &in); err != nil {
			t.Fatal(err)
		}
		in, err := normalizeDeal(in)
		if err != nil {
			t.Fatal(err)
		}
		if in.CompanyIDProvided != tc.provided {
			t.Fatalf("wrong presence flag for %s", tc.body)
		}
		if tc.id == 0 && in.CompanyID != nil {
			t.Fatal("expected nil pointer")
		}
		if tc.id != 0 && (in.CompanyID == nil || *in.CompanyID != tc.id) {
			t.Fatal("expected company id")
		}
	}
}
