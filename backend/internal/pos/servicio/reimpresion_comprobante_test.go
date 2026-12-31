// RF-55 RN-13 RN-21 11.1 CP-47 (T-PC3-06, decisión 9 y enmiendas 4-5): botón
// "Imprimir factura" de Alt+T y reimpresión de la venta con sus facturas.
//
// Contrato que asumen estas pruebas (package servicio de pos):
//
//	type ComprobantesVenta interface {
//		// nil si el comprobante es de la venta y tiene CAE; dominio.ErrNoExiste si no es de esa venta
//		// (o no existe); dominio.ErrComprobanteSinCAE si todavía no tiene CAE.
//		ComprobanteImprimible(ctx context.Context, q db.Ejecutor, ventaID, comprobanteID int64) error
//	}
//	func (s *Servicio) ConComprobantes(c ComprobantesVenta) *Servicio
//	func (s *Servicio) ReimprimirComprobante(ctx context.Context, ventaID, comprobanteID int64) (ResultadoReimpresion, error)
//	dominio: var ErrComprobanteSinCAE = &Error{"sin_cae", "Esa factura todavía no tiene CAE."}
//	TICKET_REIMPRESO audita {venta_id, numero_ticket, comprobante_id} sin PIN; el ticket publicado lleva
//	reimpresion=true, desde_consulta=true, comprobante_id y vence_en = ahora + VentanaTicket.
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
)

// comprobantesFalsos: comprobante id -> (venta, con CAE).
type comprobantesFalsos map[int64]struct {
	venta  int64
	conCAE bool
}

func (c comprobantesFalsos) ComprobanteImprimible(_ context.Context, _ db.Ejecutor, ventaID, cid int64) error {
	x, ok := c[cid]
	switch {
	case !ok || x.venta != ventaID:
		return dominio.ErrNoExiste
	case !x.conCAE:
		return dominio.ErrComprobanteSinCAE
	}
	return nil
}

func (e *entornoCobro) ventaParaFactura() dominio.Venta {
	e.t.Helper()
	return e.venderEfectivo(cajaPC, "Leche", 100_000, "7790742000011")
}

