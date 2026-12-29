package sesion

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// Hay dos entradas (T-AND1-01): la local, de la caja, con Exigir y la cookie pos_sesion, que rechaza los celulares; y
// la de celulares, con IdentificarCelular y su propia cookie, que acepta solo celulares.

// TipoPWA es el tipo de dispositivo de un celular vinculado.
const TipoPWA = "PWA"

// NombreCookieCelular es la cookie del celular. El prefijo __Host- la ata a ese host, con Secure y Path=/.
const NombreCookieCelular = "__Host-pos_celular"

// nombreCookieCelularLocal se usa sobre http en 127.0.0.1 (desarrollo y e2e), donde __Host- no vale.
const nombreCookieCelularLocal = "pos_celular"

// NombreCookieDe devuelve el nombre de la cookie del celular para ese origen.
func NombreCookieDe(origen string) string {
	if strings.HasPrefix(origen, "http://127.0.0.1:") {
		return nombreCookieCelularLocal
	}
	return NombreCookieCelular
}

// IdentificarCelular pone en el contexto el celular de la cookie, si su token es el de un dispositivo PWA activo. No
// rechaza: el 401 lo decide permisos.AplicarCelular, que sabe qué rutas son públicas. Nunca registra la cookie.
func IdentificarCelular(v Verificador, cookie string, h http.Handler, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookie)
		if err != nil || c.Value == "" {
			h.ServeHTTP(w, r)
			return
		}
		d, err := v.Verificar(r.Context(), registro.Secreto(c.Value))
		switch {
		case errors.Is(err, ErrSinSesion):
			h.ServeHTTP(w, r)
		case err != nil:
			logger.Error("sesión: no se pudo verificar el celular", "error", err)
			servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
		case d.Tipo != TipoPWA:
			h.ServeHTTP(w, r)
		default:
			h.ServeHTTP(w, r.WithContext(ConDispositivo(r.Context(), d)))
		}
	})
}
