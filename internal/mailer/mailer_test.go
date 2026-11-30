package mailer

import (
	"strings"
	"testing"
)

func TestBuildMessage(t *testing.T) {
	msg := buildMessage("Boond <no-reply@example.com>", "user@example.com", "Hello\r\nBcc: x", "line1\nline2")
	for _, want := range []string{
		"From: Boond <no-reply@example.com>\r\n",
		"To: user@example.com\r\n",
		"Subject: Hello  Bcc: x\r\n",
		"Content-Type: text/plain; charset=UTF-8\r\n",
		"line1\r\nline2",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("message missing %q:\n%s", want, msg)
		}
	}
	if strings.Contains(msg, "\r\nBcc:") {
		t.Fatal("header injection was not sanitized")
	}
}

func TestParseAddress(t *testing.T) {
	if got := parseAddress("Boond <no-reply@example.com>"); got != "no-reply@example.com" {
		t.Fatalf("got %q", got)
	}
}
