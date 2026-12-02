// Package sesion maneja la sesión por dispositivo (RNF-04, RN-21; T-PC1-08):
// emparejar una pantalla con el PIN del Dueño, el token que la identifica
// (en la base solo su SHA-256), la cookie pos_sesion y el middleware que
// exige sesión en /api/* y /ws.
package sesion

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"

	"pos/backend/internal/shared/registro"
)

// largoToken son los bytes aleatorios del token (256 bits).
const largoToken = 32

// NuevoToken devuelve un token aleatorio de 32 bytes de crypto/rand en
// base64url sin relleno (43 caracteres), como registro.Secreto.
func NuevoToken() registro.Secreto {
	// crypto/rand.Read nunca falla (Go ≥ 1.24: si no hay entropía, aborta).
	b := make([]byte, largoToken)
	_, _ = rand.Read(b)
	return registro.Secreto(base64.RawURLEncoding.EncodeToString(b))
}

// HashToken es el SHA-256 del token en hex minúscula: lo único que se guarda
// en dispositivo.token_hash.
func HashToken(t registro.Secreto) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}
