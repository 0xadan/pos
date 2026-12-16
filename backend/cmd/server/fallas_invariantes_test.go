// T-PC6-11 (pruebas de fallas): lo que tiene que cumplir la base después de un corte, un bloqueo o una
// restauración. Solo SELECT sobre una conexión aparte, sin migrar. Apunta a los duplicados que la base SÍ permite
// (outbox, movimiento_cc, auditoría): los que ya impide un índice único no se vuelven a probar con GROUP BY.
// RNF-14 RNF-08 RN-10 RN-12 RN-22 CP-30.
package main

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"
)

// opcionInv agrega exigencias que solo valen cuando el outbox ya se vació.
type opcionInv int

const (
	// invDrenado: después del drenaje, ningún evento queda EN_PROCESO ni PENDIENTE (salvo la emisión fiscal) y cada
	// venta con pago digital tiene exactamente 1 VentaFacturacionPedida.
	invDrenado opcionInv = iota + 1
	// invComprobantes: cada pago digital de una venta confirmada tiene exactamente 1 comprobante (hay CUIT, PV y
	// certificado). Implica invDrenado.
	invComprobantes
)

// abrirPlano abre la base con una conexión propia, sin migrar ni crear nada. No usa mode=ro: con el proceso muerto,
// SQLite tiene que poder recuperar el -wal.
func abrirPlano(t *testing.T, ruta string) *sql.DB {
	t.Helper()
	d, err := sql.Open("sqlite", "file:"+ruta+"?_pragma=busy_timeout(10000)")
	if err != nil {
		t.Fatalf("abrir %s: %v", ruta, err)
	}
	d.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func contarSQL(t *testing.T, d *sql.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := d.QueryRowContext(t.Context(), q, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}

func sumarSQL(t *testing.T, d *sql.DB, q string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := d.QueryRowContext(t.Context(), q, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}

const estadosConfirmada = `('Confirmada','DevueltaParcial','Anulada')`
const mediosDigitales = `('TRANSFERENCIA','QR','TARJETA')`

// verificarInvariantes revisa la base de rutaDB y falla con t.Errorf por cada invariante rota (RNF-14, RN-12).
func verificarInvariantes(t *testing.T, rutaDB string, opciones ...opcionInv) {
	t.Helper()
	d := abrirPlano(t, rutaDB)
	var drenado, comprobantes bool
	for _, o := range opciones {
		switch o {
		case invDrenado:
			drenado = true
		case invComprobantes:
			drenado, comprobantes = true, true
		}
	}

	// Por cada venta confirmada: exactamente 1 VentaConfirmada, ítems, Σ pagos = total, 1 CARGO por fiado, etc.
	rows, err := d.QueryContext(t.Context(),
		`SELECT id, total_final_centavos FROM venta WHERE estado IN `+estadosConfirmada+` ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	type vc struct{ id, total int64 }
	var confirmadas []vc
	for rows.Next() {
		var v vc
		if err := rows.Scan(&v.id, &v.total); err != nil {
			t.Fatal(err)
		}
		confirmadas = append(confirmadas, v)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	for _, v := range confirmadas {
		if n := contarSQL(t, d, `SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada' AND json_extract(payload_json, '$.venta_id') = ?`, v.id); n != 1 {
			t.Errorf("venta %d: eventos VentaConfirmada = %d; quiero exactamente 1", v.id, n)
		}
		nFact := contarSQL(t, d, `SELECT count(*) FROM outbox WHERE evento = 'VentaFacturacionPedida' AND json_extract(payload_json, '$.venta_id') = ?`, v.id)
		if nFact > 1 {
			t.Errorf("venta %d: eventos VentaFacturacionPedida = %d; quiero a lo sumo 1", v.id, nFact)
		}
		digitales := contarSQL(t, d, `SELECT count(*) FROM pago WHERE venta_id = ? AND medio IN `+mediosDigitales, v.id)
		if drenado && digitales > 0 && nFact != 1 {
			t.Errorf("venta %d: con %d pago(s) digital(es) y el outbox vacío, VentaFacturacionPedida = %d; quiero 1", v.id, digitales, nFact)
		}
		if n := contarSQL(t, d, `SELECT count(*) FROM item_venta WHERE venta_id = ?`, v.id); n < 1 {
			t.Errorf("venta %d confirmada sin ítems", v.id)
		}
		if s := sumarSQL(t, d, `SELECT COALESCE(SUM(monto_centavos), 0) FROM pago WHERE venta_id = ? AND estado = 'APROBADO'`, v.id); s != v.total {
			t.Errorf("venta %d: Σ pagos = %d; quiero el total %d", v.id, s, v.total)
		}
		if fiado := sumarSQL(t, d, `SELECT COALESCE(SUM(monto_centavos), 0) FROM pago WHERE venta_id = ? AND medio = 'FIADO'`, v.id); fiado > 0 {
			if n := contarSQL(t, d, `SELECT count(*) FROM movimiento_cc WHERE venta_id = ? AND tipo = 'CARGO'`, v.id); n != 1 {
				t.Errorf("venta %d con fiado: CARGO en movimiento_cc = %d; quiero exactamente 1", v.id, n)
			}
		}
		// Auditoría de la transacción del cobro: una sola fila por venta (cobro digital manual).
		manuales := contarSQL(t, d, `SELECT count(*) FROM pago WHERE venta_id = ? AND medio IN `+mediosDigitales+` AND intento_cobro_id IS NULL`, v.id)
		audDig := contarSQL(t, d, `SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_DIGITAL_MANUAL' AND entidad = 'venta' AND entidad_id = ?`, v.id)
		if manuales > 0 && audDig != 1 {
			t.Errorf("venta %d con pago digital manual: auditoría COBRO_DIGITAL_MANUAL = %d; quiero exactamente 1", v.id, audDig)
		}
		if manuales == 0 && audDig != 0 {
			t.Errorf("venta %d sin pago digital manual: auditoría COBRO_DIGITAL_MANUAL = %d; quiero 0", v.id, audDig)
		}
		if n := contarSQL(t, d, `SELECT count(*) FROM log_auditoria WHERE accion = 'FIADO_SOBRE_LIMITE' AND entidad = 'venta' AND entidad_id = ?`, v.id); n > 1 {
			t.Errorf("venta %d: auditoría FIADO_SOBRE_LIMITE = %d; quiero a lo sumo 1", v.id, n)
		}
		if comprobantes {
			ids, err := d.QueryContext(t.Context(), `SELECT id FROM pago WHERE venta_id = ? AND medio IN `+mediosDigitales+` AND monto_centavos > 0`, v.id)
			if err != nil {
				t.Fatal(err)
			}
			var pagos []int64
			for ids.Next() {
				var id int64
				if err := ids.Scan(&id); err != nil {
					t.Fatal(err)
				}
				pagos = append(pagos, id)
			}
			_ = ids.Close()
			for _, p := range pagos {
				if n := contarSQL(t, d, `SELECT count(*) FROM comprobante_fiscal WHERE pago_id = ? AND cbte_asociado_id IS NULL`, p); n != 1 {
					t.Errorf("venta %d, pago %d digital: comprobantes = %d; quiero exactamente 1 (RN-10)", v.id, p, n)
				}
			}
		}
	}

	// Nada colgado de una venta que no está confirmada.
	for _, c := range []struct{ que, q string }{
		{"PAGO", `SELECT count(*) FROM pago p JOIN venta v ON v.id = p.venta_id WHERE v.estado NOT IN ` + estadosConfirmada},
		{"comprobante", `SELECT count(*) FROM comprobante_fiscal c JOIN venta v ON v.id = c.venta_id WHERE v.estado NOT IN ` + estadosConfirmada},
		{"VentaConfirmada", `SELECT count(*) FROM outbox o JOIN venta v ON v.id = json_extract(o.payload_json, '$.venta_id') WHERE o.evento = 'VentaConfirmada' AND v.estado NOT IN ` + estadosConfirmada},
		{"VentaFacturacionPedida", `SELECT count(*) FROM outbox o JOIN venta v ON v.id = json_extract(o.payload_json, '$.venta_id') WHERE o.evento = 'VentaFacturacionPedida' AND v.estado NOT IN ` + estadosConfirmada},
		{"CARGO", `SELECT count(*) FROM movimiento_cc m JOIN venta v ON v.id = m.venta_id WHERE m.tipo = 'CARGO' AND v.estado NOT IN ` + estadosConfirmada},
	} {
		if n := contarSQL(t, d, c.q); n != 0 {
			t.Errorf("hay %d %s colgado(s) de ventas no confirmadas; quiero 0", n, c.que)
		}
	}

	// P1: una venta confirmada, devuelta o anulada no tiene un intento abierto (Creado, EsperandoPago, Timeout), y
	// ninguna venta tiene más de uno (el índice intento_abierto_venta lo impide; se repite acá por si se cambia).
	if n := contarSQL(t, d, `SELECT count(*) FROM intento_cobro i JOIN venta v ON v.id = i.venta_id
		WHERE i.estado IN ('Creado','EsperandoPago','Timeout') AND v.estado IN `+estadosConfirmada); n != 0 {
		t.Errorf("hay %d intento(s) abierto(s) de ventas ya confirmadas; quiero 0", n)
	}
	if n := contarSQL(t, d, `SELECT count(*) FROM (SELECT venta_id FROM intento_cobro WHERE estado IN ('Creado','EsperandoPago','Timeout')
		GROUP BY venta_id HAVING count(*) > 1)`); n != 0 {
		t.Errorf("hay %d venta(s) con más de un intento abierto", n)
	}
	// P3: el PAGO de un intento apunta a un intento Aprobado de la misma venta y por el mismo monto; un intento
	// Aprobado solo vive en una venta confirmada o EsperandoPago (cobro parcial: queda Aprobado hasta cerrar el resto).
	if n := contarSQL(t, d, `SELECT count(*) FROM pago p JOIN intento_cobro i ON i.id = p.intento_cobro_id
		WHERE i.estado <> 'Aprobado' OR i.venta_id <> p.venta_id OR i.monto_centavos <> p.monto_centavos`); n != 0 {
		t.Errorf("hay %d PAGO(s) cuyo intento no está Aprobado o es de otra venta o de otro monto; quiero 0", n)
	}
	if n := contarSQL(t, d, `SELECT count(*) FROM pago p WHERE p.intento_cobro_id IS NOT NULL
		AND NOT EXISTS (SELECT 1 FROM intento_cobro i WHERE i.id = p.intento_cobro_id)`); n != 0 {
		t.Errorf("hay %d PAGO(s) con un intento inexistente", n)
	}
	if n := contarSQL(t, d, `SELECT count(*) FROM intento_cobro i JOIN venta v ON v.id = i.venta_id
		WHERE i.estado = 'Aprobado' AND v.estado NOT IN `+estadosConfirmada[:len(estadosConfirmada)-1]+`,'EsperandoPago')`); n != 0 {
		t.Errorf("hay %d intento(s) Aprobado(s) de ventas que no están confirmadas ni esperando el resto; quiero 0", n)
	}

	// F4 RN-10: a lo sumo una emisión fiscal sin procesar por comprobante (un reenvío de contingencia, ADR 0045, puede
	// publicar otra después de procesada la primera; dos vivas a la vez serían un doble envío del mismo número).
	if n := contarSQL(t, d, `SELECT count(*) FROM (SELECT json_extract(payload_json, '$.comprobante_id') AS c FROM outbox
		WHERE evento = 'ComprobanteEmisionPedida' AND estado <> 'PROCESADO' GROUP BY c HAVING count(*) > 1)`); n != 0 {
		t.Errorf("hay %d comprobante(s) con más de una emisión fiscal sin procesar; quiero 0", n)
	}

	// A lo sumo una venta EnCurso por dispositivo.
	if n := contarSQL(t, d, `SELECT count(*) FROM (SELECT dispositivo_id FROM venta WHERE estado = 'EnCurso' GROUP BY dispositivo_id HAVING count(*) > 1)`); n != 0 {
		t.Errorf("hay %d dispositivo(s) con más de una venta EnCurso", n)
	}

	// Un intento aprobado tiene exactamente 1 PAGO; uno final no aprobado, 0.
	for _, c := range []struct {
		que, estados string
		quiero       int
	}{{"aprobado", `('Aprobado')`, 1}, {"final no aprobado", `('Rechazado','Vencido','Cancelado')`, 0}} {
		rows, err := d.QueryContext(t.Context(), `SELECT i.id, (SELECT count(*) FROM pago p WHERE p.intento_cobro_id = i.id)
			FROM intento_cobro i WHERE i.estado IN `+c.estados)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var id int64
			var n int
			if err := rows.Scan(&id, &n); err != nil {
				t.Fatal(err)
			}
			if n != c.quiero {
				t.Errorf("intento %d %s: PAGO = %d; quiero %d", id, c.que, n, c.quiero)
			}
		}
		_ = rows.Close()
	}

	if drenado {
		// F3: la exclusión de la emisión fiscal vale solo para PENDIENTE; un EN_PROCESO de cualquier evento es un huérfano.
		// Un reintento de la emisión pasa por EN_PROCESO un instante: se muestrea hasta 20 s (PlazoEmision es 9 s). Un huérfano no sale solo.
		n := contarSQL(t, d, `SELECT count(*) FROM outbox WHERE estado = 'EN_PROCESO'`)
		for fin := time.Now().Add(20 * time.Second); n != 0 && time.Now().Before(fin); {
			time.Sleep(25 * time.Millisecond)
			n = contarSQL(t, d, `SELECT count(*) FROM outbox WHERE estado = 'EN_PROCESO'`)
		}
		if n != 0 {
			t.Errorf("eventos EN_PROCESO después del drenaje = %d (20 s de muestreo); quiero 0", n)
		}
		if n := contarSQL(t, d, `SELECT count(*) FROM outbox WHERE estado = 'PENDIENTE' AND evento <> 'ComprobanteEmisionPedida'`); n != 0 {
			t.Errorf("eventos PENDIENTE (fuera de la emisión fiscal) después del drenaje = %d; quiero 0", n)
		}
	}
}

// totales es la foto comparable de la base (totalesBase).
type totales struct {
	Ventas       map[string][2]int64 // estado -> {cantidad, Σ total}
	Pagos        map[string][2]int64 // medio -> {cantidad, Σ monto}
	Comprobantes map[string][2]int64 // tipo/estado -> {cantidad, Σ monto}
	SaldoCC      int64
	Outbox       map[string]int // evento -> cantidad (sin estado)
	Auditoria    map[string]int // acción -> cantidad
	MaxOutbox    int64
	MaxAud       int64
}

// totalesBase lee los totales de rutaDB sin límite de id.
func totalesBase(t *testing.T, rutaDB string) totales { return totalesBaseHasta(t, rutaDB, 0, 0) }

// totalesBaseHasta limita outbox y auditoría a id ≤ maxOutbox / maxAud (0 = sin límite): entre una foto y otra el
// original sigue procesando y agregando filas.
func totalesBaseHasta(t *testing.T, rutaDB string, maxOutbox, maxAud int64) totales {
	t.Helper()
	d := abrirPlano(t, rutaDB)
	tt := totales{Ventas: map[string][2]int64{}, Pagos: map[string][2]int64{}, Comprobantes: map[string][2]int64{},
		Outbox: map[string]int{}, Auditoria: map[string]int{}}
	par := func(dst map[string][2]int64, q string) {
		rows, err := d.QueryContext(t.Context(), q)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		defer rows.Close()
		for rows.Next() {
			var k string
			var n, s int64
			if err := rows.Scan(&k, &n, &s); err != nil {
				t.Fatal(err)
			}
			dst[k] = [2]int64{n, s}
		}
	}
	par(tt.Ventas, `SELECT estado, count(*), COALESCE(SUM(total_final_centavos),0) FROM venta GROUP BY estado`)
	par(tt.Pagos, `SELECT medio, count(*), COALESCE(SUM(monto_centavos),0) FROM pago GROUP BY medio`)
	par(tt.Comprobantes, `SELECT tipo_cbte || '/' || estado, count(*), COALESCE(SUM(monto_centavos),0) FROM comprobante_fiscal GROUP BY 1`)
	tt.SaldoCC = sumarSQL(t, d, `SELECT COALESCE(SUM(monto_centavos),0) FROM movimiento_cc`)
	cuentaPor := func(dst map[string]int, q string, args ...any) {
		rows, err := d.QueryContext(t.Context(), q, args...)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		defer rows.Close()
		for rows.Next() {
			var k string
			var n int
			if err := rows.Scan(&k, &n); err != nil {
				t.Fatal(err)
			}
			dst[k] = n
		}
	}
	if maxOutbox == 0 {
		maxOutbox = sumarSQL(t, d, `SELECT COALESCE(MAX(id),0) FROM outbox`)
	}
	if maxAud == 0 {
		// La restauración agrega su propia fila RESTAURAR_BACKUP (RN-21): no cuenta para el tope.
		maxAud = sumarSQL(t, d, `SELECT COALESCE(MAX(id),0) FROM log_auditoria WHERE accion <> 'RESTAURAR_BACKUP'`)
	}
	tt.MaxOutbox, tt.MaxAud = maxOutbox, maxAud
	cuentaPor(tt.Outbox, `SELECT evento, count(*) FROM outbox WHERE id <= ? GROUP BY evento`, maxOutbox)
	cuentaPor(tt.Auditoria, `SELECT accion, count(*) FROM log_auditoria WHERE id <= ? GROUP BY accion`, maxAud)
	return tt
}

// soloVentasPagosComprobantes compara lo que no cambia después del Z: ventas, pagos, comprobantes y saldo de CC.
func (a totales) diferenciasDinero(b totales) []string {
	var d []string
	cmp := func(que string, x, y map[string][2]int64) {
		claves := map[string]bool{}
		for k := range x {
			claves[k] = true
		}
		for k := range y {
			claves[k] = true
		}
		ks := make([]string, 0, len(claves))
		for k := range claves {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			if x[k] != y[k] {
				d = append(d, fmt.Sprintf("%s[%s]: %v != %v", que, k, x[k], y[k]))
			}
		}
	}
	cmp("ventas", a.Ventas, b.Ventas)
	cmp("pagos", a.Pagos, b.Pagos)
	cmp("comprobantes", a.Comprobantes, b.Comprobantes)
	if a.SaldoCC != b.SaldoCC {
		d = append(d, fmt.Sprintf("saldo CC: %d != %d", a.SaldoCC, b.SaldoCC))
	}
	return d
}

// diferenciasOutbox compara el outbox por tipo y cantidad, sin estado.
func (a totales) diferenciasOutbox(b totales) []string {
	var d []string
	for k, n := range a.Outbox {
		if b.Outbox[k] != n {
			d = append(d, fmt.Sprintf("outbox[%s]: %d != %d", k, n, b.Outbox[k]))
		}
	}
	for k, n := range b.Outbox {
		if _, ok := a.Outbox[k]; !ok {
			d = append(d, fmt.Sprintf("outbox[%s]: 0 != %d", k, n))
		}
	}
	sort.Strings(d)
	return d
}

func (a totales) diferenciasAuditoria(b totales) []string {
	var d []string
	for k, n := range a.Auditoria {
		if b.Auditoria[k] != n {
			d = append(d, fmt.Sprintf("auditoría[%s]: %d != %d", k, n, b.Auditoria[k]))
		}
	}
	for k, n := range b.Auditoria {
		if _, ok := a.Auditoria[k]; !ok {
			d = append(d, fmt.Sprintf("auditoría[%s]: 0 != %d", k, n))
		}
	}
	sort.Strings(d)
	return d
}

func exigirSinDiferencias(t *testing.T, que string, d []string) {
	t.Helper()
	if len(d) > 0 {
		t.Errorf("%s: %s", que, strings.Join(d, "; "))
	}
}
