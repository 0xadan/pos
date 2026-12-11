// Package wsaa es el adaptador real de WSAA de ARCA: firma CMS propia (sin
// dependencias, con encoding/asn1 y crypto/*) y SOAP loginCms.
package wsaa

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"fmt"
	"sort"

	"pos/backend/internal/shared/registro"
)

var (
	oidSignedData    = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2}
	oidData          = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 1}
	oidSHA256        = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 1}
	oidContentType   = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 3}
	oidMessageDigest = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 4}
	oidRSA           = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 1}
)

// Los errores nunca incluyen el contenido de la clave.
var (
	errCertificado = errors.New("wsaa: no se pudo leer el certificado")
	errClave       = errors.New("wsaa: no se pudo leer la clave privada")
	errParClave    = errors.New("wsaa: la clave no es la del certificado")
)

type algoritmo struct {
	Algoritmo  asn1.ObjectIdentifier
	Parametros asn1.RawValue
}

// compuesto arma un valor DER compuesto con el contenido ya codificado.
func compuesto(clase, tag int, partes ...[]byte) []byte {
	b, err := asn1.Marshal(asn1.RawValue{Class: clase, Tag: tag, IsCompound: true, Bytes: bytes.Join(partes, nil)})
	if err != nil { // no ocurre: los campos son válidos
		panic(err)
	}
	return b
}

func secuencia(partes ...[]byte) []byte {
	return compuesto(asn1.ClassUniversal, asn1.TagSequence, partes...)
}
func conjunto(partes ...[]byte) []byte { return compuesto(asn1.ClassUniversal, asn1.TagSet, partes...) }
func contexto(tag int, partes ...[]byte) []byte {
	return compuesto(asn1.ClassContextSpecific, tag, partes...)
}

func codificar(v any) ([]byte, error) {
	b, err := asn1.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("wsaa: armar la firma: %w", err)
	}
	return b, nil
}

func parsearClave(pemBytes []byte) (*rsa.PrivateKey, error) {
	b, _ := pem.Decode(pemBytes)
	if b == nil {
		return nil, errClave
	}
	if k, err := x509.ParsePKCS1PrivateKey(b.Bytes); err == nil {
		return k, nil
	}
	k, err := x509.ParsePKCS8PrivateKey(b.Bytes)
	if err != nil {
		return nil, errClave
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, errClave
	}
	return rk, nil
}

// FirmarCMS firma contenido (el TRA) con el certificado y la clave PEM y
// devuelve el DER de un ContentInfo/SignedData (PKCS#7, SHA-256, RSA,
// atributos firmados, certificado incluido, contenido incluido).
func FirmarCMS(contenido, certPEM []byte, clavePEM registro.Secreto) ([]byte, error) {
	bc, _ := pem.Decode(certPEM)
	if bc == nil {
		return nil, errCertificado
	}
	cert, err := x509.ParseCertificate(bc.Bytes)
	if err != nil {
		return nil, errCertificado
	}
	clave, err := parsearClave([]byte(clavePEM))
	if err != nil {
		return nil, err
	}
	if pub, ok := cert.PublicKey.(*rsa.PublicKey); !ok || !pub.Equal(&clave.PublicKey) {
		return nil, errParClave
	}

	algSHA, err := codificar(algoritmo{oidSHA256, asn1.NullRawValue})
	if err != nil {
		return nil, err
	}
	algRSA, err := codificar(algoritmo{oidRSA, asn1.NullRawValue})
	if err != nil {
		return nil, err
	}
	oidTipo, _ := codificar(oidData)
	oidTipoAttr, _ := codificar(oidContentType)
	oidDigestAttr, _ := codificar(oidMessageDigest)
	hash := sha256.Sum256(contenido)
	digest, _ := codificar(hash[:])

	// Atributos firmados, ordenados por su codificación DER (SET OF).
	atributos := [][]byte{
		secuencia(oidTipoAttr, conjunto(oidTipo)),
		secuencia(oidDigestAttr, conjunto(digest)),
	}
	sort.Slice(atributos, func(i, j int) bool { return bytes.Compare(atributos[i], atributos[j]) < 0 })
	// La firma es sobre los atributos con etiqueta SET (0x31), no [0] (0xA0).
	paraFirmar := conjunto(atributos...)
	dig := sha256.Sum256(paraFirmar)
	firma, err := rsa.SignPKCS1v15(rand.Reader, clave, crypto.SHA256, dig[:])
	if err != nil {
		return nil, errors.New("wsaa: no se pudo firmar")
	}
	firmaDER, err := codificar(firma)
	if err != nil {
		return nil, err
	}
	serie, err := codificar(cert.SerialNumber)
	if err != nil {
		return nil, err
	}
	version, _ := codificar(1)

	firmante := secuencia(
		version,
		secuencia(cert.RawIssuer, serie),
		algSHA,
		contexto(0, atributos...),
		algRSA,
		firmaDER,
	)
	contenidoDER, err := codificar(contenido)
	if err != nil {
		return nil, err
	}
	signedData := secuencia(
		version,
		conjunto(algSHA),
		secuencia(oidTipo, contexto(0, contenidoDER)),
		contexto(0, cert.Raw),
		conjunto(firmante),
	)
	oidSD, _ := codificar(oidSignedData)
	return secuencia(oidSD, contexto(0, signedData)), nil
}
