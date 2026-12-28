// Package firma firma y verifica los paquetes de actualización con Ed25519 (ADR 0138). La clave privada vive cifrada
// en la PC donde se arman los paquetes; la PC del local solo tiene la pública.
package firma

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
)

var (
	// ErrArchivo: no es un archivo de clave o de claves públicas.
	ErrArchivo = errors.New("el archivo de la clave de firma no es válido")
	// ErrContrasena: la contraseña no abre la clave privada.
	ErrContrasena = errors.New("esa contraseña no abre la clave de firma")
	// ErrNoCoincide: la firma no es de este paquete o no la hizo ninguna de las claves.
	ErrNoCoincide = errors.New("la firma no corresponde a este paquete")
)

const (
	formato = "pos-firma-1"
	// prefijoMensaje separa esta firma de cualquier otro uso de la misma clave.
	prefijoMensaje = "pos-actualizacion-v1\n"
	prefijoLinea   = "pos-ed25519"
	aadPrivada     = "pos.firma.clave"
)

// Privada es la clave con la que se firma.
type Privada = ed25519.PrivateKey

// Publicas son las claves instaladas en la PC del local: vale cualquiera (para poder cambiar de clave).
type Publicas []ed25519.PublicKey

// archivoClave es la clave privada en disco: la semilla cifrada con AES-256-GCM y una clave derivada de la contraseña
// con Argon2id.
type archivoClave struct {
	Formato string `json:"formato"`
	Sal     []byte `json:"sal"`
	Memoria uint32 `json:"argon2_memoria_kib"`
	Pasadas uint32 `json:"argon2_pasadas"`
	Hilos   uint8  `json:"argon2_hilos"`
	Nonce   []byte `json:"nonce"`
	Semilla []byte `json:"semilla_cifrada"`
}

// NuevaClave crea un par y devuelve el archivo de la privada, cifrado, y la línea de la pública.
func NuevaClave(contrasena registro.Secreto) (archivo []byte, linea string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, "", err
	}
	defer clear(priv)
	p := cifrado.ParametrosFrase
	a := archivoClave{Formato: formato, Sal: make([]byte, 16), Memoria: p.MemoriaKiB, Pasadas: p.Pasadas, Hilos: p.Hilos}
	if _, err := rand.Read(a.Sal); err != nil {
		return nil, "", err
	}
	g, err := a.aead(contrasena)
	if err != nil {
		return nil, "", err
	}
	a.Nonce = make([]byte, g.NonceSize())
	if _, err := rand.Read(a.Nonce); err != nil {
		return nil, "", err
	}
	semilla := priv.Seed()
	defer clear(semilla)
	a.Semilla = g.Seal(nil, a.Nonce, semilla, []byte(aadPrivada))
	j, err := json.Marshal(a)
	if err != nil {
		return nil, "", err
	}
	return append(j, '\n'), prefijoLinea + " " + base64.StdEncoding.EncodeToString(pub), nil
}

func (a archivoClave) aead(contrasena registro.Secreto) (cipher.AEAD, error) {
	k, err := cifrado.DerivarClaveFrase(contrasena, a.Sal,
		cifrado.ParametrosArgon2{MemoriaKiB: a.Memoria, Pasadas: a.Pasadas, Hilos: a.Hilos})
	if err != nil {
		return nil, err
	}
	defer clear(k[:])
	b, err := aes.NewCipher(k[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

// AbrirClave descifra la clave privada con la contraseña.
func AbrirClave(archivo []byte, contrasena registro.Secreto) (Privada, error) {
	var a archivoClave
	if err := json.Unmarshal(archivo, &a); err != nil || a.Formato != formato {
		return nil, ErrArchivo
	}
	g, err := a.aead(contrasena)
	if err != nil {
		return nil, err
	}
	if len(a.Nonce) != g.NonceSize() {
		return nil, ErrArchivo
	}
	semilla, err := g.Open(nil, a.Nonce, a.Semilla, []byte(aadPrivada))
	if err != nil {
		return nil, ErrContrasena
	}
	defer clear(semilla)
	if len(semilla) != ed25519.SeedSize {
		return nil, ErrArchivo
	}
	return ed25519.NewKeyFromSeed(semilla), nil
}

// LeerPublicas lee el archivo de claves públicas: una por línea; se saltean las vacías y las que empiezan con #.
func LeerPublicas(contenido []byte) (Publicas, error) {
	var pubs Publicas
	for linea := range strings.Lines(string(contenido)) {
		linea = strings.TrimSpace(linea)
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		campos := strings.Fields(linea)
		if len(campos) != 2 || campos[0] != prefijoLinea {
			return nil, ErrArchivo
		}
		b, err := base64.StdEncoding.DecodeString(campos[1])
		if err != nil || len(b) != ed25519.PublicKeySize {
			return nil, ErrArchivo
		}
		pubs = append(pubs, ed25519.PublicKey(b))
	}
	if len(pubs) == 0 {
		return nil, ErrArchivo
	}
	return pubs, nil
}

// mensaje es lo que se firma: el prefijo y el SHA-256 del paquete.
func mensaje(paquete io.Reader) ([]byte, error) {
	h := sha256.New()
	if _, err := io.Copy(h, paquete); err != nil {
		return nil, err
	}
	return h.Sum([]byte(prefijoMensaje)), nil
}

// Firmar devuelve el contenido del archivo .firma del paquete.
func Firmar(priv Privada, paquete io.Reader) ([]byte, error) {
	m, err := mensaje(paquete)
	if err != nil {
		return nil, err
	}
	return []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, m)) + "\n"), nil
}

// Verificar comprueba el contenido de un .firma contra el paquete y las claves instaladas.
func Verificar(pubs Publicas, paquete io.Reader, archivoFirma []byte) error {
	f, err := base64.StdEncoding.DecodeString(string(bytes.TrimSpace(archivoFirma)))
	if err != nil || len(f) != ed25519.SignatureSize {
		return ErrNoCoincide
	}
	m, err := mensaje(paquete)
	if err != nil {
		return err
	}
	for _, p := range pubs {
		if ed25519.Verify(p, m, f) {
			return nil
		}
	}
	return ErrNoCoincide
}
