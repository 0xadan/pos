package permisos

import (
	"context"
	"errors"
	"net/http"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

// Lo que puede pedir un celular (T-AND1-01). Al revés que en la caja, está cerrado por defecto: un patrón que no está en
// Celular no se atiende, ni al Dueño.

// Acceso es lo que pide una ruta abierta al celular. El cero es «no está abierta».
type Acceso int

const (
	Publica     Acceso = iota + 1 // sin vincular
	Vinculado                     // celular vinculado, con o sin operador
	ConOperador                   // Cajero o Dueño elegido
	SoloDueno                     // Dueño con su llave
)

// Celular son los patrones exactos del mux abiertos al celular.
var Celular = map[string]Acceso{
	"GET /{$}":                         Publica,
	"GET /assets/":                     Publica,
	"GET /sw.js":                       Publica,
	"GET /celular/{archivo}":           Publica,
	"POST /api/celular/vincular":       Publica,
	"GET /api/celular/sesion":          Vinculado,
	"GET /api/celular/personas":        Vinculado,
	"POST /api/celular/operador":       Vinculado,
	"POST /api/celular/operador/salir": Vinculado,
	"GET /ws":                          Vinculado,
}

// EncabezadoLlave lleva la llave del Dueño que devolvió su PIN.
const EncabezadoLlave = sesion.EncabezadoLlave

const (
	msjNoVinculado    = "Este celular no está vinculado. Pedile un código al Dueño."
	msjSinOperador    = "Elegí quién sos y poné tu PIN."
	msjNoDesdeCelular = "Eso se hace en la PC del local."
)

// UsuariosCelular es lo que el middleware del celular necesita (lo cumple *usuarios.Servicio).
type UsuariosCelular interface {
	OperadorCelular(ctx context.Context, dispositivoID int64, llave registro.Secreto) (operador.Operador, error)
}

// AplicarCelular envuelve al mux de la entrada de celulares. Va detrás de sesion.IdentificarCelular. rutas es Celular
// (se recibe para probar los accesos que todavía no tienen rutas). Solo ConOperador y SoloDueno miran al operador: así
// Vinculado y /ws no reinician los 15 minutos del Dueño.
func AplicarCelular(u UsuariosCelular, rutas map[string]Acceso, mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, patron := mux.Handler(r)
		acceso := rutas[patron]
		if acceso == Publica {
			mux.ServeHTTP(w, r)
			return
		}
		d, ok := sesion.DispositivoDe(r.Context())
		if !ok || d.Tipo != sesion.TipoPWA {
			servidor.ResponderError(w, http.StatusUnauthorized, "celular_no_vinculado", msjNoVinculado)
			return
		}
		switch acceso {
		case Vinculado:
			mux.ServeHTTP(w, r)
			return
		case ConOperador, SoloDueno:
		default:
			servidor.ResponderError(w, http.StatusForbidden, "no_desde_celular", msjNoDesdeCelular)
			return
		}
		op, err := u.OperadorCelular(r.Context(), d.ID, registro.Secreto(r.Header.Get(EncabezadoLlave)))
		switch {
		case errors.Is(err, operador.ErrSinOperador):
			servidor.ResponderError(w, http.StatusForbidden, "sin_operador", msjSinOperador)
			return
		case err != nil:
			servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
			return
		case acceso == SoloDueno && op.Rol != operador.RolDueno:
			servidor.ResponderError(w, http.StatusForbidden, "sin_permiso", msjSinPermiso)
			return
		}
		r = r.WithContext(operador.Con(r.Context(), op))
		if op.Rol == operador.RolDueno {
			mux.ServeHTTP(w, r)
			return
		}
		// Cualquier rol que no sea el Dueño recibe lo del Cajero.
		atenderCajero(w, r, mux, patron)
	})
}
