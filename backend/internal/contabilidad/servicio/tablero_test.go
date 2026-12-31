// T-AND3-03 (RF-79 @AND-3): el tablero del Dueño en el celular. El día se suma con la misma regla que el Cierre X.
package servicio_test

import (
	"reflect"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func TestTablero_ElDiaEsElDelCierreX_RF79(t *testing.T) {
	e := nuevoCCDigital(t)
	turno := e.turnoAbierto()

	// Ayer, en un turno ya cerrado: una venta a la misma hora, otra una hora más tarde y otra de anteayer.
	ayer := func(desplazo time.Duration, medio string, monto int64) {
		t.Helper()
		f := db.Fecha(e.reloj.Ahora().Add(-24*time.Hour + desplazo))
		viejo := e.exec(`INSERT INTO caja_turno (usuario_id, dispositivo_id, apertura, cierre, fondo_fijo_centavos,
			esperado_efectivo_centavos, contado_efectivo_centavos, diferencia_centavos, estado, created_at)
			SELECT usuario_id, dispositivo_id, ?1, ?1, 0, 0, 0, -150000, 'CERRADO', ?1 FROM caja_turno WHERE id = ?2`, f, turno)
		v := e.venta(viejo, monto, "Confirmada")
		e.exec(`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, aprobado_manual, created_at)
			VALUES (?, ?, ?, ?, 0, 'APROBADO', 1, ?)`, v, viejo, medio, monto, f)
	}
	ayer(0, "EFECTIVO", 700_000)
	ayer(time.Hour, "EFECTIVO", 9_000_000)
	ayer(-24*time.Hour, "EFECTIVO", 8_000_000)

	// Hoy: efectivo con vuelto, un pago mixto y una deuda cobrada, que no es una venta.
	v1 := e.venta(turno, 500_050, "Confirmada")
	e.pago(v1, turno, "EFECTIVO", 500_050, 49_950)
	v2 := e.venta(turno, 300_000, "Confirmada")
	e.pago(v2, turno, "EFECTIVO", 100_000, 0)
	e.exec(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, aprobado_manual, created_at)
		VALUES (?, ?, ?, 'TRANSFERENCIA', 200000, 0, 'APROBADO', 1, ?)`, v2, turno, e.cuenta, db.Fecha(e.reloj.Ahora()))
	e.fiar(80_000)
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, dominio.PedidoCobroCC{MontoCentavos: 30_000}); err != nil {
		t.Fatal(err)
	}

	tb, err := e.svc.Tablero(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	quiero := []dominio.MedioDelDia{
		{Medio: "EFECTIVO", HoyCentavos: 600_050, AyerCentavos: 700_000},
		{Medio: "TRANSFERENCIA", HoyCentavos: 200_000},
		{Medio: "FIADO", HoyCentavos: 80_000},
	}
	if !reflect.DeepEqual(tb.Medios, quiero) {
		t.Errorf("medios = %+v; quiero %+v", tb.Medios, quiero)
	}
	if tb.HoyCentavos != 880_050 || tb.AyerCentavos != 700_000 || tb.Ventas != 3 {
		t.Errorf("hoy %d, ayer %d, ventas %d; quiero 880050, 700000 y 3", tb.HoyCentavos, tb.AyerCentavos, tb.Ventas)
	}

	x, err := e.svc.CierreX(conCaja(t), false, nil)
	if err != nil {
		t.Fatal(err)
	}
	porMedio := map[string]dinero.Centavos{}
	for _, m := range x.VentasPorMedio {
		porMedio[m.Medio] = m.MontoCentavos
	}
	for _, m := range tb.Medios {
		if m.HoyCentavos != porMedio[m.Medio] {
			t.Errorf("%s: tablero %d, Cierre X %d", m.Medio, m.HoyCentavos, porMedio[m.Medio])
		}
		delete(porMedio, m.Medio)
	}
	if len(porMedio) != 0 || tb.Ventas != x.CantidadVentas {
		t.Errorf("el Cierre X tiene además %v; ventas %d y %d", porMedio, tb.Ventas, x.CantidadVentas)
	}
	if tb.Turno == nil || tb.Turno.VendidoCentavos != 880_050 || tb.Turno.Operador != x.Operador || !tb.Turno.Apertura.Equal(x.Apertura) {
		t.Errorf("turno = %+v", tb.Turno)
	}
	if tb.UltimoCierre == nil || tb.UltimoCierre.DiferenciaCentavos != -150_000 {
		t.Errorf("último cierre = %+v; quiero la diferencia de -150000", tb.UltimoCierre)
	}

	// Pasada la medianoche con el mismo turno: el día arranca de cero y el turno sigue siendo el del Cierre X.
	e.reloj.Avanzar(24 * time.Hour)
	if tb, err = e.svc.Tablero(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	if tb.HoyCentavos != 0 || tb.Ventas != 0 || tb.AyerCentavos != 880_050 || tb.Turno == nil || tb.Turno.VendidoCentavos != 880_050 {
		t.Errorf("al otro día = %+v, turno %+v", tb, tb.Turno)
	}
}

func TestTablero_SinTurnoNiCierres_RF79(t *testing.T) {
	e := nuevoEntorno(t)
	tb, err := e.svc.Tablero(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	if tb.Turno != nil || tb.UltimoCierre != nil || tb.HoyCentavos != 0 || tb.Medios == nil || tb.Topes == nil {
		t.Errorf("tablero vacío = %+v", tb)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != 0 {
		t.Errorf("auditorías = %d; solo lee", n)
	}
}
