package db

import (
	"errors"
	"strings"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// EsUnico dice si err es una violación de UNIQUE o de clave primaria, según el código de SQLite. Con en, además tiene
// que ser la de esa columna («tabla.columna») o ese índice: SQLite solo los da en el mensaje.
func EsUnico(err error, en ...string) bool {
	if !conCodigo(err, sqlite3.SQLITE_CONSTRAINT_UNIQUE, sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY) {
		return false
	}
	for _, t := range en {
		if !strings.Contains(err.Error(), t) {
			return false
		}
	}
	return true
}

// EsRegla dice si err es un RAISE de un trigger (el código) con ese mensaje, que es nuestro y está en la migración.
func EsRegla(err error, mensaje string) bool {
	return conCodigo(err, sqlite3.SQLITE_CONSTRAINT_TRIGGER) && strings.Contains(err.Error(), mensaje)
}

func conCodigo(err error, codigos ...int) bool {
	e, ok := errors.AsType[*sqlite.Error](err)
	if !ok {
		return false
	}
	for _, c := range codigos {
		if e.Code() == c {
			return true
		}
	}
	return false
}
