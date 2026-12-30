// T-NUE-154, RN-03, RN-21, RN-23: dos cobros a la vez y los límites del control. SQLite temporal, Mercado Pago y ARCA falsos.
package servicio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

// pagosEnElMedio corre algo una sola vez, justo después del control previo y antes de la transacción del cobro.
type pagosEnElMedio struct {
	servicio.Pagos
	trasParecidas   func()
	todaviaNoEspera bool // el control previo ve que la transferencia no es de nadie
}

func (p *pagosEnElMedio) TransferenciasParecidas(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde time.Time, sinUnir bool) ([]dominio.TransferenciaParecida, error) {
	out, err := p.Pagos.TransferenciasParecidas(ctx, q, cuentaID, monto, desde, sinUnir)
	if g := p.trasParecidas; g != nil {
		p.trasParecidas = nil
		g()
	}
	return out, err
}

func (p *pagosEnElMedio) EsperaEleccion(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error) {
	if p.todaviaNoEspera {
		p.todaviaNoEspera = false
		return false, nil
	}
	return p.Pagos.EsperaEleccion(ctx, q, idExterno)
}

func (e *entornoNC) efectivo(monto int64) dominio.TramoCobro {
	return dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: dinero.Centavos(monto), EfectivoRecibidoCentavos: cent(monto)}
}

// enElCelular abre el mismo ticket en un celular.
func (e *entornoNC) enElCelular() context.Context {
	e.t.Helper()
	e.agregarCelular()
	ctx := sesion.ConDispositivo(e.t.Context(), celular)
	if _, err := e.pos.EscanearCodigo(ctx, servicio.EscanearPedido{Codigo: codTransf, Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
		e.t.Fatal(err)
	}
	return ctx
}

// La PC y un celular cobran a mano a la vez: el celular entra después del control previo de la PC.
func TestTransferenciaRepetida_PCyCelularALaVez_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	otra := e.enElCelular()
	entro := false
	e.pos.ConPagos(&pagosEnElMedio{Pagos: pospagos.Nuevo(e.pagos), trasParecidas: func() {
		entro = true
		if _, err := e.pos.CobrarTicket(otra, servicio.CobrarPedido{Tramos: []dominio.TramoCobro{e.transfManual(totalTransf)}}); err != nil {
			t.Errorf("el celular: %v", err)
		}
	}})
	if _, err := e.aMano(); codigoPos(err) != "transferencia_repetida" {
		t.Errorf("la PC = %v; quiero transferencia_repetida", err)
	}
	if !entro {
		t.Fatal("el celular no llegó a cobrar en el medio")
	}
	e.quieroVentasYFacturas(1, 1)
}

// La transferencia pasa a ser candidata de A entre el control previo de B y su transacción: también pide el PIN.
func TestTransferenciaRepetida_EmpiezaAEsperarEnElMedio_PidePIN_TNUE154(t *testing.T) {
	e := conPagoQueEspera(t)
	e.abrirTransferencia()
	e.reloj.Avanzar(3 * time.Second)
	e.seguir()
	quieroIDs(t, e.actual(), 9001)
	ctx, _ := e.marta()
	p := servicio.PedidoConfirmarTransferencia{PagoID: 9001}
	_, err := e.pos.ConfirmarTransferencia(ctx, p)
	p.TransferenciasVistas = clavesParecidas(t, err)
	previo := &pagosEnElMedio{Pagos: pospagos.Nuevo(e.pagos), todaviaNoEspera: true}
	e.pos.ConPagos(previo)
	if _, err := e.pos.ConfirmarTransferencia(ctx, p); codigoPos(err) != "pin_requerido" {
		t.Errorf("confirmar = %v; quiero pin_requerido", err)
	}
	if previo.todaviaNoEspera {
		t.Fatal("no pasó por el control previo")
	}
	e.pasaElPoller()
	e.quiero("sin el PIN", 1, 1, 1)
}

