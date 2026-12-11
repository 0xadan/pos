// Package certprueba genera certificados y claves de prueba (autofirmados,
// con serialNumber=CUIT <c>) para las pruebas y la semilla e2e. No se versiona
// ninguna clave y nada de esto se usa con ARCA real.
package certprueba

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"time"
)

// Par es un certificado y su clave RSA (PKCS#8, sin frase).
type Par struct {
	CertPEM  []byte
	ClavePEM []byte
	CertDER  []byte
	Clave    *rsa.PrivateKey
	NotAfter time.Time
	Huella   string // SHA-256 hex del DER
}

// Generar crea un par para el CUIT, válido hasta hasta (días enteros hacia atrás: 2 años).
func Generar(cuit string, hasta time.Time) (Par, error) {
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return Par{}, err
	}
	return ConClave(cuit, clave, hasta.AddDate(-2, 0, 0), hasta)
}

// ConClave crea el certificado con la clave dada.
func ConClave(cuit string, clave *rsa.PrivateKey, desde, hasta time.Time) (Par, error) {
	hasta = hasta.UTC().Truncate(time.Second)
	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "pos-prueba", SerialNumber: "CUIT " + cuit},
		NotBefore:    desde.UTC().Truncate(time.Second),
		NotAfter:     hasta,
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, &clave.PublicKey, clave)
	if err != nil {
		return Par{}, err
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(clave)
	if err != nil {
		return Par{}, err
	}
	h := sha256.Sum256(der)
	return Par{
		CertPEM:  pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		ClavePEM: pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}),
		CertDER:  der,
		Clave:    clave,
		NotAfter: hasta,
		Huella:   hex.EncodeToString(h[:]),
	}, nil
}
