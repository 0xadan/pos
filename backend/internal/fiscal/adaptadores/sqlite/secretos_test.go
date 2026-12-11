// RNF-04, RF-09 @PC-3 (T-PC3-01, tanda 2): certificado, clave y TA cifrados con
// AES-256-GCM y AAD por CUIT; en la base solo hay texto "v1:".
//
// Contrato fijado:
//
//	sqlite.NuevoRepositorio(b *db.Base, c *cifrado.Cifrador) *Repositorio
//	sqlite.PropositoCert(cuit)  = "fiscal.cert:cuit=<c>"
//	sqlite.PropositoClave(cuit) = "fiscal.clave:cuit=<c>"
//	sqlite.PropositoTA(cuit, servicio) = "fiscal.ta:cuit=<c>:servicio=<s>"
//	GuardarCertificado(ctx, tx, cuit, certPEM, clave, vence, ahora) error
//	LeerCredencial(ctx, q, cuit) (dominio.Credencial{CertPEM, ClavePEM, Huella}, ok, error)
//	GuardarTA(ctx, tx, cuit, servicio, dominio.TAGuardado, ahora) error / LeerTA(ctx, q, cuit, servicio)
//	El JSON del TA cifrado tiene las claves entorno, huella, token, sign, generado, vence.
package sqlite_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
)

// RNF-04: solo hay v1: en la base y el AAD de otro CUIT no descifra.
func TestSecretosCifradosConAAD_RNF04(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	par := e.ConCertificado(fiscaltest.CuitA)
	e.Sembrar(fiscaltest.CuitB, true)
	ctx := t.Context()

	var cert, clave string
	if err := e.Base.Lector().QueryRowContext(ctx, `SELECT cert_cifrado, clave_privada_cifrada FROM cuit_monotributo WHERE cuit = ?`,
		fiscaltest.CuitA).Scan(&cert, &clave); err != nil {
		t.Fatal(err)
	}
	for nombre, v := range map[string]string{"cert_cifrado": cert, "clave_privada_cifrada": clave} {
		if !strings.HasPrefix(v, "v1:") || strings.Contains(v, "BEGIN") || strings.Contains(v, "PRIVATE") {
			t.Errorf("%s = %.20q…; quiero texto cifrado v1: sin PEM", nombre, v)
		}
	}

	// Con el AAD propio se descifra; con el de otro CUIT, ErrSecretoDanado.
	if plano, err := e.Cif.Descifrar(cert, sqlite.PropositoCert(fiscaltest.CuitA)); err != nil || string(plano) != string(par.CertPEM) {
		t.Errorf("descifrar certificado con su AAD: %v", err)
	}
	if plano, err := e.Cif.Descifrar(clave, sqlite.PropositoClave(fiscaltest.CuitA)); err != nil || string(plano) != string(par.ClavePEM) {
		t.Errorf("descifrar clave con su AAD: %v", err)
	}
	if _, err := e.Cif.Descifrar(cert, sqlite.PropositoCert(fiscaltest.CuitB)); !errors.Is(err, cifrado.ErrSecretoDanado) {
		t.Errorf("certificado con el AAD de otro CUIT: %v; quiero ErrSecretoDanado", err)
	}
	if _, err := e.Cif.Descifrar(cert, sqlite.PropositoClave(fiscaltest.CuitA)); !errors.Is(err, cifrado.ErrSecretoDanado) {
		t.Errorf("certificado con el AAD de la clave: %v; quiero ErrSecretoDanado", err)
	}
	if got := sqlite.PropositoCert("1"); got != "fiscal.cert:cuit=1" {
		t.Errorf("PropositoCert = %q", got)
	}
	if got := sqlite.PropositoTA("1", "wsfe"); got != "fiscal.ta:cuit=1:servicio=wsfe" {
		t.Errorf("PropositoTA = %q", got)
	}

	// Leída por el repositorio: el par y la huella.
	cred := leer(t, e, fiscaltest.CuitA)
	if string(cred.CertPEM) != string(par.CertPEM) || string(cred.ClavePEM) != string(par.ClavePEM) || cred.Huella != par.Huella {
		t.Errorf("LeerCredencial no devuelve el par guardado (huella %q, quiero %q)", cred.Huella, par.Huella)
	}

	// Copiado a otro CUIT, no se descifra (el repositorio lo informa).
	e.SQL(`UPDATE cuit_monotributo SET cert_cifrado = ?, clave_privada_cifrada = ?, cert_vence = ? WHERE cuit = ?`,
		cert, clave, db.Fecha(par.NotAfter), fiscaltest.CuitB)
	err := e.Base.EnLectura(ctx, func(q db.Ejecutor) error {
		_, _, err := e.Repo.LeerCredencial(ctx, q, fiscaltest.CuitB)
		return err
	})
	if !errors.Is(err, cifrado.ErrSecretoDanado) {
		t.Errorf("LeerCredencial del CUIT con el cifrado copiado: %v; quiero ErrSecretoDanado", err)
	}
}

