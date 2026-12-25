// RF-09, RN-21, RNF-04 @PC-3 (T-PC3-01, tanda 2): datos fiscales y certificado de
// un CUIT con PIN del Dueño y auditoría CONFIGURACION_CAMBIADA en la misma transacción.
//
// Contrato fijado:
//
//	(*Servicio).GuardarDatos(ctx, cuit string, d dominio.DatosFiscalesCuit, pin registro.Secreto, confirmarAtrasadas bool) (dominio.CuitFiscal, error)
//	(*Servicio).CargarCertificado(ctx, cuit string, certPEM []byte, clavePEM, pin registro.Secreto, confirmarAtrasadas bool) (dominio.CuitFiscal, error)
//	Auditoría: accion CONFIGURACION_CAMBIADA, entidad "cuit_monotributo", autorizado_por = Dueño,
//	  detalle {"accion":"datos_fiscales","campos":[...]} o
//	  {"accion":"certificado_cargado","huella_sha256":...,"vence":...,"reemplazo":bool}; nunca PEM ni TA.
//	Errores de PIN: dominio.ErrPINRequerido (sin PIN), ErrPINIncorrecto.
package servicio_test

import (
	"encoding/json"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/registro"
)

type detalleAud struct {
	Accion string   `json:"accion"`
	Campos []string `json:"campos"`
	Huella string   `json:"huella_sha256"`
	Vence  string   `json:"vence"`
	Reempl *bool    `json:"reemplazo"`
}

func ultimaAuditoria(t *testing.T, e *fiscaltest.Entorno) (d detalleAud, crudo, entidad string, autorizado bool) {
	t.Helper()
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT detalle_json, entidad, autorizado_por IS NOT NULL
		FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' ORDER BY id DESC LIMIT 1`).Scan(&crudo, &entidad, &autorizado); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(crudo), &d); err != nil {
		t.Fatalf("detalle %s: %v", crudo, err)
	}
	return d, crudo, entidad, autorizado
}

func certGuardado(t *testing.T, e *fiscaltest.Entorno, cuit string) bool {
	t.Helper()
	return e.Contar(`SELECT count(*) FROM cuit_monotributo WHERE cuit = ? AND cert_cifrado IS NOT NULL`, cuit) == 1
}

// RN-21, RNF-04: sin PIN o con PIN malo no se guarda; con PIN, una fila de auditoría con huella y sin PEM.
func TestCargarCertificadoPINyAuditoria_RF09_RN21_RNF04(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	par := fiscaltest.Par(t, fiscaltest.CuitA, 29)
	clave := registro.Secreto(par.ClavePEM)

	for _, c := range []struct {
		nombre string
		pin    registro.Secreto
		quiero error
	}{
		{"sin PIN", "", dominio.ErrPINRequerido},
		{"PIN incorrecto", "0000", dominio.ErrPINIncorrecto},
	} {
		_, err := e.Svc.CargarCertificado(e.Ctx, fiscaltest.CuitA, par.CertPEM, clave, c.pin, false)
		esperarError(t, err, c.quiero)
		if certGuardado(t, e, fiscaltest.CuitA) || e.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'`) != 0 {
			t.Fatalf("%s: guardó el certificado o auditó", c.nombre)
		}
	}
	if n := e.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'PIN_RECHAZADO'`); n != 1 {
		t.Errorf("PIN_RECHAZADO = %d; quiero 1", n)
	}

	// Un par inválido no guarda ni audita aunque el PIN sea correcto.
	otro := fiscaltest.Par(t, fiscaltest.CuitA, 29)
	_, err := e.Svc.CargarCertificado(e.Ctx, fiscaltest.CuitA, par.CertPEM, registro.Secreto(otro.ClavePEM), fiscaltest.PIN, false)
	esperarError(t, err, dominio.ErrParNoCoincide)
	if certGuardado(t, e, fiscaltest.CuitA) || e.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'`) != 0 {
		t.Fatal("un par que no coincide guardó o auditó")
	}

	// Con PIN: guarda, devuelve vencimiento y huella, y audita una vez.
	r, err := e.Svc.CargarCertificado(e.Ctx, fiscaltest.CuitA, par.CertPEM, clave, fiscaltest.PIN, false)
	if err != nil {
		t.Fatal(err)
	}
	if !r.CertVence.Equal(par.NotAfter) || r.CertHuella != par.Huella {
		t.Errorf("devuelve vence %v y huella %q; quiero %v y %q", r.CertVence, r.CertHuella, par.NotAfter, par.Huella)
	}
	if n := e.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'`); n != 1 {
		t.Fatalf("CONFIGURACION_CAMBIADA = %d; quiero 1", n)
	}
	d, crudo, entidad, aut := ultimaAuditoria(t, e)
	if d.Accion != "certificado_cargado" || d.Huella != par.Huella || d.Vence == "" || d.Reempl == nil || *d.Reempl || entidad != "cuit_monotributo" || !aut {
		t.Errorf("auditoría = %s (entidad %s, autorizada %v)", crudo, entidad, aut)
	}

	// Reemplazar: segunda fila con reemplazo = true.
	par2 := fiscaltest.Par(t, fiscaltest.CuitA, 300)
	if _, err := e.Svc.CargarCertificado(e.Ctx, fiscaltest.CuitA, par2.CertPEM, registro.Secreto(par2.ClavePEM), fiscaltest.PIN, false); err != nil {
		t.Fatal(err)
	}
	if d, crudo, _, _ := ultimaAuditoria(t, e); d.Reempl == nil || !*d.Reempl || d.Huella != par2.Huella {
		t.Errorf("auditoría del reemplazo = %s", crudo)
	}

	// Ninguna fila de auditoría ni log lleva PEM, clave ni PIN.
	filas, err := e.Base.Lector().QueryContext(t.Context(), `SELECT detalle_json FROM log_auditoria`)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	for filas.Next() {
		var det string
		if err := filas.Scan(&det); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(det, "BEGIN") || strings.Contains(det, "PRIVATE") {
			t.Errorf("la auditoría lleva un PEM: %s", det)
		}
	}
	for _, prohibido := range []string{"BEGIN", "PRIVATE KEY", strings.TrimSpace(strings.Split(string(par.ClavePEM), "\n")[1])} {
		if strings.Contains(e.Logs.String(), prohibido) {
			t.Errorf("los logs llevan %q", prohibido)
		}
	}
	if registro.PINEnSalida(e.Logs.String(), string(fiscaltest.PIN)) {
		t.Error("los logs llevan el PIN")
	}
}

