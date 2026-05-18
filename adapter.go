// Package smtp is the Lazuli @plugin/smtp adapter — wire-thin wrapper
// around github.com/wneessen/go-mail for RFC-compliant MIME multipart
// email (HTML+text alternative, STARTTLS, OAuth2 SMTP).
package smtp

import (
	"context"
	"errors"

	"github.com/wneessen/go-mail"

	"lazuli.dev/runtime/lazuli"
)

const AdapterRef = "@plugin/smtp"

var ErrUnconfigured = errors.New("smtp: SMTP_HOST not set")

// EmailMessage is the in-plugin contract; hoists to
// notifications.EmailSender when the framework slot lands.
type EmailMessage struct {
	From, Subject, HTMLBody, TextBody string
	To                                []string
	Headers                           map[string]string
}

type EmailSender interface {
	SendEmail(ctx context.Context, msg EmailMessage) error
	SendEmailBatch(ctx context.Context, msgs []EmailMessage) ([]error, error)
}

type Adapter struct {
	host, username, password, fromDefault string
	port                                  int
	tlsMode                               mail.TLSPolicy
	err                                   error
}

var _ EmailSender = (*Adapter)(nil)

func init() { lazuli.RegisterAdapter(AdapterRef, newAdapter()) }

func (a *Adapter) SendEmail(ctx context.Context, em EmailMessage) error {
	if a.err != nil {
		return a.err
	}
	msg, err := a.buildMessage(em)
	if err != nil {
		return err
	}
	client, err := a.newClient()
	if err != nil {
		return err
	}
	return client.DialAndSendWithContext(ctx, msg)
}

// SendEmailBatch dials once and sends N messages on one connection.
// Per-message errors share the input length; the second return is
// non-nil only when the dial/auth itself failed.
func (a *Adapter) SendEmailBatch(ctx context.Context, ems []EmailMessage) ([]error, error) {
	if a.err != nil {
		return nil, a.err
	}
	if len(ems) == 0 {
		return nil, nil
	}
	client, err := a.newClient()
	if err != nil {
		return nil, err
	}
	if err := client.DialWithContext(ctx); err != nil {
		return nil, err
	}
	defer func() { _ = client.Close() }()
	out := make([]error, len(ems))
	for i, em := range ems {
		msg, bErr := a.buildMessage(em)
		if bErr != nil {
			out[i] = bErr
			continue
		}
		if sErr := client.Send(msg); sErr != nil {
			out[i] = sErr
		}
	}
	return out, nil
}
