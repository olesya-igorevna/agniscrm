package entities

import (
	"encoding/json"
	"time"
)

type Deal struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Amount      int64      `json:"amount"`
	ContactID   int64      `json:"contact_id"`
	CompanyID   *int64     `json:"company_id"`
	StageID     int64      `json:"stage_id"`
	OwnerID     int64      `json:"owner_id"`
	Description string     `json:"description"`
	ClosedAt    *time.Time `json:"closed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type DealInput struct {
	// CompanyIDProvided distinguishes omitted company_id from explicit JSON null.
	CompanyIDProvided bool   `json:"-"`
	Title             string `json:"title"`
	Amount            int64  `json:"amount"`
	ContactID         int64  `json:"contact_id"`
	CompanyID         *int64 `json:"company_id"`
	StageID           *int64 `json:"stage_id"`
	OwnerID           *int64 `json:"owner_id"`
	Description       string `json:"description"`
}

type DealMoveInput struct {
	StageID int64 `json:"stage_id"`
}

func (in *DealInput) UnmarshalJSON(data []byte) error {
	type plain DealInput
	var value plain
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	*in = DealInput(value)
	_, in.CompanyIDProvided = fields["company_id"]
	return nil
}
