package smtp

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/wneessen/go-mail"
)

func newAdapter() *Adapter {
	host := strings.TrimSpace(os.Getenv("SMTP_HOST"))
	if host == "" {
		return &Adapter{err: ErrUnconfigured}
	}
	portStr := strings.TrimSpace(os.Getenv("SMTP_PORT"))
	if portStr == "" {
		portStr = "587"
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return &Adapter{err: fmt.Errorf("smtp: invalid SMTP_PORT: %w", err)}
	}
	tls := mail.TLSOpportunistic
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SMTP_TLS_MODE"))) {
	case "none":
		tls = mail.NoTLS
	case "mandatory":
		tls = mail.TLSMandatory
	}
	return &Adapter{
		host: host, port: port, tlsMode: tls,
		username: os.Getenv("SMTP_USERNAME"), password: os.Getenv("SMTP_PASSWORD"),
		fromDefault: os.Getenv("SMTP_FROM_DEFAULT"),
	}
}

func (a *Adapter) buildMessage(em EmailMessage) (*mail.Msg, error) {
	from := em.From
	if from == "" {
		from = a.fromDefault
	}
	if from == "" {
		return nil, errors.New("smtp: empty From and no SMTP_FROM_DEFAULT")
	}
	if len(em.To) == 0 {
		return nil, errors.New("smtp: empty To")
	}
	msg := mail.NewMsg()
	if err := msg.From(from); err != nil {
		return nil, fmt.Errorf("smtp: From: %w", err)
	}
	if err := msg.To(em.To...); err != nil {
		return nil, fmt.Errorf("smtp: To: %w", err)
	}
	msg.Subject(em.Subject)
	switch {
	case em.TextBody != "" && em.HTMLBody != "":
		msg.SetBodyString(mail.TypeTextPlain, em.TextBody)
		msg.AddAlternativeString(mail.TypeTextHTML, em.HTMLBody)
	case em.HTMLBody != "":
		msg.SetBodyString(mail.TypeTextHTML, em.HTMLBody)
	default:
		msg.SetBodyString(mail.TypeTextPlain, em.TextBody)
	}
	for k, v := range em.Headers {
		msg.SetGenHeader(mail.Header(k), v)
	}
	return msg, nil
}

func (a *Adapter) newClient() (*mail.Client, error) {
	opts := []mail.Option{mail.WithPort(a.port), mail.WithTLSPolicy(a.tlsMode)}
	if a.username != "" {
		opts = append(opts, mail.WithSMTPAuth(mail.SMTPAuthPlain),
			mail.WithUsername(a.username), mail.WithPassword(a.password))
	}
	return mail.NewClient(a.host, opts...)
}
