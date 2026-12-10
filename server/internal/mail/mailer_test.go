package mail

import (
	"bufio"
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	"github.com/lyzer-px/AREA/server/config"
)

type data struct{ Username, Link, SignInLink, ResetLink string }

func TestRender(t *testing.T) {
	d := data{Username: "jm<b>k", Link: "http://web.test/confirm?token=abc-_1", SignInLink: "http://web.test/sign-in", ResetLink: "http://web.test/forgot-password"}
	tests := []struct {
		name, template, lang string
		wantSubject          string
		wantInBody           []string
		wantErr              bool
	}{
		{name: "confirm", template: "confirm_email", lang: "en", wantSubject: "Confirm your AREA account", wantInBody: []string{"Hello jm&lt;b&gt;k,", d.Link, "24 hours"}},
		{name: "exists", template: "account_exists", lang: "en", wantSubject: "You already have an AREA account", wantInBody: []string{d.SignInLink, d.ResetLink}},
		{name: "no French yet: English", template: "confirm_email", lang: "fr", wantSubject: "Confirm your AREA account", wantInBody: []string{d.Link}},
		{name: "unknown template", template: "nope", lang: "en", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			subject, body, err := Render(tc.template, tc.lang, d)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
			if subject != tc.wantSubject {
				t.Errorf("subject = %q, want %q", subject, tc.wantSubject)
			}
			for _, s := range tc.wantInBody {
				if !strings.Contains(body, s) {
					t.Errorf("body %q lacks %q", body, s)
				}
			}
		})
	}
}

// smtpServer is a minimal SMTP server that accepts one email and passes on what it received.
func smtpServer(t *testing.T) (port int, received <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	out := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		r, w := bufio.NewReader(conn), conn
		reply := func(s string) { _, _ = w.Write([]byte(s + "\r\n")) }
		var got strings.Builder
		reply("220 test")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			got.WriteString(line)
			switch cmd := strings.ToUpper(strings.Fields(line + " x")[0]); cmd {
			case "EHLO", "HELO", "MAIL", "RCPT":
				reply("250 ok")
			case "DATA":
				reply("354 go on")
				for {
					l, err := r.ReadString('\n')
					if err != nil || l == ".\r\n" {
						break
					}
					got.WriteString(l)
				}
				reply("250 queued")
			case "QUIT":
				reply("221 bye")
				out <- got.String()
				return
			default:
				reply("502 unknown")
			}
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port, out
}

func TestSMTPSend(t *testing.T) {
	port, received := smtpServer(t)
	m := NewSMTP(&config.Config{SMTPHost: "127.0.0.1", SMTPPort: port, SMTPFrom: "AREA <no-reply@area.local>"})
	err := m.Send(context.Background(), "jm@example.com", "confirm_email", "en", data{Username: "jmk", Link: "http://web.test/confirm?token=t0k"})
	if err != nil {
		t.Fatal(err)
	}
	got := <-received
	for _, want := range []string{
		"MAIL FROM:<no-reply@area.local>", "RCPT TO:<jm@example.com>",
		`From: "AREA" <no-reply@area.local>`, "To: jm@example.com", "Subject: Confirm your AREA account",
		"Content-Type: text/plain; charset=utf-8", "Hello jmk,\r\n", "http://web.test/confirm?token=t0k",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the server received\n%s\nwithout %q", got, want)
		}
	}
}

func TestSMTPSendUnreachable(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close() // nothing listens there now
	m := NewSMTP(&config.Config{SMTPHost: "127.0.0.1", SMTPPort: port, SMTPFrom: "no-reply@area.local"})
	if err := m.Send(context.Background(), "jm@example.com", "confirm_email", "en", data{}); err == nil {
		t.Fatal("Send to a closed port: want an error")
	}
}

func TestFake(t *testing.T) {
	f := &Fake{}
	if err := f.Send(context.Background(), "a@example.com", "confirm_email", "en", data{}); err != nil {
		t.Fatal(err)
	}
	if err := f.Send(context.Background(), "a@example.com", "nope", "en", data{}); err == nil {
		t.Error("unknown template: want an error")
	}
	f.Err = errors.New("down")
	if err := f.Send(context.Background(), "b@example.com", "confirm_email", "en", data{}); err == nil {
		t.Error("Err set: want an error")
	}
	if got := f.Messages(); len(got) != 1 || got[0].To != "a@example.com" || got[0].Template != "confirm_email" {
		t.Errorf("Messages() = %+v, want the first email only", got)
	}
}
