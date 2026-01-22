package account

import "github.com/google/uuid"

type Account struct {
	ID            uint
	UUID          uuid.UUID
	Username      string
	Email         string
	Role          Role
	IsVerifyEmail bool
}
