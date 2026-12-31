// RF-47, RN-13, RN-21 (T-PC1-22, tanda 2): reimprimir una venta desde la consulta (Alt+T).
//
// API que asumen estas pruebas:
//
//	dominio: var ErrVentaNoReimprimible = &Error{"venta_no_reimprimible", …}
//	servicio:
//		func (s *Servicio) ReimprimirVenta(ctx context.Context, ventaID int64) (ResultadoReimpresion, error)
//		// inexistente: dominio.ErrNoExiste; nunca confirmada: ErrVentaNoReimprimible.
//	TicketImpresionPedida: reimpresion=true, desde_consulta=true, vence_en = ahora+VentanaTicket.
//	DatosTicket acepta Confirmada, DevueltaParcial y Anulada.
package servicio_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/registro"
)

// RF-47 RN-13 RN-21 @PC-1
func TestReimprimirVenta(t *testing.T) {
	t.Run("venta vieja: 120 s desde el pedido, desde_consulta y auditoría sin PIN", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.agregarCelular()
		vieja := e.venderEfectivo(celular, "Pan lactal", 230_000, "7790040000029")
		e.venderEfectivo(cajaPC, "Leche", 100_000, "7790742000011")
		e.pedirOriginal(vieja.ID)
		antes := len(e.filasOutbox())
		e.reloj.Avanzar(72 * time.Hour)
		pedida := e.reloj.Ahora().Truncate(time.Millisecond)

		res, err := e.pos.ReimprimirVenta(conCaja(t), vieja.ID)
		if err != nil || res.VentaID != vieja.ID || res.NumeroTicket != vieja.NumeroTicket {
			t.Fatalf("res = %+v, %v", res, err)
		}
		todos := e.filasOutbox()
		if len(todos) != antes+1 || todos[len(todos)-1].Tipo != servicio.EventoTicketImpresionPedida {
			t.Fatalf("eventos nuevos = %d", len(todos)-antes)
		}
		var p struct {
			VentaID       int64     `json:"venta_id"`
			DispositivoID int64     `json:"dispositivo_id"`
			Reimpresion   bool      `json:"reimpresion"`
			DesdeConsulta bool      `json:"desde_consulta"`
			VenceEn       time.Time `json:"vence_en"`
		}
		if err := json.Unmarshal([]byte(todos[len(todos)-1].Payload), &p); err != nil {
			t.Fatal(err)
		}
		if p.VentaID != vieja.ID || p.DispositivoID != cajaPC.ID || !p.Reimpresion || !p.DesdeConsulta ||
			!p.VenceEn.Equal(pedida.Add(servicio.VentanaTicket)) {
			t.Fatalf("payload = %s", todos[len(todos)-1].Payload)
		}
		auds := e.auditoriasReimpresion()
		if len(auds) != 1 || auds[0].AutorizadoPor != nil || auds[0].DispositivoID != cajaPC.ID ||
			auds[0].EntidadID == nil || *auds[0].EntidadID != vieja.ID {
			t.Fatalf("auditorías = %+v", auds)
		}
	})

	t.Run("devuelta parcial y anulada se reimprimen y tienen datos de ticket", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.prepararProducto("Leche", 100_000, "7790742000011")
		e.escanear("7790742000011", 2)
		v := e.cobrar(dominio.TramoCobro{
			Medio: dominio.MedioEfectivo, MontoCentavos: 200_000, EfectivoRecibidoCentavos: cent(200_000),
		}).Venta
		for _, total := range []bool{false, true} {
			p := servicio.DevolverVentaPedido{VentaID: v.ID, Motivo: "Vencido", Total: total, PIN: registro.Secreto(pinDuenoPrueba)}
			if !total {
				p.Items = []dominio.ItemDevolucionSolicitado{{ItemID: v.Items[0].ID, CantidadMilesimas: 1000}}
			}
			if _, err := e.pos.RegistrarDevolucion(conCaja(t), p); err != nil {
				t.Fatal(err)
			}
			if _, err := e.pos.ReimprimirVenta(conCaja(t), v.ID); err != nil {
				t.Fatalf("reimprimir (total=%v): %v", total, err)
			}
			if d, err := e.pos.DatosTicket(t.Context(), v.ID); err != nil || d.TotalCentavos != 200_000 {
				t.Fatalf("DatosTicket (total=%v) = %+v, %v", total, d, err)
			}
		}
	})

	t.Run("inexistente, en curso y cancelada: sin auditoría ni eventos", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.prepararProducto("Fernet", 1_200_000, "7790290000013")
		enCurso := e.escanear("7790290000013", 1)
		if _, err := e.pos.ReimprimirVenta(conCaja(t), 9999); !errors.Is(err, dominio.ErrNoExiste) {
			t.Errorf("inexistente: %v", err)
		}
		if _, err := e.pos.ReimprimirVenta(conCaja(t), enCurso.ID); !errors.Is(err, dominio.ErrVentaNoReimprimible) {
			t.Errorf("en curso: %v", err)
		}
		if _, err := e.pos.CancelarTicket(conCaja(t), "No"); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pos.ReimprimirVenta(conCaja(t), enCurso.ID); !errors.Is(err, dominio.ErrVentaNoReimprimible) {
			t.Errorf("cancelada: %v", err)
		}
		if _, err := e.pos.ReimprimirVenta(t.Context(), enCurso.ID); !errors.Is(err, servicio.ErrSinDispositivo) {
			t.Errorf("sin dispositivo: %v", err)
		}
		if a, o := len(e.auditoriasReimpresion()), e.contar("SELECT count(*) FROM outbox"); a != 0 || o != 0 {
			t.Fatalf("auditorías = %d, outbox = %d; quiero 0 y 0", a, o)
		}
	})
}