func leer(t *testing.T, e *fiscaltest.Entorno, cuit string) dominio.Credencial {
	t.Helper()
	var c dominio.Credencial
	if err := e.Base.EnLectura(t.Context(), func(q db.Ejecutor) error {
		var ok bool
		var err error
		c, ok, err = e.Repo.LeerCredencial(t.Context(), q, cuit)
		if err == nil && !ok {
			t.Fatal("sin credencial")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return c
}

// RNF-04: el TA va cifrado con su AAD, con el JSON de persistencia propio.
func TestTACifradoConAAD_RNF04(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	parA := e.ConCertificado(fiscaltest.CuitA)
	e.ConCertificado(fiscaltest.CuitB)
	ctx := t.Context()
	ta := dominio.TAGuardado{Entorno: "homologacion", Huella: parA.Huella, Token: "TOKEN-secreto-uno", Sign: "SIGN-secreto-uno",
		Generado: fiscaltest.Ahora, Vence: fiscaltest.Ahora.Add(12 * time.Hour)}
	if err := e.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return e.Repo.GuardarTA(ctx, tx, fiscaltest.CuitA, "wsfe", ta, fiscaltest.Ahora)
	}); err != nil {
		t.Fatal(err)
	}

	var cifrado1 string
	if err := e.Base.Lector().QueryRowContext(ctx, `SELECT ta_cifrado FROM cuit_monotributo WHERE cuit = ?`, fiscaltest.CuitA).Scan(&cifrado1); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(cifrado1, "v1:") || strings.Contains(cifrado1, "TOKEN-secreto") || strings.Contains(cifrado1, "SIGN-secreto") {
		t.Fatalf("ta_cifrado = %.30q…; quiero v1: sin token ni sign", cifrado1)
	}
	plano, err := e.Cif.Descifrar(cifrado1, sqlite.PropositoTA(fiscaltest.CuitA, "wsfe"))
	if err != nil {
		t.Fatalf("descifrar con el AAD del TA: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(plano, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"entorno", "huella", "token", "sign", "generado", "vence"} {
		if _, ok := m[k]; !ok {
			t.Errorf("el JSON del TA no tiene %q: %s", k, plano)
		}
	}
	if m["token"] != ta.Token || m["sign"] != ta.Sign || m["entorno"] != "homologacion" {
		t.Errorf("JSON del TA = %s", plano)
	}

	var leido dominio.TAGuardado
	var ok bool
	if err := e.Base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		leido, ok, err = e.Repo.LeerTA(ctx, q, fiscaltest.CuitA, "wsfe")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if !ok || leido.Token != ta.Token || leido.Sign != ta.Sign || leido.Huella != ta.Huella || leido.Entorno != ta.Entorno ||
		!leido.Vence.Equal(ta.Vence) || !leido.Generado.Equal(ta.Generado) {
		t.Errorf("LeerTA = %+v (%v); quiero %+v", leido, ok, ta)
	}

	// Copiado al otro CUIT, no se descifra.
	e.SQL(`UPDATE cuit_monotributo SET ta_cifrado = ? WHERE cuit = ?`, cifrado1, fiscaltest.CuitB)
	err = e.Base.EnLectura(ctx, func(q db.Ejecutor) error {
		_, _, err := e.Repo.LeerTA(ctx, q, fiscaltest.CuitB, "wsfe")
		return err
	})
	if !errors.Is(err, cifrado.ErrSecretoDanado) {
		t.Errorf("LeerTA con el cifrado de otro CUIT: %v; quiero ErrSecretoDanado", err)
	}
}
