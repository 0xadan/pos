// Package permisos aplica los permisos del Cajero (RF-26 PC-4, RF-32): pone el
// operador en el contexto, veda rutas del Dueño y saca costos y márgenes de lo
// que ve o manda el Cajero. Se conecta así:
// ProtegerOrigen(Exigir(permisos.Aplicar(usuarios, mux))).
package permisos

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

const (
	rutaWS            = "/ws"
	patronProdRapido  = "POST /api/caja/ticket/producto-rapido"
	claveCostoCentavo = "costo_centavos"

	msjSinPermiso       = "Esto lo puede hacer solo el Dueño."
	msjSinPermisoCostos = "Los costos y márgenes los carga solo el Dueño."
	msjErrorInterno     = "Algo falló. Probá de nuevo."
)

// Usuarios es lo que el middleware necesita (lo cumple *usuarios.Servicio).
type Usuarios interface {
	OperadorDe(ctx context.Context, dispositivoID int64) (operador.Operador, error)
}

// Aplicar envuelve al mux. Solo actúa si hay un dispositivo en el contexto
// (rutas protegidas por sesion.Exigir).
func Aplicar(u Usuarios, mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, ok := sesion.DispositivoDe(r.Context())
		if !ok {
			mux.ServeHTTP(w, r)
			return
		}
		op, err := u.OperadorDe(r.Context(), d.ID)
		if err != nil {
			servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
			return
		}
		r = r.WithContext(operador.Con(r.Context(), op))
		switch {
		case op.Rol == operador.RolDueno, op.Rol == operador.RolCajero && r.URL.Path == rutaWS:
			mux.ServeHTTP(w, r)
		case op.Rol == operador.RolCajero:
			_, patron := mux.Handler(r)
			atenderCajero(w, r, mux, patron)
		default: // la caja falla cerrada: un Encargado u otro rol no entra ni a /ws (RN-30)
			servidor.ResponderError(w, http.StatusForbidden, "sin_permiso", msjSinPermiso)
		}
	})
}

// atenderCajero es lo que se le aplica al Cajero en las dos entradas: las rutas vedadas, el rechazo de costos en lo que
// manda y el filtro de costos en lo que recibe.
func atenderCajero(w http.ResponseWriter, r *http.Request, mux *http.ServeMux, patron string) {
	if Vedadas[patron] {
		servidor.ResponderError(w, http.StatusForbidden, "sin_permiso", msjSinPermiso)
		return
	}
	if r.Body != nil && r.Body != http.NoBody {
		cuerpo, err := io.ReadAll(io.LimitReader(r.Body, servidor.MaxCuerpo+1))
		if err != nil {
			servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", "Los datos enviados no son válidos.")
			return
		}
		if len(cuerpo) <= servidor.MaxCuerpo && traeCostos(cuerpo, patron == patronProdRapido) {
			servidor.ResponderError(w, http.StatusForbidden, "sin_permiso_costos", msjSinPermisoCostos)
			return
		}
		// Se devuelve el cuerpo entero (lo ya leído más el resto, si era grande).
		r.Body = struct {
			io.Reader
			io.Closer
		}{io.MultiReader(bytes.NewReader(cuerpo), r.Body), r.Body}
	}
	fw := &filtrador{ResponseWriter: w, sacar: esClaveCosto}
	mux.ServeHTTP(fw, r)
	fw.terminar()
}

// traeCostos dice si el JSON trae una clave de ClavesCosto con valor no nulo.
// En producto-rapido, costo_centavos = 0 vale como null (supuesto 14).
func traeCostos(cuerpo []byte, cerosOk bool) bool {
	var v any
	dec := json.NewDecoder(bytes.NewReader(cuerpo))
	dec.UseNumber()
	if dec.Decode(&v) != nil {
		return false // el manejador lo rechaza como siempre
	}
	return buscarCostos(v, cerosOk)
}

func buscarCostos(v any, cerosOk bool) bool {
	switch x := v.(type) {
	case map[string]any:
		for k, h := range x {
			if esClaveCosto(k) && h != nil {
				if n, ok := h.(json.Number); ok && cerosOk && strings.EqualFold(k, claveCostoCentavo) && n.String() == "0" {
					continue
				}
				return true
			}
			if buscarCostos(h, cerosOk) {
				return true
			}
		}
	case []any:
		for _, h := range x {
			if buscarCostos(h, cerosOk) {
				return true
			}
		}
	}
	return false
}
