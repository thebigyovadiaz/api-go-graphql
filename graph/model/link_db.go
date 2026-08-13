package model

import "github.com/google/uuid"

type LinkDB struct {
	ID      int       `json:"id"`
	UUID    uuid.UUID `json:"uuid"`
	Title   string    `json:"title"`
	Address string    `json:"address"`
	User    int       `json:"user"`
}
