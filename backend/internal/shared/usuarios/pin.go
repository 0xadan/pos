package usuarios

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
)

// errUsuario es un error con un mensaje para el usuario (empieza con
// mayúscula y termina en punto). Es comparable: sirve como sentinela.
type errUsuario string

func (e errUsuario) Error() string { return string(e) }

// Errores del PIN y del Dueño. Nunca llevan el PIN ni el hash.
var (
	ErrFormatoPIN       error = errUsuario("El PIN tiene que tener de 4 a 8 números.")
	ErrPINIncorrecto    error = errUsuario("PIN incorrecto.")
	ErrPINSinConfigurar error = errUsuario("Falta configurar el PIN del Dueño.")
	ErrPINRequerido     error = errUsuario("Ingresá el PIN del Dueño.")
	ErrPINYaConfigurado error = errUsuario("El PIN ya está configurado.")
	ErrNombreInvalido   error = errUsuario("Escribí un nombre de 1 a 40 letras.")
	ErrNombreRepetido   error = errUsuario("Ya hay un usuario activo con ese nombre.")
	ErrNoExiste         error = errUsuario("Ese cajero no existe o ya está dado de baja.")
	ErrEsDueno          error = errUsuario("Al Dueño no se lo da de baja.")
	ErrSoloCajero       error = errUsuario("Estos permisos son solo de los cajeros.")
	ErrRolInvalido      error = errUsuario("Ese rol no existe.")
	ErrSinDueno               = errors.New("no hay usuario Dueño")
	ErrHashInvalido           = errors.New("pin_hash con formato inválido")
)

// Formato del PIN: solo números ASCII, de 4 a 8 (decisión del Dueño).
const (
	minPIN = 4
	maxPIN = 8
)

// Formato PHC del pin_hash (plan T-PC1-04, "Formatos").
const (
	algoritmoPHC = "argon2id"
	versionPHC   = "v=19"
	largoSal     = 16
	largoHash    = 32
	usoPepper    = "pin/pepper/v1"
)

// Topes de los parámetros leídos de un pin_hash: acotan la memoria (RNF-02).
const (
	maxMemoriaKiB = 262144
	maxPasadas    = 10
	maxHilos      = 4
)

// base64PHC es base64 estándar sin relleno, estricto.
var base64PHC = base64.RawStdEncoding.Strict()

// ValidarFormatoPIN exige de 4 a 8 dígitos ASCII (nada de espacios, signos ni
// dígitos de otros alfabetos).
func ValidarFormatoPIN(pin registro.Secreto) error {
	if len(pin) < minPIN || len(pin) > maxPIN {
		return ErrFormatoPIN
	}
	for i := 0; i < len(pin); i++ {
		if pin[i] < '0' || pin[i] > '9' {
			return ErrFormatoPIN
		}
	}
	return nil
}

// Hasheador calcula y verifica el pin_hash: Argon2id sobre
// HMAC-SHA256(pepper, PIN), con el pepper derivado de la clave de datos.
// Calcula un solo Argon2 a la vez (contrato 7, RNF-02).
type Hasheador struct {
	pepper [32]byte
	params cifrado.ParametrosArgon2
	sem    chan struct{}

	aleatorio io.Reader // fuente de la sal (costura de pruebas)
	calcular  func(clave, sal []byte, pasadas, memoriaKiB uint32, hilos uint8, largo uint32) []byte
}

// NuevoHasheador arma el hasheador con el pepper "pin/pepper/v1" de la clave
// y los parámetros p para los hashes nuevos.
func NuevoHasheador(c *cifrado.ClaveDatos, p cifrado.ParametrosArgon2) *Hasheador {
	return &Hasheador{
		pepper:    c.Subclave(usoPepper),
		params:    p,
		sem:       make(chan struct{}, 1),
		aleatorio: rand.Reader,
		calcular:  argon2.IDKey,
	}
}

// parametrosPHC son los parámetros leídos de (o escritos en) un pin_hash.
type parametrosPHC struct {
	m, t uint32
	p    uint8
}

