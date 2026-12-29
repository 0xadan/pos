// T-AND1-01, ronda 1 de F4: avisos a la PC al vincular (CP-103) y alta y baja con la auditoría fallando (RN-21).
package sesion_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// CP-103: la PC se entera del alta y de que el quinto código malo anuló el código; antes, de nada.
func TestVincular_Avisos(t *testing.T) {
	e := nuevoEntornoCel(t)
	pub := &publicadorFalso{}
	mux := http.NewServeMux()
	sesion.RutasCelular(e.cel, e.usu, pub, nil)(mux)
	h := servidor.ProtegerOrigenDe("pc.prueba.ts.net", origenPrueba, mux, nil)
	vincular := func(codigo registro.Secreto, quiero int) {
		t.Helper()
		b, err := json.Marshal(map[string]string{"codigo": string(codigo), "nombre": "Celu"})
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequestWithContext(t.Context(), "POST", origenPrueba+"/api/celular/vincular", bytes.NewReader(b))
		r.Header.Set("Origin", origenPrueba)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != quiero {
			t.Fatalf("vincular = %d %s; quiero %d", w.Code, w.Body, quiero)
		}
	}
	bueno := e.cod.Nuevo().Codigo
	for range 4 {
		vincular(otroCodigo(bueno), http.StatusForbidden)
	}
	if a := pub.vaciar(); len(a) != 0 {
		t.Errorf("con 4 códigos malos avisó %v", a)
	}
	vincular(otroCodigo(bueno), http.StatusForbidden)
	if a := pub.vaciar(); len(a) != 1 || a[0] != "dispositivos_cambio {}" {
		t.Errorf("con el quinto avisó %v; quiero uno", a)
	}
	vincular(bueno, http.StatusForbidden) // anulado
	if a := pub.vaciar(); len(a) != 0 {
		t.Errorf("con el código ya anulado avisó %v", a)
	}
	vincular(e.cod.Nuevo().Codigo, http.StatusCreated)
	if a := pub.vaciar(); len(a) != 1 || a[0] != "dispositivos_cambio {}" {
		t.Errorf("con el alta avisó %v; quiero uno", a)
	}
}

// romperAuditoria hace fallar toda fila de auditoría de esa acción; devuelve cómo arreglarlo.
func (e *entornoCel) romperAuditoria(accion string) (arreglar func()) {
	e.ejecutar("CREATE TRIGGER falla_prueba BEFORE INSERT ON log_auditoria WHEN NEW.accion = '" + accion +
		"' BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END")
	return func() { e.ejecutar("DROP TRIGGER falla_prueba") }
}

func TestVincular_SinAuditoriaNoHayAlta(t *testing.T) {
	e := nuevoEntornoCel(t)
	cod := e.cod.Nuevo().Codigo
	arreglar := e.romperAuditoria(sesion.AccionDispositivoVinculado)
	if v, err := e.cel.Vincular(t.Context(), cod, "Celu"); err == nil || v.Token != "" {
		t.Fatalf("vinculó sin auditar: %+v, %v", v.Dispositivo, err)
	}
	if n := e.contar(contarPWA); n != 0 {
		t.Errorf("quedaron %d celulares", n)
	}
	arreglar()
	if _, err := e.cel.Vincular(t.Context(), cod, "Celu"); err != nil {
		t.Errorf("el mismo código ya no sirve: %v", err)
	}
}

func TestBaja_SinAuditoriaNoHayBaja(t *testing.T) {
	e := nuevoEntornoCel(t)
	v := e.vincular("Celu")
	e.romperAuditoria(sesion.AccionDispositivoRevocado)
	if err := e.cel.Baja(t.Context(), v.Dispositivo.ID, usuarios.Autorizacion{AutorizadoPor: e.dueno}, e.dueno, e.caja); err == nil {
		t.Fatal("dio de baja sin auditar")
	}
	if _, err := e.svc.Verificar(t.Context(), v.Token); err != nil {
		t.Errorf("el celular perdió la sesión: %v", err)
	}
	if len(e.desc.cerrados()) != 0 || len(e.olv.ids) != 0 {
		t.Errorf("cortó %v, olvidó %v", e.desc.cerrados(), e.olv.ids)
	}
}
