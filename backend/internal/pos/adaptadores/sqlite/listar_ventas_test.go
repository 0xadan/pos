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

	cbteTramite := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 200_000})
	eventoOutbox(e, "ComprobanteEmisionPedida", fmt.Sprintf(`{"comprobante_id":%d}`, cbteTramite), "PENDIENTE", 0)
	enTramite := ventaDeComprobante(e, cbteTramite)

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

// emision publica un ComprobanteEmisionPedida del comprobante.
func emision(e *fiscaltest.Entorno, cbte int64, estado string, intentos int) {
	e.T.Helper()
	eventoOutbox(e, "ComprobanteEmisionPedida", fmt.Sprintf(`{"comprobante_id":%d}`, cbte), estado, intentos)
}

// cierre agrega un evento cerrado (PROCESADO) con su código en ultimo_error.
func cierre(e *fiscaltest.Entorno, evento, payload, codigo string) {
	e.T.Helper()
	e.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, ultimo_error, proximo_intento, procesado_en, created_at)
		VALUES (?, ?, 'PROCESADO', 1, ?, '2026-12-11T15:00:00.000Z', '2026-12-11T15:00:01.000Z', '2026-12-11T15:00:00.000Z')`, evento, payload, codigo)
}

// RN-04 RN-19 ADR-0045 T-DIS-04 (revisión F4): incidentes, reintentos reales, NC, eventos duplicados, medios
// solo aprobados y facturación omitida.
func TestListarVentas_CorreccionesF4(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	nuevo := func() int64 { return e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{}) }

	// Punto 1: PendienteCAE cuya emisión se cerró con un incidente (o sin ningún evento abierto) = serie trabada.
	cbteConflicto := nuevo()
	cierre(e, "ComprobanteEmisionPedida", fmt.Sprintf(`{"comprobante_id":%d}`, cbteConflicto), "conflicto_cae")
	cbteSinEvento := nuevo()
	// Un incidente viejo con un intento más nuevo en marcha ya no traba (igual que EmisionesAbiertas).
	cbteDestrabado := nuevo()
	cierre(e, "ComprobanteEmisionPedida", fmt.Sprintf(`{"comprobante_id":%d}`, cbteDestrabado), "pv_cambiado")
	emision(e, cbteDestrabado, "PENDIENTE", 0)

	// Punto 2: reintentando solo con un intento fallido.
	cbtePend0 := nuevo()
	emision(e, cbtePend0, "PENDIENTE", 0)
	cbteProc1 := nuevo()
	emision(e, cbteProc1, "EN_PROCESO", 1)
	cbteProc2 := nuevo()
	emision(e, cbteProc2, "EN_PROCESO", 2)
	cbtePend1 := nuevo()
	emision(e, cbtePend1, "PENDIENTE", 1)

	// Punto 4: dos eventos abiertos del mismo comprobante cuentan una sola vez.
	cbteDoble := nuevo()
	emision(e, cbteDoble, "PENDIENTE", 0)
	emision(e, cbteDoble, "EN_PROCESO", 1)

	// Punto 3: NC de la venta.
	cbteNCPend := nuevo()
	e.Facturar(cbteNCPend, 51)
	ncPend := e.NuevaNC(cbteNCPend, 10_000)
	emision(e, ncPend, "PENDIENTE", 0)
	cbteNCRech := nuevo()
	e.Facturar(cbteNCRech, 52)
	ncRech := e.NuevaNC(cbteNCRech, 10_000)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, ncRech)

	// Pedido de facturación: primer intento en curso, y en ERROR.
	pedidoProc1 := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 10_000, Cuit: fiscaltest.CuitA}).ID
	eventoOutbox(e, "VentaFacturacionPedida", fmt.Sprintf(`{"venta_id":%d}`, pedidoProc1), "EN_PROCESO", 1)
	pedidoError := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 10_000, Cuit: fiscaltest.CuitA}).ID
	eventoOutbox(e, "VentaFacturacionPedida", fmt.Sprintf(`{"venta_id":%d}`, pedidoError), "ERROR", 3)

	// Punto 7: pedido cerrado con omitido_receptor.
	omitida := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 10_000, Cuit: fiscaltest.CuitA}).ID
	cierre(e, "VentaFacturacionPedida", fmt.Sprintf(`{"venta_id":%d}`, omitida), "omitido_receptor")

	// Punto 5: pagos no aprobados y la devolución por otro medio no son medios de la venta.
	vm := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 100_000},
		fiscaltest.PagoFx{Medio: "QR", Monto: 1_000, Cuit: fiscaltest.CuitA},
		fiscaltest.PagoFx{Medio: "TARJETA", Monto: 1_000, Cuit: fiscaltest.CuitA},
		fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_000, Cuit: fiscaltest.CuitA})
	e.SQL(`UPDATE pago SET estado = 'PENDIENTE' WHERE id = ?`, vm.Pagos[1])
	e.SQL(`UPDATE pago SET estado = 'RECHAZADO' WHERE id = ?`, vm.Pagos[2])
	e.SQL(`UPDATE pago SET estado = 'ANULADO' WHERE id = ?`, vm.Pagos[3])
	e.SQL(`INSERT INTO devolucion (venta_id, tipo, usuario_id, motivo, total, monto_centavos, fecha_hora, created_at)
		VALUES (?, 'VENTA', ?, 'prueba', 0, 5000, '2026-12-11T15:00:00.000Z', '2026-12-11T15:00:00.000Z')`, vm.ID, e.Dueno)
	e.SQL(`INSERT INTO pago (devolucion_id, turno_id, medio, monto_centavos, created_at)
		SELECT (SELECT max(id) FROM devolucion), turno_id, 'FIADO', -5000, '2026-12-11T15:00:00.000Z' FROM venta WHERE id = ?`, vm.ID)

	repo := sqlite.NuevoRepositorio(e.Base)
	q := &contador{Ejecutor: e.Base.Lector()}
	ventas, err := repo.ListarVentasEntre(t.Context(), q, servicio.FiltroVentas{Limite: 100})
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
	v := func(cbte int64) int64 { return ventaDeComprobante(e, cbte) }
	casos := []struct {
		nombre string
		id     int64
		want   dominio.EstadoFacturaVenta
	}{
		{"incidente conflicto_cae", v(cbteConflicto), dominio.FacturaConError},
		{"pendiente sin evento abierto", v(cbteSinEvento), dominio.FacturaConError},
		{"incidente viejo con reintento nuevo", v(cbteDestrabado), dominio.FacturaEnTramite},
		{"pendiente sin intentos", v(cbtePend0), dominio.FacturaEnTramite},
		{"primer intento en curso", v(cbteProc1), dominio.FacturaEnTramite},
		{"segundo intento en curso", v(cbteProc2), dominio.FacturaReintentando},
		{"pendiente tras un fallo", v(cbtePend1), dominio.FacturaReintentando},
		{"dos eventos abiertos", v(cbteDoble), dominio.FacturaEnTramite},
		{"NC pendiente", v(cbteNCPend), dominio.FacturaEnTramite},
		{"NC rechazada", v(cbteNCRech), dominio.FacturaRechazada},
		{"pedido en su primer intento", pedidoProc1, dominio.FacturaEnTramite},
		{"pedido en ERROR", pedidoError, dominio.FacturaConError},
		{"pedido omitido", omitida, dominio.FacturaSin},
		{"solo efectivo aprobado", vm.ID, dominio.FacturaSin},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			vr, ok := porID[c.id]
			if !ok {
				t.Fatalf("falta la venta %d", c.id)
			}
			if got := dominio.ResumirFactura(vr.Fiscal); got != c.want {
				t.Errorf("factura = %q (%+v), quiero %q", got, vr.Fiscal, c.want)
			}
		})
	}
	if f := porID[v(cbteDoble)].Fiscal; f.Pendientes != 1 || f.ConCAE != 0 {
		t.Errorf("dos eventos abiertos: conteo = %+v, quiero una sola pendiente", f)
	}
	if f := porID[v(cbteNCPend)].Fiscal; f.ConCAE != 1 || f.Pendientes != 1 {
		t.Errorf("NC pendiente: conteo = %+v, quiero la factura con CAE y la NC pendiente", f)
	}
	if !porID[omitida].Fiscal.Omitida {
		t.Errorf("pedido omitido: Omitida = false, quiero true")
	}
	if porID[pedidoError].Fiscal.Omitida {
		t.Errorf("pedido en ERROR: Omitida = true, quiero false")
	}
	if got := dominio.OrdenarMedios(porID[vm.ID].Medios); !slices.Equal(got, []dominio.MedioPago{"EFECTIVO"}) {
		t.Errorf("medios = %v, quiero solo EFECTIVO", got)
	}
}

// RN-23.3 ADR 0047 (auditoría I30): la venta cuyo pago se unió a un cobro ya facturado figura con esa factura, y sus
// notas de crédito cuentan como las de cualquier otra.
func TestListarVentas_FacturaDelCobroUnido(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	v := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: fiscaltest.CuitA})
	e.CobroRecibidoFacturado(v.Pagos[0], fiscaltest.CuitA)
	var fac int64
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT id FROM comprobante_fiscal WHERE cobro_recibido_id IS NOT NULL`).Scan(&fac); err != nil {
		t.Fatal(err)
	}
	estado := func() dominio.EstadoFacturaVenta {
		t.Helper()
		vs, err := sqlite.NuevoRepositorio(e.Base).ListarVentasEntre(t.Context(), e.Base.Lector(), servicio.FiltroVentas{})
		if err != nil || len(vs) != 1 {
			t.Fatalf("ventas = %+v, %v", vs, err)
		}
		return dominio.ResumirFactura(vs[0].Fiscal)
	}
	emision(e, fac, "PENDIENTE", 0)
	if got := estado(); got != dominio.FacturaEnTramite {
		t.Errorf("sin CAE todavía: %q, quiero %q", got, dominio.FacturaEnTramite)
	}
	e.Facturar(fac, 1)
	if got := estado(); got != dominio.FacturaFacturada {
		t.Errorf("con CAE: %q, quiero %q", got, dominio.FacturaFacturada)
	}
}
