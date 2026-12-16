package cifrado

import (
	"errors"

	"golang.org/x/crypto/argon2"

	"pos/backend/internal/shared/registro"
)

// ParametrosArgon2 son los parámetros de Argon2id.
type ParametrosArgon2 struct {
	MemoriaKiB, Pasadas uint32
	Hilos               uint8
}

// Parámetros por defecto (plan T-PC1-04, "Parámetros de Argon2id").
var (
	ParametrosPIN   = ParametrosArgon2{MemoriaKiB: 19456, Pasadas: 2, Hilos: 1}
	ParametrosFrase = ParametrosArgon2{MemoriaKiB: 65536, Pasadas: 3, Hilos: 1}
)

// minSal es el largo mínimo de la sal de DerivarClaveFrase.
const minSal = 16

// Topes de los parámetros (los mismos que acepta el PHC del PIN): acotan la
// memoria (RNF-02) ante parámetros leídos de un backup o de un hash.
const (
	maxMemoriaKiB = 262144
	maxPasadas    = 10
	maxHilos      = 4
)

// Errores de DerivarClaveFrase. Nunca llevan la frase.
var (
	errFraseVacia     = errors.New("la frase está vacía")
	errSalCorta       = errors.New("la sal tiene menos de 16 bytes")
	errParametrosNulo = errors.New("parámetros de Argon2id con pasadas o hilos en cero")
	errParametrosAlto = errors.New("parámetros de Argon2id por encima del tope")
)

// validar rechaza parámetros con los que argon2.IDKey entra en pánico o que pasan los topes.
func (p ParametrosArgon2) validar() error {
	switch {
	case p.Pasadas == 0 || p.Hilos == 0:
		return errParametrosNulo
	case p.MemoriaKiB > maxMemoriaKiB || p.Pasadas > maxPasadas || p.Hilos > maxHilos:
		return errParametrosAlto
	}
	return nil
}

// DerivarClaveFrase deriva 32 bytes con Argon2id desde la frase del Dueño
// (sin secret ni datos asociados). La usa T-PC1-25 para los backups.
func DerivarClaveFrase(frase registro.Secreto, sal []byte, p ParametrosArgon2) ([32]byte, error) {
	var k [32]byte
	switch {
	case frase == "":
		return k, errFraseVacia
	case len(sal) < minSal:
		return k, errSalCorta
	}
	if err := p.validar(); err != nil {
		return k, err
	}
	b := []byte(frase)
	defer clear(b)
	d := argon2.IDKey(b, sal, p.Pasadas, p.MemoriaKiB, p.Hilos, uint32(len(k)))
	copy(k[:], d)
	clear(d)
	return k, nil
}
