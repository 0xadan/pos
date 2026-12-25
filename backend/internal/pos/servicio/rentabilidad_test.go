// RF-22, RN-26, CP-66, CP-67 (T-PC5-06): rentabilidad neta y mapa sobre SQLite.
package servicio_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

type comisionesFalsas struct{ filas []dominio.TarifaComision }

func (c *comisionesFalsas) Tarifas(context.Context) ([]dominio.TarifaComision, error) {
	return c.filas, nil
}

// RF-22: el ranking suma igual que el informe de ventas (con una devolución adentro).
func TestRentabilidad_SumaIgualInformeVentas(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.prepararProducto("Yerba", 100_000, "7790387000019")
	e.prepararProducto("Fideos", 40_000, "7790387000026")
	efectivo := func(m int64) dominio.TramoCobro {
		return dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: dinero.Centavos(m), EfectivoRecibidoCentavos: cent(m)}
	}
	var primera dominio.Venta
	for i := range 3 {
		e.escanear("7790387000019", 1)
		e.escanear("7790387000026", 1)
		v := e.cobrar(efectivo(140_000)).Venta
		if i == 0 {
			primera = v
		}
	}
	e.reloj.Avanzar(24 * time.Hour)
	if _, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
		VentaID: primera.ID, Motivo: "Vencido", Total: true, PIN: registro.Secreto(pinDuenoPrueba),
	}); err != nil {
		t.Fatal(err)
	}
	e.pos.ConComisiones(&comisionesFalsas{}, dominio.ConfigRentabilidadPorDefecto())

	inf, err := e.pos.InformeVentas(conCaja(t), "2026-12-01", "2026-12-02")
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.pos.Rentabilidad(conCaja(t), "2026-12-01", "2026-12-02")
	if err != nil {
		t.Fatal(err)
	}
	if r.Totales.MontoCentavos != inf.NetoCentavos {
		t.Fatalf("monto %d != neto del informe %d", r.Totales.MontoCentavos, inf.NetoCentavos)
	}
	monto := map[string]int64{}
	for _, p := range r.Productos {
		monto[p.Nombre] = int64(p.MontoCentavos)
		if p.ComisionCentavos != 0 || p.NetaCentavos != p.GananciaCentavos {
			t.Errorf("efectivo no tiene comisión: %+v", p)
		}
	}
	for _, p := range inf.Productos {
		if monto[p.Nombre] != int64(p.MontoCentavos) {
			t.Errorf("%s: %d != %d", p.Nombre, monto[p.Nombre], p.MontoCentavos)
		}
	}
	if len(r.Productos) != len(inf.Productos) || len(r.Rubros) != len(inf.Rubros) {
		t.Fatalf("filas: %d/%d productos, %d/%d rubros", len(r.Productos), len(inf.Productos), len(r.Rubros), len(inf.Rubros))
	}
}

