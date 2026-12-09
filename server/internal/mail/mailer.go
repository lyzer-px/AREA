// Package mail sends the account emails, from templates (3.4 Mailer). Mailpit catches them in development.
package mail

import (
	"context"
	"crypto/tls"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"mime"
	"net"
	netmail "net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lyzer-px/AREA/server/config"
)

// Mailer sends an email from a template, in a language.
type Mailer interface {
	Send(ctx context.Context, to, template, lang string, data any) error
}

// templateFS holds templates/<lang>/<name>.tmpl. Each file defines a "subject" and a "body".
// shortcut: English only (decided on 2026-12-09, against RG8): add templates/fr/ to send French emails.
//
//go:embed templates
var templateFS embed.FS

// templates are parsed once, by "<lang>/<name>". html/template escapes the values, such as a username (3.7 Input).
var templates = func() map[string]*template.Template {
	paths, err := fs.Glob(templateFS, "templates/*/*.tmpl")
	if err != nil {
		panic(err)
	}
	m := make(map[string]*template.Template, len(paths))
	for _, p := range paths {
		m[strings.TrimSuffix(strings.TrimPrefix(p, "templates/"), ".tmpl")] = template.Must(template.ParseFS(templateFS, p))
	}
	return m
}()

// Render returns the subject and the body of the template name in lang, or in English when lang has none.
func Render(name, lang string, data any) (subject, body string, err error) {
	t, ok := templates[lang+"/"+name]
	if !ok {
		t, ok = templates["en/"+name]
	}
	if !ok {
		return "", "", fmt.Errorf("mail: no template %q", name)
	}
	var s, b strings.Builder
	if err := t.ExecuteTemplate(&s, "subject", data); err != nil {
		return "", "", err
	}
	if err := t.ExecuteTemplate(&b, "body", data); err != nil {
		return "", "", err
	}
	return strings.TrimSpace(s.String()), b.String(), nil
}

// sendTimeout bounds one email, so a mail server that hangs cannot hold the request (3.7 Limits).
const sendTimeout = 10 * time.Second

// SMTP sends through the server of SMTP_HOST and SMTP_PORT (3.8).
type SMTP struct {
	host, addr         string
	username, password string
	from               *netmail.Address
}

// NewSMTP returns the mailer of the configuration. config.Load has checked SMTP_FROM.
func NewSMTP(c *config.Config) *SMTP {
	from, _ := netmail.ParseAddress(c.SMTPFrom)
	return &SMTP{
		host:     c.SMTPHost,
		addr:     net.JoinHostPort(c.SMTPHost, strconv.Itoa(c.SMTPPort)),
		username: c.SMTPUsername,
		password: c.SMTPPassword,
		from:     from,
	}
}

// Send renders the template and hands the email to the SMTP server: STARTTLS when offered,
// and a login only when SMTP_USERNAME is set (Mailpit needs none).
func (s *SMTP) Send(ctx context.Context, to, name, lang string, data any) error {
	subject, body, err := Render(name, lang, data)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.addr)
	if err != nil {
		return err
	}
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	c, err := smtp.NewClient(conn, s.host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() { _ = c.Close() }()

	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if s.username != "" {
		if err := c.Auth(smtp.PlainAuth("", s.username, s.password, s.host)); err != nil {
			return err
		}
	}
	if err := c.Mail(s.from.Address); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(message(s.from, to, subject, body)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// message is the email as sent: headers, then the plain text body in UTF-8, with CRLF line ends.
func message(from *netmail.Address, to, subject, body string) []byte {
	var b strings.Builder
	b.WriteString("From: " + from.String() + "\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n")
	b.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(strings.ReplaceAll(body, "\n", "\r\n"))
	return []byte(b.String())
}

// Message is an email the Fake received.
type Message struct {
	To, Template, Lang string
	Data               any
}

// Fake records the emails instead of sending them, for tests. It renders each one, so a template that does not
// fit its data fails the test. Set Err to make Send fail.
type Fake struct {
	mu   sync.Mutex
	Err  error
	sent []Message
}

// Send records the email, or returns f.Err.
func (f *Fake) Send(_ context.Context, to, name, lang string, data any) error {
	if _, _, err := Render(name, lang, data); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.sent = append(f.sent, Message{To: to, Template: name, Lang: lang, Data: data})
	return nil
}

// Messages returns the emails recorded so far.
func (f *Fake) Messages() []Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Message(nil), f.sent...)
}
