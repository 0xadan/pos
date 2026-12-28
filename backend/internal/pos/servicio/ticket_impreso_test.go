// RF-04 RF-47 11.1 @PC-1 CP-04: datos del ticket no fiscal de una venta
// confirmada (T-PC1-17). Solo ítems activos (los suprimidos no salen), ajustes
// aparte, operador, pagos con vuelto y, si hubo fiado, el cliente con su saldo
// después de esa venta (no el saldo de hoy: una reimpresión muestra el mismo).
// Lo consume el worker de la impresora (sin sesión).
//
// Contrato que asumen estas pruebas (backend/internal/pos/servicio):
//
//	type TicketImpreso struct {
//		VentaID        int64
//		NumeroTicket   int64
//		FechaHora      time.Time // confirmación, UTC
//		Operador       string
//		Items          []ItemImpreso
//		Ajustes        []AjusteImpreso
//		TotalCentavos  dinero.Centavos
//		Pagos          []PagoImpreso
//		VueltoCentavos dinero.Centavos
//		Cliente        *ClienteImpreso // solo si hubo un pago FIADO
//	}
//	type ItemImpreso struct {
//		Descripcion            string
//		Pesable                bool
//		CantidadMilesimas      dinero.Milesimas
//		PrecioUnitarioCentavos dinero.Centavos
//		ImporteCentavos        dinero.Centavos
//	}
//	type AjusteImpreso struct { Descripcion string; ImporteCentavos dinero.Centavos }
//	type PagoImpreso struct { Medio dominio.MedioPago; MontoCentavos, VueltoCentavos dinero.Centavos }
//	type ClienteImpreso struct { Nombre string; SaldoCentavos dinero.Centavos }
//	func (s *Servicio) DatosTicket(ctx context.Context, ventaID int64) (TicketImpreso, error)
//
//	El puerto Clientes suma SaldoHastaVenta(ctx, q, clienteID, ventaID int64) (dinero.Centavos, bool, error).
package servicio_test

