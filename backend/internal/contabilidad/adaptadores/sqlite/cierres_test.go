// RF-20 RN-22 CP-45 (T-PC1-18 tanda 2, supuestos 2, 6 y 8 del plan):
// repositorio SQLite de cierres. El resumen suma por PAGO.turno_id (un ticket
// pausado en el turno 1 y cobrado en el 2 cuenta en el 2), el fiado va a
// "ventas por medio" y no al esperado, y "hasta" deja afuera lo posterior.
// Bloqueos del Z, tickets en espera, cierre del turno y lista de cerrados.
//
// Contrato que asumen estas pruebas (sqlite.Repositorio; tipos de dominio en
// contabilidad/servicio/caja_ayudas_test.go):
//
//	ResumenTurno(ctx, q, turnoID int64, hasta time.Time) (dominio.ResumenTurno, error) // pagos por created_at <= hasta, movimientos por fecha_hora <= hasta; inexistente: ErrSinTurno
//	CerrarTurno(ctx, q, turnoID int64, esperado, contado, diferencia dinero.Centavos, cierre time.Time) error // si no está ABIERTO: dominio.ErrSinTurno
//	ContarBloqueosCierre(ctx, q) (int, error) // ventas EnCurso con algún ítem activo (devuelto < cantidad) + EsperandoPago
//	ContarPausadas(ctx, q) (int, error)        // ventas Pausada de todos los dispositivos
//	ListarCerrados(ctx, q, limite int) ([]dominio.CierreTurno, error) // CERRADO, cierre DESC, id DESC
//	ObtenerCierre(ctx, q, turnoID int64) (dominio.CierreTurno, error)  // inexistente o abierto: dominio.ErrCierreNoExiste
package sqlite_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func cents(v int64) dinero.Centavos { return dinero.Centavos(v) }

