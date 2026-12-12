// RF-10 RN-01 RN-15 RN-16 RN-21 CP-07 @PC-3 HU-08 (T-PC3-04, tanda 2): tecla C (AlternarFactura), CUIT de la factura en el
// cobro, marca de política en VentaConfirmada y publicación de VentaFacturacionPedida por el repartidor.
// SQLite temporal, outbox real, reloj falso; ARCA no interviene (solo se publican eventos).
//
// Contrato fijado (stubs en pos/servicio/factura_manual.go y pos/dominio/factura_manual.go):
//
//	(*Servicio).ConFacturacion(c CuitsFacturables, clavePolitica string) *Servicio
//	(*Servicio).AlternarFactura(ctx, facturar bool) (ResultadoFactura{Venta, Cuits}, error)
//	CobrarPedido.CUITFactura string
//	VentaConfirmada suma "politica" ("digitales") y "cuit_factura"; el repartidor publica VentaFacturacionPedida
//	  {venta_id, politica, facturar_manual, cuit_factura} en su Aplicar, sin ventana, solo si el evento trae "politica".
package servicio_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const (
	cuitPruebaA = "20123456786"
	cuitPruebaB = "27123456780"
)

type cuitsFalsos struct{ cuits []servicio.CuitFacturable }

func (c cuitsFalsos) CuitsParaFacturar(context.Context, db.Ejecutor) ([]servicio.CuitFacturable, error) {
	return c.cuits, nil
}

func conCuits(e *entornoCobro, cuits ...string) {
	var l []servicio.CuitFacturable
	for _, c := range cuits {
		l = append(l, servicio.CuitFacturable{CUIT: c, RazonSocial: "Almacén " + c})
	}
	e.pos.ConFacturacion(cuitsFalsos{l}, "digitales")
}

func (e *entornoCobro) marcaEnBase() int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT COALESCE(MAX(facturar_manual), 0) FROM venta`).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

type payloadConfirmada struct {
	VentaID        int64  `json:"venta_id"`
	FacturarManual bool   `json:"facturar_manual"`
	Politica       string `json:"politica"`
	CuitFactura    string `json:"cuit_factura"`
}

func (e *entornoCobro) confirmada() payloadConfirmada {
	e.t.Helper()
	fs := e.filasOutbox(servicio.EventoVentaConfirmada)
	if len(fs) != 1 {
		e.t.Fatalf("VentaConfirmada = %d eventos; quiero 1", len(fs))
	}
	var p payloadConfirmada
	if err := json.Unmarshal([]byte(fs[0].Payload), &p); err != nil {
		e.t.Fatal(err)
	}
	return p
}

// RF-10 / RN-15: C enciende y apaga la marca del ticket EnCurso (también en la base) y devuelve los CUIT aptos.
// RN-21 no lista la tecla: no audita.
func TestAlternarFactura_EnciendeYApaga(t *testing.T) {
	e := nuevoEntornoCobro(t)
	conCuits(e, cuitPruebaA, cuitPruebaB)
	e.prepararProducto("Yerba", 250_000, "7790001000011")
	e.escanear("7790001000011", 1)
	auditorias := e.contar(`SELECT count(*) FROM log_auditoria`)

	r, err := e.pos.AlternarFactura(conCaja(t), true)
	if err != nil {
		t.Fatalf("AlternarFactura(true): %v", err)
	}
	if !r.Venta.FacturarManual || e.marcaEnBase() != 1 {
		t.Fatalf("marca = (%v, base %d); quiero encendida", r.Venta.FacturarManual, e.marcaEnBase())
	}
	if len(r.Cuits) != 2 || r.Cuits[0].CUIT != cuitPruebaA || r.Cuits[1].CUIT != cuitPruebaB {
		t.Fatalf("cuits = %+v; quiero A y B", r.Cuits)
	}
	r, err = e.pos.AlternarFactura(conCaja(t), false)
	if err != nil || r.Venta.FacturarManual || e.marcaEnBase() != 0 {
		t.Fatalf("AlternarFactura(false) = (%v, %v, base %d); quiero apagada", err, r.Venta.FacturarManual, e.marcaEnBase())
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria`); n != auditorias {
		t.Errorf("auditoría %d → %d; quiero sin cambios (RN-21 no lista la tecla C)", auditorias, n)
	}
}

