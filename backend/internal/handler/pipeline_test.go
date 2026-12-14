package handler_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"agnis-crm/internal/entities"
	"agnis-crm/internal/handler"
	"agnis-crm/internal/storage"
	"agnis-crm/internal/testdb"
	"agnis-crm/internal/usecase"

	"github.com/gin-gonic/gin"
)

func TestPipelineInvalidRequests(t *testing.T) {
	r := router()
	cases := []struct {
		method, path, body, code string
		status                   int
	}{
		{"POST", "/api/v1/stages", `{"name":null}`, "invalid_json", 400},
		{"POST", "/api/v1/stages", `{"name":"Test","position":1.5}`, "invalid_json", 400},
		{"POST", "/api/v1/stages", `{"name":"Test","position":null}`, "invalid_json", 400},
		{"POST", "/api/v1/stages", `{"name":"Test","outcome":"bad"}`, "validation_error", 400},
		{"POST", "/api/v1/stages", `{} {}`, "invalid_json", 400},
		{"POST", "/api/v1/deals", `[]`, "invalid_json", 400},
		{"POST", "/api/v1/deals", `{"title":"Test","contact_id":1,"amount":2.5}`, "invalid_json", 400},
		{"POST", "/api/v1/deals", `{"title":"Test","contact_id":1,"stage_id":null}`, "invalid_json", 400},
		{"POST", "/api/v1/deals", `{"title":"Test","contact_id":1,"owner_id":0}`, "validation_error", 400},
		{"POST", "/api/v1/deals/1/move", `{}`, "validation_error", 400},
		{"POST", "/api/v1/deals/1/move", `{"stage_id":null}`, "invalid_json", 400},
		{"GET", "/api/v1/stages/abc", "", "invalid_id", 400},
		{"POST", "/api/v1/deals/0/delete", "", "invalid_id", 400},
		{"DELETE", "/api/v1/deals/1", "", "method_not_allowed", 405},
		{"GET", "/api/v1/stages", "", "unavailable", 503},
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
func decodePipeline[T any](t *testing.T, body []byte) T {
	t.Helper()
	var item T
	if err := json.Unmarshal(body, &item); err != nil {
		t.Fatal(err)
	}
	return item
}
func TestPipelinePostgres(t *testing.T) {
	db := testdb.Open(t)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	handler.New(usecase.New(storage.NewWithDB(db, 3*time.Second))).Register(r)
	stage := func(id int64) entities.Stage {
		return decodePipeline[entities.Stage](t, request(t, r, "GET", fmt.Sprintf("/api/v1/stages/%d", id), "", 200).Body.Bytes())
	}
	initial := stage(2)
	inserted := decodePipeline[entities.Stage](t, request(t, r, "POST", "/api/v1/stages", `{"name":"Pipeline Test","position":2,"id":"ignored"}`, 201).Body.Bytes())
	defer db.Exec(`DELETE FROM stages WHERE id=$1`, inserted.ID)
	if inserted.Position != 2 || inserted.Outcome != "open" || stage(2).Position != initial.Position+1 {
		t.Fatal("insertion did not shift positions")
	}
	request(t, r, "POST", fmt.Sprintf("/api/v1/stages/%d/update", inserted.ID), `{"name":"Новый лид","position":1}`, 409)
	if stage(inserted.ID).Position != 2 {
		t.Fatal("failed update was not rolled back")
	}
	request(t, r, "GET", "/api/v1/stages/99999999", "", 404)
	request(t, r, "POST", "/api/v1/stages/99999999/update", `{"name":"Missing"}`, 404)
	// A uniqueness failure must roll back any shifts.
	request(t, r, "POST", "/api/v1/stages", `{"name":"pipeline test","position":2}`, 409)
	if stage(inserted.ID).Position != 2 {
		t.Fatal("failed insertion was not rolled back")
	}
	updated := decodePipeline[entities.Stage](t, request(t, r, "POST", fmt.Sprintf("/api/v1/stages/%d/update", inserted.ID), `{"name":"Pipeline Test","position":4}`, 200).Body.Bytes())
	if updated.Position != 4 || !updated.CreatedAt.Equal(inserted.CreatedAt) {
		t.Fatal("bad stage update")
	}
	won := decodePipeline[entities.Stage](t, request(t, r, "POST", "/api/v1/stages", `{"name":"Pipeline Won","outcome":"won"}`, 201).Body.Bytes())
	defer db.Exec(`DELETE FROM stages WHERE id=$1`, won.ID)
	lost := decodePipeline[entities.Stage](t, request(t, r, "POST", "/api/v1/stages", `{"name":"Pipeline Lost","outcome":"lost"}`, 201).Body.Bytes())
	defer db.Exec(`DELETE FROM stages WHERE id=$1`, lost.ID)
	var list struct {
		Items []entities.Stage `json:"items"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(request(t, r, "GET", "/api/v1/stages", "", 200).Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if list.Total != len(list.Items) {
		t.Fatal("bad total")
	}
	for i := 1; i < len(list.Items); i++ {
		if list.Items[i].Position <= list.Items[i-1].Position {
			t.Fatal("invalid stage order")
		}
	}
	created := decodePipeline[entities.Deal](t, request(t, r, "POST", "/api/v1/deals", `{"title":"  Pipeline Deal  ","contact_id":1,"id":999,"closed_at":"ignored"}`, 201).Body.Bytes())
	defer db.Exec(`DELETE FROM deals WHERE id=$1`, created.ID)
	if created.Title != "Pipeline Deal" || created.StageID != 1 || created.OwnerID != 1 || created.CompanyID == nil || *created.CompanyID != 1 || created.Amount != 0 || created.ClosedAt != nil {
		t.Fatalf("bad defaults: %+v", created)
	}
	path := fmt.Sprintf("/api/v1/deals/%d", created.ID)
	request(t, r, "GET", path, "", 200)
	request(t, r, "GET", "/api/v1/deals", "", 200)
	move := func(target int64) entities.Deal {
		return decodePipeline[entities.Deal](t, request(t, r, "POST", path+"/move", fmt.Sprintf(`{"stage_id":%d}`, target), 200).Body.Bytes())
	}
	closed := move(won.ID)
	if closed.ClosedAt == nil || closed.StageID != won.ID || closed.ClosedAt.Location() != time.UTC {
		t.Fatalf("deal was not closed: %+v", closed)
	}
	sameUpdated := decodePipeline[entities.Deal](t, request(t, r, "POST", path+"/update", fmt.Sprintf(`{"title":"Edited while closed","contact_id":1,"stage_id":%d}`, won.ID), 200).Body.Bytes())
	if sameUpdated.ClosedAt == nil || !sameUpdated.ClosedAt.Equal(*closed.ClosedAt) {
		t.Fatal("ordinary update changed closing date")
	}
	same := move(won.ID)
	if !same.ClosedAt.Equal(*closed.ClosedAt) {
		t.Fatal("same-stage move must preserve closing date")
	}
	rejected := move(lost.ID)
	if rejected.ClosedAt == nil {
		t.Fatal("lost stage must close deal")
	}
	reopened := move(inserted.ID)
	if reopened.ClosedAt != nil {
		t.Fatal("return to open stage must clear date")
	}
	request(t, r, "POST", fmt.Sprintf("/api/v1/stages/%d/delete", inserted.ID), "", 409)
	// Editing a stage outcome also keeps its attached deals consistent.
	request(t, r, "POST", fmt.Sprintf("/api/v1/stages/%d/update", inserted.ID), `{"name":"Pipeline Test","position":4,"outcome":"won"}`, 200)
	if got := decodePipeline[entities.Deal](t, request(t, r, "GET", path, "", 200).Body.Bytes()); got.ClosedAt == nil {
		t.Fatal("stage outcome update did not close deal")
	}
	request(t, r, "POST", fmt.Sprintf("/api/v1/stages/%d/update", inserted.ID), `{"name":"Pipeline Test","position":4}`, 200)
	if got := decodePipeline[entities.Deal](t, request(t, r, "GET", path, "", 200).Body.Bytes()); got.ClosedAt != nil {
		t.Fatal("stage reopening did not clear closed_at")
	}
	replaced := decodePipeline[entities.Deal](t, request(t, r, "POST", path+"/update", fmt.Sprintf(`{"title":"Changed","contact_id":3,"amount":12500,"stage_id":%d}`, won.ID), 200).Body.Bytes())
	if replaced.CompanyID != nil || replaced.ClosedAt == nil || replaced.Amount != 12500 || !replaced.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("bad full update: %+v", replaced)
	}
	for _, body := range []string{`{"title":"Bad","contact_id":99999999}`, `{"title":"Bad","contact_id":1,"company_id":99999999}`, `{"title":"Bad","contact_id":1,"owner_id":99999999}`, `{"title":"Bad","contact_id":1,"stage_id":99999999}`} {
		request(t, r, "POST", "/api/v1/deals", body, 400)
	}
	request(t, r, "POST", path+"/move", `{"stage_id":99999999}`, 400)
	// Deleting a deal must leave its task and null the FK (ON DELETE SET NULL).
	var taskID int64
	if err := db.QueryRow(`INSERT INTO tasks(title,due_at,deal_id,assignee_id) VALUES('Pipeline task',now(),$1,1) RETURNING id`, created.ID).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	defer db.Exec(`DELETE FROM tasks WHERE id=$1`, taskID)
	request(t, r, "POST", path+"/delete", "", 200)
	var task struct {
		DealID *int64 `db:"deal_id"`
	}
	if err := db.Get(&task, `SELECT deal_id FROM tasks WHERE id=$1`, taskID); err != nil || task.DealID != nil {
		t.Fatal("task link was not cleared")
	}
	request(t, r, "GET", path, "", 404)
	request(t, r, "POST", path+"/delete", "", 404)
	request(t, r, "POST", path+"/update", `{"title":"Missing","contact_id":1}`, 404)
	request(t, r, "POST", path+"/move", `{"stage_id":1}`, 404)
	request(t, r, "POST", fmt.Sprintf("/api/v1/stages/%d/delete", inserted.ID), "", 200)
	request(t, r, "GET", fmt.Sprintf("/api/v1/stages/%d", inserted.ID), "", 404)
	request(t, r, "POST", "/api/v1/stages/99999999/delete", "", 404)
}

func TestDealCompanyPresencePostgres(t *testing.T) {
	db := testdb.Open(t)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	handler.New(usecase.New(storage.NewWithDB(db, 3*time.Second))).Register(r)
	cases := []struct {
		name, extra string
		want        int64
	}{
		{"omitted", "", 1},
		{"explicit null", `,"company_id":null`, 0},
		{"explicit id", `,"company_id":2`, 2},
	}
	assertCompany := func(t *testing.T, item entities.Deal, want int64) {
		t.Helper()
		if want == 0 {
			if item.CompanyID != nil {
				t.Fatalf("want null company, got %d", *item.CompanyID)
			}
		} else if item.CompanyID == nil || *item.CompanyID != want {
			t.Fatalf("want company %d, got %+v", want, item.CompanyID)
		}
	}
	for _, tc := range cases {
		t.Run("create/"+tc.name, func(t *testing.T) {
			body := `{"title":"Company presence","contact_id":1` + tc.extra + `}`
			item := decodePipeline[entities.Deal](t, request(t, r, "POST", "/api/v1/deals", body, 201).Body.Bytes())
			assertCompany(t, item, tc.want)
			persisted := decodePipeline[entities.Deal](t, request(t, r, "GET", fmt.Sprintf("/api/v1/deals/%d", item.ID), "", 200).Body.Bytes())
			assertCompany(t, persisted, tc.want)
		})
	}
	item := decodePipeline[entities.Deal](t, request(t, r, "POST", "/api/v1/deals", `{"title":"For update","contact_id":1}`, 201).Body.Bytes())
	path := fmt.Sprintf("/api/v1/deals/%d", item.ID)
	for _, tc := range cases {
		t.Run("update/"+tc.name, func(t *testing.T) {
			body := `{"title":"Updated","contact_id":1` + tc.extra + `}`
			updated := decodePipeline[entities.Deal](t, request(t, r, "POST", path+"/update", body, 200).Body.Bytes())
			assertCompany(t, updated, tc.want)
			persisted := decodePipeline[entities.Deal](t, request(t, r, "GET", path, "", 200).Body.Bytes())
			assertCompany(t, persisted, tc.want)
		})
	}
	// Omission must restore inheritance even after an explicit null in the previous update.
	request(t, r, "POST", path+"/update", `{"title":"Clear","contact_id":1,"company_id":null}`, 200)
	restored := decodePipeline[entities.Deal](t, request(t, r, "POST", path+"/update", `{"title":"Inherit","contact_id":1}`, 200).Body.Bytes())
	assertCompany(t, restored, 1)
}

func TestStagePositionOverflowPostgres(t *testing.T) {
	db := testdb.Open(t)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	handler.New(usecase.New(storage.NewWithDB(db, 3*time.Second))).Register(r)
	high := decodePipeline[entities.Stage](t, request(t, r, "POST", "/api/v1/stages", `{"name":"Max position","position":2147483647}`, 201).Body.Bytes())
	for _, body := range []string{`{"name":"Append"}`, `{"name":"Shift","position":1}`} {
		response := request(t, r, "POST", "/api/v1/stages", body, 400)
		if !strings.Contains(response.Body.String(), `"code":"validation_error"`) || !strings.Contains(response.Body.String(), `"field":"position"`) {
			t.Fatal(response.Body.String())
		}
		unchanged := decodePipeline[entities.Stage](t, request(t, r, "GET", fmt.Sprintf("/api/v1/stages/%d", high.ID), "", 200).Body.Bytes())
		if unchanged.Position != 2147483647 {
			t.Fatal("overflow mutated existing stage")
		}
		first := decodePipeline[entities.Stage](t, request(t, r, "GET", "/api/v1/stages/1", "", 200).Body.Bytes())
		if first.Position != 1 {
			t.Fatal("failed insertion was not atomic")
		}
	}
	// An update first vacates the old slot; its valid final position must be accepted.
	moved := decodePipeline[entities.Stage](t, request(t, r, "POST", "/api/v1/stages/1/update", `{"name":"Moved to max","position":2147483647}`, 200).Body.Bytes())
	if moved.Position != 2147483647 {
		t.Fatal("valid boundary update rejected")
	}
	request(t, r, "POST", "/api/v1/stages/1/update", `{"name":"Invalid","position":2147483648}`, 400)
	unchanged := decodePipeline[entities.Stage](t, request(t, r, "GET", "/api/v1/stages/1", "", 200).Body.Bytes())
	if unchanged.Name != "Moved to max" || unchanged.Position != 2147483647 {
		t.Fatal("invalid update changed stage")
	}
}
