package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"

	"pos/backend/internal/shared/registro"
)

// LectorPIN muestra un mensaje y lee un PIN sin eco. El real lee de la
// terminal; las pruebas usan uno falso.
type LectorPIN interface {
	LeerPIN(ctx context.Context, mensaje string) (registro.Secreto, error)
}

// errSinTerminal: la entrada no es una terminal. Así el PIN no puede llegar
// por un pipe ni por el entorno.
var errSinTerminal = errors.New("hace falta una terminal para escribir el PIN")

// lectorTerminal lee de una terminal con x/term.
type lectorTerminal struct {
	entrada *os.File
	salida  io.Writer
}

// nuevoLectorTerminal arma el lector real: lee de entrada (que tiene que ser
// una terminal) y muestra los mensajes en salida.
func nuevoLectorTerminal(entrada *os.File, salida io.Writer) LectorPIN {
	return &lectorTerminal{entrada: entrada, salida: salida}
}

// LeerPIN muestra mensaje y lee una línea sin eco. Si ctx se cancela
// (Ctrl+C, SIGTERM), restaura la terminal y devuelve ctx.Err().
func (l *lectorTerminal) LeerPIN(ctx context.Context, mensaje string) (registro.Secreto, error) {
	fd := int(l.entrada.Fd())
	if !term.IsTerminal(fd) {
		return "", errSinTerminal
	}
	estado, err := term.GetState(fd)
	if err != nil {
		return "", fmt.Errorf("leer el estado de la terminal: %w", err)
	}
	fmt.Fprint(l.salida, mensaje+" ")

	type lectura struct {
		b   []byte
		err error
	}
	fin := make(chan lectura, 1)
	go func() {
		b, err := term.ReadPassword(fd)
		fin <- lectura{b, err}
	}()

	select {
	case r := <-fin:
		fmt.Fprintln(l.salida) // sin eco, el Enter no se ve
		if r.err != nil {
			return "", fmt.Errorf("leer el PIN: %w", r.err)
		}
		pin := registro.Secreto(r.b)
		clear(r.b)
		return pin, nil
	case <-ctx.Done():
		// La lectura queda colgada, pero el proceso termina enseguida: lo
		// que importa es que la terminal vuelva a mostrar lo que se escribe.
		if err := term.Restore(fd, estado); err != nil {
			return "", errors.Join(ctx.Err(), fmt.Errorf("restaurar la terminal: %w", err))
		}
		fmt.Fprintln(l.salida)
		return "", ctx.Err()
	}
}
