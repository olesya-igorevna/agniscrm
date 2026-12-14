package usecase

import (
	"context"

	"agnis-crm/internal/storage"
)

type Usecase struct {
	Companies *Companies
	storage   *storage.Storage
	Contacts  *Contacts
	Stages    *Stages
	Deals     *Deals
}

func New(st *storage.Storage) *Usecase {
	return &Usecase{storage: st, Contacts: NewContacts(st), Companies: NewCompanies(st), Stages: NewStages(st), Deals: NewDeals(st)}
}

// Health проверяет, что все нижележащие слои живы.
func (u *Usecase) Health(ctx context.Context) error {
	return u.storage.Ping(ctx)
}
