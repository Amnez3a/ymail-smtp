package inbound

import (
	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
)

func (s *Session) AuthMechanism() []string {
	return []string{sasl.Plain}
}

func (s *Session) Auth(mech string) (sasl.Server, error) {
	return sasl.NewPlainServer(func(identity, username, password string) error {
		if username != "test" || password != "test123" {
			return smtp.ErrAuthFailed
		}
		s.authenticated = true
		return nil
	}), nil
}
