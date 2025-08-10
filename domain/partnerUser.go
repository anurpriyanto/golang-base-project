package domain

import (
	"context"
	"time"
)

type PartnerUser struct {
	ID        string    `db:"id"`
	Username  string    `db:"user_name"`
	Password  string    `db:"password"`
	Status    int       `db:"status"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
	CreatedBy string    `db:"created_by"`
	UpdatedBy string    `db:"updated_by"`
}

type PartnerUserRepository interface {
	Save(ctx context.Context, user *PartnerUser) error
	FindByUsername(ctx context.Context, username string) (*PartnerUser, error)
}
