package strava

import "github.com/brianvoe/gofakeit/v7"

const (
	DefaultSeed = 42
	AppID       = "synthetic-app"
)

type Factory struct{ faker *gofakeit.Faker }

func New(seed uint64) *Factory { return &Factory{faker: gofakeit.New(seed)} }
