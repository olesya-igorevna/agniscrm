package handler_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"agnis-crm/internal/entities"
	"agnis-crm/internal/handler"
	"agnis-crm/internal/storage"
	"agnis-crm/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func TestCompanyRequestValidation(t *testing.T) {
	r := router()
	cases := []struct {
		method, path, body, code string
		status                   int
	}{
		{"POST", "/api/v1/companies", `{`, "invalid_json", 400},
		{"POST", "/api/v1/companies", `[]`, "invalid_json", 400},
		{"POST", "/api/v1/companies", `null`, "invalid_json", 400},
		{"POST", "/api/v1/companies", `{} {}`, "invalid_json", 400},
		{"POST", "/api/v1/companies", `{"name":1}`, "invalid_json", 400},
		{"POST", "/api/v1/companies", `{"name":null}`, "invalid_json", 400},
		{"POST", "/api/v1/companies", `{"name":"Тест","website":null}`, "invalid_json", 400},
		{"POST", "/api/v1/companies", `{"name":"Тест","phone":false}`, "invalid_json", 400},
		{"POST", "/api/v1/companies", `{}`, "validation_error", 400},
		{"POST", "/api/v1/companies/1/update", `{"comment":"Текст"}`, "validation_error", 400},
		{"GET", "/api/v1/companies/abc", "", "invalid_id", 400},
		{"POST", "/api/v1/companies/0/delete", "", "invalid_id", 400},
		{"GET", "/api/v1/companies/9999999999999999999999", "", "invalid_id", 400},
		{"DELETE", "/api/v1/companies/1", "", "method_not_allowed", 405},
		{"GET", "/api/v1/companies", "", "unavailable", 503},
	}
	for _, tc := range cases {
		t.Run(tc.path+tc.body, func(t *testing.T) {
			w := request(t, r, tc.method, tc.path, tc.body, tc.status)
			if !strings.Contains(w.Body.String(), `"code":"`+tc.code+`"`) {
				t.Fatal(w.Body.String())
			}
		})
	}
}

func TestCompanyAPIPostgres(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is required for PostgreSQL integration tests")
	}
	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Check that all company timestamps are returned as UTC even on a non-UTC DB session.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`SET TIME ZONE 'Europe/Moscow'`); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	handler.New(usecase.New(storage.NewWithDB(db, 3*time.Second))).Register(r)
	decode := func(body []byte) entities.Company {
		t.Helper()
		var c entities.Company
		if err := json.Unmarshal(body, &c); err != nil {
			t.Fatal(err)
		}
		return c
	}
	created := decode(request(t, r, "POST", "/api/v1/companies", `{"name":"  Компания-тест  ","website":" https://example.com ","phone":" +79991234567 ","comment":" текст ","id":"ignored","created_at":"ignored"}`, 201).Body.Bytes())
	if created.ID <= 2 || created.Name != "Компания-тест" || created.Website != "https://example.com" || created.CreatedAt.IsZero() || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("bad created company: %+v", created)
	}
	defer db.Exec(`DELETE FROM companies WHERE id=$1`, created.ID)
	path := fmt.Sprintf("/api/v1/companies/%d", created.ID)
	request(t, r, "GET", path, "", 200)
	var list struct {
		Items []entities.Company `json:"items"`
		Total int                `json:"total"`
	}
	if err := json.Unmarshal(request(t, r, "GET", "/api/v1/companies", "", 200).Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if list.Total != len(list.Items) {
		t.Fatal("invalid total")
	}
	found := false
	for i, c := range list.Items {
		if c.ID == created.ID {
			found = true
		}
		if i > 0 && list.Items[i-1].ID >= c.ID {
			t.Fatal("not sorted")
		}
	}
	if !found {
		t.Fatal("created company is missing from list")
	}
	updated := decode(request(t, r, "POST", path+"/update", `{"name":"Новое название"}`, 200).Body.Bytes())
	if updated.Website != "" || updated.Phone != "" || updated.Comment != "" || !updated.CreatedAt.Equal(created.CreatedAt) || updated.UpdatedAt.Before(created.UpdatedAt) {
		t.Fatalf("invalid replacement: %+v", updated)
	}
	// FK from a contact prevents deletion.
	var contactID int64
	err = db.QueryRow(`INSERT INTO contacts(first_name,phone,company_id,owner_id) VALUES('Тест компании','+79990000000',$1,1) RETURNING id`, created.ID).Scan(&contactID)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Exec(`DELETE FROM contacts WHERE id=$1`, contactID)
	request(t, r, "POST", path+"/delete", "", 409)
	if _, err := db.Exec(`DELETE FROM contacts WHERE id=$1`, contactID); err != nil {
		t.Fatal(err)
	}
	// Independently check a deal FK, with no contact belonging to this company.
	var dealID int64
	err = db.QueryRow(`INSERT INTO deals(title,company_id,contact_id,stage_id,owner_id) VALUES('Тест компании',$1,1,1,1) RETURNING id`, created.ID).Scan(&dealID)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Exec(`DELETE FROM deals WHERE id=$1`, dealID)
	request(t, r, "POST", path+"/delete", "", 409)
	if _, err := db.Exec(`DELETE FROM deals WHERE id=$1`, dealID); err != nil {
		t.Fatal(err)
	}
	request(t, r, "POST", path+"/delete", "", 200)
	request(t, r, "GET", path, "", 404)
	request(t, r, "POST", path+"/update", `{"name":"Тест"}`, 404)
	request(t, r, "POST", path+"/delete", "", 404)
}
