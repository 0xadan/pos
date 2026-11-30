package cifrado

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// Formato del texto cifrado (plan T-PC1-04, "Formatos").
const (
	prefijoV1     = "v1:"
	usoSecretosV1 = "secretos/aes-256-gcm/v1"
	aadV1         = "pos-secreto/v1\x00"
	maxPlano      = 1 << 20 // 1 MiB
	maxProposito  = 128
	tamNonce      = 12
	tamTag        = 16
)

// errPlanoGrande: el texto plano supera 1 MiB.
var errPlanoGrande = errors.New("el secreto supera 1 MiB")

// base64V1 es base64 URL sin relleno y estricto (una sola forma por texto).
var base64V1 = base64.RawURLEncoding.Strict()

// Cifrador cifra y descifra secretos con AES-256-GCM (formato "v1:").
type Cifrador struct{ aead cipher.AEAD }

// NuevoCifrador arma el cifrador con la subclave "secretos/aes-256-gcm/v1".
func NuevoCifrador(c *ClaveDatos) (*Cifrador, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: clave nula", ErrClaveInvalida)
	}
	sub := c.Subclave(usoSecretosV1)
	defer clear(sub[:])
	bloque, err := aes.NewCipher(sub[:])
	if err != nil {
		return nil, fmt.Errorf("armar AES: %w", err)
	}
	// Nonce aleatorio nuevo en cada Seal; la salida es nonce ‖ cifrado ‖ tag.
	aead, err := cipher.NewGCMWithRandomNonce(bloque)
	if err != nil {
		return nil, fmt.Errorf("armar GCM: %w", err)
	}
	return &Cifrador{aead: aead}, nil
}

// Cifrar devuelve "v1:" + base64url(nonce ‖ cifrado ‖ tag), con AAD por propósito.
func (x *Cifrador) Cifrar(plano []byte, proposito string) (string, error) {
	if !propositoValido(proposito) {
		return "", ErrProposito
	}
	if len(plano) > maxPlano {
		return "", errPlanoGrande
	}
	sellado := x.aead.Seal(nil, nil, plano, aad(proposito))
	return prefijoV1 + base64V1.EncodeToString(sellado), nil
}

// Descifrar invierte Cifrar con el mismo propósito. Prefijo o base64
// desconocidos dan ErrFormatoCifrado; cualquier falla de autenticación (texto
// alterado o truncado, otra clave, otro propósito) da ErrSecretoDanado.
func (x *Cifrador) Descifrar(cifrado, proposito string) ([]byte, error) {
	if !propositoValido(proposito) {
		return nil, ErrProposito
	}
	cuerpo, ok := strings.CutPrefix(cifrado, prefijoV1)
	if !ok {
		return nil, ErrFormatoCifrado
	}
	crudo, err := base64V1.DecodeString(cuerpo)
	if err != nil {
		return nil, ErrFormatoCifrado
	}
	if len(crudo) < tamNonce+tamTag {
		return nil, ErrSecretoDanado
	}
	plano, err := x.aead.Open(nil, nil, crudo, aad(proposito))
	if err != nil {
		return nil, ErrSecretoDanado
	}
	return plano, nil
}

// aad arma los datos asociados del propósito.
func aad(proposito string) []byte { return []byte(aadV1 + proposito) }

// propositoValido: ASCII imprimible (0x20 a 0x7e), de 1 a 128 bytes.
func propositoValido(p string) bool {
	if len(p) == 0 || len(p) > maxProposito {
		return false
	}
	for i := 0; i < len(p); i++ {
		if p[i] < 0x20 || p[i] > 0x7e {
			return false
		}
	}
	return true
}
