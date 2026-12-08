// RF-33, RF-64, RN-08 (T-PC1-22, tanda 2): cada devolución de venta guarda en
// devolucion_item, en la misma transacción, una línea por ítem devuelto; la
// suma de monto_centavos es el monto de la devolución. Las señas y envases sin
// ticket no tienen líneas. Se verifica contra SQLite (sin fijar nombres del
// repositorio).
package servicio_test

import (
	"errors"
	"testing"

	posfalso "pos/backend/internal/pos/adaptadores/falso"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/registro"
)

// lineas devuelve cantidad de líneas, suma de montos y de cantidades de una devolución.
func (e *entornoCobro) lineas(devID int64) (n, monto, cantidad int64) {
	e.t.Helper()
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT count(*), COALESCE(sum(monto_centavos), 0),
		COALESCE(sum(cantidad_milesimas), 0) FROM devolucion_item WHERE devolucion_id = ?`, devID).
		Scan(&n, &monto, &cantidad); err != nil {
		e.t.Fatal(err)
	}
	return n, monto, cantidad
}

// RF-64 RN-08
func TestDevolucion_Lineas(t *testing.T) {
	preparar := func(t *testing.T, opts ...opcionCobro) (*entornoCobro, dominio.Venta) {
		e := nuevoEntornoCobro(t, opts...)
		e.prepararProducto("Queso", 100_000, "7791111000011")
		e.prepararProducto("Jamón", 200_000, "7791111000028")
		e.escanear("7791111000011", 3)
		e.escanear("7791111000028", 1)
		// Descuento global de $100 que no divide exacto entre las líneas.
		if _, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte,
			Valor: 10_000, PIN: registro.Secreto(pinDuenoPrueba),
		}); err != nil {
			t.Fatal(err)
		}
		return e, e.cobrar(dominio.TramoCobro{
			Medio: dominio.MedioEfectivo, MontoCentavos: 490_000, EfectivoRecibidoCentavos: cent(490_000),
		}).Venta
	}
	pedido := func(v dominio.Venta, total bool, items ...dominio.ItemDevolucionSolicitado) servicio.DevolverVentaPedido {
		return servicio.DevolverVentaPedido{
			VentaID: v.ID, Motivo: "Vencido", Total: total, Items: items, PIN: registro.Secreto(pinDuenoPrueba),
		}
	}

	t.Run("parcial y después el resto: las líneas suman cada monto", func(t *testing.T) {
		e, v := preparar(t)
		r1, err := e.pos.RegistrarDevolucion(conCaja(t), pedido(v, false,
			dominio.ItemDevolucionSolicitado{ItemID: v.Items[0].ID, CantidadMilesimas: 1000}))
		if err != nil {
			t.Fatal(err)
		}
		n, monto, cant := e.lineas(r1.Devolucion.ID)
		if n != 1 || monto != int64(r1.Devolucion.MontoCentavos) || cant != 1000 {
			t.Fatalf("parcial: líneas=%d monto=%d cantidad=%d; quiero 1, %d, 1000", n, monto, cant, r1.Devolucion.MontoCentavos)
		}
		r2, err := e.pos.RegistrarDevolucion(conCaja(t), pedido(v, true))
		if err != nil {
			t.Fatal(err)
		}
		n, monto, cant = e.lineas(r2.Devolucion.ID)
		if n != 2 || monto != int64(r2.Devolucion.MontoCentavos) || cant != 3000 {
			t.Fatalf("resto: líneas=%d monto=%d cantidad=%d; quiero 2, %d, 3000", n, monto, cant, r2.Devolucion.MontoCentavos)
		}
		if got := r1.Devolucion.MontoCentavos + r2.Devolucion.MontoCentavos; got != 490_000 {
			t.Fatalf("devuelto = %d; quiero 490000", got)
		}
	})

	t.Run("atómico: si falla la transacción no quedan líneas", func(t *testing.T) {
		pub := posfalso.NuevoPublicadorOutbox()
		e, v := preparar(t, conOutboxFalso(pub))
		pub.FallarCon(errors.New("disco lleno"))
		if _, err := e.pos.RegistrarDevolucion(conCaja(t), pedido(v, true)); err == nil {
			t.Fatal("no falló")
		}
		if n := e.contar("SELECT count(*) FROM devolucion_item"); n != 0 {
			t.Fatalf("líneas = %d; quiero 0", n)
		}
		pub.FallarCon(nil)
		res, err := e.pos.RegistrarDevolucion(conCaja(t), pedido(v, true))
		if err != nil {
			t.Fatal(err)
		}
		if n, monto, _ := e.lineas(res.Devolucion.ID); n != 2 || monto != 490_000 {
			t.Fatalf("líneas=%d monto=%d; quiero 2 y 490000", n, monto)
		}
	})

	t.Run("seña sin ticket: sin líneas", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		res, err := e.pos.DevolverSenaEnvaseSinTicket(conCaja(t), servicio.DevolverSenaEnvasePedido{
			Tipo: dominio.ItemSena, MontoCentavos: 50_000, Motivo: "Seña", PIN: registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatal(err)
		}
		if n, _, _ := e.lineas(res.Devolucion.ID); n != 0 {
			t.Fatalf("líneas = %d; quiero 0", n)
		}
	})
}
