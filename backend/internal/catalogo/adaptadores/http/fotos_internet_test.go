// RF-12 y RF-56 (ADR 0135): /api/fotos-internet y el descarte, solo para el Dueño. Fuente de guion: nada sale a
// la red.
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"

	"pos/backend/internal/catalogo/adaptadores/falso"
	catalogohttp "pos/backend/internal/catalogo/adaptadores/http"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

type fuenteFotoFija struct{ url string }

func (fuenteFotoFija) Fuente() string { return dominio.FuenteCarrefour }

func (f fuenteFotoFija) Consultar(context.Context, string) (dominio.ResultadoEAN, error) {
	return dominio.ResultadoEAN{FotoURL: f.url}, nil
}

func apiFotosInternet(t *testing.T) (*api, int64) {
	t.Helper()
	a := nuevaAPI(t, true)
	a.svc.FijarFuentesFoto(fuenteFotoFija{"https://fotos.invalid/yerba.jpg"})
	p := id(t, a.pedir("POST", "/api/productos", a.yerba("9101")).quiere(t, 201).objeto(t))
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", p), map[string]any{
		"codigo": falso.EANEncontrado, "unidades_por_pack": 1, "precio_pack_centavos": nil,
	}).quiere(t, 201)
	t.Cleanup(a.svc.CerrarBusquedaFotos)
	return a, p
}

func estadoBusqueda(t *testing.T, r respuesta, buscando bool, revisados, total, porRevisar, sinBuscar int) {
	t.Helper()
	got := r.quiere(t, http.StatusOK).objeto(t)
	n := func(v int) json.Number { return json.Number(fmt.Sprint(v)) }
	quiero := map[string]any{"buscando": buscando, "revisados": n(revisados), "total": n(total),
		"sin_conexion": false, "por_revisar": n(porRevisar), "sin_buscar": n(sinBuscar)}
	if !reflect.DeepEqual(got, quiero) {
		t.Errorf("estado = %v; quiero %v", got, quiero)
	}
}

// RF-56 ADR 0135 (puntos 4 y 5): buscar, ver lo encontrado, detener y descartar.
func TestHTTP_FotosInternet_CaminoFeliz(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, p := apiFotosInternet(t)
		estadoBusqueda(t, a.pedir("GET", "/api/fotos-internet", nil), false, 0, 0, 0, 1)
		a.pedir("POST", "/api/fotos-internet/buscar", nil).quiere(t, http.StatusOK)
		synctest.Wait()
		estadoBusqueda(t, a.pedir("GET", "/api/fotos-internet", nil), false, 1, 1, 1, 0)

		lista := a.pedir("GET", "/api/fotos-internet/por-revisar?limite=10", nil).quiere(t, http.StatusOK)
		var got any
		if err := json.Unmarshal(lista.cuerpo, &got); err != nil {
			t.Fatal(err)
		}
		// La miniatura se le pide a este servidor: la dirección de afuera no viaja.
		var quiero any
		if err := json.Unmarshal([]byte(fmt.Sprintf(`[{"producto_id":%d,"nombre":"Yerba Playadito 1 kg","opciones":[{
			"codigo":%q,"url":"/api/catalogo/ean/%s/foto-sugerida?fuente=carrefour","fuente":"carrefour","licencia":%q,"enlace":""}]}]`,
			p, falso.EANEncontrado, falso.EANEncontrado, dominio.AtribucionDeFuenteEAN(dominio.FuenteCarrefour, "").Licencia)), &quiero); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, quiero) {
			t.Errorf("por revisar = %s", lista.cuerpo)
		}

		estadoBusqueda(t, a.pedir("POST", "/api/fotos-internet/detener", nil), false, 1, 1, 1, 0)
		a.pedir("POST", fmt.Sprintf("/api/productos/%d/foto/sugerida/descartar", p), nil).quiere(t, http.StatusNoContent)
		if got := a.pedir("GET", "/api/fotos-internet/por-revisar", nil).quiere(t, http.StatusOK); strings.TrimSpace(string(got.cuerpo)) != "[]" {
			t.Errorf("después de descartar = %s; quiero []", got.cuerpo)
		}
		estadoBusqueda(t, a.pedir("GET", "/api/fotos-internet", nil), false, 1, 1, 0, 0)
	})
}

type operadorFijo struct{ rol string }

func (o operadorFijo) OperadorDe(_ context.Context, disp int64) (operador.Operador, error) {
	return operador.Operador{UsuarioID: 2, Rol: o.rol, DispositivoID: disp}, nil
}

// RF-26 ADR 0135 (punto 4): un Cajero no entra a ninguna de las rutas; el Dueño sí.
func TestHTTP_FotosInternet_SoloDueno(t *testing.T) {
	rutas := []struct {
		metodo, ruta string
		dueno        int
	}{
		{"GET", "/api/fotos-internet", http.StatusOK},
		{"POST", "/api/fotos-internet/buscar", http.StatusOK},
		{"POST", "/api/fotos-internet/detener", http.StatusOK},
		{"GET", "/api/fotos-internet/por-revisar", http.StatusOK},
		{"POST", "/api/productos/%d/foto/sugerida/descartar", http.StatusNoContent},
	}
	synctest.Test(t, func(t *testing.T) {
		a, p := apiFotosInternet(t)
		mux := servidor.NuevoMux("v-prueba", catalogohttp.Rutas(a.svc))
		for _, c := range rutas {
			ruta := strings.Replace(c.ruta, "%d", fmt.Sprint(p), 1)
			for rol, quiero := range map[string]int{"CAJERO": http.StatusForbidden, "DUENO": c.dueno} {
				r := httptest.NewRequestWithContext(sesion.ConDispositivo(t.Context(), cajaPC), c.metodo, ruta, nil)
				w := httptest.NewRecorder()
				permisos.Aplicar(operadorFijo{rol}, mux).ServeHTTP(w, r)
				if w.Code != quiero || (rol == "CAJERO" && !strings.Contains(w.Body.String(), `"sin_permiso"`)) {
					t.Errorf("%s %s como %s: %d %s; quiero %d", c.metodo, ruta, rol, w.Code, w.Body, quiero)
				}
			}
			synctest.Wait()
		}
	})
}
