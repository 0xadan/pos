// T-AND1-01 tanda 1: la entrada local (la caja) rechaza los tokens PWA
// (RNF-04; H2, H3). Usa solo lo que ya existe.
package sesion_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// dispositivoCon inserta un dispositivo activo de ese tipo con ese token.
func (e *entorno) dispositivoCon(nombre, tipo string, tok registro.Secreto) int64 {
	e.t.Helper()
	const f = "2026-12-01T12:00:00.000Z"
	r, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO dispositivo
		(nombre, tipo, token_hash, activo, created_at, updated_at) VALUES (?, ?, ?, 1, ?, ?)`,
		nombre, tipo, sesion.HashToken(tok), f, f)
	if err != nil {
		e.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	return id
}

// RNF-04: en el puerto local, la cookie de un celular no vale; CAJA y VISOR siguen igual.
func TestEntradaLocal_RechazaPWA(t *testing.T) {
	a := nuevaAPI(t, conPIN)
	a.dispositivoCon("Celu", "PWA", "token-celular")
	a.dispositivoCon("Visor", "VISOR", "token-visor")
	em := a.emparejar()
	pedir := func(ruta string, tok registro.Secreto) *httptest.ResponseRecorder {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, ruta, nil)
		r.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: string(tok)})
		w := httptest.NewRecorder()
		a.h.ServeHTTP(w, r)
		return w
	}
	for _, c := range []struct {
		nombre string
		tok    registro.Secreto
		pasa   bool
	}{{"CAJA", em.Token, true}, {"VISOR", "token-visor", true}, {"PWA", "token-celular", false}} {
		w := pedir("/api/x", c.tok)
		if c.pasa && w.Code != 200 {
			t.Errorf("%s: %d %s", c.nombre, w.Code, w.Body.String())
		}
		if !c.pasa && (w.Code != 401 || strings.TrimSpace(w.Body.String()) != cuerpoSinSesion) {
			t.Errorf("%s: %d %s; quiero 401 sin_sesion", c.nombre, w.Code, w.Body.String())
		}
	}
	w := pedir("/api/sesion", "token-celular")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"emparejado":false`) || len(w.Result().Cookies()) != 0 {
		t.Errorf("GET /api/sesion con PWA: %d %s; quiero emparejado=false y sin renovar la cookie", w.Code, w.Body.String())
	}
}
