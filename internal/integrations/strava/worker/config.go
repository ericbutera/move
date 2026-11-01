// Package worker runs the activity import worker and authenticated Strava activity delivery server.
package worker

import (
	"errors"

	"github.com/caarlos0/env/v11"
	"github.com/ericbutera/move/internal/core/config"
	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/samber/lo"
)

var errConfiguration = errors.New("strava imports require activity delivery and UPLOAD_DIRECTORY")

type Config struct {
	config.Config

	Activities integration.ActivityConfig
	Files      integration.ClientConfig `envPrefix:"STRAVA_FILES_"`
}

func Load() Config {
	settings := lo.Must(env.ParseAs[Config]())
	lo.Must0(settings.Validate())

	return settings
}

func (settings Config) Validate() error {
	if err := settings.Config.Validate(); err != nil {
		return err
	}

	if !settings.Activities.Enabled || settings.UploadDirectory == "" {
		return errConfiguration
	}

	if err := settings.Activities.Validate(); err != nil {
		return err
	}

	return settings.Files.Validate()
}
