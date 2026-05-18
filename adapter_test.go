package smtp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/wneessen/go-mail"
)

func TestAdapterSatisfiesEmailSender(t *testing.T) {
	var _ EmailSender = (*Adapter)(nil)
}

func TestAdapterUnconfiguredReturnsError(t *testing.T) {
	a := &Adapter{err: ErrUnconfigured}
	if err := a.SendEmail(context.Background(), EmailMessage{}); !errors.Is(err, ErrUnconfigured) {
		t.Errorf("SendEmail: want ErrUnconfigured, got %v", err)
	}
	if _, err := a.SendEmailBatch(context.Background(), []EmailMessage{{}}); !errors.Is(err, ErrUnconfigured) {
		t.Errorf("SendEmailBatch: want ErrUnconfigured, got %v", err)
	}
}

func TestSendEmailBatchEmptyIsNoOp(t *testing.T) {
	a := &Adapter{host: "x", port: 1, tlsMode: mail.NoTLS}
	errs, err := a.SendEmailBatch(context.Background(), nil)
	if err != nil || errs != nil {
		t.Errorf("empty batch: want (nil, nil), got (%v, %v)", errs, err)
	}
}

func TestBuildMessageRejectsEmptyFrom(t *testing.T) {
	a := &Adapter{}
	if _, err := a.buildMessage(EmailMessage{To: []string{"x@y"}}); err == nil {
		t.Error("buildMessage(empty From, no SMTP_FROM_DEFAULT): want error, got nil")
	}
}

func TestBuildMessageRejectsEmptyTo(t *testing.T) {
	a := &Adapter{fromDefault: "noreply@example.com"}
	if _, err := a.buildMessage(EmailMessage{}); err == nil {
		t.Error("buildMessage(empty To): want error, got nil")
	}
}

func TestBuildMessageFallsBackToFromDefault(t *testing.T) {
	a := &Adapter{fromDefault: "noreply@example.com"}
	msg, err := a.buildMessage(EmailMessage{To: []string{"r@example.com"}, Subject: "hi", TextBody: "body"})
	if err != nil {
		t.Fatalf("buildMessage: %v", err)
	}
	got := msg.GetFromString()
	if len(got) == 0 || !strings.Contains(got[0], "noreply@example.com") {
		t.Errorf("From header: got %v want noreply@example.com", got)
	}
}

func TestBuildMessageBodyVariants(t *testing.T) {
	a := &Adapter{fromDefault: "f@x"}
	cases := []struct{ name, html, text string }{
		{"plain only", "", "plain body"},
		{"html only", "<p>html</p>", ""},
		{"both", "<p>html</p>", "plain body"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := a.buildMessage(EmailMessage{To: []string{"t@x"}, Subject: "s", HTMLBody: c.html, TextBody: c.text}); err != nil {
				t.Errorf("buildMessage(%s): %v", c.name, err)
			}
		})
	}
}

// TestSmoke runs against a live MailHog at localhost:1025 (SMTP) and
// localhost:8025 (HTTP API). Gate on INTEGRATION=1.
//
//	docker-compose up -d
//	INTEGRATION=1 go test -run TestSmoke ./...
//	docker-compose down
func TestSmoke(t *testing.T) {
	if os.Getenv("INTEGRATION") == "" {
		t.Skip("INTEGRATION=1 not set; skipping MailHog smoke")
	}

	mailhogAPI := "http://localhost:8025"
	purgeMailhog(t, mailhogAPI)

	t.Run("HTML+text roundtrip (opportunistic)", func(t *testing.T) {
		a := newSmokeAdapter(mail.TLSOpportunistic)
		em := EmailMessage{
			From: "sender@example.com", To: []string{"recipient@example.com"},
			Subject:  fmt.Sprintf("smoke-%d", time.Now().UnixNano()),
			TextBody: "Plain text version.",
			HTMLBody: "<html><body><strong>HTML</strong> version.</body></html>",
			Headers:  map[string]string{"X-Lazuli-Plugin": "smtp"},
		}
		if err := a.SendEmail(context.Background(), em); err != nil {
			t.Fatalf("SendEmail: %v", err)
		}
		assertReceived(t, mailhogAPI, em.Subject, "HTML", "Plain text")
	})

	t.Run("Mandatory TLS fails against plaintext MailHog", func(t *testing.T) {
		a := newSmokeAdapter(mail.TLSMandatory)
		err := a.SendEmail(context.Background(), EmailMessage{
			From: "x@y", To: []string{"a@b"}, Subject: "mand", TextBody: "x",
		})
		if err == nil {
			t.Error("expected mandatory TLS to fail against MailHog (no STARTTLS); got nil")
		}
	})

	t.Run("Batch send", func(t *testing.T) {
		purgeMailhog(t, mailhogAPI)
		a := newSmokeAdapter(mail.TLSOpportunistic)
		ems := []EmailMessage{
			{From: "f@x", To: []string{"a@x"}, Subject: "batch-1", TextBody: "one"},
			{From: "f@x", To: []string{"b@x"}, Subject: "batch-2", TextBody: "two"},
		}
		perMsg, err := a.SendEmailBatch(context.Background(), ems)
		if err != nil {
			t.Fatalf("SendEmailBatch dial: %v", err)
		}
		for i, e := range perMsg {
			if e != nil {
				t.Errorf("msg %d: %v", i, e)
			}
		}
	})
}

func newSmokeAdapter(tls mail.TLSPolicy) *Adapter {
	return &Adapter{host: "localhost", port: 1025, tlsMode: tls, fromDefault: "noreply@example.com"}
}

type mailhogMsg struct {
	Content struct {
		Headers map[string][]string `json:"Headers"`
		Body    string              `json:"Body"`
	} `json:"Content"`
}

func purgeMailhog(t *testing.T, api string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodDelete, api+"/api/v1/messages", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("MailHog purge: %v (is it running on %s?)", err, api)
	}
	_ = resp.Body.Close()
}

func assertReceived(t *testing.T, api, subject string, mustContain ...string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		msgs := fetchMailhog(t, api)
		for _, m := range msgs {
			if subjects := m.Content.Headers["Subject"]; len(subjects) > 0 && subjects[0] == subject {
				for _, want := range mustContain {
					if !strings.Contains(m.Content.Body, want) {
						t.Errorf("body missing %q in message %q\nbody:\n%s", want, subject, m.Content.Body)
					}
				}
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("no MailHog message with Subject=%q after 5s", subject)
}

func fetchMailhog(t *testing.T, api string) []mailhogMsg {
	t.Helper()
	resp, err := http.Get(api + "/api/v2/messages")
	if err != nil {
		t.Fatalf("MailHog GET: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var env struct {
		Items []mailhogMsg `json:"items"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("MailHog parse: %v\nbody: %s", err, string(body))
	}
	return env.Items
}
