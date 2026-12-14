package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"agnis-crm/internal/entities"

	"github.com/gin-gonic/gin"
)

// Decode a single object, checking null/type only for editable fields.
// Server-owned and unknown fields are ignored per the API contract.
func pipelineInput(c *gin.Context, dst any, fields []string, nullable string) bool {
	invalid := func() bool {
		writeError(c, 400, "invalid_json", "ожидается один JSON-объект с корректными типами полей")
		return false
	}
	decoder := json.NewDecoder(c.Request.Body)
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		return invalid()
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return invalid()
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil || object == nil {
		return invalid()
	}
	clean := make(map[string]json.RawMessage)
	for _, field := range fields {
		if value, ok := object[field]; ok {
			if field != nullable && bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
				return invalid()
			}
			clean[field] = value
		}
	}
	body, err := json.Marshal(clean)
	if err != nil {
		return invalid()
	}
	if err = json.Unmarshal(body, dst); err != nil {
		return invalid()
	}
	return true
}
func pipelineDomainError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, entities.ErrNotFound):
		writeError(c, 404, "not_found", "запись не найдена")
	case errors.Is(err, entities.ErrConflict):
		writeError(c, 409, "conflict", "конфликт данных: запись используется или нарушена уникальность")
	default:
		domainError(c, err)
	}
}
func (h *Handler) ListStages(c *gin.Context) {
	items, err := h.uc.Stages.List(c.Request.Context())
	if err != nil {
		pipelineDomainError(c, err)
		return
	}
	c.JSON(200, gin.H{"items": items, "total": len(items)})
}
func (h *Handler) GetStage(c *gin.Context) {
	id, ok := contactID(c)
	if !ok {
		return
	}
	item, err := h.uc.Stages.Get(c.Request.Context(), id)
	if err != nil {
		pipelineDomainError(c, err)
		return
	}
	c.JSON(200, item)
}
func (h *Handler) CreateStage(c *gin.Context) {
	var in entities.StageInput
	if !pipelineInput(c, &in, []string{"name", "position", "outcome"}, "") {
		return
	}
	item, err := h.uc.Stages.Create(c.Request.Context(), in)
	if err != nil {
		pipelineDomainError(c, err)
		return
	}
	c.JSON(201, item)
}
func (h *Handler) UpdateStage(c *gin.Context) {
	id, ok := contactID(c)
	if !ok {
		return
	}
	var in entities.StageInput
	if !pipelineInput(c, &in, []string{"name", "position", "outcome"}, "") {
		return
	}
	item, err := h.uc.Stages.Update(c.Request.Context(), id, in)
	if err != nil {
		pipelineDomainError(c, err)
		return
	}
	c.JSON(200, item)
}
func (h *Handler) DeleteStage(c *gin.Context) {
	id, ok := contactID(c)
	if !ok {
		return
	}
	if err := h.uc.Stages.Delete(c.Request.Context(), id); err != nil {
		pipelineDomainError(c, err)
		return
	}
	c.JSON(200, gin.H{"id": id, "deleted": true})
}
func (h *Handler) ListDeals(c *gin.Context) {
	items, err := h.uc.Deals.List(c.Request.Context())
	if err != nil {
		pipelineDomainError(c, err)
		return
	}
	c.JSON(200, gin.H{"items": items, "total": len(items)})
}
func (h *Handler) GetDeal(c *gin.Context) {
	id, ok := contactID(c)
	if !ok {
		return
	}
	item, err := h.uc.Deals.Get(c.Request.Context(), id)
	if err != nil {
		pipelineDomainError(c, err)
		return
	}
	c.JSON(200, item)
}
func (h *Handler) CreateDeal(c *gin.Context) {
	var in entities.DealInput
	if !pipelineInput(c, &in, []string{"title", "amount", "contact_id", "company_id", "stage_id", "owner_id", "description"}, "company_id") {
		return
	}
	item, err := h.uc.Deals.Create(c.Request.Context(), in)
	if err != nil {
		pipelineDomainError(c, err)
		return
	}
	c.JSON(201, item)
}
func (h *Handler) UpdateDeal(c *gin.Context) {
	id, ok := contactID(c)
	if !ok {
		return
	}
	var in entities.DealInput
	if !pipelineInput(c, &in, []string{"title", "amount", "contact_id", "company_id", "stage_id", "owner_id", "description"}, "company_id") {
		return
	}
	item, err := h.uc.Deals.Update(c.Request.Context(), id, in)
	if err != nil {
		pipelineDomainError(c, err)
		return
	}
	c.JSON(200, item)
}
func (h *Handler) DeleteDeal(c *gin.Context) {
	id, ok := contactID(c)
	if !ok {
		return
	}
	if err := h.uc.Deals.Delete(c.Request.Context(), id); err != nil {
		pipelineDomainError(c, err)
		return
	}
	c.JSON(200, gin.H{"id": id, "deleted": true})
}
func (h *Handler) MoveDeal(c *gin.Context) {
	id, ok := contactID(c)
	if !ok {
		return
	}
	var in entities.DealMoveInput
	if !pipelineInput(c, &in, []string{"stage_id"}, "") {
		return
	}
	item, err := h.uc.Deals.Move(c.Request.Context(), id, in)
	if err != nil {
		pipelineDomainError(c, err)
		return
	}
	c.JSON(200, item)
}
