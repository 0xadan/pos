package cifrado

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strconv"

	"pos/backend/internal/shared/registro"
)

// PropositoClaveFrase es el AAD de la clave derivada de la frase del Dueño (ADR 0063).
const PropositoClaveFrase = "backup.clave_frase"

const versionClaveFrase = 1

// ClaveFrase es la clave que sale de la frase del Dueño (Argon2id) con su sal y sus parámetros. Alcanza para
// crear backups que se abren con esa frase; la frase no se puede sacar de acá. Nunca se muestra: todos los
// métodos de formato (por valor y por puntero) devuelven [REDACTADO].
type ClaveFrase struct {
	b   [TamClave]byte
	sal []byte
	p   ParametrosArgon2
}

// NuevaClaveFrase deriva la clave con una sal nueva y ParametrosFrase.
func NuevaClaveFrase(frase registro.Secreto) (*ClaveFrase, error) {
	sal := make([]byte, minSal)
	if _, err := rand.Read(sal); err != nil {
		return nil, fmt.Errorf("generar la sal de la frase: %w", err)
	}
	k, err := DerivarClaveFrase(frase, sal, ParametrosFrase)
	if err != nil {
		return nil, err
	}
	defer clear(k[:])
	return &ClaveFrase{b: k, sal: sal, p: ParametrosFrase}, nil
}

// CopiaPlano devuelve una copia de la clave, solo para cifrar un backup; el llamador debe usar clear().
func (c *ClaveFrase) CopiaPlano() [TamClave]byte { return c.b }

// Coincide dice si la frase es la que dio esta clave: la deriva con su misma sal y sus parámetros y compara en
// tiempo constante. Una frase vacía no coincide.
func (c *ClaveFrase) Coincide(frase registro.Secreto) (bool, error) {
	if frase == "" {
		return false, nil
	}
	k, err := DerivarClaveFrase(frase, c.sal, c.p)
	if err != nil {
		return false, err
	}
	defer clear(k[:])
	return subtle.ConstantTimeCompare(k[:], c.b[:]) == 1, nil
}

// Sal devuelve una copia de la sal (va en la cabecera del backup).
func (c *ClaveFrase) Sal() []byte { return bytes.Clone(c.sal) }

// Parametros devuelve los parámetros de Argon2id con los que se derivó.
func (c *ClaveFrase) Parametros() ParametrosArgon2 { return c.p }

// String implementa fmt.Stringer.
func (ClaveFrase) String() string { return registro.Redactado }

// GoString implementa fmt.GoStringer (%#v).
func (ClaveFrase) GoString() string { return registro.Redactado }

// Format implementa fmt.Formatter: ningún verbo muestra los bytes.
func (ClaveFrase) Format(f fmt.State, verbo rune) { ClaveDatos{}.Format(f, verbo) }

// LogValue implementa slog.LogValuer.
func (ClaveFrase) LogValue() slog.Value { return slog.StringValue(registro.Redactado) }

// MarshalJSON implementa json.Marshaler.
func (ClaveFrase) MarshalJSON() ([]byte, error) {
	return []byte(strconv.Quote(registro.Redactado)), nil
}

// claveFraseJSON es lo que se cifra y se guarda (nunca la frase).
type claveFraseJSON struct {
	V       int    `json:"v"`
	Clave   []byte `json:"clave"`
	Sal     []byte `json:"sal"`
	Memoria uint32 `json:"memoria_kib"`
	Pasadas uint32 `json:"pasadas"`
	Hilos   uint8  `json:"hilos"`
}

// CifrarClaveFrase devuelve la clave de la frase cifrada con la clave de datos, lista para guardar.
func (x *Cifrador) CifrarClaveFrase(c *ClaveFrase) (string, error) {
	k := c.CopiaPlano()
	defer clear(k[:])
	plano, err := json.Marshal(claveFraseJSON{V: versionClaveFrase, Clave: k[:], Sal: c.sal,
		Memoria: c.p.MemoriaKiB, Pasadas: c.p.Pasadas, Hilos: c.p.Hilos})
	if err != nil {
		return "", fmt.Errorf("armar la clave de la frase: %w", err)
	}
	defer clear(plano)
	return x.Cifrar(plano, PropositoClaveFrase)
}

// DescifrarClaveFrase invierte CifrarClaveFrase. Texto ilegible o contenido inválido: ErrFormatoCifrado o
// ErrSecretoDanado.
func (x *Cifrador) DescifrarClaveFrase(texto string) (*ClaveFrase, error) {
	plano, err := x.Descifrar(texto, PropositoClaveFrase)
	if err != nil {
		return nil, err
	}
	defer clear(plano)
	var j claveFraseJSON
	dec := json.NewDecoder(bytes.NewReader(plano))
	if err := dec.Decode(&j); err != nil || dec.Decode(&struct{}{}) != io.EOF {
		return nil, ErrSecretoDanado // sin el error de json: puede citar el contenido
	}
	defer clear(j.Clave)
	p := ParametrosArgon2{MemoriaKiB: j.Memoria, Pasadas: j.Pasadas, Hilos: j.Hilos}
	if j.V != versionClaveFrase || len(j.Clave) != TamClave || len(j.Sal) < minSal || p.validar() != nil {
		return nil, ErrSecretoDanado
	}
	c := &ClaveFrase{sal: j.Sal, p: p}
	copy(c.b[:], j.Clave)
	return c, nil
}
