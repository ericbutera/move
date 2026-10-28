// Package fixtures supplies deterministic synthetic domain data for tests.
package fixtures

import (
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

const DefaultSeed = 42

type (
	Factory    struct{ faker *gofakeit.Faker }
	UserOption func(*ent.User)
)

func New(seed uint64) *Factory { return &Factory{faker: gofakeit.New(seed)} }

func (factory *Factory) User(options ...UserOption) *ent.User {
	timestamp := time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)

	user := &ent.User{
		Pid:         uuid.MustParse(factory.faker.UUID()),
		OidcIssuer:  "https://identity.example.test/",
		OidcSubject: factory.faker.UUID(),
		Email:       factory.faker.UUID() + "@example.test",
		Name:        factory.faker.Name(), CreatedAt: timestamp, UpdatedAt: timestamp,
	}
	for _, option := range options {
		option(user)
	}

	return user
}

func WithUserName(name string) UserOption   { return func(user *ent.User) { user.Name = name } }
func WithUserEmail(email string) UserOption { return func(user *ent.User) { user.Email = email } }

func WithUserDisabled() UserOption { return func(user *ent.User) { user.Disabled = true } }
