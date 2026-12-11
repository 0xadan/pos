package dominio

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"
)

const (
	cuitUno  = "20111111112"
	cuitDos  = "27123456780"
	ahoraCer = "2026-12-11T15:00:00Z"
)

type parGenerado struct {
	certPEM, certDER []byte
	clavePKCS1       []byte
	clavePKCS8       []byte
	clave            *rsa.PrivateKey
}

// generarPar crea un certificado autofirmado con serialNumber=CUIT <cuit>,
// generado en la prueba (no se versiona ninguna clave).
func generarPar(t *testing.T, cuit string, clave *rsa.PrivateKey, desde, hasta time.Time) parGenerado {
	t.Helper()
	if clave == nil {
		var err error
		clave, err = rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatal(err)
		}
	}
	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName:   "pos-prueba",
			SerialNumber: "CUIT " + cuit,
		},
		NotBefore: desde,
		NotAfter:  hasta,
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, &clave.PublicKey, clave)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(clave)
	if err != nil {
		t.Fatal(err)
	}
	return parGenerado{
		certDER:    der,
		certPEM:    pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		clavePKCS1: pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(clave)}),
		clavePKCS8: pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}),
		clave:      clave,
	}
}

func vigenteHasta(t *testing.T, cuit string, hasta time.Time) parGenerado {
	return generarPar(t, cuit, nil, hasta.AddDate(-2, 0, 0), hasta)
}

// RF-09, RNF-04 (certificado y clave PEM del CUIT; la huella identifica el
// certificado sin exponerlo).
func TestValidarParCertificado_RF09(t *testing.T) {
	ahora, _ := time.Parse(time.RFC3339, ahoraCer)
	hasta := time.Date(2027, 6, 30, 12, 0, 0, 0, time.UTC)
	par := vigenteHasta(t, cuitUno, hasta)
	otra := vigenteHasta(t, cuitUno, hasta) // otra clave distinta
	otroCuit := vigenteHasta(t, cuitDos, hasta)
	vencido := generarPar(t, cuitUno, nil, ahora.AddDate(-3, 0, 0), ahora.AddDate(0, 0, -1))

	conFraseLegacy := pem.EncodeToMemory(&pem.Block{
		Type:    "RSA PRIVATE KEY",
		Headers: map[string]string{"Proc-Type": "4,ENCRYPTED", "DEK-Info": "AES-256-CBC,00112233445566778899AABBCCDDEEFF"},
		Bytes:   []byte("datos-cifrados-de-mentira"),
	})
	conFrasePKCS8 := pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: []byte("datos-cifrados-de-mentira")})
	claveEC, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ecDER, err := x509.MarshalPKCS8PrivateKey(claveEC)
	if err != nil {
		t.Fatal(err)
	}
	claveECPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: ecDER})
	certRoto := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("no-es-un-der")})
	claveRota := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("no-es-un-der")})
	pkcs12Falso := append([]byte{0x30, 0x82, 0x01, 0x00}, []byte("PKCS12-de-mentira")...)
	truncado := []byte(strings.TrimSuffix(string(par.certPEM), "-----END CERTIFICATE-----\n"))

	huella := sha256.Sum256(par.certDER)
	casos := []struct {
		nombre string
		cert   []byte
		clave  []byte
		cuit   string
		err    error
	}{
		{"válido con clave PKCS#8", par.certPEM, par.clavePKCS8, cuitUno, nil},
		{"válido con clave PKCS#1", par.certPEM, par.clavePKCS1, cuitUno, nil},
		{"la clave no es la del certificado", par.certPEM, otra.clavePKCS8, cuitUno, ErrParNoCoincide},
		{"certificado de otro CUIT", otroCuit.certPEM, otroCuit.clavePKCS8, cuitUno, ErrCuitDistinto},
		{"clave con frase (formato clásico)", par.certPEM, conFraseLegacy, cuitUno, ErrClaveConFrase},
		{"clave con frase (PKCS#8 cifrado)", par.certPEM, conFrasePKCS8, cuitUno, ErrClaveConFrase},
		{"clave que no es RSA", par.certPEM, claveECPEM, cuitUno, ErrClaveInvalida},
		{"certificado en DER crudo", par.certDER, par.clavePKCS8, cuitUno, ErrNoEsPEM},
		{"PKCS#12", pkcs12Falso, par.clavePKCS8, cuitUno, ErrNoEsPEM},
		{"clave en DER crudo", par.certPEM, pkcs12Falso, cuitUno, ErrNoEsPEM},
		{"PEM truncado sin cierre", truncado, par.clavePKCS8, cuitUno, ErrNoEsPEM},
		{"certificado PEM con contenido roto", certRoto, par.clavePKCS8, cuitUno, ErrCertificadoInvalido},
		{"clave PEM con contenido roto", par.certPEM, claveRota, cuitUno, ErrClaveInvalida},
		{"certificado vencido", vencido.certPEM, vencido.clavePKCS8, cuitUno, ErrCertificadoVencido},
		{"vacíos", nil, nil, cuitUno, ErrNoEsPEM},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			res, err := ValidarParCertificado(c.cert, c.clave, c.cuit, ahora)
			if c.err == nil {
				if err != nil {
					t.Fatalf("ValidarParCertificado: %v", err)
				}
				if !res.NotAfter.Equal(hasta) {
					t.Errorf("NotAfter = %v; se esperaba %v", res.NotAfter, hasta)
				}
				if res.HuellaSHA256 != hex.EncodeToString(huella[:]) {
					t.Errorf("HuellaSHA256 = %q; se esperaba %q", res.HuellaSHA256, hex.EncodeToString(huella[:]))
				}
				return
			}
			if !errors.Is(err, c.err) {
				t.Fatalf("error = %v; se esperaba %v", err, c.err)
			}
		})
	}
}