// RF-09, RN-21: los datos fiscales también piden PIN y auditan los campos que cambiaron.
func TestGuardarDatosFiscalesPINyAuditoria_RF09_RN21(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	pv := 3
	d := dominio.DatosFiscalesCuit{Domicilio: "Av. Siempre Viva 742", InicioActividades: "2020-03-01", PuntoVenta: &pv, Categoria: "C"}

	_, err := e.Svc.GuardarDatos(e.Ctx, fiscaltest.CuitA, d, "", false)
	esperarError(t, err, dominio.ErrPINRequerido)
	_, err = e.Svc.GuardarDatos(e.Ctx, fiscaltest.CuitA, d, "0000", false)
	esperarError(t, err, dominio.ErrPINIncorrecto)
	if e.Contar(`SELECT count(*) FROM cuit_monotributo WHERE domicilio IS NOT NULL`) != 0 {
		t.Fatal("guardó sin PIN válido")
	}
	malo := 0
	_, err = e.Svc.GuardarDatos(e.Ctx, fiscaltest.CuitA, dominio.DatosFiscalesCuit{PuntoVenta: &malo}, fiscaltest.PIN, false)
	esperarError(t, err, dominio.ErrPuntoVentaInvalido)

	r, err := e.Svc.GuardarDatos(e.Ctx, fiscaltest.CuitA, d, fiscaltest.PIN, false)
	if err != nil {
		t.Fatal(err)
	}
	if r.Domicilio != d.Domicilio || r.PuntoVenta == nil || *r.PuntoVenta != 3 || r.Categoria != "C" {
		t.Errorf("devuelve %+v", r.DatosFiscalesCuit)
	}
	a, crudo, entidad, aut := ultimaAuditoria(t, e)
	want := []string{"domicilio", "inicio_actividades", "punto_venta", "categoria"}
	if a.Accion != "datos_fiscales" || strings.Join(a.Campos, ",") != strings.Join(want, ",") || entidad != "cuit_monotributo" || !aut {
		t.Errorf("auditoría = %s; quiero campos %v", crudo, want)
	}

	// Cambiar solo el IIBB audita solo ese campo.
	d.IIBB = "901-123456-7"
	if _, err := e.Svc.GuardarDatos(e.Ctx, fiscaltest.CuitA, d, fiscaltest.PIN, false); err != nil {
		t.Fatal(err)
	}
	if a, crudo, _, _ := ultimaAuditoria(t, e); strings.Join(a.Campos, ",") != "iibb" {
		t.Errorf("auditoría = %s; quiero solo iibb", crudo)
	}
	if n := e.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'`); n != 2 {
		t.Errorf("CONFIGURACION_CAMBIADA = %d; quiero 2", n)
	}
	_, err = e.Svc.GuardarDatos(e.Ctx, "30711111116", d, fiscaltest.PIN, false)
	esperarError(t, err, dominio.ErrCuitNoExiste)
}

// RN-21: el PIN se pide antes de validar el par (un par roto con PIN malo da error de PIN).
func TestCargarCertificadoPINAntesDelPar_RN21(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	_, err := e.Svc.CargarCertificado(e.Ctx, fiscaltest.CuitA, []byte("no es pem"), registro.Secreto("x"), "0000", false)
	esperarError(t, err, dominio.ErrPINIncorrecto)
}