func (p parametrosPHC) validos() bool {
	return p.m >= 1 && p.m <= maxMemoriaKiB && p.t >= 1 && p.t <= maxPasadas && p.p >= 1 && p.p <= maxHilos
}

// Hashear devuelve el PHC de un PIN de formato válido, con sal nueva.
func (h *Hasheador) Hashear(pin registro.Secreto) (string, error) {
	if err := ValidarFormatoPIN(pin); err != nil {
		return "", err
	}
	p := parametrosPHC{m: h.params.MemoriaKiB, t: h.params.Pasadas, p: h.params.Hilos}
	if !p.validos() {
		return "", errors.New("parámetros de Argon2id fuera de rango")
	}
	sal := make([]byte, largoSal)
	if _, err := io.ReadFull(h.aleatorio, sal); err != nil {
		return "", fmt.Errorf("generar la sal del PIN: %w", err)
	}
	hash := h.derivar(pin, sal, p)
	defer clear(hash)
	return fmt.Sprintf("$%s$%s$m=%d,t=%d,p=%d$%s$%s", algoritmoPHC, versionPHC, p.m, p.t, p.p,
		base64PHC.EncodeToString(sal), base64PHC.EncodeToString(hash)), nil
}

// Verificar dice si pin corresponde a phc. Usa los parámetros del phc (así se
// pueden subir sin migrar). Un phc fuera de formato da ErrHashInvalido sin
// calcular Argon2.
func (h *Hasheador) Verificar(pin registro.Secreto, phc string) (bool, error) {
	p, sal, guardado, err := leerPHC(phc)
	if err != nil {
		return false, err
	}
	hash := h.derivar(pin, sal, p)
	defer clear(hash)
	return subtle.ConstantTimeCompare(hash, guardado) == 1, nil
}

// derivar calcula Argon2id sobre HMAC-SHA256(pepper, pin), con el semáforo
// tomado.
func (h *Hasheador) derivar(pin registro.Secreto, sal []byte, p parametrosPHC) []byte {
	mac := hmac.New(sha256.New, h.pepper[:])
	mac.Write([]byte(pin))
	clave := mac.Sum(nil)
	defer clear(clave)

	h.sem <- struct{}{}
	defer func() { <-h.sem }()
	return h.calcular(clave, sal, p.t, p.m, p.p, largoHash)
}

// leerPHC interpreta "$argon2id$v=19$m=…,t=…,p=…$<sal>$<hash>" con los
// límites del plan. Cualquier desvío da ErrHashInvalido.
func leerPHC(phc string) (parametrosPHC, []byte, []byte, error) {
	var p parametrosPHC
	partes := strings.Split(phc, "$")
	if len(partes) != 6 || partes[0] != "" || partes[1] != algoritmoPHC || partes[2] != versionPHC {
		return p, nil, nil, ErrHashInvalido
	}
	params := strings.Split(partes[3], ",")
	if len(params) != 3 {
		return p, nil, nil, ErrHashInvalido
	}
	var vals [3]uint64
	for i, pref := range []string{"m=", "t=", "p="} {
		v, ok := strings.CutPrefix(params[i], pref)
		if !ok {
			return p, nil, nil, ErrHashInvalido
		}
		n, err := strconv.ParseUint(v, 10, 32)
		if err != nil || strconv.FormatUint(n, 10) != v { // sin ceros adelante ni signos
			return p, nil, nil, ErrHashInvalido
		}
		vals[i] = n
	}
	if vals[2] > maxHilos {
		return p, nil, nil, ErrHashInvalido
	}
	p = parametrosPHC{m: uint32(vals[0]), t: uint32(vals[1]), p: uint8(vals[2])}
	if !p.validos() {
		return p, nil, nil, ErrHashInvalido
	}
	sal, err := base64PHC.DecodeString(partes[4])
	if err != nil || len(sal) != largoSal {
		return p, nil, nil, ErrHashInvalido
	}
	hash, err := base64PHC.DecodeString(partes[5])
	if err != nil || len(hash) != largoHash {
		return p, nil, nil, ErrHashInvalido
	}
	return p, sal, hash, nil
}