// RNF-04 (el mensaje de error nunca repite el contenido de la clave).
func TestValidarParCertificado_ErrorSinClave_RNF04(t *testing.T) {
	ahora, _ := time.Parse(time.RFC3339, ahoraCer)
	hasta := time.Date(2027, 6, 30, 12, 0, 0, 0, time.UTC)
	par := vigenteHasta(t, cuitUno, hasta)
	otra := vigenteHasta(t, cuitUno, hasta)
	_, err := ValidarParCertificado(par.certPEM, otra.clavePKCS8, cuitUno, ahora)
	if err == nil {
		t.Fatal("se esperaba error por par que no coincide")
	}
	if strings.Contains(err.Error(), "PRIVATE KEY") || strings.Contains(err.Error(), string(otra.clavePKCS8)) {
		t.Fatalf("el error contiene la clave: %v", err)
	}
}

// RF-09: bordes del vencimiento (NotAfter == ahora se rechaza; ahora+1s vale) y NotBefore futuro.
func TestValidarParCertificadoBordes_RF09(t *testing.T) {
	ahora, _ := time.Parse(time.RFC3339, ahoraCer)
	casos := []struct {
		nombre       string
		desde, hasta time.Time
		err          error
	}{
		{"NotAfter igual a ahora", ahora.AddDate(-1, 0, 0), ahora, ErrCertificadoVencido},
		{"NotAfter ahora más 1 s", ahora.AddDate(-1, 0, 0), ahora.Add(time.Second), nil},
		{"NotBefore futuro", ahora.Add(time.Hour), ahora.AddDate(1, 0, 0), ErrCertificadoAunNoVigente},
		{"NotBefore igual a ahora", ahora, ahora.AddDate(1, 0, 0), nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := generarPar(t, cuitUno, nil, c.desde, c.hasta)
			_, err := ValidarParCertificado(p.certPEM, p.clavePKCS8, cuitUno, ahora)
			if c.err == nil && err != nil || c.err != nil && !errors.Is(err, c.err) {
				t.Fatalf("error = %v; se esperaba %v", err, c.err)
			}
		})
	}
}
