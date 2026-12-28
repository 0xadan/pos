package wsaa_test

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/wsaa"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/registro"
)

// RF-09 RNF-04 (auditoría 2026-12-26, B-039): el pedido de acceso firmado con el certificado no se reenvía a otra
// dirección. Ante una redirección (307 y 308 repiten el cuerpo), el cliente corta y devuelve error, igual que WSFEv1.
func TestClienteWSAA_NoSigueRedirecciones_B039(t *testing.T) {
	par := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	cred := dominio.Credencial{CertPEM: par.CertPEM, ClavePEM: registro.Secreto(par.ClavePEM)}
	tra, err := dominio.ArmarTRA("wsfe", fiscaltest.Ahora)
	if err != nil {
		t.Fatal(err)
	}
	for _, codigo := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect, http.StatusFound} {
		var llegaron atomic.Int32
		otro := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			llegaron.Add(1)
			_, _ = w.Write([]byte(respuestaOK(tokenWS, signWS)))
		}))
		arca := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, otro.URL, codigo)
		}))
		ta, err := wsaa.NuevoCliente(arca.URL).ConTimeout(3*time.Second).LoginCms(t.Context(), cred, "wsfe", tra)
		arca.Close()
		otro.Close()
		if err == nil || len(ta.Token) != 0 {
			t.Errorf("con %d: aceptó el acceso que dio otra dirección (err = %v)", codigo, err)
		}
		if n := llegaron.Load(); n != 0 {
			t.Errorf("con %d: el pedido firmado llegó %d vez a otra dirección; quiero 0", codigo, n)
		}
	}
}
