package model

import "github.com/google/uuid"

type UserDB struct {
	ID    int       `json:"id"`
	UUID  uuid.UUID `json:"uuid"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
}