// RN-21 dec. 9: audita sin PIN y publica el ticket solo-factura.
func TestReimprimirComprobante(t *testing.T) {
	t.Run("con CAE: auditoría sin PIN y ticket solo-factura", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		v := e.ventaParaFactura()
		e.pos.ConComprobantes(comprobantesFalsos{501: {venta: v.ID, conCAE: true}})
		antes := len(e.filasOutbox())
		e.reloj.Avanzar(48 * time.Hour)
		pedida := e.reloj.Ahora().Truncate(time.Millisecond)

		res, err := e.pos.ReimprimirComprobante(conCaja(t), v.ID, 501)
		if err != nil || res.VentaID != v.ID || res.NumeroTicket != v.NumeroTicket {
			t.Fatalf("res = %+v, %v", res, err)
		}
		todos := e.filasOutbox()
		if len(todos) != antes+1 || todos[len(todos)-1].Tipo != servicio.EventoTicketImpresionPedida {
			t.Fatalf("eventos nuevos = %d; quiero un TicketImpresionPedida", len(todos)-antes)
		}
		var p struct {
			VentaID       int64     `json:"venta_id"`
			Reimpresion   bool      `json:"reimpresion"`
			DesdeConsulta bool      `json:"desde_consulta"`
			ComprobanteID int64     `json:"comprobante_id"`
			VenceEn       time.Time `json:"vence_en"`
		}
		if err := json.Unmarshal([]byte(todos[len(todos)-1].Payload), &p); err != nil {
			t.Fatal(err)
		}
		if p.VentaID != v.ID || !p.Reimpresion || !p.DesdeConsulta || p.ComprobanteID != 501 || !p.VenceEn.Equal(pedida.Add(servicio.VentanaTicket)) {
			t.Fatalf("payload = %s", todos[len(todos)-1].Payload)
		}
		auds := e.auditoriasReimpresion()
		if len(auds) != 1 || auds[0].AutorizadoPor != nil {
			t.Fatalf("auditorías = %+v; quiero una TICKET_REIMPRESO sin PIN", auds)
		}
		var d struct {
			VentaID       int64 `json:"venta_id"`
			NumeroTicket  int64 `json:"numero_ticket"`
			ComprobanteID int64 `json:"comprobante_id"`
		}
		if err := json.Unmarshal([]byte(auds[0].Detalle), &d); err != nil || d.ComprobanteID != 501 || d.VentaID != v.ID || d.NumeroTicket != v.NumeroTicket {
			t.Errorf("detalle = %s (%v)", auds[0].Detalle, err)
		}
	})

	t.Run("sin CAE: 409 sin_cae, sin auditoría ni evento", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		v := e.ventaParaFactura()
		e.pos.ConComprobantes(comprobantesFalsos{502: {venta: v.ID, conCAE: false}})
		antes := len(e.filasOutbox())
		_, err := e.pos.ReimprimirComprobante(conCaja(t), v.ID, 502)
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != "sin_cae" || de.Mensaje != "Esa factura todavía no tiene CAE." {
			t.Fatalf("error = %v; quiero ErrComprobanteSinCAE", err)
		}
		if a, o := len(e.auditoriasReimpresion()), len(e.filasOutbox())-antes; a != 0 || o != 0 {
			t.Errorf("auditorías = %d, eventos nuevos = %d; quiero 0 y 0", a, o)
		}
	})

	t.Run("comprobante de otra venta o inexistente: 404", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		v := e.ventaParaFactura()
		e.pos.ConComprobantes(comprobantesFalsos{503: {venta: v.ID + 100, conCAE: true}})
		for _, cid := range []int64{503, 9999} {
			if _, err := e.pos.ReimprimirComprobante(conCaja(t), v.ID, cid); !errors.Is(err, dominio.ErrNoExiste) {
				t.Errorf("comprobante %d: error = %v; quiero ErrNoExiste", cid, err)
			}
		}
		if a := len(e.auditoriasReimpresion()); a != 0 {
			t.Errorf("auditorías = %d; quiero 0", a)
		}
	})

	t.Run("venta inexistente o sin dispositivo", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		v := e.ventaParaFactura()
		e.pos.ConComprobantes(comprobantesFalsos{501: {venta: v.ID, conCAE: true}})
		if _, err := e.pos.ReimprimirComprobante(conCaja(t), 9999, 501); !errors.Is(err, dominio.ErrNoExiste) {
			t.Errorf("venta inexistente: %v", err)
		}
		if _, err := e.pos.ReimprimirComprobante(t.Context(), v.ID, 501); !errors.Is(err, servicio.ErrSinDispositivo) {
			t.Errorf("sin dispositivo: %v", err)
		}
	})
}

// Enmienda 5: la reimpresión de la venta (P y Alt+T) no lleva comprobante_id ni
// espera: el manejador de hardware agrega las facturas con CAE por su cuenta.
func TestReimprimirVentaIncluyeFacturas(t *testing.T) {
	e := nuevoEntornoCobro(t)
	v := e.ventaParaFactura()
	e.pedirOriginal(v.ID)
	if _, err := e.pos.ReimprimirVenta(conCaja(t), v.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.ReimprimirUltimo(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	tick := e.filasOutbox(servicio.EventoTicketImpresionPedida)
	if len(tick) < 2 {
		t.Fatalf("tickets = %d; quiero 2", len(tick))
	}
	for _, f := range tick[len(tick)-2:] {
		m := decodificarMapa(t, f)
		if m["reimpresion"] != true {
			t.Errorf("reimpresion = %v", m["reimpresion"])
		}
		for _, k := range []string{"comprobante_id", "espera_cae_hasta"} {
			if _, hay := m[k]; hay {
				t.Errorf("la reimpresión de la venta no lleva %s: %s", k, f.Payload)
			}
		}
	}
}