import (
	"reflect"
	"testing"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func (e *entornoCobro) cobrar(tramos ...dominio.TramoCobro) servicio.ResultadoCobro {
	e.t.Helper()
	res, err := e.pos.CobrarTicket(conCaja(e.t), servicio.CobrarPedido{Tramos: tramos})
	if err != nil {
		e.t.Fatalf("CobrarTicket: %v", err)
	}
	return res
}

func (e *entornoCobro) asignar(cli int64) {
	e.t.Helper()
	if _, err := e.pos.AsignarCliente(conCaja(e.t), &cli); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entornoCobro) datosTicket(ventaID int64) servicio.TicketImpreso {
	e.t.Helper()
	d, err := e.pos.DatosTicket(e.t.Context(), ventaID)
	if err != nil {
		e.t.Fatalf("DatosTicket(%d): %v", ventaID, err)
	}
	return d
}

// RF-04 11.1 CP-04 @PC-1
func TestDatosTicket_Venta(t *testing.T) {
	t.Run("CP-04 efectivo con vuelto, sin el ítem suprimido", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.prepararProducto("Leche La Serenísima 1 L", 100_000, "7790742000011")
		e.prepararProducto("Galletitas Criollitas", 195_000, "7790040000012")
		e.prepararProducto("Gaseosa que se borra", 250_000, "7790040000036")
		e.escanear("7790742000011", 3)
		v := e.escanear("7790040000036", 1)
		if _, err := e.pos.SuprimirItem(conCaja(t), v.Items[len(v.Items)-1].ID); err != nil {
			t.Fatal(err)
		}
		e.escanear("7790040000012", 1)
		if _, err := e.pos.FijarSena(conCaja(t), v.ID, "campera roja"); err != nil { // RF-02 CP-98: la seña no sale impresa
			t.Fatal(err)
		}
		e.reloj.Avanzar(time.Minute)
		res := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(500_000)})

		got := e.datosTicket(res.Venta.ID)
		quiero := servicio.TicketImpreso{
			VentaID:      res.Venta.ID,
			NumeroTicket: res.Venta.NumeroTicket,
			FechaHora:    res.Venta.FechaHora,
			Operador:     "Dueño",
			Items: []servicio.ItemImpreso{
				{Descripcion: "Leche La Serenísima 1 L", CantidadMilesimas: 3000, PrecioUnitarioCentavos: 100_000, ImporteCentavos: 300_000},
				{Descripcion: "Galletitas Criollitas", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 195_000, ImporteCentavos: 195_000},
			},
			TotalCentavos:  495_000,
			Pagos:          []servicio.PagoImpreso{{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, VueltoCentavos: 5_000}},
			VueltoCentavos: 5_000,
		}
		if !got.FechaHora.Equal(quiero.FechaHora) || got.FechaHora.Location() != time.UTC {
			t.Errorf("FechaHora = %v; quiero %v en UTC", got.FechaHora, quiero.FechaHora)
		}
		got.FechaHora = quiero.FechaHora
		if !reflect.DeepEqual(got, quiero) {
			t.Fatalf("DatosTicket =\n %+v\nquiero\n %+v", got, quiero)
		}
	})

	t.Run("RN-06 pesables por gramos y por importe, y ajuste aparte", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		var catFiam int64
		if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT c.id FROM categoria c JOIN rubro r ON r.id = c.rubro_id
			WHERE r.nombre = 'Fiambrería' AND c.nombre = 'Fiambrería' AND c.deleted_at IS NULL`).Scan(&catFiam); err != nil {
			t.Fatal(err)
		}
		queso, err := e.cat.CrearProducto(conCaja(t), catdominio.DatosProducto{
			Nombre: "Queso Cremoso", CategoriaID: catFiam, Tipo: catdominio.TipoPesable,
			PLU: ptr(int64(110)), CostoCentavos: 500_000, PrecioKgCentavos: cent(800_000),
		})
		if err != nil {
			t.Fatal(err)
		}
		jamon, err := e.cat.CrearProducto(conCaja(t), catdominio.DatosProducto{
			Nombre: "Jamón Cocido", CategoriaID: catFiam, Tipo: catdominio.TipoPesable,
			PLU: ptr(int64(111)), CostoCentavos: 750_000, PrecioKgCentavos: cent(1_200_000),
		})
		if err != nil {
			t.Fatal(err)
		}
		g350 := dinero.Milesimas(350)
		if _, err := e.pos.AgregarPesable(conCaja(t), servicio.AgregarPesablePedido{ProductoID: queso.ID, GramosMilesimas: &g350}); err != nil {
			t.Fatal(err)
		}
		v, err := e.pos.AgregarPesable(conCaja(t), servicio.AgregarPesablePedido{ProductoID: jamon.ID, ImporteCentavos: cent(100_000)})
		if err != nil {
			t.Fatal(err)
		}
		// Ajuste de -$500 como en TestCobrarTicket_ConAjusteRN08 (los ajustes E/D llegan en T-PC1-19).
		if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO item_venta (venta_id, tipo, descripcion,
			cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos, created_at)
			VALUES (?, 'AJUSTE', 'Descuento 10%', 1000, 1, -50000, -50000, ?)`, v.ID, db.Fecha(e.reloj.Ahora())); err != nil {
			t.Fatal(err)
		}
		if _, err := e.base.Escritor().ExecContext(t.Context(),
			"UPDATE venta SET ajustes_centavos = -50000, total_final_centavos = 330000 WHERE id = ?", v.ID); err != nil {
			t.Fatal(err)
		}
		res := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 330_000, EfectivoRecibidoCentavos: cent(330_000)})

		got := e.datosTicket(res.Venta.ID)
		quieroItems := []servicio.ItemImpreso{
			{Descripcion: "Queso Cremoso", Pesable: true, CantidadMilesimas: 350, PrecioUnitarioCentavos: 800_000, ImporteCentavos: 280_000},
			{Descripcion: "Jamón Cocido", Pesable: true, CantidadMilesimas: 83, PrecioUnitarioCentavos: 1_200_000, ImporteCentavos: 100_000},
		}
		if !reflect.DeepEqual(got.Items, quieroItems) {
			t.Errorf("Items = %+v; quiero %+v", got.Items, quieroItems)
		}
		if quiero := []servicio.AjusteImpreso{{Descripcion: "Descuento 10%", ImporteCentavos: -50_000}}; !reflect.DeepEqual(got.Ajustes, quiero) {
			t.Errorf("Ajustes = %+v; quiero %+v", got.Ajustes, quiero)
		}
		if got.TotalCentavos != 330_000 || got.VueltoCentavos != 0 || got.Cliente != nil {
			t.Errorf("total %d vuelto %d cliente %+v", got.TotalCentavos, got.VueltoCentavos, got.Cliente)
		}
	})

	t.Run("fiado: saldo después de esa venta, igual al reimprimir más tarde", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		maria := e.crearCliente("María Gómez", 3_000_000, 1_150_000)
		e.prepararProducto("Yerba Playadito 1 kg", 450_000, "7790387000019")
		e.prepararProducto("Azúcar Ledesma 1 kg", 120_000, "7790150000015")
		e.escanear("7790387000019", 1)
		e.escanear("7790150000015", 2)
		e.asignar(maria)
		primera := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioFiado, MontoCentavos: 690_000})

		got := e.datosTicket(primera.Venta.ID)
		if got.Cliente == nil || *got.Cliente != (servicio.ClienteImpreso{Nombre: "María Gómez", SaldoCentavos: 1_840_000}) {
			t.Fatalf("Cliente = %+v; quiero María Gómez con $18.400", got.Cliente)
		}
		if len(got.Pagos) != 1 || got.Pagos[0] != (servicio.PagoImpreso{Medio: dominio.MedioFiado, MontoCentavos: 690_000}) {
			t.Fatalf("Pagos = %+v", got.Pagos)
		}

		// Otra compra fiada después: el ticket viejo no cambia.
		e.escanear("7790150000015", 1)
		e.asignar(maria)
		segunda := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioFiado, MontoCentavos: 120_000})
		if got := e.datosTicket(primera.Venta.ID); got.Cliente == nil || got.Cliente.SaldoCentavos != 1_840_000 {
			t.Fatalf("reimpresión de la primera: Cliente = %+v; quiero saldo $18.400", got.Cliente)
		}
		if got := e.datosTicket(segunda.Venta.ID); got.Cliente == nil || got.Cliente.SaldoCentavos != 1_960_000 {
			t.Fatalf("segunda: Cliente = %+v; quiero saldo $19.600", got.Cliente)
		}
	})

	t.Run("mixto efectivo + fiado: dos pagos y el cliente", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		juan := e.crearCliente("Juan Pérez", 2_000_000, 0)
		e.prepararProducto("Aceite Natura 1,5 L", 450_000, "7790060000016")
		e.escanear("7790060000016", 1)
		e.asignar(juan)
		res := e.cobrar(
			dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 300_000, EfectivoRecibidoCentavos: cent(300_000)},
			dominio.TramoCobro{Medio: dominio.MedioFiado, MontoCentavos: 150_000},
		)
		got := e.datosTicket(res.Venta.ID)
		quieroPagos := []servicio.PagoImpreso{
			{Medio: dominio.MedioEfectivo, MontoCentavos: 300_000},
			{Medio: dominio.MedioFiado, MontoCentavos: 150_000},
		}
		if !reflect.DeepEqual(got.Pagos, quieroPagos) {
			t.Errorf("Pagos = %+v; quiero %+v", got.Pagos, quieroPagos)
		}
		if got.Cliente == nil || *got.Cliente != (servicio.ClienteImpreso{Nombre: "Juan Pérez", SaldoCentavos: 150_000}) {
			t.Errorf("Cliente = %+v", got.Cliente)
		}
	})

	t.Run("cliente asignado pero todo en efectivo: sin cliente en el ticket", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		rosa := e.crearCliente("Rosa Díaz", 2_000_000, 500_000)
		e.prepararProducto("Pan lactal", 230_000, "7790040000029")
		e.escanear("7790040000029", 1)
		e.asignar(rosa)
		res := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 230_000, EfectivoRecibidoCentavos: cent(230_000)})
		if got := e.datosTicket(res.Venta.ID); got.Cliente != nil {
			t.Fatalf("Cliente = %+v; quiero nil (11.1: cliente y saldo solo con fiado)", got.Cliente)
		}
	})

	t.Run("venta inexistente o sin confirmar: error", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		if _, err := e.pos.DatosTicket(t.Context(), 9999); err == nil {
			t.Fatal("venta inexistente sin error")
		}
		e.prepararProducto("Pan lactal", 230_000, "7790040000029")
		v := e.escanear("7790040000029", 1)
		if _, err := e.pos.DatosTicket(t.Context(), v.ID); err == nil {
			t.Fatal("venta EnCurso sin error")
		}
	})
}
