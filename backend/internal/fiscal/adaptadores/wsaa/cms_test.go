// RF-09 @PC-3 (T-PC3-01, tanda 2): firma CMS SignedData (PKCS#7) propia, sin
// dependencias, con encoding/asn1 y crypto/*.
//
// Contrato fijado:
//
//	wsaa.FirmarCMS(contenido, certPEM []byte, clavePEM registro.Secreto) (der []byte, err error)
//	  ContentInfo(signedData): versión 1, digest SHA-256, contenido INCLUIDO (eContent = TRA),
//	  certificado incluido ([0]), un SignerInfo con atributos firmados (contentType, messageDigest,
//	  ordenados en DER) y firma RSA PKCS#1 v1.5 con SHA-256 sobre los atributos con etiqueta SET (0x31).
package wsaa_test

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/asn1"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"pos/backend/internal/fiscal/adaptadores/wsaa"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/registro"
)

var (
	oidSignedData    = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2}
	oidData          = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 1}
	oidSHA256        = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 1}
	oidContentType   = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 3}
	oidMessageDigest = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 4}
	oidRSA           = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 1}
	oidSHA256RSA     = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 11}
)

// hijos separa los elementos consecutivos del contenido de una estructura.
func hijos(t *testing.T, contenido []byte) []asn1.RawValue {
	t.Helper()
	var out []asn1.RawValue
	for len(contenido) > 0 {
		var v asn1.RawValue
		resto, err := asn1.Unmarshal(contenido, &v)
		if err != nil {
			t.Fatalf("DER inválido: %v", err)
		}
		out = append(out, v)
		contenido = resto
	}
	return out
}

func entero(t *testing.T, v asn1.RawValue) int {
	t.Helper()
	var n int
	if _, err := asn1.Unmarshal(v.FullBytes, &n); err != nil {
		t.Fatal(err)
	}
	return n
}

func oidDe(t *testing.T, v asn1.RawValue) asn1.ObjectIdentifier {
	t.Helper()
	var o asn1.ObjectIdentifier
	if _, err := asn1.Unmarshal(v.FullBytes, &o); err != nil {
		t.Fatalf("no es un OID: %v", err)
	}
	return o
}

const tra = `<?xml version="1.0" encoding="UTF-8"?><loginTicketRequest version="1.0"><header><uniqueId>1</uniqueId></header><service>wsfe</service></loginTicketRequest>`

// RF-09: la estructura, el contenido, el certificado, el digest y la firma son los esperados.
func TestFirmaCMS_RF09(t *testing.T) {
	par := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	der, err := wsaa.FirmarCMS([]byte(tra), par.CertPEM, registro.Secreto(par.ClavePEM))
	if err != nil {
		t.Fatal(err)
	}

	var ci asn1.RawValue
	if resto, err := asn1.Unmarshal(der, &ci); err != nil || len(resto) != 0 {
		t.Fatalf("no es un único DER válido: %v (sobran %d bytes)", err, len(resto))
	}
	partes := hijos(t, ci.Bytes)
	if len(partes) != 2 || !oidDe(t, partes[0]).Equal(oidSignedData) || partes[1].Tag != 0 || partes[1].Class != asn1.ClassContextSpecific {
		t.Fatalf("ContentInfo = %d partes; quiero signedData con [0] EXPLICIT", len(partes))
	}
	sd := hijos(t, hijos(t, partes[1].Bytes)[0].Bytes) // SignedData ::= SEQUENCE
	if len(sd) != 5 {
		t.Fatalf("SignedData tiene %d campos; quiero 5 (versión, digests, contenido, certificados, firmantes)", len(sd))
	}
	if entero(t, sd[0]) != 1 {
		t.Errorf("versión = %d; quiero 1", entero(t, sd[0]))
	}
	algs := hijos(t, sd[1].Bytes)
	if sd[1].Tag != asn1.TagSet || len(algs) != 1 || !oidDe(t, hijos(t, algs[0].Bytes)[0]).Equal(oidSHA256) {
		t.Errorf("digestAlgorithms no es {SHA-256}")
	}
	encap := hijos(t, sd[2].Bytes)
	if len(encap) != 2 || !oidDe(t, encap[0]).Equal(oidData) {
		t.Fatalf("encapContentInfo sin contenido incluido")
	}
	var contenido []byte
	if _, err := asn1.Unmarshal(encap[1].Bytes, &contenido); err != nil || string(contenido) != tra {
		t.Errorf("el contenido firmado no es el TRA (error %v)", err)
	}
	if sd[3].Class != asn1.ClassContextSpecific || sd[3].Tag != 0 {
		t.Fatalf("falta [0] con certificados")
	}
	if !bytes.Contains(sd[3].Bytes, par.CertDER) {
		t.Error("el certificado no está incluido")
	}
	if sd[4].Tag != asn1.TagSet {
		t.Fatalf("signerInfos no es un SET")
	}
	firmantes := hijos(t, sd[4].Bytes)
	if len(firmantes) != 1 {
		t.Fatalf("firmantes = %d; quiero 1", len(firmantes))
	}
	si := hijos(t, firmantes[0].Bytes)
	if len(si) != 6 || entero(t, si[0]) != 1 {
		t.Fatalf("SignerInfo = %d campos; quiero 6 con versión 1 (issuerAndSerial, digest, atributos, firma, firma)", len(si))
	}
	if !oidDe(t, hijos(t, si[2].Bytes)[0]).Equal(oidSHA256) {
		t.Error("el digestAlgorithm del firmante no es SHA-256")
	}
	if algF := oidDe(t, hijos(t, si[4].Bytes)[0]); !algF.Equal(oidRSA) && !algF.Equal(oidSHA256RSA) {
		t.Errorf("signatureAlgorithm = %v; quiero rsaEncryption o sha256WithRSA", algF)
	}

	attrs := si[3]
	if attrs.Class != asn1.ClassContextSpecific || attrs.Tag != 0 {
		t.Fatalf("faltan los atributos firmados ([0] IMPLICIT)")
	}
	cada := hijos(t, attrs.Bytes)
	var tieneTipo, tieneDigest bool
	h := sha256.Sum256([]byte(tra))
	for i, a := range cada {
		campos := hijos(t, a.Bytes)
		switch oid := oidDe(t, campos[0]); {
		case oid.Equal(oidContentType):
			tieneTipo = true
			if !oidDe(t, hijos(t, campos[1].Bytes)[0]).Equal(oidData) {
				t.Error("contentType no es data")
			}
		case oid.Equal(oidMessageDigest):
			tieneDigest = true
			var md []byte
			if _, err := asn1.Unmarshal(hijos(t, campos[1].Bytes)[0].FullBytes, &md); err != nil || !bytes.Equal(md, h[:]) {
				t.Error("messageDigest no es el SHA-256 del TRA")
			}
		}
		// Orden DER del SET OF: los atributos van ordenados por su codificación.
		if i > 0 && bytes.Compare(cada[i-1].FullBytes, a.FullBytes) >= 0 {
			t.Errorf("los atributos firmados no están en orden DER (atributo %d)", i)
		}
	}
	if !tieneTipo || !tieneDigest {
		t.Error("faltan contentType o messageDigest entre los atributos firmados")
	}

	// La firma es sobre los atributos con etiqueta SET (0x31), no con [0] (0xA0).
	paraFirmar := append([]byte{0x31}, attrs.FullBytes[1:]...)
	var firma []byte
	if _, err := asn1.Unmarshal(si[5].FullBytes, &firma); err != nil {
		t.Fatal(err)
	}
	dig := sha256.Sum256(paraFirmar)
	if err := rsa.VerifyPKCS1v15(&par.Clave.PublicKey, crypto.SHA256, dig[:], firma); err != nil {
		t.Errorf("la firma no verifica sobre los atributos con etiqueta SET: %v", err)
	}
	malo := sha256.Sum256(attrs.FullBytes)
	if rsa.VerifyPKCS1v15(&par.Clave.PublicKey, crypto.SHA256, malo[:], firma) == nil {
		t.Error("la firma verifica sobre los atributos con la etiqueta [0]: tiene que ser sobre SET")
	}
}

