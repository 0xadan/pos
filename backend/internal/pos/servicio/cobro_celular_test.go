// RF-23, RF-52, RN-13 (T-AND1-02, tanda 1; riesgos R1 y R9; ajustes 3 y 5): lo que se cobra desde un celular no abre el
// cajón, no imprime solo y no toca el visor de la caja. SQLite temporal y adaptadores falsos.
package servicio_test

import (
	"context"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

// celular vincula un dispositivo PWA.
func (e *entornoCobro) celular(nombre string) sesion.Dispositivo {
	e.t.Helper()
	f := db.Fecha(e.reloj.Ahora())
	r, err := e.base.Escritor().ExecContext(e.t.Context(),
		`INSERT INTO dispositivo (nombre, tipo, created_at, updated_at) VALUES (?, 'PWA', ?, ?)`, nombre, f, f)
	if err != nil {
		e.t.Fatal(err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		e.t.Fatal(err)
	}
	return sesion.Dispositivo{ID: id, Nombre: nombre, Tipo: sesion.TipoPWA}
}

// ctxCelular es el pedido de un celular operado por el Dueño.
func (e *entornoCobro) ctxCelular(d sesion.Dispositivo) context.Context {
	return operador.Con(sesion.ConDispositivo(e.t.Context(), d),
		operador.Operador{UsuarioID: e.dueno, Rol: operador.RolDueno, DispositivoID: d.ID, DuenoVerificado: true})
}

func (e *entornoCobro) escanearEn(ctx context.Context, cod string) dominio.Venta {
	e.t.Helper()
	v, err := e.pos.EscanearCodigo(ctx, servicio.EscanearPedido{Codigo: cod, Origen: dominio.OrigenLector, Multiplicador: 1})
	if err != nil {
		e.t.Fatalf("escanear %q: %v", cod, err)
	}
	return v
}

func (e *entornoQR) iniciarEn(ctx context.Context) servicio.CobroQR {
	e.t.Helper()
	c, err := e.pos.IniciarCobroQR(ctx, e.pedido()) // pedido trae imprimir = true
	if err != nil {
		e.t.Fatalf("IniciarCobroQR: %v", err)
	}
	return c
}

// sinTicketNiCajon exige que nada haya pedido el cajón ni el ticket (ni la factura en papel, que sale por el ticket).
func (e *entornoCobro) sinTicketNiCajon() {
	e.t.Helper()
	if n := e.contar(`SELECT count(*) FROM outbox WHERE evento IN ('CajonAperturaPedida', 'TicketImpresionPedida')`); n != 0 {
		e.t.Errorf("pedidos de cajón o ticket = %d; quiero 0", n)
	}
	if n := e.contar(`SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'
		AND (json_extract(payload_json, '$.imprimir') = 1 OR json_extract(payload_json, '$.abrir_cajon') = 1)`); n != 0 {
		e.t.Errorf("VentaConfirmada con imprimir o abrir_cajon = %d; quiero 0", n)
	}
}

func cobroEfectivo250() servicio.CobrarPedido {
	return servicio.CobrarPedido{Imprimir: ptr(true), Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 250_000, EfectivoRecibidoCentavos: cent(300_000)}}}
}

// R1, RF-23: efectivo desde el celular, con «imprimir» pedido y el modo «siempre». La PC sigue igual.
func TestCobroCelular_SinCajonNiImpresion(t *testing.T) {
	e := nuevoEntornoCobro(t, conModoImpresion("siempre", "imprimir"))
	e.registrarRepartidor(nil)
	e.prepararProducto("Yerba", 250_000, "7790000000017")
	cel := e.ctxCelular(e.celular("Celu de Ana"))

	e.escanearEn(cel, "7790000000017")
	res, err := e.pos.CobrarTicket(cel, cobroEfectivo250())
	if err != nil {
		t.Fatalf("CobrarTicket desde el celular: %v", err)
	}
	if res.VueltoCentavos != 50_000 || res.Imprimir {
		t.Errorf("vuelto = %d, imprimir = %v; quiero 50000 y false", res.VueltoCentavos, res.Imprimir)
	}
	for e.procesar() {
	}
	e.sinTicketNiCajon()

	e.escanear("7790000000017", 1)
	pc, err := e.pos.CobrarTicket(conCaja(t), cobroEfectivo250())
	if err != nil {
		t.Fatal(err)
	}
	if !pc.Imprimir {
		t.Error("la PC dejó de imprimir")
	}
	for e.procesar() {
	}
	for _, ev := range []string{"CajonAperturaPedida", "TicketImpresionPedida"} {
		if n := e.contar("SELECT count(*) FROM outbox WHERE evento = ?", ev); n != 1 {
			t.Errorf("%s desde la PC = %d; quiero 1", ev, n)
		}
	}
}

