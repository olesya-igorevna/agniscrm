package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"agnis-crm/internal/entities"

	"github.com/gin-gonic/gin"
)

func companyInput(c *gin.Context) (entities.CompanyInput, bool) {
	var in entities.CompanyInput
	invalid := func() (entities.CompanyInput, bool) {
		writeError(c, 400, "invalid_json", "ожидается один JSON-объект с корректными типами полей")
		return in, false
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
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return invalid()
	}
	// Decode editable fields individually, ignoring server-owned fields entirely.
	for key, dst := range map[string]*string{"name": &in.Name, "website": &in.Website, "phone": &in.Phone, "comment": &in.Comment} {
		if value, ok := fields[key]; ok {
			if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
				return invalid()
			}
			if err := json.Unmarshal(value, dst); err != nil {
				return invalid()
			}
		}
	}
	return in, true
}

// Use the shared JSON writer; keep company wording separate from contact errors.
func companyError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, entities.ErrNotFound):
		writeError(c, 404, "not_found", "компания не найдена")
	case errors.Is(err, entities.ErrConflict):
		writeError(c, 409, "conflict", "компания используется контактами или сделками")
	default:
		domainError(c, err)
	}
}
func (h *Handler) ListCompanies(c *gin.Context) {
	items, err := h.uc.Companies.List(c.Request.Context())
	if err != nil {
		companyError(c, err)
		return
	}
	c.JSON(200, gin.H{"items": items, "total": len(items)})
}
func (h *Handler) GetCompany(c *gin.Context) {
	id, ok := contactID(c)
	if !ok {
		return
	}
	company, err := h.uc.Companies.Get(c.Request.Context(), id)
	if err != nil {
		companyError(c, err)
		return
	}
	c.JSON(200, company)
}
func (h *Handler) CreateCompany(c *gin.Context) {
	in, ok := companyInput(c)
	if !ok {
		return
	}
	company, err := h.uc.Companies.Create(c.Request.Context(), in)
	if err != nil {
		companyError(c, err)
		return
	}
	c.JSON(201, company)
}
func (h *Handler) UpdateCompany(c *gin.Context) {
	id, ok := contactID(c)
	if !ok {
		return
	}
	in, ok := companyInput(c)
	if !ok {
		return
	}
	company, err := h.uc.Companies.Update(c.Request.Context(), id, in)
	if err != nil {
		companyError(c, err)
		return
	}
	c.JSON(200, company)
}
func (h *Handler) DeleteCompany(c *gin.Context) {
	id, ok := contactID(c)
	if !ok {
		return
	}
	if err := h.uc.Companies.Delete(c.Request.Context(), id); err != nil {
		companyError(c, err)
		return
	}
	c.JSON(200, gin.H{"id": id, "deleted": true})
}
