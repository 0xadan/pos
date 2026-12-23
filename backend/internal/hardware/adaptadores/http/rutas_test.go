package http_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pos/backend/internal/hardware"
	"pos/backend/internal/hardware/adaptadores/falso"
	hardwarehttp "pos/backend/internal/hardware/adaptadores/http"
	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

type dueno struct{}

func (dueno) Dueno(context.Context) (usuarios.Usuario, error) { return usuarios.Usuario{ID: 1}, nil }
func (dueno) RequierePIN(context.Context, usuarios.Solicitud) (usuarios.Autorizacion, error) {
	return usuarios.Autorizacion{AutorizadoPor: 1}, nil
}

type sinAuditoria struct{}

func (sinAuditoria) RegistrarSolo(context.Context, auditoria.Entrada) (int64, error) {
	return 0, errors.New("disco")
}

// RN-21: si no se pudo auditar, el aviso no afirma que el cajón se abrió cuando no se sabe.
func TestCajonSinAuditar_MensajeSegunEnvio(t *testing.T) {
	for _, c := range []struct {
		falla           error
		contiene, evita string
	}{
		{nil, "El cajón se abrió", "No se sabe"},
		{servicio.ErrIncierto, "No se sabe si el cajón se abrió", "El cajón se abrió pero"},
	} {
		imp := falso.NuevaImpresora("")
		imp.FallarProximos(c.falla)
		mod, err := hardware.Nuevo(servicio.Dependencias{
			Impresora:  imp,
			Fuente:     struct{ servicio.FuenteTicket }{},
			FuenteCaja: struct{ servicio.FuenteCaja }{},
			Avisador:   struct{ servicio.Avisador }{},
			Config:     dominio.ConfigImpresora{Columnas: 48, CajonPin: 2},
			Reloj:      reloj.Sistema{},
		})
		if err != nil {
			t.Fatal(err)
		}
		mux := http.NewServeMux()
		log := slog.New(slog.NewTextHandler(io.Discard, nil))
		hardwarehttp.Rutas(mod.Panel(func() bool { return true }, dueno{}, sinAuditoria{}), log)(mux)
		req := httptest.NewRequest("POST", "/api/impresora/cajon", strings.NewReader(`{"pin":"1234"}`))
		req = req.WithContext(sesion.ConDispositivo(req.Context(), sesion.Dispositivo{ID: 1}))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		cuerpo := w.Body.String()
		if w.Code != http.StatusInternalServerError || !strings.Contains(cuerpo, c.contiene) || strings.Contains(cuerpo, c.evita) {
			t.Errorf("envío %v: %d %s", c.falla, w.Code, cuerpo)
		}
	}
}