func (e *entornoRepoCaja) venta(turno int64, num int64, estado string, cuando time.Time) int64 {
	e.t.Helper()
	f := db.Fecha(cuando)
	return e.exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
		total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (?, ?, ?, ?, ?, 0, 0, 0, ?, 0, ?)`, num, turno, e.usuario, e.caja, f, estado, f)
}

func (e *entornoRepoCaja) item(venta int64, anulado bool, cuando time.Time) {
	e.t.Helper()
	dev := 0
	if anulado {
		dev = 1000
	}
	var prod int64
	if err := e.b.Lector().QueryRowContext(e.t.Context(), "SELECT id FROM producto WHERE codigo_generico = '01'").Scan(&prod); err != nil {
		e.t.Fatal(err)
	}
	e.exec(`INSERT INTO item_venta (venta_id, producto_id, tipo, descripcion, cantidad_milesimas, unidades_por_pack,
		precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
		VALUES (?, ?, 'GENERICO', 'Almacén', 1000, 1, 100000, 100000, 0, 1, ?, ?)`, venta, prod, dev, db.Fecha(cuando))
}

func (e *entornoRepoCaja) pago(venta, turno int64, medio string, monto, vuelto int64, cuando time.Time) {
	e.t.Helper()
	var aut any
	if medio == "FIADO" {
		aut = e.usuario
	}
	e.exec(`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, autorizado_por, created_at)
		VALUES (?, ?, ?, ?, ?, 'APROBADO', ?, ?)`, venta, turno, medio, monto, vuelto, aut, db.Fecha(cuando))
}

func (e *entornoRepoCaja) abrirOtro(fondo int64, cuando time.Time) int64 {
	e.t.Helper()
	id, err := e.repo.InsertarTurno(e.t.Context(), e.b.Escritor(), e.usuario, e.caja, dominio.Turno{
		Estado: dominio.EstadoAbierto, FondoFijoCentavos: cents(fondo), Apertura: cuando,
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *entornoRepoCaja) cerrar(turno int64, esperado, contado int64, cuando time.Time) {
	e.t.Helper()
	if err := e.repo.CerrarTurno(e.t.Context(), e.b.Escritor(), turno, cents(esperado), cents(contado), cents(contado-esperado), cuando); err != nil {
		e.t.Fatalf("CerrarTurno(%d): %v", turno, err)
	}
}

// RN-22, supuesto 8, CP-45: suma por PAGO.turno_id, fiado fuera del
// esperado, hasta inclusive.
func TestRepositorio_ResumenTurno_SumaPorPagoTurnoID(t *testing.T) {
	e := nuevoRepoCaja(t)
	turno1 := e.turno
	// Ticket pausado en el turno 1.
	pausada := e.venta(turno1, 1, "Pausada", t0Caja.Add(time.Hour))
	e.item(pausada, false, t0Caja.Add(time.Hour))
	e.cerrar(turno1, 5_000_000, 5_000_000, t0Caja.Add(2*time.Hour))

	inicio2 := t0Caja.Add(3 * time.Hour)
	turno2 := e.abrirOtro(2_000_000, inicio2)
	// Se retoma y se cobra en el turno 2 en efectivo ($1.500 con $2.000).
	e.exec("UPDATE venta SET estado = 'Confirmada' WHERE id = ?", pausada)
	e.pago(pausada, turno2, "EFECTIVO", 150_000, 50_000, inicio2.Add(time.Minute))
	// Venta fiado de $2.500 en el turno 2.
	fiado := e.venta(turno2, 2, "Confirmada", inicio2.Add(2*time.Minute))
	e.item(fiado, false, inicio2.Add(2*time.Minute))
	e.pago(fiado, turno2, "FIADO", 250_000, 0, inicio2.Add(2*time.Minute))
	hasta := inicio2.Add(3 * time.Minute)
	e.insertar(turno2, dominio.MovCajaIngreso, 1_000_000, ptr("Cambio del banco"), nil, hasta) // justo en el corte: entra
	// Después del corte: no entran.
	tarde := e.venta(turno2, 3, "Confirmada", hasta.Add(time.Millisecond))
	e.item(tarde, false, hasta.Add(time.Millisecond))
	e.pago(tarde, turno2, "EFECTIVO", 99_900, 0, hasta.Add(time.Millisecond))
	e.insertar(turno2, dominio.MovCajaRetiro, 300_000, nil, nil, hasta.Add(time.Millisecond))

	r, err := e.repo.ResumenTurno(t.Context(), e.b.Lector(), turno2, hasta)
	if err != nil {
		t.Fatalf("ResumenTurno: %v", err)
	}
	c := r.Componentes
	if r.TurnoID != turno2 || !r.Apertura.Equal(inicio2) || !r.Hasta.Equal(hasta) || r.Operador != "Dueño" || r.CantidadVentas != 2 {
		t.Errorf("resumen = turno %d apertura %v hasta %v operador %q ventas %d", r.TurnoID, r.Apertura, r.Hasta, r.Operador, r.CantidadVentas)
	}
	if c.FondoFijoCentavos != 2_000_000 || c.PagosEfectivoVentasCentavos != 150_000 || c.IngresosCentavos != 1_000_000 || c.RetirosCentavos != 0 {
		t.Errorf("componentes = %+v", c)
	}
	if got := r.EsperadoCentavos(); got != 3_150_000 {
		t.Errorf("esperado = %d; quiero 3150000 (20.000 + 1.500 + 10.000; el fiado no suma)", got)
	}
	quiero := []dominio.VentasMedio{{Medio: "EFECTIVO", MontoCentavos: 150_000}, {Medio: "FIADO", MontoCentavos: 250_000}}
	if !slices.Equal(r.VentasPorMedio, quiero) {
		t.Errorf("ventas por medio = %+v; quiero %+v", r.VentasPorMedio, quiero)
	}
	if len(r.Movimientos) != 1 || r.Movimientos[0].Tipo != dominio.MovCajaIngreso {
		t.Errorf("movimientos = %+v; quiero solo el ingreso", r.Movimientos)
	}

	// El turno 1 no ve la venta que se cobró en el 2.
	r1, err := e.repo.ResumenTurno(t.Context(), e.b.Lector(), turno1, t0Caja.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if r1.CantidadVentas != 0 || r1.Componentes.PagosEfectivoVentasCentavos != 0 || len(r1.VentasPorMedio) != 0 || r1.EsperadoCentavos() != 5_000_000 {
		t.Errorf("turno 1 = %+v; quiero solo el fondo", r1)
	}
	if _, err := e.repo.ResumenTurno(t.Context(), e.b.Lector(), 9999, hasta); !errors.Is(err, dominio.ErrSinTurno) {
		t.Errorf("turno inexistente = %v; quiero ErrSinTurno", err)
	}
}

// Supuesto 2: bloquean EnCurso con ítems activos y EsperandoPago; no
// bloquean EnCurso vacío, con ítems anulados, ni Pausada. Pausadas se cuentan aparte.
func TestRepositorio_ContarBloqueosCierre(t *testing.T) {
	e := nuevoRepoCaja(t)
	contar := func() (int, int) {
		t.Helper()
		b, err := e.repo.ContarBloqueosCierre(t.Context(), e.b.Lector())
		if err != nil {
			t.Fatal(err)
		}
		p, err := e.repo.ContarPausadas(t.Context(), e.b.Lector())
		if err != nil {
			t.Fatal(err)
		}
		return b, p
	}
	if b, p := contar(); b != 0 || p != 0 {
		t.Fatalf("sin ventas = %d, %d; quiero 0, 0", b, p)
	}
	// Dispositivo extra: un EnCurso por dispositivo (índice único).
	f := db.Fecha(t0Caja)
	otro := e.exec(`INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at) VALUES ('Celular', 'PWA', 1, ?, ?)`, f, f)

	vacia := e.venta(e.turno, 1, "EnCurso", t0Caja)
	e.item(vacia, true, t0Caja) // Supr
	if b, _ := contar(); b != 0 {
		t.Fatalf("EnCurso con ítems anulados bloquea (%d)", b)
	}
	for i, est := range []string{"Pausada", "Pausada"} {
		v := e.venta(e.turno, int64(10+i), est, t0Caja)
		e.item(v, false, t0Caja)
	}
	if b, p := contar(); b != 0 || p != 2 {
		t.Fatalf("con 2 pausadas = %d, %d; quiero 0, 2", b, p)
	}
	esp := e.venta(e.turno, 20, "EsperandoPago", t0Caja)
	e.item(esp, false, t0Caja)
	if b, _ := contar(); b != 1 {
		t.Fatalf("con EsperandoPago = %d; quiero 1", b)
	}
	// EnCurso con un ítem activo en otro dispositivo.
	r := e.exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
		VALUES (30, ?, ?, ?, ?, 'EnCurso', ?)`, e.turno, e.usuario, otro, f, f)
	e.item(r, false, t0Caja)
	if b, p := contar(); b != 2 || p != 2 {
		t.Fatalf("con EnCurso activo = %d, %d; quiero 2, 2", b, p)
	}
}

