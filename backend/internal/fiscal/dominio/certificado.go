package dominio

import (
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"strings"
	"time"
)

// ParCertificado es el resultado de validar un certificado y su clave.
type ParCertificado struct {
	NotAfter     time.Time
	HuellaSHA256 string // hex en minúsculas del DER del certificado
}

// ValidarParCertificado valida el par PEM para un CUIT: certificado legible,
// clave RSA sin frase, que la clave sea la del certificado, que el CUIT del
// serialNumber del sujeto coincida y que no esté vencido. Los errores nunca
// incluyen el contenido de la clave.
func ValidarParCertificado(certPEM, clavePEM []byte, cuit string, ahora time.Time) (ParCertificado, error) {
	bc, _ := pem.Decode(certPEM)
	if bc == nil || bc.Type != "CERTIFICATE" {
		return ParCertificado{}, ErrNoEsPEM
	}
	bk, _ := pem.Decode(clavePEM)
	if bk == nil {
		return ParCertificado{}, ErrNoEsPEM
	}
	if _, cifrada := bk.Headers["DEK-Info"]; cifrada || bk.Type == "ENCRYPTED PRIVATE KEY" ||
		strings.Contains(bk.Headers["Proc-Type"], "ENCRYPTED") {
		return ParCertificado{}, ErrClaveConFrase
	}
	cert, err := x509.ParseCertificate(bc.Bytes)
	if err != nil {
		return ParCertificado{}, ErrCertificadoInvalido
	}
	clave, err := parsearClaveRSA(bk)
	if err != nil {
		return ParCertificado{}, err
	}
	pub, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok || !pub.Equal(&clave.PublicKey) {
		return ParCertificado{}, ErrParNoCoincide
	}
	if strings.TrimSpace(strings.TrimPrefix(cert.Subject.SerialNumber, "CUIT")) != cuit {
		return ParCertificado{}, ErrCuitDistinto
	}
	if !cert.NotAfter.After(ahora) {
		return ParCertificado{}, ErrCertificadoVencido
	}
	if cert.NotBefore.After(ahora) {
		return ParCertificado{}, ErrCertificadoAunNoVigente
	}
	h := sha256.Sum256(cert.Raw)
	return ParCertificado{NotAfter: cert.NotAfter, HuellaSHA256: hex.EncodeToString(h[:])}, nil
}

func parsearClaveRSA(b *pem.Block) (*rsa.PrivateKey, error) {
	switch b.Type {
	case "RSA PRIVATE KEY":
		k, err := x509.ParsePKCS1PrivateKey(b.Bytes)
		if err != nil {
			return nil, ErrClaveInvalida
		}
		return k, nil
	case "PRIVATE KEY":
		k, err := x509.ParsePKCS8PrivateKey(b.Bytes)
		if err != nil {
			return nil, ErrClaveInvalida
		}
		r, ok := k.(*rsa.PrivateKey)
		if !ok {
			return nil, ErrClaveInvalida
		}
		return r, nil
	}
	return nil, ErrClaveInvalida
}

// HuellaCertificado devuelve el SHA-256 (hex) del DER del certificado PEM, o ""
// si no se puede leer.
func HuellaCertificado(certPEM []byte) string {
	b, _ := pem.Decode(certPEM)
	if b == nil {
		return ""
	}
	h := sha256.Sum256(b.Bytes)
	return hex.EncodeToString(h[:])
}
