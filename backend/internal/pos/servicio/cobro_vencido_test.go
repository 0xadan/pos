// RF-86, RF-71, CP-63, CP-34, RN-21, @PC-4 HU-07 «Aviso de saldo vencido al asignar con W» (T-PC4-07): el saldo
// vencido es solo un aviso. Con 3.000 vencidos, límite 20.000 y saldo 6.000, un fiado de 2.000 se cobra sin PIN y uno
// de 15.000 (supera el límite) sigue pidiendo el PIN del Dueño, como hoy.
package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

func TestCobroFiado_ConVencido_CP63(t *testing.T) {
	e := nuevoEntornoCobro(t)
	cli := e.crearCliente("Juan Pérez", 2_000_000, 0)
	var turno int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`).Scan(&turno); err != nil {
		t.Fatal(err)
	}
	// CP-62: cargos 10.000 (70 d), 5.000 (40 d), 3.000 (5 d) y pago 12.000 (ayer) → saldo 6.000, vencido 3.000.
	for _, m := range []struct {
		tipo  string
		monto int64
		dias  int
	}{{"CARGO", 1_000_000, 70}, {"CARGO", 500_000, 40}, {"CARGO", 300_000, 5}, {"PAGO", -1_200_000, 1}} {
		f := db.Fecha(fechaRef.Add(-time.Duration(m.dias) * 24 * time.Hour))
		if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO movimiento_cc
			(cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at) VALUES (?, ?, ?, ?, ?, 0, ?, ?)`,
			cli, turno, e.dueno, m.tipo, m.monto, f, f); err != nil {
			t.Fatal(err)
		}
	}
	vencido := func() int64 {
		t.Helper()
		c, err := e.cont.ObtenerCliente(conCaja(t), cli)
		if err != nil {
			t.Fatal(err)
		}
		return int64(c.Antiguedad.VencidoCentavos)
	}
	if v := vencido(); v != 300_000 {
		t.Fatalf("vencido inicial = %d; quiero 300000 (3.000)", v)
	}

	fiar := func(cod string, monto int64, pin registro.Secreto) error {
		t.Helper()
		e.escanear(cod, 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cli); err != nil {
			t.Fatal(err)
		}
		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: dinero.Centavos(monto)}}, PIN: pin,
		})
		return err
	}

	// Fiado de 2.000: 6.000 + 2.000 = 8.000 < 20.000, sin PIN pese al vencido.
	e.prepararProducto("Yerba", 200_000, "7796666666001")
	if err := fiar("7796666666001", 200_000, ""); err != nil {
		t.Fatalf("fiado de 2.000 con vencido = %v; quiero éxito sin PIN", err)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionFiadoSobreLimite); n != 0 {
		t.Errorf("FIADO_SOBRE_LIMITE = %d; quiero 0 (dentro del límite)", n)
	}
	if v := vencido(); v != 300_000 {
		t.Errorf("vencido tras el fiado = %d; quiero 300000 (el cargo nuevo no está vencido)", v)
	}

	// Fiado de 15.000: 8.000 + 15.000 = 23.000 > 20.000, pide PIN como hoy; con el PIN del Dueño se cobra.
	e.prepararProducto("Jamón entero", 1_500_000, "7796666666002")
	if err := fiar("7796666666002", 1_500_000, ""); !errors.Is(err, dominio.ErrPINRequerido) {
		t.Fatalf("fiado de 15.000 sin PIN = %v; quiero ErrPINRequerido", err)
	}
	if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
		Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 1_500_000}}, PIN: registro.Secreto(pinDuenoPrueba),
	}); err != nil {
		t.Fatalf("fiado de 15.000 con PIN = %v; quiero éxito", err)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionFiadoSobreLimite); n != 1 {
		t.Errorf("FIADO_SOBRE_LIMITE = %d; quiero 1", n)
	}
}
