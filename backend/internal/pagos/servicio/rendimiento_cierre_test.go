// Rendimiento de las dudas de un cobro recibido (auditoría 2026-12-26, B-005 y N-10). No cambia ningún resultado.
package servicio_test

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

// espiaConsultas guarda todas las consultas que pasan por el ejecutor.
type espiaConsultas struct {
	db.Ejecutor
	consultas []string
	args      [][]any
}

func (s *espiaConsultas) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	s.consultas, s.args = append(s.consultas, q), append(s.args, args)
	return s.Ejecutor.QueryContext(ctx, q, args...)
}

func (s *espiaConsultas) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	s.consultas, s.args = append(s.consultas, q), append(s.args, args)
	return s.Ejecutor.QueryRowContext(ctx, q, args...)
}

func (s *espiaConsultas) con(texto string) int {
	n := 0
	for _, q := range s.consultas {
		if strings.Contains(q, texto) {
			n++
		}
	}
	return n
}

// RNF-01 RF-20 (B-005): «¿hay una venta a mano con otro monto cerca de este cobro?» busca por la hora, con el índice de
// los pagos anotados a mano. Antes recorría todos los pagos de la cuenta, de todos los años, una vez por cobro.
func TestVentaConOtroMonto_BuscaPorLaHora_B005(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	ahora := e.reloj.Ahora()
	e.sql(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 20000)
		INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
		SELECT i + 1000, i + 1000, 1, ?, 'QR', 100 + i % 997, 'APROBADO', 1, strftime('%Y-%m-%dT%H:%M:%fZ', ?, '-' || i || ' minutes') FROM n`,
		e.cuentaMP, db.Fecha(ahora))
	espia := &espiaConsultas{Ejecutor: e.base.Lector()}
	if _, _, err := e.repo.VentaConOtroMonto(e.ctx, espia, e.cuentaMP, 500, ahora.Add(-time.Hour), ahora.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if len(espia.consultas) != 1 {
		t.Fatalf("consultas = %d; quiero 1", len(espia.consultas))
	}
	filas, err := e.base.Lector().QueryContext(e.ctx, "EXPLAIN QUERY PLAN "+espia.consultas[0], espia.args[0]...)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	plan := ""
	for filas.Next() {
		var a, b, c int
		var d string
		if err := filas.Scan(&a, &b, &c, &d); err != nil {
			t.Fatal(err)
		}
		plan += d + "; "
	}
	if !strings.Contains(plan, "pago_anotado_a_mano") || strings.Contains(plan, "pago_cuenta_cobro") {
		t.Fatalf("plan = %s; quiero que busque por la hora (pago_anotado_a_mano)", plan)
	}
}

// RNF-01 RF-20 (N-10): la fecha de la última recuperación se lee una sola vez para todos los cobros del cierre. Antes
// se recorría toda la auditoría una vez por cobro, dentro de la transacción del Z.
func TestPedirFacturasDelCierre_LeeLaRecuperacionUnaVez_N10(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.cvu(101, 400_000)
	e.cvu(102, 410_000)
	e.cvu(103, 420_000)
	var espia *espiaConsultas
	err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		espia = &espiaConsultas{Ejecutor: tx}
		f, err := e.svc.PedirFacturasDelCierre(e.ctx, espia, nil)
		if err == nil && len(f.Pedidas) != 3 {
			t.Errorf("facturas pedidas = %d; quiero 3", len(f.Pedidas))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := espia.con("max(created_at) FROM log_auditoria"); n != 1 {
		t.Errorf("lecturas de la auditoría = %d; quiero 1 para los tres cobros", n)
	}
}

// planDe devuelve el plan de SQLite de la consulta n del espía.
func planDe(t *testing.T, e *entornoCobros, espia *espiaConsultas, n int) string {
	t.Helper()
	filas, err := e.base.Lector().QueryContext(e.ctx, "EXPLAIN QUERY PLAN "+espia.consultas[n], espia.args[n]...)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	plan := ""
	for filas.Next() {
		var a, b, c int
		var d string
		if err := filas.Scan(&a, &b, &c, &d); err != nil {
			t.Fatal(err)
		}
		plan += d + "; "
	}
	return plan
}

// RNF-01 RF-20 (B-006): dentro de la transacción del Z se leen solo los cobros que se pueden facturar: sueltos, sin
// factura y de cuentas con la facturación prendida, desde que se prendió. Antes se leían todos los «Recibido» de
// siempre, también los unidos a una venta. El resultado del cierre es el mismo.
func TestPedirFacturasDelCierre_LeeSoloLoQuePuedeFacturar_B006(t *testing.T) {
	e := nuevoEntornoCierre(t)
	viejo := e.cvu(101, 400_000) // anterior a prender la facturación: no se toca
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, false, 1, pin); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	e.activarFacturacion()
	e.reloj.Avanzar(time.Minute)
	unido := e.cvu(102, 410_000) // unido a una venta: lo factura la venta
	e.ventaAMano(40, "TRANSFERENCIA", e.cuentaMP, 410_000)
	e.sql(`UPDATE cobro_recibido SET pago_id = (SELECT id FROM pago WHERE venta_id = 40) WHERE id = ?`, unido)
	suelto := e.cvu(103, 420_000)

	var espia *espiaConsultas
	err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		espia = &espiaConsultas{Ejecutor: tx}
		f, err := e.svc.PedirFacturasDelCierre(e.ctx, espia, nil)
		if err != nil {
			return err
		}
		if len(f.Pedidas) != 1 || f.Pedidas[0] != suelto || len(f.Retenidas) != 0 {
			t.Errorf("cierre = %+v; quiero pedir solo el cobro %d", f, suelto)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	lista := -1
	for i, q := range espia.consultas {
		if strings.Contains(q, "FROM cobro_recibido cr") && strings.Contains(q, "ORDER BY cr.fecha_pago DESC") {
			lista = i
			break
		}
	}
	if lista < 0 {
		t.Fatal("no encontré la lectura de los cobros del cierre")
	}
	q := espia.consultas[lista]
	for _, cond := range []string{"cr.pago_id IS NULL", "cr.estado = 'Recibido'", "cr.fecha_pago >= ?"} {
		if !strings.Contains(q, cond) {
			t.Errorf("la lectura del cierre no filtra por %q:\n%s", cond, q)
		}
	}
	if plan := planDe(t, e.entornoCobros, espia, lista); !strings.Contains(plan, "cobro_recibido_pendiente") {
		t.Errorf("plan = %s; quiero el índice cobro_recibido_pendiente", plan)
	}
	if e.estadoCobro(viejo) != "Recibido" || e.estadoCobro(unido) != "Recibido" {
		t.Errorf("el cobro viejo quedó %s y el unido %s; quiero Recibido los dos", e.estadoCobro(viejo), e.estadoCobro(unido))
	}
}

// RNF-01 RF-80 (B-006): la lista de la pantalla busca los pendientes viejos por su índice, sin recorrer los cobros ya
// resueltos ni los unidos a una venta.
func TestListarPendientesAntesDe_UsaElIndice_B006(t *testing.T) {
	e := nuevoEntornoCierre(t)
	c := e.cvu(101, 400_000)
	cobro, ok, err := e.repo.ObtenerCobroRecibido(e.ctx, e.base.Lector(), c)
	if err != nil || !ok {
		t.Fatalf("cobro = %v, %v", ok, err)
	}
	espia := &espiaConsultas{Ejecutor: e.base.Lector()}
	if _, err := e.repo.ListarPendientesAntesDe(e.ctx, espia, 0, cobro); err != nil {
		t.Fatal(err)
	}
	if plan := planDe(t, e.entornoCobros, espia, 0); !strings.Contains(plan, "cobro_recibido_pendiente") {
		t.Errorf("plan = %s; quiero el índice cobro_recibido_pendiente", plan)
	}
}

// RNF-01 RF-20 (B-006, revisión): la vista previa del cierre lee los «A revisar» sueltos por su índice. Un cobro unido
// a una venta también queda «A revisar» y se acumula para siempre: esos no se leen.
func TestListarARevisarSueltos_UsaElIndice_B006(t *testing.T) {
	e := nuevoEntornoCierre(t)
	unido := e.cvu(101, 400_000)
	e.ventaAMano(40, "TRANSFERENCIA", e.cuentaMP, 400_000)
	e.sql(`UPDATE cobro_recibido SET estado = 'ARevisar', pago_id = (SELECT id FROM pago WHERE venta_id = 40) WHERE id = ?`, unido)
	suelto := e.cvu(102, 410_000)
	e.sql(`UPDATE cobro_recibido SET estado = 'ARevisar' WHERE id = ?`, suelto)
	e.cvu(103, 420_000) // Recibido: no es de esta lista

	espia := &espiaConsultas{Ejecutor: e.base.Lector()}
	lista, err := e.repo.ListarARevisarSueltos(e.ctx, espia)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 1 || lista[0].ID != suelto {
		t.Fatalf("lista = %+v; quiero solo el cobro %d", lista, suelto)
	}
	if plan := planDe(t, e.entornoCobros, espia, 0); !strings.Contains(plan, "cobro_recibido_pendiente") {
		t.Errorf("plan = %s; quiero el índice cobro_recibido_pendiente", plan)
	}
}

// RNF-01 RF-80 (B-006, revisión): la primera página de Cobros recibidos sale ya ordenada de un índice. Antes ordenaba
// toda la tabla para quedarse con 50, después de cada cobro de la caja.
func TestListarCobrosRecibidos_LaPrimeraPaginaNoOrdenaTodo_B006(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.cvu(101, 400_000)
	espia := &espiaConsultas{Ejecutor: e.base.Lector()}
	if _, err := e.repo.ListarCobrosRecibidos(e.ctx, espia, 0, "", 50); err != nil {
		t.Fatal(err)
	}
	// Solo los pasos de la lista: las subconsultas de cada fila ordenan lo suyo, que son una o dos filas.
	filas, err := e.base.Lector().QueryContext(e.ctx, "EXPLAIN QUERY PLAN "+espia.consultas[0], espia.args[0]...)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	plan := ""
	for filas.Next() {
		var id, padre, c int
		var d string
		if err := filas.Scan(&id, &padre, &c, &d); err != nil {
			t.Fatal(err)
		}
		if padre == 0 {
			plan += d + "; "
		}
	}
	if strings.Contains(plan, "TEMP B-TREE") || !strings.Contains(plan, "cobro_recibido_fecha") {
		t.Errorf("plan = %s; quiero el índice cobro_recibido_fecha y sin ordenar aparte", plan)
	}
}

// RF-80 RN-23 (B-006, revisión): con dos cuentas que prendieron la facturación en momentos distintos, el Z pide de
// cada una solo los cobros posteriores a su fecha. La lectura arranca en la fecha más vieja y cada cuenta se controla
// después; una apagada y una dada de baja no se facturan.
func TestPedirFacturasDelCierre_CadaCuentaDesdeSuFecha_B006(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.sinClavesAjenas()
	base := e.reloj.Ahora() // un minuto después de prender la facturación de la cuenta de siempre
	f := func(min int) string { return db.Fecha(base.Add(time.Duration(min) * time.Minute)) }
	cuenta := func(id int64, activa bool, auto int, desde any) {
		t.Helper()
		var baja any
		if !activa {
			baja = f(0)
		}
		e.sql(`INSERT INTO cuenta_cobro (id, cuit, tipo, nombre, admite_transferencia, activo, created_at, updated_at, deleted_at,
				ver_cobros, facturar_automatico, facturar_desde, rubro_id)
			SELECT ?, cuit, 'MANUAL', nombre || ?, 1, ?, created_at, updated_at, ?, 1, ?, ?, rubro_id FROM cuenta_cobro WHERE id = ?`,
			id, id, activa, baja, auto, desde, e.cuentaMP)
	}
	cuenta(901, true, 1, f(30))    // prendida más tarde
	cuenta(902, true, 0, nil)      // apagada
	cuenta(903, false, 1, f(-100)) // dada de baja
	id := int64(5000)
	var quiero []int64
	for i, c := range []int64{e.cuentaMP, 901, 902, 903} {
		for j, min := range []int{-200, 10, 40, 60} {
			id++
			e.sql(`INSERT INTO cobro_recibido (id, cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
				VALUES (?, ?, 'mp:' || ?, ?, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, id, c, id, 100_000+i*1000+j*10, f(min), f(min))
			if (c == e.cuentaMP && min > 0) || (c == 901 && min > 30) {
				quiero = append(quiero, id)
			}
		}
	}
	e.reloj.Avanzar(2 * time.Hour)
	var pedidas []int64
	err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		r, err := e.svc.PedirFacturasDelCierre(e.ctx, tx, nil)
		pedidas = r.Pedidas
		if len(r.Retenidas) != 0 {
			t.Errorf("retenidas = %v; quiero ninguna", r.Retenidas)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(pedidas)
	if !slices.Equal(pedidas, quiero) {
		t.Errorf("pedidas = %v; quiero %v", pedidas, quiero)
	}
}