// Sin ningún CUIT con certificado y punto de venta no se puede encender; apagarla siempre se puede.
func TestAlternarFactura_SinCuitApto(t *testing.T) {
	e := nuevoEntornoCobro(t)
	conCuits(e)
	e.prepararProducto("Yerba", 250_000, "7790001000011")
	e.escanear("7790001000011", 1)
	_, err := e.pos.AlternarFactura(conCaja(t), true)
	if !errors.Is(err, dominio.ErrSinCuitFacturable) {
		t.Fatalf("err = %v; quiero «No hay un CUIT listo para facturar.»", err)
	}
	if e.marcaEnBase() != 0 {
		t.Errorf("la marca quedó encendida")
	}
	if _, err := e.pos.AlternarFactura(conCaja(t), false); err != nil {
		t.Errorf("apagar sin CUIT apto = %v; quiero nil", err)
	}
}

// Sin ticket en curso no hay nada que marcar.
func TestAlternarFactura_SinTicket(t *testing.T) {
	e := nuevoEntornoCobro(t)
	conCuits(e, cuitPruebaA)
	if _, err := e.pos.AlternarFactura(conCaja(t), true); err == nil {
		t.Fatal("sin ticket en curso: quiero error")
	}
}

func (e *entornoCobro) efectivoExacto(monto int64) servicio.CobrarPedido {
	return servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: dinero.Centavos(monto), EfectivoRecibidoCentavos: cent(monto)}}}
}