// Límites del tramo ya cobrado de una venta que sigue abierta.
func TestTransferenciaRepetida_TramoSinCerrar_Limites_TNUE154(t *testing.T) {
	const parte = 800_000
	casos := map[string]struct {
		sinAprobar bool
		menos      int64
		pasa       time.Duration
		pregunta   bool
	}{
		"igual":                  {pasa: time.Minute, pregunta: true},
		"a las 12 horas justas":  {pasa: 12 * time.Hour, pregunta: true},
		"pasadas las 12 horas":   {pasa: 12*time.Hour + time.Second},
		"un centavo menos":       {pasa: time.Minute, menos: 1},
		"todavía no se confirmó": {pasa: time.Second, sinAprobar: true},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoNC(t, true)
			otra := e.enElCelular()
			e.escanear(codTransf, 1)
			desde := e.reloj.Ahora()
			e.iniciarTransf(e.cuentaT, parte)
			if !c.sinAprobar {
				e.mpp.agregar(e.pago(7008, e.reloj.Ahora(), parte))
				e.reloj.Avanzar(5 * time.Second)
				e.seguir()
				if _, err := e.confirmar(7008); err != nil {
					t.Fatal(err)
				}
			}
			e.irA(desde.Add(c.pasa))
			monto := parte - c.menos
			_, err := e.pos.CobrarTicket(otra, servicio.CobrarPedido{Tramos: []dominio.TramoCobro{e.transfManual(monto), e.efectivo(totalTransf - monto)}})
			if !c.pregunta {
				if err != nil {
					t.Fatalf("err = %v; no tenía que preguntar", err)
				}
				return
			}
			r, ok := errors.AsType[*dominio.TransferenciaRepetida](err)
			if !ok || len(r.Parecidas) != 1 || r.Parecidas[0].AMano {
				t.Fatalf("err = %v; quiero una parecida que no es a mano", err)
			}
		})
	}
}

// Una transferencia con su ID no se confunde con el tramo que otra venta abierta ya cobró con otro ID.
func TestTransferenciaRepetida_TramoSinCerrar_ConID_NoPregunta_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	otra := e.enElCelular()
	const parte = 800_000
	e.escanear(codTransf, 1)
	e.iniciarTransf(e.cuentaT, parte)
	e.mpp.agregar(e.pago(7008, e.reloj.Ahora(), parte))
	e.reloj.Avanzar(5 * time.Second)
	e.seguir()
	if _, err := e.confirmar(7008); err != nil {
		t.Fatal(err)
	}
	p := e.pedido()
	p.MontoCentavos = parte
	if _, err := e.pos.IniciarCobroTransferencia(otra, p); err != nil {
		t.Fatal(err)
	}
	e.mpp.agregar(e.pago(7009, e.reloj.Ahora(), parte))
	e.reloj.Avanzar(5 * time.Second)
	e.seguir()
	if _, err := e.pos.ConfirmarTransferencia(otra, servicio.PedidoConfirmarTransferencia{PagoID: 7009}); err != nil {
		t.Fatalf("confirmar = %v; no tenía que preguntar", err)
	}
}

// Con dos transferencias en el mismo cobro se miran las dos.
func TestTransferenciaRepetida_LaSegundaDelCobro_TNUE154(t *testing.T) {
	const primera, repetida = 200_000, 300_000
	e := nuevoEntornoNC(t, true)
	e.escanear(codTransf, 1)
	v := e.cobrar(e.transfManual(repetida), e.efectivo(totalTransf-repetida))
	e.reloj.Avanzar(time.Minute)
	e.escanear(codTransf, 1)
	_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		e.transfEn(e.cuenta2, primera), e.transfManual(repetida), e.efectivo(totalTransf - primera - repetida)}})
	r, ok := errors.AsType[*dominio.TransferenciaRepetida](err)
	if !ok || len(r.Parecidas) != 1 || r.Parecidas[0].NumeroTicket == nil || *r.Parecidas[0].NumeroTicket != v.Venta.NumeroTicket {
		t.Fatalf("err = %v; quiero una sola parecida, el ticket %d", err, v.Venta.NumeroTicket)
	}
}

// El tope de antigüedad es el que está configurado, no siempre 12 horas.
func TestTransferenciaRepetida_TopeConfigurado_TNUE154(t *testing.T) {
	for pasa, pregunta := range map[time.Duration]bool{time.Hour: true, time.Hour + time.Second: false} {
		t.Run(pasa.String(), func(t *testing.T) {
			e := nuevoEntornoNC(t, true)
			e.cfg.Ventana.TicketMax = time.Hour
			if _, err := e.aMano(); err != nil {
				t.Fatal(err)
			}
			e.reloj.Avanzar(pasa)
			_, err := e.aMano()
			if pregunta && codigoPos(err) != "transferencia_repetida" || !pregunta && err != nil {
				t.Fatalf("err = %v; ¿pregunta? %v", err, pregunta)
			}
		})
	}
}
