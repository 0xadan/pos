package db

import (
	"errors"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// errBaseVacia: pos.db quedó en 0 bytes. SQLite la tomaría por una base nueva.
var errBaseVacia = errors.New("el archivo de la base está vacío")

// EstaDanada dice si el error es de una base rota o que no es de SQLite (SQLITE_CORRUPT, SQLITE_NOTADB): no se arregla
// reintentando. Un problema de permisos, de lugar o de otra versión no cuenta.
func EstaDanada(err error) bool {
	if errors.Is(err, errBaseVacia) {
		return true
	}
	e, ok := errors.AsType[*sqlite.Error](err)
	if !ok {
		return false
	}
	primario := e.Code() & 0xff
	return primario == sqlite3.SQLITE_CORRUPT || primario == sqlite3.SQLITE_NOTADB
}