// RN-16 / dec. 3 y 4: con C y parte efectivo, varios CUIT aptos y sin cuit_factura es error y no se cobra; con un CUIT apto
// es automático; el CUIT elegido tiene que ser uno de los aptos; el payload lleva política, marca y CUIT.
func TestCobrarTicket_CuitFactura(t *testing.T) {
	t.Run("dos CUIT aptos y sin cuit_factura: error y la venta sigue EnCurso", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		conCuits(e, cuitPruebaA, cuitPruebaB)
		e.prepararProducto("Yerba", 250_000, "7790001000011")
		e.escanear("7790001000011", 1)
		if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pos.CobrarTicket(conCaja(t), e.efectivoExacto(250_000)); !errors.Is(err, dominio.ErrCuitFacturaRequerido) {
			t.Fatalf("err = %v; quiero ErrCuitFacturaRequerido", err)
		}
		if n := e.contar(`SELECT count(*) FROM venta WHERE estado = 'Confirmada'`); n != 0 {
			t.Fatalf("ventas confirmadas = %d; quiero 0", n)
		}
		p := e.efectivoExacto(250_000)
		p.CUITFactura = "20999999991"
		if _, err := e.pos.CobrarTicket(conCaja(t), p); !errors.Is(err, dominio.ErrCuitFacturaInvalido) {
			t.Fatalf("CUIT no apto: err = %v; quiero ErrCuitFacturaInvalido", err)
		}
	})
	t.Run("dos CUIT aptos y cuit_factura B: el payload lo lleva", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		conCuits(e, cuitPruebaA, cuitPruebaB)
		e.prepararProducto("Yerba", 250_000, "7790001000011")
		e.escanear("7790001000011", 1)
		if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
			t.Fatal(err)
		}
		p := e.efectivoExacto(250_000)
		p.CUITFactura = cuitPruebaB
		if _, err := e.pos.CobrarTicket(conCaja(t), p); err != nil {
			t.Fatalf("CobrarTicket: %v", err)
		}
		if got := e.confirmada(); got.Politica != "digitales" || !got.FacturarManual || got.CuitFactura != cuitPruebaB {
			t.Fatalf("payload = %+v; quiero política digitales, C y CUIT B", got)
		}
	})
	t.Run("un solo CUIT apto: automático", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		conCuits(e, cuitPruebaA)
		e.prepararProducto("Yerba", 250_000, "7790001000011")
		e.escanear("7790001000011", 1)
		if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pos.CobrarTicket(conCaja(t), e.efectivoExacto(250_000)); err != nil {
			t.Fatalf("CobrarTicket: %v", err)
		}
		if got := e.confirmada(); got.CuitFactura != cuitPruebaA {
			t.Fatalf("payload = %+v; quiero el único CUIT apto (A)", got)
		}
	})
	t.Run("sin C: el payload lleva la política y no lleva CUIT", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		conCuits(e, cuitPruebaA, cuitPruebaB)
		e.prepararProducto("Yerba", 250_000, "7790001000011")
		e.escanear("7790001000011", 1)
		if _, err := e.pos.CobrarTicket(conCaja(t), e.efectivoExacto(250_000)); err != nil {
			t.Fatalf("CobrarTicket: %v", err)
		}
		if got := e.confirmada(); got.Politica != "digitales" || got.FacturarManual || got.CuitFactura != "" {
			t.Fatalf("payload = %+v; quiero política digitales, sin C y sin CUIT", got)
		}
	})
	t.Run("fiado con C: el cargo nace facturado = 1 (dec. 4)", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		conCuits(e, cuitPruebaA)
		cli := e.crearCliente("Rosa Díaz", 2_000_000, 0)
		e.prepararProducto("Café", 200_000, "7795555555551")
		e.escanear("7795555555551", 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cli); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioFiado, MontoCentavos: 200_000}}}); err != nil {
			t.Fatalf("CobrarTicket fiado: %v", err)
		}
		if n := e.contar(`SELECT count(*) FROM movimiento_cc WHERE tipo = 'CARGO' AND monto_centavos = 200000 AND facturado = 1`); n != 1 {
			t.Fatalf("cargos facturados = %d; quiero 1", n)
		}
	})
	t.Run("sin C el cargo de fiado nace facturado = 0", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		conCuits(e, cuitPruebaA)
		cli := e.crearCliente("Rosa Díaz", 2_000_000, 0)
		e.prepararProducto("Café", 200_000, "7795555555551")
		e.escanear("7795555555551", 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cli); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioFiado, MontoCentavos: 200_000}}}); err != nil {
			t.Fatalf("CobrarTicket fiado: %v", err)
		}
		if n := e.contar(`SELECT count(*) FROM movimiento_cc WHERE tipo = 'CARGO' AND facturado = 0`); n != 1 {
			t.Fatalf("cargos sin facturar = %d; quiero 1", n)
		}
	})
}

type payloadFacturacion struct {
	VentaID        int64  `json:"venta_id"`
	Politica       string `json:"politica"`
	FacturarManual bool   `json:"facturar_manual"`
	CuitFactura    string `json:"cuit_factura"`
}

