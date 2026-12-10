// Package logger builds the server's logger: JSON lines, with secrets removed (3.7 Secrets and logs, 3.8 Logs).
package logger

import (
	"io"
	"log/slog"
	"strings"
)

// secretWords name the attributes never logged, whatever their value: a second line of defence (3.7).
var secretWords = []string{"token", "password", "secret", "key", "authorization", "cookie"}

// New returns a JSON logger writing to w from level up, which drops every attribute whose name holds a secret word.
func New(w io.Writer, level slog.Leveler) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level, ReplaceAttr: redact}))
}

func redact(_ []string, a slog.Attr) slog.Attr {
	name := strings.ToLower(a.Key)
	for _, w := range secretWords {
		if strings.Contains(name, w) {
			return slog.Attr{} // slog drops an empty attribute
		}
	}
	return a
}
