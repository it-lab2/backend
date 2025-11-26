package config

import (
	"github.com/pkg/errors"
	"gitlab.com/distributed_lab/figure"
	"gitlab.com/distributed_lab/kit/kv"
)

const mailerConfigKey = "mailer"

type MailerConfig struct {
	ApiKey    string
	SecretKey string
	FromEmail string
	FromName  string
}

type mailerConfig struct {
	ApiKey    string `figure:"api_key,required"`
	SecretKey string `figure:"secret_key,required"`
	FromEmail string `figure:"from_email,required"`
	FromName  string `figure:"from_name,required"`
}

func (c *config) MailerConfig() *MailerConfig {
	return c.mailerConfig.Do(func() interface{} {
		config := &mailerConfig{}
		err := figure.
			Out(config).
			From(kv.MustGetStringMap(c.getter, mailerConfigKey)).
			Please()
		if err != nil {
			panic(errors.Wrap(err, "failed to figure out mailer config"))
		}

		return &MailerConfig{
			ApiKey:    config.ApiKey,
			SecretKey: config.SecretKey,
			FromEmail: config.FromEmail,
			FromName:  config.FromName,
		}
	}).(*MailerConfig)
}
