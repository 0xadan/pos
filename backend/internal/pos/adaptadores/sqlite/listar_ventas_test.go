// T-DIS-04 (decisión 6), RN-04, 7.4: la lista de ventas (modal Ventas) trae
// por venta los medios aprobados y la facturación resumida, y filtra por
// total exacto. Toda la página sale en dos consultas (sin una por venta).
package sqlite_test

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/pos/adaptadores/sqlite"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// contador cuenta las consultas que pasan por el ejecutor.
type contador struct {
	db.Ejecutor
	n atomic.Int64
}

func (c *contador) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	c.n.Add(1)
	return c.Ejecutor.QueryContext(ctx, q, args...)
}

func (c *contador) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	c.n.Add(1)
	return c.Ejecutor.QueryRowContext(ctx, q, args...)
}

func ventaDeComprobante(e *fiscaltest.Entorno, cbte int64) int64 {
	e.T.Helper()
	var v int64
	if err := e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT venta_id FROM comprobante_fiscal WHERE id = ?`, cbte).Scan(&v); err != nil {
		e.T.Fatal(err)
	}
	return v
}

func eventoOutbox(e *fiscaltest.Entorno, evento, payload, estado string, intentos int) {
	e.T.Helper()
	e.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
		VALUES (?, ?, ?, ?, '2026-12-11T15:00:00.000Z', '2026-12-11T15:00:00.000Z')`, evento, payload, estado, intentos)
}

// RN-04 T-DIS-04
func TestListarVentas_MediosYFactura(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)

	sinFactura := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 100_000}).ID

	enTramite := ventaDeComprobante(e, e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 200_000}))

	cbteFacturado := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 300_000})
	e.Facturar(cbteFacturado, 41)
	facturada := ventaDeComprobante(e, cbteFacturado)

	cbteReint := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 400_000})
	eventoOutbox(e, "ComprobanteEmisionPedida", fmt.Sprintf(`{"comprobante_id":%d}`, cbteReint), "PENDIENTE", 2)
	reintentando := ventaDeComprobante(e, cbteReint)

	cbteError := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 500_000})
	eventoOutbox(e, "ComprobanteEmisionPedida", fmt.Sprintf(`{"comprobante_id":%d}`, cbteError), "ERROR", 1)
	conError := ventaDeComprobante(e, cbteError)

	cbteRech := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 600_000})
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, cbteRech)
	rechazada := ventaDeComprobante(e, cbteRech)

	cbteDesc := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 700_000})
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, cbteDesc)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE id = ?`, cbteDesc)
	descartada := ventaDeComprobante(e, cbteDesc)

	mixta := e.NuevaVentaConPagos(
		fiscaltest.PagoFx{Medio: "FIADO", Monto: 50_000},
		fiscaltest.PagoFx{Medio: "QR", Monto: 30_000, Cuit: fiscaltest.CuitA},
		fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 20_000},
		fiscaltest.PagoFx{Medio: "QR", Monto: 10_000, Cuit: fiscaltest.CuitA},
	).ID
	eventoOutbox(e, "VentaFacturacionPedida", fmt.Sprintf(`{"venta_id":%d,"politica":"digitales"}`, mixta), "PENDIENTE", 0)

	repo := sqlite.NuevoRepositorio(e.Base)
	q := &contador{Ejecutor: e.Base.Lector()}
	ventas, err := repo.ListarVentasEntre(t.Context(), q, servicio.FiltroVentas{Limite: 50})
	if err != nil {
		t.Fatal(err)
	}
	if q.n.Load() != 2 {
		t.Errorf("consultas = %d, quiero 2 para toda la página", q.n.Load())
	}
	porID := map[int64]servicio.VentaResumen{}
	for _, v := range ventas {
		porID[v.ID] = v
	}
	casos := []struct {
		nombre string
		id     int64
		medios []dominio.MedioPago
		want   dominio.EstadoFacturaVenta
	}{
		{"efectivo sin factura", sinFactura, []dominio.MedioPago{"EFECTIVO"}, dominio.FacturaSin},
		{"pendiente", enTramite, []dominio.MedioPago{"TRANSFERENCIA"}, dominio.FacturaEnTramite},
		{"con CAE", facturada, []dominio.MedioPago{"TRANSFERENCIA"}, dominio.FacturaFacturada},
		{"emisión reintentando", reintentando, []dominio.MedioPago{"TRANSFERENCIA"}, dominio.FacturaReintentando},
		{"emisión en error", conError, []dominio.MedioPago{"TRANSFERENCIA"}, dominio.FacturaConError},
		{"rechazada", rechazada, []dominio.MedioPago{"TRANSFERENCIA"}, dominio.FacturaRechazada},
		{"descartada", descartada, []dominio.MedioPago{"TRANSFERENCIA"}, dominio.FacturaSin},
		{"mixta con pedido abierto", mixta, []dominio.MedioPago{"EFECTIVO", "QR", "FIADO"}, dominio.FacturaEnTramite},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v, ok := porID[c.id]
			if !ok {
				t.Fatalf("falta la venta %d", c.id)
			}
			if got := dominio.OrdenarMedios(v.Medios); !slices.Equal(got, c.medios) {
				t.Errorf("medios = %v, quiero %v", got, c.medios)
			}
			if got := dominio.ResumirFactura(v.Fiscal); got != c.want {
				t.Errorf("factura = %q (%+v), quiero %q", got, v.Fiscal, c.want)
			}
		})
	}

	// Filtro por total exacto (T-DIS-04): solo la de $3.000.
	total := dinero.Centavos(300_000)
	solo, err := repo.ListarVentasEntre(t.Context(), e.Base.Lector(), servicio.FiltroVentas{TotalCentavos: &total})
	if err != nil || len(solo) != 1 || solo[0].ID != facturada {
		t.Fatalf("filtro por total = %+v, %v", solo, err)
	}
	// Combinado con el número (AND): otro número no trae nada.
	num := int64(1)
	nada, err := repo.ListarVentasEntre(t.Context(), e.Base.Lector(), servicio.FiltroVentas{TotalCentavos: &total, NumeroTicket: &num})
	if err != nil || len(nada) != 0 {
		t.Fatalf("total + número = %+v, %v", nada, err)
	}
}