// Supuesto 6: ListarCerrados devuelve los CERRADO, más reciente primero,
// hasta el límite, sin el abierto; ObtenerCierre da los importes congelados;
// CerrarTurno sobre un turno que no está abierto falla.
func TestRepositorio_ListarCerrados(t *testing.T) {
	e := nuevoRepoCaja(t)
	var ids []int64
	cuando := t0Caja
	actual := e.turno
	for i := range 12 {
		cuando = cuando.Add(time.Hour)
		e.cerrar(actual, int64(1_000_000+i), int64(1_000_000+i-100), cuando)
		ids = append(ids, actual)
		cuando = cuando.Add(time.Hour)
		actual = e.abrirOtro(1_000_000, cuando)
	}
	l, err := e.repo.ListarCerrados(t.Context(), e.b.Lector(), 10)
	if err != nil {
		t.Fatalf("ListarCerrados: %v", err)
	}
	if len(l) != 10 {
		t.Fatalf("cerrados = %d; quiero 10", len(l))
	}
	for i, c := range l {
		quiero := ids[len(ids)-1-i]
		if c.TurnoID != quiero || c.TurnoID == actual || c.DiferenciaCentavos != -100 || c.Operador != "Dueño" ||
			c.Cierre.Location() != time.UTC || !c.Cierre.After(c.Apertura) {
			t.Errorf("cerrado[%d] = %+v; quiero turno %d", i, c, quiero)
		}
	}
	if l2, err := e.repo.ListarCerrados(t.Context(), e.b.Lector(), 3); err != nil || len(l2) != 3 {
		t.Errorf("límite 3 = %d, %v", len(l2), err)
	}

	c, err := e.repo.ObtenerCierre(t.Context(), e.b.Lector(), ids[0])
	if err != nil || c.TurnoID != ids[0] || c.EsperadoCentavos != 1_000_000 || c.ContadoCentavos != 999_900 ||
		c.DiferenciaCentavos != -100 || c.FondoFijoCentavos != 5_000_000 {
		t.Fatalf("ObtenerCierre = %+v, %v", c, err)
	}
	for _, id := range []int64{actual, 9999} {
		if _, err := e.repo.ObtenerCierre(t.Context(), e.b.Lector(), id); !errors.Is(err, dominio.ErrCierreNoExiste) {
			t.Errorf("ObtenerCierre(%d) = %v; quiero ErrCierreNoExiste", id, err)
		}
	}
	// Doble cierre: el turno ya no está ABIERTO.
	if err := e.repo.CerrarTurno(t.Context(), e.b.Escritor(), ids[0], 0, 0, 0, cuando); !errors.Is(err, dominio.ErrSinTurno) {
		t.Errorf("CerrarTurno sobre cerrado = %v; quiero ErrSinTurno", err)
	}
}
