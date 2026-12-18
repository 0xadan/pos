package dominio

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
)

// VersionConModelo es la versión de un cartel armado con un modelo subido por el Dueño (T-DIS-14, RF-16, ADR 0078):
// sha256 (16 hex) de la versión de las partes de la oferta y del id del modelo. Cambia si cambia la oferta o el
// modelo; el SVG de un modelo no se edita (se sube otro), así que el id alcanza.
func VersionConModelo(version string, modeloID int64) string {
	s := sha256.Sum256([]byte(version + "\x1fmodelo_cartel=" + strconv.FormatInt(modeloID, 10)))
	return hex.EncodeToString(s[:])[:16]
}
