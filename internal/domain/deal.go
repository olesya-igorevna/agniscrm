package domain

import "time"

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
	Title       string `json:"title"`
	Amount      int64  `json:"amount"`
	ContactID   int64  `json:"contact_id"`
	CompanyID   *int64 `json:"company_id"`
	StageID     *int64 `json:"stage_id"`
	OwnerID     *int64 `json:"owner_id"`
	Description string `json:"description"`
}

type DealMoveInput struct {
	StageID int64 `json:"stage_id"`
}
