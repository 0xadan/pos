// RF-20 RF-50 RF-69 HU-20 RN-22 (T-PC1-18 tanda 2): repositorio SQLite de
// movimientos de caja sobre 0008_movimiento_caja.sql. Inserta y lista con el
// nombre del proveedor (lectura de proveedor, solo lectura, sin importar
// catálogo), valida proveedor activo y suma los movimientos al esperado.
//
// Contrato que asumen estas pruebas (sqlite.Repositorio; tipos de dominio en
// contabilidad/servicio/caja_ayudas_test.go):
//
//	InsertarMovimiento(ctx, q, m dominio.MovimientoCaja) (int64, error)
//	ObtenerMovimiento(ctx, q, id int64) (dominio.DetalleMovimiento, error)  // inexistente: dominio.ErrMovimientoNoExiste
//	ProveedorActivo(ctx, q, id int64) (string, error)                      // nombre; inexistente o de baja: dominio.ErrProveedorInvalido
//	ListarMovimientosTurno(ctx, q, turnoID int64, hasta time.Time) ([]dominio.DetalleMovimiento, error) // fecha_hora <= hasta; fecha_hora, id ASC
//	EfectivoEsperadoTurno suma IngresosCentavos, RetirosCentavos, PagosProveedorCentavos y GastosCentavos
package sqlite_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
)

var t0Caja = time.Date(2026, 12, 5, 11, 0, 0, 0, time.UTC) // 08:00 en Buenos Aires

type entornoRepoCaja struct {
	t       *testing.T
	b       *db.Base
	repo    *sqlite.Repositorio
	usuario int64
	caja    int64
	turno   int64
}

