// Package fitness persists selected activity loads and daily cycling fitness through Ent.
package fitness

import "github.com/ericbutera/move/internal/storage/ent"

type Repository struct{ client *ent.Client }

func New(client *ent.Client) *Repository { return &Repository{client: client} }