// RN-01 @PC-3: el repartidor publica VentaFacturacionPedida en su Aplicar aunque no haya cajón ni impresión y aunque
// la ventana corta ya venció (la factura no tiene ventana); los derivados físicos vencidos siguen sin publicarse.
func TestRepartidor_PublicaVentaFacturacionPedida_SinVentana(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.registrarRepartidor(nil)
	vieja := e.reloj.Ahora().Add(-10 * time.Minute)
	e.publicarCrudo(servicio.EventoVentaConfirmada, map[string]any{
		"venta_id": 41, "numero_ticket": 7, "turno_id": 1, "dispositivo_id": 1, "imprimir": true, "abrir_cajon": true,
		"facturar_manual": true, "politica": "digitales", "cuit_factura": cuitPruebaB, "confirmada_en": vieja})
	if !e.procesar() {
		t.Fatal("no había evento")
	}
	if d := e.derivados(); len(d) != 0 {
		t.Fatalf("derivados físicos = %v; quiero 0 (vencidos)", tiposDe(d))
	}
	fs := e.filasOutbox(servicio.EventoVentaFacturacionPedida)
	if len(fs) != 1 {
		t.Fatalf("VentaFacturacionPedida = %d; quiero 1", len(fs))
	}
	var p payloadFacturacion
	if err := json.Unmarshal([]byte(fs[0].Payload), &p); err != nil {
		t.Fatal(err)
	}
	if p != (payloadFacturacion{VentaID: 41, Politica: "digitales", FacturarManual: true, CuitFactura: cuitPruebaB}) {
		t.Fatalf("payload = %+v", p)
	}
}

// Eventos viejos: un VentaConfirmada sin "politica" (ya guardado o pendiente al actualizar) no publica la facturación,
// pero sigue repartiendo cajón e impresión como antes.
func TestRepartidor_EventoViejoNoPublicaFacturacion(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.registrarRepartidor(nil)
	e.publicarCrudo(servicio.EventoVentaConfirmada, map[string]any{
		"venta_id": 42, "numero_ticket": 8, "turno_id": 1, "dispositivo_id": 1, "imprimir": true, "abrir_cajon": false,
		"facturar_manual": true, "confirmada_en": e.reloj.Ahora()})
	if !e.procesar() {
		t.Fatal("no había evento")
	}
	if fs := e.filasOutbox(servicio.EventoVentaFacturacionPedida); len(fs) != 0 {
		t.Fatalf("VentaFacturacionPedida = %d; quiero 0 (el evento no trae política)", len(fs))
	}
	if d := e.derivados(); len(d) != 1 || d[0].Tipo != servicio.EventoTicketImpresionPedida {
		t.Fatalf("derivados = %v; quiero solo la impresión", tiposDe(d))
	}
}

// Cobro real → repartidor: efectivo + transferencia tras CobrarTicket publica un único VentaFacturacionPedida con el id de la venta.
func TestCobrarTicket_PublicaFacturacionPorElRepartidor(t *testing.T) {
	e := nuevoEntornoCobro(t)
	conCuits(e, cuitPruebaA)
	e.registrarRepartidor(nil)
	e.prepararProducto("Yerba", 250_000, "7790001000011")
	v := e.escanear("7790001000011", 1)
	if _, err := e.pos.CobrarTicket(conCaja(t), e.efectivoExacto(250_000)); err != nil {
		t.Fatalf("CobrarTicket: %v", err)
	}
	e.procesar()
	fs := e.filasOutbox(servicio.EventoVentaFacturacionPedida)
	if len(fs) != 1 {
		t.Fatalf("VentaFacturacionPedida = %d; quiero 1", len(fs))
	}
	var p payloadFacturacion
	_ = json.Unmarshal([]byte(fs[0].Payload), &p)
	if p.VentaID != v.ID || p.Politica != "digitales" || p.FacturarManual {
		t.Fatalf("payload = %+v; quiero la venta %d con política digitales y sin C", p, v.ID)
	}
}

// T-PC3-05: sin rubros cargados el CUIT factura todo y sin caché rige el respaldo.
func (cuitsFalsos) RubrosHabilitados(context.Context, db.Ejecutor, string) ([]int64, error) {
	return nil, nil
}

func (cuitsFalsos) CondicionesIVA(context.Context, db.Ejecutor) ([]int, error) { return nil, nil }

// SugerenciaTope: sin topes en este falso (T-PC3-09).
func (cuitsFalsos) SugerenciaTope(context.Context, db.Ejecutor) (servicio.SugerenciaTope, error) {
	return servicio.SugerenciaTope{}, nil
}