// RN-26, CP-67: cargar una comisión nueva después no cambia lo ya calculado del pasado.
func TestRentabilidad_CambioDeComisionNoTocaPasado(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.prepararProducto("Yerba", 100_000, "7790387000019")
	e.escanear("7790387000019", 1)
	v := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}).Venta
	f0 := db.Fecha(e.reloj.Ahora())
	for _, q := range []string{
		`INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at) VALUES ('20123456786', 'Don José', 1, '` + f0 + `', '` + f0 + `')`,
		`INSERT INTO cuenta_cobro (id, cuit, tipo, nombre, admite_qr, activo, created_at, updated_at) VALUES (7, '20123456786', 'MANUAL', 'Caja QR', 1, 1, '` + f0 + `', '` + f0 + `')`,
	} {
		if _, err := e.base.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	// Un cobro QR registrado a mano sobre la venta (la cuenta 7 no necesita existir: no hay FK).
	if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, created_at)
		SELECT id, turno_id, 7, 'QR', 100000, 'APROBADO', fecha_hora FROM venta WHERE id = ?`, v.ID); err != nil {
		t.Fatal(err)
	}
	antes := e.reloj.Ahora().Add(-30 * 24 * time.Hour)
	f := &comisionesFalsas{filas: []dominio.TarifaComision{{ID: 1, CuentaCobroID: 7, Medio: dominio.MedioQR, PB: 99, VigenteDesde: antes}}}
	e.pos.ConComisiones(f, dominio.ConfigRentabilidadPorDefecto())
	r1, err := e.pos.Rentabilidad(conCaja(t), "2026-12-01", "2026-12-02")
	if err != nil {
		t.Fatal(err)
	}
	if r1.Totales.ComisionCentavos != 990 || !r1.Totales.ComisionEstimada {
		t.Fatalf("comisión = %+v", r1.Totales)
	}
	f.filas = append(f.filas, dominio.TarifaComision{ID: 2, CuentaCobroID: 7, Medio: dominio.MedioQR, PB: 500, VigenteDesde: e.reloj.Ahora().Add(time.Hour)})
	r2, _ := e.pos.Rentabilidad(conCaja(t), "2026-12-01", "2026-12-02")
	if r2.Totales != r1.Totales {
		t.Fatalf("el pasado cambió: %+v → %+v", r1.Totales, r2.Totales)
	}
	m, err := e.pos.MapaProductos(conCaja(t), 30)
	if err != nil || m.Dias != 30 || len(m.Productos) != 1 {
		t.Fatalf("mapa: %+v, %v", m, err)
	}
	if _, err := e.pos.MapaProductos(conCaja(t), 45); err == nil {
		t.Fatal("45 días no es válido")
	}
}

// RN-26 (T-NUE-123, ADR 0126): de un cobro de cuenta anulado no se cuenta la comisión estimada; la que Mercado Pago cobró de
// verdad, sí.
func TestRentabilidad_CobroDeCuentaAnulado(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.prepararProducto("Yerba", 100_000, "7790387000019")
	e.escanear("7790387000019", 1)
	e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)})
	f := db.Fecha(e.reloj.Ahora())
	sql := func(q string, args ...any) {
		t.Helper()
		if _, err := e.base.Escritor().ExecContext(t.Context(), q, args...); err != nil {
			t.Fatal(err)
		}
	}
	sql(`INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at) VALUES ('20123456786', 'Don José', 1, ?, ?)`, f, f)
	sql(`INSERT INTO cuenta_cobro (id, cuit, tipo, nombre, admite_qr, activo, created_at, updated_at) VALUES (7, '20123456786', 'MANUAL', 'Caja QR', 1, 1, ?, ?)`, f, f)
	sql(`INSERT INTO cliente (id, nombre, limite_centavos, activo, created_at, updated_at) VALUES (70, 'Marta', 0, 1, ?, ?)`, f, f)
	for i, real := range []any{nil, 1_234} { // uno con comisión estimada y otro con la real
		pago, mov := 700+i, 800+10*i
		sql(`INSERT INTO movimiento_cc (id, cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
			SELECT ?, 70, turno_id, usuario_id, 'PAGO', -100000, 0, ?, ? FROM venta LIMIT 1`, mov, f, f)
		sql(`INSERT INTO movimiento_cc (id, cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
			SELECT ?, 70, turno_id, usuario_id, 'AJUSTE', 100000, 0, ?, ? FROM venta LIMIT 1`, mov+1, f, f)
		sql(`INSERT INTO pago (id, movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, comision_real_centavos, created_at)
			SELECT ?, ?, turno_id, 7, 'QR', 100000, 'APROBADO', ?, ? FROM venta LIMIT 1`, pago, mov, real, f)
	}
	e.pos.ConComisiones(&comisionesFalsas{filas: []dominio.TarifaComision{{ID: 1, CuentaCobroID: 7, Medio: dominio.MedioQR, PB: 99,
		VigenteDesde: e.reloj.Ahora().Add(-24 * time.Hour)}}}, dominio.ConfigRentabilidadPorDefecto())
	comision := func() dinero.Centavos {
		t.Helper()
		r, err := e.pos.Rentabilidad(conCaja(t), "2026-12-01", "2026-12-02")
		if err != nil {
			t.Fatal(err)
		}
		return r.CuentaCorrienteCentavos
	}
	if c := comision(); c != 990+1_234 {
		t.Fatalf("antes de anular = %d; quiero %d", c, 990+1_234)
	}
	for i := range 2 {
		sql(`INSERT INTO anulacion_cobro_cc (pago_id, movimiento_cc_id, turno_id, monto_centavos, motivo, usuario_id, autorizado_por, clave_solicitud, created_at)
			SELECT ?, ?, turno_id, 100000, 'x', usuario_id, usuario_id, ?, ? FROM venta LIMIT 1`, 700+i, 801+10*i, fmt.Sprintf("k%d", i), f)
	}
	if c := comision(); c != 1_234 {
		t.Errorf("anulados = %d; quiero solo la real, 1234", c)
	}
}