// Ajuste 3, RF-23: el intento de QR o transferencia de un celular nace sin impresión, y al confirmarse tampoco sale.
func TestCobroCelular_QRYTransferenciaNoImprimen(t *testing.T) {
	t.Run("QR confirmado por el poller", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		if err := e.pos.FijarImpresion("siempre", "imprimir"); err != nil {
			t.Fatal(err)
		}
		e.registrarRepartidor(nil)
		cel := e.ctxCelular(e.celular("Celu"))
		v := e.escanearEn(cel, "7791111111111")
		e.iniciarEn(cel)
		if n := e.contar("SELECT imprimir FROM intento_cobro"); n != 0 {
			t.Errorf("intento.imprimir = %d; quiero 0", n)
		}
		e.mp.fijar(func() { e.mp.status = "processed" })
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		for e.procesar() {
		}
		e.sinTicketNiCajon()
	})
	t.Run("transferencia: factura igual, sin papel", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		if err := e.pos.FijarImpresion("siempre", "imprimir"); err != nil {
			t.Fatal(err)
		}
		cel := e.ctxCelular(e.celular("Celu"))
		e.escanearEn(cel, codTransf)
		p := e.pedido()
		p.Receptor = dni()
		if _, err := e.pos.IniciarCobroTransferencia(cel, p); err != nil {
			t.Fatal(err)
		}
		if n := e.contar("SELECT imprimir FROM intento_cobro"); n != 0 {
			t.Errorf("intento.imprimir = %d; quiero 0", n)
		}
		t0 := e.reloj.Ahora()
		e.mpp.agregar(e.pago(5001, t0, totalTransf))
		e.reloj.Avanzar(5 * time.Second)
		e.seguir()
		if _, err := e.pos.ConfirmarTransferencia(cel, servicio.PedidoConfirmarTransferencia{PagoID: 5001}); err != nil {
			t.Fatal(err)
		}
		e.drenar()
		e.sinTicketNiCajon()
		if n := e.contar("SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11"); n != 1 {
			t.Errorf("facturas = %d; quiero 1 (RN-13)", n)
		}
	})
}

// R9, ajuste 5, RF-52: la caja tiene un ticket en el visor; nada de lo del celular lo pisa.
func TestCobroCelular_NoTocaElVisor(t *testing.T) {
	sinVisor := func(t *testing.T, e *entornoQR) {
		t.Helper()
		for _, tipo := range []string{"venta_visor", "cobro_visor", "ticket_visor"} {
			if av := e.avisos.de(tipo); len(av) != 0 {
				t.Errorf("%s desde el celular = %v; quiero ninguno", tipo, av)
			}
		}
	}
	preparar := func(t *testing.T) *entornoQR {
		e := nuevoEntornoQR(t)
		e.conVisor(true)
		e.escanear("7791111111111", 1) // el ticket de la caja
		return e
	}
	t.Run("efectivo", func(t *testing.T) {
		e := preparar(t)
		cel := e.ctxCelular(e.celular("Celu"))
		e.escanearEn(cel, "7791111111111")
		e.pos.AvisarVisor(cel)
		if _, err := e.pos.CobrarTicket(cel, servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)}}}); err != nil {
			t.Fatal(err)
		}
		sinVisor(t, e)
	})
	t.Run("QR confirmado por el poller", func(t *testing.T) {
		e := preparar(t)
		cel := e.ctxCelular(e.celular("Celu"))
		v := e.escanearEn(cel, "7791111111111")
		e.iniciarEn(cel)
		e.mp.fijar(func() { e.mp.status = "processed" })
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		sinVisor(t, e)
	})
	t.Run("transferencia", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.conVisor(true)
		e.escanear("7791111111111", 1)
		cel := e.ctxCelular(e.celular("Celu"))
		e.escanearEn(cel, codTransf)
		if _, err := e.pos.IniciarCobroTransferencia(cel, e.pedido()); err != nil {
			t.Fatal(err)
		}
		e.mpp.agregar(e.pago(5002, e.reloj.Ahora(), totalTransf))
		e.reloj.Avanzar(5 * time.Second)
		e.seguir()
		if _, err := e.pos.ConfirmarTransferencia(cel, servicio.PedidoConfirmarTransferencia{PagoID: 5002}); err != nil {
			t.Fatal(err)
		}
		sinVisor(t, e.entornoQR)
	})
}
