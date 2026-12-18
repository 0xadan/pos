// T-DIS-16 (ADR 0079): la pantalla «Asistente e IA» carga, cambia y borra la clave de la IA por las rutas de
// T-PC1-07, con el PIN del Dueño validado por el servicio de usuarios REAL (no el autorizador falso de clave_test.go).
// RF-82 (el asistente necesita la clave), RN-21 (PIN del Dueño y auditoría CONFIGURACION_CAMBIADA) y RNF-04 (la clave
// nunca vuelve en una respuesta, ni va al log ni a la auditoría). SQLite en t.TempDir() y LLM falso.
package http_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/adaptadores/falso"
	iahttp "pos/backend/internal/compras_ia/adaptadores/http"
	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const (
	centinelaDIS16  = "CLAVE-CENTINELA-DIS16-A"
	centinelaDIS16b = "CLAVE-CENTINELA-DIS16-B"
)

// nuevaAPIReal arma las rutas de la IA con usuarios.Servicio real y el PIN del Dueño ya fijado. Devuelve también
// el mux sin la sesión de «Caja PC».
func nuevaAPIReal(t *testing.T) (*api, http.Handler) {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	aud := auditoria.NuevoServicio(r, b, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...)
	h := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	us := usuarios.NuevoServicio(b, r, h, aud)
	u, _, err := us.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := us.FijarPINDueno(t.Context(), registro.Secreto(pinBueno), cajaPC.ID); err != nil {
		t.Fatal(err)
	}
	c, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	a := &api{t: t, base: b, log: &bytes.Buffer{}}
	logger := slog.New(slog.NewTextHandler(a.log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	svc := servicio.Nuevo(servicio.Deps{
		Base: b, Reloj: r, Auditoria: aud, Almacen: sqlite.NuevoAlmacenClave(c), LLM: falso.Nuevo(),
		Autorizador: us, Config: servicio.ConfigPorDefecto(), IAHabilitada: true,
		DuenoID: u.ID, Logger: logger, UsosFondo: sqlite.NuevoUsosFondo(b),
	})
	mux := http.NewServeMux()
	iahttp.Rutas(svc, logger)(mux)
	a.mux = conCaja(mux)
	return a, mux
}

// operacionesClave lee, en orden, las operaciones y orígenes auditados de la clave (ajuste ia_clave).
func (a *api) operacionesClave() []string {
	a.t.Helper()
	filas, err := a.base.Lector().QueryContext(a.t.Context(),
		"SELECT detalle_json FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' ORDER BY id")
	if err != nil {
		a.t.Fatal(err)
	}
	defer filas.Close()
	var ops []string
	for filas.Next() {
		var d string
		if err := filas.Scan(&d); err != nil {
			a.t.Fatal(err)
		}
		var det struct{ Ajuste, Operacion, Origen string }
		if err := json.Unmarshal([]byte(d), &det); err != nil {
			a.t.Fatal(err)
		}
		if det.Ajuste != "ia_clave" {
			a.t.Errorf("ajuste auditado = %q; quiero ia_clave", det.Ajuste)
		}
		ops = append(ops, det.Operacion+"/"+det.Origen)
	}
	if err := filas.Err(); err != nil {
		a.t.Fatal(err)
	}
	return ops
}

// RF-82, RN-21, RNF-04: el recorrido de la pantalla con el PIN real.
func TestClavePorPantalla_PINRealYAuditoria(t *testing.T) {
	a, _ := nuevaAPIReal(t)
	if e := a.estado(); e.Clave != servicio.ClaveFalta {
		t.Fatalf("estado inicial = %q; quiero falta", e.Clave)
	}

	rechazos := []struct {
		nombre, metodo, ruta, cuerpo string
		estado                       int
		codigo                       string
	}{
		{"cargar sin PIN", "PUT", "/api/ia/clave", `{"clave":"` + centinelaDIS16 + `"}`, http.StatusBadRequest, "pin_formato"},
		{"cargar con PIN vacío", "PUT", "/api/ia/clave", `{"clave":"` + centinelaDIS16 + `","pin":""}`, http.StatusBadRequest, "pin_formato"},
		{"cargar con PIN mal", "PUT", "/api/ia/clave", `{"clave":"` + centinelaDIS16 + `","pin":"0000"}`, http.StatusForbidden, "pin_incorrecto"},
		{"clave vacía", "PUT", "/api/ia/clave", `{"clave":"","pin":"` + pinBueno + `"}`, http.StatusBadRequest, "clave_invalida"},
		{"clave en la URL no se acepta", "PUT", "/api/ia/clave?clave=" + centinelaDIS16, `{"pin":"` + pinBueno + `"}`, http.StatusBadRequest, "clave_invalida"},
	}
	for _, c := range rechazos {
		s, b := a.pedir(c.metodo, c.ruta, c.cuerpo)
		if s != c.estado {
			t.Errorf("%s: estado = %d %s; quiero %d", c.nombre, s, b, c.estado)
			continue
		}
		if cod, _ := codigoError(t, b); cod != c.codigo {
			t.Errorf("%s: código = %q; quiero %q", c.nombre, cod, c.codigo)
		}
	}
	if a.hayClave() {
		t.Fatal("un pedido rechazado guardó la clave")
	}
	if ops := a.operacionesClave(); len(ops) != 0 {
		t.Fatalf("un rechazo auditó un cambio de la clave: %v", ops)
	}

	// Carga, cambio y borrado: 204, estado sin la clave y una auditoría por paso.
	pasos := []struct {
		nombre, metodo, ruta, cuerpo, estado string
	}{
		{"carga", "PUT", "/api/ia/clave", `{"clave":"` + centinelaDIS16 + `","pin":"` + pinBueno + `"}`, servicio.ClaveConfigurada},
		{"cambio", "PUT", "/api/ia/clave", `{"clave":"` + centinelaDIS16b + `","pin":"` + pinBueno + `"}`, servicio.ClaveConfigurada},
		{"borrado", "POST", "/api/ia/clave/borrar", `{"pin":"` + pinBueno + `"}`, servicio.ClaveFalta},
	}
	for _, p := range pasos {
		if s, b := a.pedir(p.metodo, p.ruta, p.cuerpo); s != http.StatusNoContent || len(b) != 0 {
			t.Fatalf("%s = %d %q; quiero 204 sin cuerpo", p.nombre, s, b)
		}
		if e := a.estado(); e.Clave != p.estado {
			t.Errorf("después de %s, clave = %q; quiero %q", p.nombre, e.Clave, p.estado)
		}
	}
	want := []string{"cargada/api", "reemplazada/api", "borrada/api"}
	if got := a.operacionesClave(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("auditoría = %v; quiero %v", got, want)
	}

	// Borrar con PIN mal no borra ni audita (después de volver a cargarla).
	a.pedir("PUT", "/api/ia/clave", `{"clave":"`+centinelaDIS16+`","pin":"`+pinBueno+`"}`)
	if s, _ := a.pedir("POST", "/api/ia/clave/borrar", `{"pin":"0000"}`); s != http.StatusForbidden {
		t.Errorf("borrar con PIN mal = %d; quiero 403", s)
	}
	if !a.hayClave() {
		t.Error("borrar con PIN mal borró la clave")
	}

	// RNF-04: ninguna de las dos claves en respuestas, log ni auditoría.
	var detalles string
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT coalesce(group_concat(detalle_json, '|'), '') FROM log_auditoria").Scan(&detalles); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{centinelaDIS16, centinelaDIS16b} {
		if strings.Contains(a.respuestas.String(), c) {
			t.Errorf("una respuesta trae la clave %q", c)
		}
		if strings.Contains(a.log.String(), c) {
			t.Errorf("el log trae la clave %q", c)
		}
		if strings.Contains(detalles, c) {
			t.Errorf("log_auditoria trae la clave %q", c)
		}
	}
}

// RN-21: sin la sesión del dispositivo (ruta fuera de sesion.Exigir) no se pide el PIN ni se guarda nada.
func TestClavePorPantalla_SinSesion(t *testing.T) {
	a, sinSesion := nuevaAPIReal(t)
	r := httptest.NewRequestWithContext(t.Context(), "PUT", "/api/ia/clave", strings.NewReader(`{"clave":"`+centinelaDIS16+`","pin":"`+pinBueno+`"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	sinSesion.ServeHTTP(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("sin sesión = %d %s; quiero 500", w.Code, w.Body.Bytes())
	}
	if a.hayClave() || len(a.operacionesClave()) != 0 {
		t.Error("sin sesión se guardó o auditó la clave")
	}
	if strings.Contains(w.Body.String(), centinelaDIS16) || strings.Contains(a.log.String(), centinelaDIS16) {
		t.Error("la clave salió en la respuesta o el log")
	}
}
