package servicio_test

import (
	"context"
	"errors"
	"testing"

	"pos/backend/internal/hardware"
	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

type duenoFalso struct{ sinPIN []usuarios.Solicitud }

func (duenoFalso) Dueno(context.Context) (usuarios.Usuario, error) {
	return usuarios.Usuario{ID: 1}, nil
}

func (d *duenoFalso) RequierePIN(_ context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error) {
	d.sinPIN = append(d.sinPIN, s)
	return usuarios.Autorizacion{AutorizadoPor: 1}, nil
}

type auditorFalso struct {
	entradas []auditoria.Entrada
	err      error
}

func (a *auditorFalso) RegistrarSolo(_ context.Context, e auditoria.Entrada) (int64, error) {
	a.entradas = append(a.entradas, e)
	return 1, a.err
}

// RF-39 RN-21: si la impresora no responde hay un error y nada queda para después; con un envío incierto, se audita.
func TestPanelCajonSinRespuesta_RF39(t *testing.T) {
	e := nuevoEntornoHW(t, dominio.ConfigImpresora{Columnas: 48, CajonPin: 2})
	mod, err := hardware.Nuevo(e.deps)
	if err != nil {
		t.Fatal(err)
	}
	dueno, aud := &duenoFalso{}, &auditorFalso{}
	panel := mod.Panel(func() bool { return true }, dueno, aud)
	ctx := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: 1})

	e.imp.FallarProximos(servicio.ErrNoEnviado)
	if err := panel.AbrirCajon(ctx, "1234", nil); !errors.Is(err, servicio.ErrNoEnviado) {
		t.Fatalf("err = %v; quiero ErrNoEnviado", err)
	}
	if e.imp.Intentos() != 1 || len(aud.entradas) != 0 {
		t.Fatalf("intentos = %d, auditoría = %d; quiero 1 y 0", e.imp.Intentos(), len(aud.entradas))
	}
	var eventos int
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM outbox").Scan(&eventos); err != nil || eventos != 0 {
		t.Fatalf("outbox = %d (%v); el cajón no puede quedar encolado", eventos, err)
	}

	e.imp.FallarProximos(servicio.ErrIncierto)
	if err := panel.AbrirCajon(ctx, "1234", nil); !errors.Is(err, servicio.ErrIncierto) || len(aud.entradas) != 1 {
		t.Fatalf("incierto: err = %v, auditoría = %d", err, len(aud.entradas))
	}
	if dueno.sinPIN[0].SiemprePIN { // propuesta 0142: con el Dueño verificado no se pide
		t.Error("el cajón no tiene que exigir el PIN al Dueño verificado")
	}

	aud.err = errors.New("disco")
	if err := panel.AbrirCajon(ctx, "1234", nil); !errors.Is(err, servicio.ErrCajonSinRegistrar) {
		t.Fatalf("sin auditar: err = %v", err)
	}
}

// impresoraTrabada no devuelve el primer envío hasta que se cierra soltar.
type impresoraTrabada struct{ entro, soltar chan struct{} }

func (i impresoraTrabada) Enviar(context.Context, []byte) error {
	i.entro <- struct{}{}
	<-i.soltar
	return nil
}

// Una sola prueba del panel a la vez: las demás no se encolan detrás.
func TestPanelUnaPruebaALaVez_RF39(t *testing.T) {
	e := nuevoEntornoHW(t, dominio.ConfigImpresora{Columnas: 48, CajonPin: 2})
	imp := impresoraTrabada{entro: make(chan struct{}, 8), soltar: make(chan struct{})}
	e.deps.Impresora = imp
	mod, err := hardware.Nuevo(e.deps)
	if err != nil {
		t.Fatal(err)
	}
	aud := &auditorFalso{}
	panel := mod.Panel(func() bool { return true }, &duenoFalso{}, aud)
	ctx := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: 1})

	primera := make(chan error, 1)
	go func() { primera <- panel.ImprimirPrueba(ctx) }()
	<-imp.entro
	if err := panel.ImprimirPrueba(ctx); !errors.Is(err, servicio.ErrPanelOcupado) {
		t.Errorf("segunda prueba: %v; quiero ErrPanelOcupado", err)
	}
	if err := panel.AbrirCajon(ctx, "1234", nil); !errors.Is(err, servicio.ErrPanelOcupado) || len(aud.entradas) != 0 {
		t.Errorf("cajón durante la prueba: %v, auditoría %d", err, len(aud.entradas))
	}
	close(imp.soltar)
	if err := <-primera; err != nil {
		t.Fatal(err)
	}
	if err := panel.ImprimirPrueba(ctx); err != nil {
		t.Errorf("después: %v", err)
	}
}