func nuevoRepoCaja(t *testing.T) *entornoRepoCaja {
	t.Helper()
	b, usuario, caja := abrirBase(t)
	repo := sqlite.NuevoRepositorio(b)
	turno, err := repo.InsertarTurno(t.Context(), b.Escritor(), usuario, caja, dominio.Turno{
		Estado: dominio.EstadoAbierto, FondoFijoCentavos: 5_000_000, Apertura: t0Caja,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &entornoRepoCaja{t: t, b: b, repo: repo, usuario: usuario, caja: caja, turno: turno}
}

func (e *entornoRepoCaja) exec(q string, args ...any) int64 {
	e.t.Helper()
	r, err := e.b.Escritor().ExecContext(e.t.Context(), q, args...)
	if err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return id
}

func (e *entornoRepoCaja) proveedor(nombre string, deBaja bool) int64 {
	e.t.Helper()
	f := db.Fecha(t0Caja.Add(-24 * time.Hour))
	id := e.exec(`INSERT INTO proveedor (nombre, activo, created_at, updated_at) VALUES (?, 1, ?, ?)`, nombre, f, f)
	if deBaja {
		e.exec(`UPDATE proveedor SET activo = 0, deleted_at = ?, updated_at = ? WHERE id = ?`, f, f, id)
	}
	return id
}

func (e *entornoRepoCaja) insertar(turno int64, tipo dominio.TipoMovimiento, monto int64, concepto *string, prov *int64, cuando time.Time) int64 {
	e.t.Helper()
	id, err := e.repo.InsertarMovimiento(e.t.Context(), e.b.Escritor(), dominio.MovimientoCaja{
		TurnoID: turno, UsuarioID: e.usuario, Tipo: tipo, ProveedorID: prov,
		MontoCentavos: cents(monto), Concepto: concepto, FechaHora: cuando, CreatedAt: cuando,
	})
	if err != nil {
		e.t.Fatalf("InsertarMovimiento(%s %d): %v", tipo, monto, err)
	}
	return id
}

// HU-20 RF-20: insertar y listar con el nombre del proveedor, en orden, con
// fechas UTC; ObtenerMovimiento por id; inexistente → ErrMovimientoNoExiste.
func TestRepositorio_InsertarYListarMovimientos_ConNombreProveedor(t *testing.T) {
	e := nuevoRepoCaja(t)
	sur := e.proveedor("Distribuidora Sur", false)
	ing := e.insertar(e.turno, dominio.MovCajaIngreso, 1_000_000, ptr("Cambio del banco"), nil, t0Caja.Add(time.Hour))
	pag := e.insertar(e.turno, dominio.MovCajaPagoProveedor, 4_000_000, nil, &sur, t0Caja.Add(2*time.Hour))
	ret := e.insertar(e.turno, dominio.MovCajaRetiro, 500_000, nil, nil, t0Caja.Add(3*time.Hour))
	tarde := e.insertar(e.turno, dominio.MovCajaRetiro, 100, nil, nil, t0Caja.Add(4*time.Hour))
	if ing <= 0 || pag <= ing || ret <= pag {
		t.Fatalf("ids = %d %d %d", ing, pag, ret)
	}

	l, err := e.repo.ListarMovimientosTurno(t.Context(), e.b.Lector(), e.turno, t0Caja.Add(3*time.Hour))
	if err != nil {
		t.Fatalf("ListarMovimientosTurno: %v", err)
	}
	if len(l) != 3 || l[0].ID != ing || l[1].ID != pag || l[2].ID != ret {
		t.Fatalf("lista = %+v; quiero ingreso, pago, retiro (sin el posterior %d)", l, tarde)
	}
	if l[1].ProveedorNombre == nil || *l[1].ProveedorNombre != "Distribuidora Sur" || l[1].ProveedorID == nil || *l[1].ProveedorID != sur {
		t.Errorf("pago = %+v; quiero «Distribuidora Sur»", l[1])
	}
	if l[0].ProveedorNombre != nil || l[0].Concepto == nil || *l[0].Concepto != "Cambio del banco" {
		t.Errorf("ingreso = %+v", l[0])
	}
	if l[2].UsuarioNombre != "Dueño" || l[2].UsuarioID != e.usuario || l[2].TurnoID != e.turno {
		t.Errorf("retiro = %+v; quiero usuario Dueño y turno %d", l[2], e.turno)
	}
	if l[0].FechaHora.Location() != time.UTC || !l[0].FechaHora.Equal(t0Caja.Add(time.Hour)) {
		t.Errorf("fecha_hora = %v; quiero UTC exacto", l[0].FechaHora)
	}

	m, err := e.repo.ObtenerMovimiento(t.Context(), e.b.Lector(), pag)
	if err != nil || m.ID != pag || m.MontoCentavos != 4_000_000 || m.ProveedorNombre == nil || *m.ProveedorNombre != "Distribuidora Sur" {
		t.Fatalf("ObtenerMovimiento = %+v, %v", m, err)
	}
	if _, err := e.repo.ObtenerMovimiento(t.Context(), e.b.Lector(), 9999); !errors.Is(err, dominio.ErrMovimientoNoExiste) {
		t.Fatalf("inexistente = %v; quiero ErrMovimientoNoExiste", err)
	}

	// La tabla sigue rechazando un turno cerrado (trigger de la 0008).
	e.exec(`UPDATE caja_turno SET estado = 'CERRADO', cierre = ?, esperado_efectivo_centavos = 0,
		contado_efectivo_centavos = 0, diferencia_centavos = 0 WHERE id = ?`, db.Fecha(t0Caja.Add(5*time.Hour)), e.turno)
	if _, err := e.repo.InsertarMovimiento(t.Context(), e.b.Escritor(), dominio.MovimientoCaja{
		TurnoID: e.turno, UsuarioID: e.usuario, Tipo: dominio.MovCajaRetiro, MontoCentavos: 100,
		FechaHora: t0Caja.Add(6 * time.Hour), CreatedAt: t0Caja.Add(6 * time.Hour),
	}); err == nil {
		t.Fatal("InsertarMovimiento sobre un turno cerrado no falló")
	}
}

// HU-20: proveedor activo devuelve su nombre; de baja o inexistente → ErrProveedorInvalido.
func TestRepositorio_ProveedorActivo(t *testing.T) {
	e := nuevoRepoCaja(t)
	sur := e.proveedor("Distribuidora Sur", false)
	baja := e.proveedor("Lácteos del Oeste", true)
	n, err := e.repo.ProveedorActivo(t.Context(), e.b.Lector(), sur)
	if err != nil || n != "Distribuidora Sur" {
		t.Fatalf("ProveedorActivo(sur) = %q, %v", n, err)
	}
	for _, id := range []int64{baja, 9999} {
		if _, err := e.repo.ProveedorActivo(t.Context(), e.b.Lector(), id); !errors.Is(err, dominio.ErrProveedorInvalido) {
			t.Errorf("ProveedorActivo(%d) = %v; quiero ErrProveedorInvalido", id, err)
		}
	}
}

// RN-22 @PC-1 HU-18 HU-20: EfectivoEsperadoTurno suma ingresos y resta
// retiros, pagos a proveedores y gastos del turno (no de otros turnos).
func TestRepositorio_EfectivoEsperado_SumaMovimientos(t *testing.T) {
	e := nuevoRepoCaja(t)
	sur := e.proveedor("Distribuidora Sur", false)
	e.insertar(e.turno, dominio.MovCajaIngreso, 1_000_000, ptr("Cambio del banco"), nil, t0Caja.Add(time.Minute))
	e.insertar(e.turno, dominio.MovCajaRetiro, 500_000, nil, nil, t0Caja.Add(2*time.Minute))
	e.insertar(e.turno, dominio.MovCajaPagoProveedor, 4_000_000, nil, &sur, t0Caja.Add(3*time.Minute))
	e.insertar(e.turno, dominio.MovCajaGasto, 20_000, ptr("Artículos de limpieza"), nil, t0Caja.Add(4*time.Minute))

	esp, err := e.repo.EfectivoEsperadoTurno(t.Context(), e.b.Lector(), e.turno)
	if err != nil {
		t.Fatal(err)
	}
	if esp.IngresosCentavos != 1_000_000 || esp.RetirosCentavos != 500_000 || esp.PagosProveedorCentavos != 4_000_000 ||
		esp.GastosCentavos != 20_000 || esp.FondoFijoCentavos != 5_000_000 {
		t.Fatalf("componentes = %+v", esp)
	}
	// 50.000 + 10.000 − 5.000 − 40.000 − 200 = 14.800
	if esp.EsperadoEfectivoCentavos != 1_480_000 || esp.EsperadoEfectivoCentavos != dominio.CalcularEsperado(esp.Componentes()) {
		t.Fatalf("esperado = %d; quiero 1480000 (= CalcularEsperado)", esp.EsperadoEfectivoCentavos)
	}
}