// RF-09: la clave que no es del certificado o el PEM roto no firman.
func TestFirmaCMS_Rechazos_RF09(t *testing.T) {
	par := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	otro := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	if _, err := wsaa.FirmarCMS([]byte(tra), par.CertPEM, registro.Secreto(otro.ClavePEM)); err == nil {
		t.Error("firmó con una clave que no es la del certificado")
	}
	if _, err := wsaa.FirmarCMS([]byte(tra), []byte("no es pem"), registro.Secreto(par.ClavePEM)); err == nil {
		t.Error("firmó con un certificado roto")
	}
	if _, err := wsaa.FirmarCMS([]byte(tra), par.CertPEM, "no es pem"); err == nil {
		t.Error("firmó con una clave rota")
	} else if bytes.Contains([]byte(err.Error()), []byte("no es pem")) {
		t.Error("el error incluye el contenido de la clave")
	}
	_ = dominio.ErrNoEsPEM
}

// RF-09: verificación cruzada con openssl (si falta: falla con CI, se salta en local).
func TestFirmaCMS_OpenSSL_RF09(t *testing.T) {
	ruta, err := exec.LookPath("openssl")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("falta openssl y existe CI: la verificación cruzada de la firma CMS es obligatoria en CI")
		}
		t.Skip("sin openssl en esta máquina; en CI es obligatorio")
	}
	par := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	der, err := wsaa.FirmarCMS([]byte(tra), par.CertPEM, registro.Secreto(par.ClavePEM))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cms, cert := filepath.Join(dir, "firma.der"), filepath.Join(dir, "cert.pem")
	if err := os.WriteFile(cms, der, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cert, par.CertPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	salida, err := exec.CommandContext(t.Context(), ruta, "cms", "-verify", "-inform", "DER", "-in", cms,
		"-certfile", cert, "-noverify", "-purpose", "any").CombinedOutput()
	if err != nil {
		t.Fatalf("openssl cms -verify: %v\n%s", err, salida)
	}
	if !bytes.Contains(salida, []byte("loginTicketRequest")) {
		t.Errorf("openssl no devolvió el TRA firmado:\n%s", salida)
	}
}

// RF-09: los atributos firmados van en orden DER ascendente (SET OF), aunque se armen en otro orden.
func TestFirmaCMSAtributosEnOrdenDER_RF09(t *testing.T) {
	par := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	der, err := wsaa.FirmarCMS([]byte(tra), par.CertPEM, registro.Secreto(par.ClavePEM))
	if err != nil {
		t.Fatal(err)
	}
	var ci asn1.RawValue
	if _, err := asn1.Unmarshal(der, &ci); err != nil {
		t.Fatal(err)
	}
	partes := hijos(t, ci.Bytes)
	sd := hijos(t, hijos(t, partes[1].Bytes)[0].Bytes)
	si := hijos(t, hijos(t, sd[4].Bytes)[0].Bytes)
	attrs := hijos(t, si[3].Bytes)
	if len(attrs) != 2 {
		t.Fatalf("atributos = %d; quiero 2", len(attrs))
	}
	if bytes.Compare(attrs[0].FullBytes, attrs[1].FullBytes) >= 0 {
		t.Error("los atributos firmados no están en orden DER ascendente")
	}
}
