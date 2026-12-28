package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// msjNoArranca empieza todo registro de un arranque que se corta.
const msjNoArranca = "no arranca"

// archivoNoArranca es donde queda el motivo para que la caja lo muestre (scripts/mint/iniciar-caja.sh, ADR 0027): la
// carpeta RuntimeDirectory de pos.service. Sin systemd no hay carpeta y no se escribe ("").
func archivoNoArranca(getenv func(string) string) string {
	dir := getenv("RUNTIME_DIRECTORY")
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "no-arranca")
}

// anotadorNoArranca copia a un archivo el motivo de cada «no arranca» que pasa por el registro: solo el motivo, nunca
// el detalle técnico.
type anotadorNoArranca struct {
	slog.Handler
	archivo string
}

// Handle implementa slog.Handler.
func (a anotadorNoArranca) Handle(ctx context.Context, r slog.Record) error {
	if resto, ok := strings.CutPrefix(r.Message, msjNoArranca); ok && a.archivo != "" {
		motivo := strings.TrimLeft(resto, ": ")
		r.Attrs(func(at slog.Attr) bool {
			if at.Key == "motivo" {
				motivo = at.Value.String()
			}
			return true
		})
		// Si no se puede escribir, la caja avisa igual, sin el motivo; el registro lo tiene.
		if os.WriteFile(a.archivo, []byte(enMayuscula(motivo)+"\n"), 0o644) == nil {
			_ = os.Chmod(a.archivo, 0o644) // aunque la umask sea más cerrada
		}
	}
	return a.Handler.Handle(ctx, r)
}

// WithAttrs implementa slog.Handler.
func (a anotadorNoArranca) WithAttrs(attrs []slog.Attr) slog.Handler {
	return anotadorNoArranca{a.Handler.WithAttrs(attrs), a.archivo}
}

// WithGroup implementa slog.Handler.
func (a anotadorNoArranca) WithGroup(nombre string) slog.Handler {
	return anotadorNoArranca{a.Handler.WithGroup(nombre), a.archivo}
}

// enMayuscula pone en mayúscula la primera letra.
func enMayuscula(s string) string {
	c, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(c)) + s[n:]
}
