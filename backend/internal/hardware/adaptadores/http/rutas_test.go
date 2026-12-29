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
	"time"

	"pos/backend/internal/hardware"
	"pos/backend/internal/hardware/adaptadores/falso"
	hardwarehttp "pos/backend/internal/hardware/adaptadores/http"
	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/outbox"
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

type ticketRoto struct{}

func (ticketRoto) DatosTicket(context.Context, int64) (dominio.DatosTicket, error) {
	return dominio.DatosTicket{}, errors.New("no se puede leer")
}

type avisadorMudo struct{}

func (avisadorMudo) Avisar(servicio.Aviso) {}

// RF-39 RF-47 (L9): al volver la conexión la caja pregunta por sus avisos; solo ve los suyos y sin sesión no ve ninguno.
func TestAvisosDeLaImpresora_SoloLosDeSuDispositivo(t *testing.T) {
	ahora := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	r := reloj.NuevoFalso(ahora)
	man, err := servicio.NuevosManejadores(servicio.Dependencias{
		Impresora: falso.NuevaImpresora(""), Fuente: ticketRoto{}, FuenteCaja: struct{ servicio.FuenteCaja }{}, Avisador: avisadorMudo{},
		Config: dominio.ConfigImpresora{Columnas: 48, CajonPin: 2}, Reloj: r,
	})
	if err != nil {
		t.Fatal(err)
	}
	ev := outbox.Evento{ID: 1, Tipo: servicio.EventoTicketImpresionPedida,
		Payload: []byte(`{"venta_id":9,"numero_ticket":44,"dispositivo_id":7,"vence_en":"2026-12-29T12:02:00Z"}`)}
	if _, err := man.Ticket().Manejar(t.Context(), ev); err == nil {
		t.Fatal("quería una falla que se reintenta")
	}
	r.Avanzar(3500 * time.Millisecond)
	mux := http.NewServeMux()
	hardwarehttp.Rutas(servicio.NuevoPanel(man, func() bool { return true }, dueno{}, sinAuditoria{}), slog.New(slog.DiscardHandler))(mux)
	pedir := func(disp int64) (int, string) {
		req := httptest.NewRequest("GET", "/api/impresora/avisos", nil)
		if disp != 0 {
			req = req.WithContext(sesion.ConDispositivo(req.Context(), sesion.Dispositivo{ID: disp}))
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w.Code, strings.TrimSpace(w.Body.String())
	}
	quiero := `{"avisos":[{"estado":"reintentando","objeto":"ticket","numero_ticket":44,"dispositivo_id":7,"mensaje":"No se pudo imprimir el ticket Nº 44. Reintentando…","hace_segundos":3}]}`
	if s, b := pedir(7); s != http.StatusOK || b != quiero {
		t.Errorf("su caja: %d %s; quiero %s", s, b, quiero)
	}
	if s, b := pedir(8); s != http.StatusOK || b != `{"avisos":[]}` {
		t.Errorf("otra caja: %d %s", s, b)
	}
	if s, b := pedir(0); s != http.StatusUnauthorized || strings.Contains(b, "44") {
		t.Errorf("sin dispositivo: %d %s", s, b)
	}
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
