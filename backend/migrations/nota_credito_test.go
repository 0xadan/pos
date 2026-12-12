// T-PC3-07 (RF-38, CP-11, RN-04, RN-10, RN-11, RN-16): migración 0025_nota_credito.sql. Tabla devolucion_nc de solo
// agregado y triggers de comprobante_fiscal para la Nota de Crédito C (tipo 13): asociado válido, tope de saldo
// (reserva por inserción), reintento y transición de la factura según lo que suman sus NC con CAE.
// Supuesto: 0019 ya tiene cbte_asociado_id; 0025 no toca 0019.
package migrations_test

import (
	"strings"
	"testing"
)

const tablaNC = "devolucion_nc"

// RF-38: 0025 aplicada y con la tabla devolucion_nc.
func TestNC0025_Aplicada(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 25 AND nombre = '0025_nota_credito.sql'"); n != 1 {
		t.Fatal("falta 0025_nota_credito.sql en schema_migraciones")
	}
	if n := contar(t, b, "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?", tablaNC); n != 1 {
		t.Fatalf("falta la tabla %s", tablaNC)
	}
}

// RF-38 CP-11 RN-04: la suma de NC reservadas (PendienteCAE y FacturadaCAE) no pasa del monto de la factura;
// una RechazadaARCA no cuenta y libera el saldo.
func TestNCSuperaSaldoTrigger(t *testing.T) {
	t.Run("alta: tope exacto con $1.500 = 150.000 centavos", func(t *testing.T) {
		f := nuevoFixtureCF(t)
		fac := f.debeInsertar(m{})
		f.facturar(fac, 1)
		if _, err := f.nc(fac, 100000, nil); err != nil {
			t.Fatalf("NC de $1.000 sobre $1.500: %v", err)
		}
		if _, err := f.nc(fac, 50001, m{"intentos": 0}); err == nil {
			t.Error("aceptó una NC que deja la suma en $1.500,01 sobre una factura de $1.500")
		}
		if _, err := f.nc(fac, 50000, nil); err != nil {
			t.Errorf("rechazó una NC que completa exactamente el monto: %v", err)
		}
		if _, err := f.nc(fac, 1, nil); err == nil {
			t.Error("aceptó una NC más con la factura ya reservada entera")
		}
	})
	t.Run("las NC con CAE también cuentan", func(t *testing.T) {
		f := nuevoFixtureCF(t)
		fac := f.debeInsertar(m{})
		f.facturar(fac, 1)
		f.ncFacturada(fac, 90000)
		if _, err := f.nc(fac, 60001, nil); err == nil {
			t.Error("aceptó una NC que supera el saldo tras una NC con CAE de $900")
		}
		if _, err := f.nc(fac, 60000, nil); err != nil {
			t.Errorf("rechazó una NC por el saldo exacto: %v", err)
		}
	})
	t.Run("una RechazadaARCA no cuenta: libera el saldo", func(t *testing.T) {
		f := nuevoFixtureCF(t)
		fac := f.debeInsertar(m{})
		f.facturar(fac, 1)
		rech, err := f.nc(fac, 100000, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.nc(fac, 100000, nil); err == nil {
			t.Fatal("aceptó una segunda NC de $1.000 con la primera pendiente")
		}
		f.debeActualizar(rech, m{"estado": "RechazadaARCA"})
		if _, err := f.nc(fac, 100000, nil); err != nil {
			t.Errorf("tras el rechazo la NC por $1.000 tendría que entrar: %v", err)
		}
	})
	t.Run("reintento RechazadaARCA a PendienteCAE con el mismo tope", func(t *testing.T) {
		f := nuevoFixtureCF(t)
		fac := f.debeInsertar(m{})
		f.facturar(fac, 1)
		rech, _ := f.nc(fac, 100000, nil)
		f.debeActualizar(rech, m{"estado": "RechazadaARCA"})
		otra, err := f.nc(fac, 100000, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.actualizar(rech, m{"estado": "PendienteCAE"}); err == nil {
			t.Error("el reintento dejó $2.000 de NC reservadas sobre una factura de $1.500")
		}
		f.debeActualizar(otra, m{"estado": "RechazadaARCA"})
		f.debeActualizar(rech, m{"estado": "PendienteCAE"}) // sin la otra, entra
		// Con una de $500 pendiente, el reintento de $1.000 entra justo.
		f2 := nuevoFixtureCF(t)
		fac2 := f2.debeInsertar(m{})
		f2.facturar(fac2, 1)
		r2, _ := f2.nc(fac2, 100000, nil)
		f2.debeActualizar(r2, m{"estado": "RechazadaARCA"})
		if _, err := f2.nc(fac2, 50000, nil); err != nil {
			t.Fatal(err)
		}
		f2.debeActualizar(r2, m{"estado": "PendienteCAE"})
	})
}

// RF-38 RN-11 RN-16 RN-04: la NC lleva un asociado válido; la factura no lleva asociado.
func TestNCAsociadoInvalido(t *testing.T) {
	t.Run("tipo 13 sin asociado", func(t *testing.T) {
		f := nuevoFixtureCF(t)
		if _, err := f.insertar(m{"tipo_cbte": 13, "pago_id": nil}); err == nil {
			t.Error("aceptó una NC sin comprobante asociado")
		}
	})
	t.Run("tipo 13 con pago_id", func(t *testing.T) {
		f := nuevoFixtureCF(t)
		fac := f.debeInsertar(m{})
		f.facturar(fac, 1)
		if _, err := f.insertar(m{"tipo_cbte": 13, "cbte_asociado_id": fac}); err == nil {
			t.Error("aceptó una NC con pago_id (la NC cuelga de la venta, no del pago)")
		}
	})
	t.Run("el asociado tiene que ser una factura tipo 11 con CAE sin anular", func(t *testing.T) {
		f := nuevoFixtureCF(t)
		for i, est := range []string{"PendienteCAE", "RechazadaARCA", "Descartado", "AnuladaConNC"} {
			id := f.llegarA(est, 50+i)
			if _, err := f.nc(id, 1000, nil); err == nil {
				t.Errorf("aceptó una NC contra una factura %s", est)
			}
		}
		for i, est := range []string{"FacturadaCAE", "ConNCParcial"} {
			id := f.llegarA(est, 60+i)
			if _, err := f.nc(id, 1000, nil); err != nil {
				t.Errorf("rechazó una NC contra una factura %s: %v", est, err)
			}
		}
	})
	t.Run("el asociado no puede ser otra NC", func(t *testing.T) {
		f := nuevoFixtureCF(t)
		fac := f.debeInsertar(m{})
		f.facturar(fac, 1)
		nc := f.ncFacturada(fac, 50000)
		if _, err := f.nc(nc, 1000, nil); err == nil {
			t.Error("aceptó una NC contra una NC")
		}
	})
	t.Run("mismo CUIT, punto de venta y venta que el asociado", func(t *testing.T) {
		f := nuevoFixtureCF(t)
		fac := f.debeInsertar(m{})
		f.facturar(fac, 1)
		casos := map[string]m{
			"otro CUIT":            {"cuit": cuitB},
			"otro punto de venta":  {"punto_venta": 2},
			"otra venta":           {"venta_id": f.ventas[1]},
			"sin venta (cobro CC)": {"venta_id": nil},
		}
		for nombre, cols := range casos {
			if _, err := f.nc(fac, 1000, cols); err == nil {
				t.Errorf("%s: aceptó la NC", nombre)
			}
		}
	})
	t.Run("mismo receptor que el asociado (RN-11)", func(t *testing.T) {
		f := nuevoFixtureCF(t)
		fac := f.debeInsertar(m{})
		f.facturar(fac, 1)
		casos := map[string]m{
			"otro tipo de documento":   {"doc_tipo": 96},
			"otro número de documento": {"doc_nro": "30111222"},
			"otra condición IVA":       {"condicion_iva_receptor": 1},
		}
		for nombre, cols := range casos {
			if _, err := f.nc(fac, 1000, cols); err == nil {
				t.Errorf("%s: aceptó la NC", nombre)
			}
		}
		if _, err := f.nc(fac, 1000, nil); err != nil {
			t.Errorf("rechazó una NC con el receptor del asociado: %v", err)
		}
	})
	t.Run("la factura tipo 11 no lleva asociado", func(t *testing.T) {
		f := nuevoFixtureCF(t)
		fac := f.debeInsertar(m{})
		f.facturar(fac, 1)
		if _, err := f.insertar(m{"cbte_asociado_id": fac}); err == nil {
			t.Error("aceptó una Factura C con comprobante asociado")
		}
		if _, err := f.insertar(m{}); err != nil {
			t.Errorf("rechazó una Factura C sin asociado: %v", err)
		}
	})
}

// RF-38 7.2: devolucion_nc es de solo agregado (no se actualiza, no se borra, no se reemplaza).
func TestDevolucionNCSoloAgregado(t *testing.T) {
	f := nuevoFixtureCF(t)
	fac := f.debeInsertar(m{})
	f.facturar(fac, 1)
	var usuario int64
	if err := f.b.Lector().QueryRowContext(t.Context(), "SELECT id FROM usuario LIMIT 1").Scan(&usuario); err != nil {
		t.Fatal(err)
	}
	dev := func() int64 {
		return debeAndar(t, f.b, `INSERT INTO devolucion (venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
			VALUES (?, 'VENTA', ?, ?, 'Producto vencido', 0, 50000, ?, ?)`, f.ventas[0], usuario, usuario, ahora, ahora)
	}
	d1 := dev()
	nc1, _ := f.nc(fac, 50000, nil)
	nc2, _ := f.nc(fac, 40000, nil)
	ins := func(d, c, nc int64, monto int) error {
		return exec(t, f.b, `INSERT INTO devolucion_nc (devolucion_id, comprobante_id, nota_credito_id, monto_centavos, created_at)
			VALUES (?, ?, ?, ?, ?)`, d, c, nc, monto, ahora)
	}
	if err := ins(d1, fac, nc1, 0); err == nil {
		t.Error("aceptó un monto de $0")
	}
	if err := ins(d1, fac, nc1, -5); err == nil {
		t.Error("aceptó un monto negativo")
	}
	if err := ins(d1, fac, nc1, 50000); err != nil {
		t.Fatalf("alta válida: %v", err)
	}
	if err := ins(d1, fac, nc2, 40000); err == nil {
		t.Error("aceptó dos NC de la misma devolución contra la misma factura (UNIQUE devolución+comprobante)")
	}
	d2 := dev()
	if err := ins(d2, fac, nc1, 50000); err == nil {
		t.Error("aceptó la misma NC en dos devoluciones (UNIQUE nota_credito_id)")
	}
	if err := ins(d2, fac, nc2, 40000); err != nil {
		t.Errorf("otra devolución con otra NC: %v", err)
	}
	if err := exec(t, f.b, "UPDATE devolucion_nc SET monto_centavos = 1 WHERE nota_credito_id = ?", nc1); err == nil {
		t.Error("aceptó un UPDATE")
	}
	if err := exec(t, f.b, "DELETE FROM devolucion_nc WHERE nota_credito_id = ?", nc1); err == nil {
		t.Error("aceptó un DELETE")
	}
	if err := exec(t, f.b, `INSERT OR REPLACE INTO devolucion_nc (id, devolucion_id, comprobante_id, nota_credito_id, monto_centavos, created_at)
		VALUES (1, ?, ?, ?, 7, ?)`, d1, fac, nc1, ahora); err == nil {
		t.Error("aceptó un REPLACE")
	}
	// REPLACE con un id nuevo que choca con una de las dos UNIQUE: borraría la fila existente en silencio.
	if err := exec(t, f.b, `INSERT OR REPLACE INTO devolucion_nc (id, devolucion_id, comprobante_id, nota_credito_id, monto_centavos, created_at)
		VALUES (100, ?, ?, ?, 7, ?)`, d1, fac, nc2, ahora); err == nil {
		t.Error("aceptó un REPLACE con otro id que choca con UNIQUE(devolucion_id, comprobante_id)")
	}
	if err := exec(t, f.b, `INSERT OR REPLACE INTO devolucion_nc (id, devolucion_id, comprobante_id, nota_credito_id, monto_centavos, created_at)
		VALUES (101, ?, ?, ?, 7, ?)`, d2+1000, fac, nc1, ahora); err == nil {
		t.Error("aceptó un REPLACE con otro id que choca con nota_credito_id UNIQUE")
	}
	if n := contar(t, f.b, "SELECT count(*) FROM devolucion_nc"); n != 2 {
		t.Errorf("filas = %d; quiero 2", n)
	}
}

// RF-38 7.4, decisión 13: la factura solo pasa a ConNCParcial si 0 < Σ NC con CAE < monto, y a AnuladaConNC si Σ = monto.
func TestTransicionAsociadoSegunSuma(t *testing.T) {
	f := nuevoFixtureCF(t)
	fac := f.debeInsertar(m{})
	f.facturar(fac, 1)
	if err := f.actualizar(fac, m{"estado": "ConNCParcial"}); err == nil {
		t.Error("pasó a ConNCParcial sin ninguna NC")
	}
	if err := f.actualizar(fac, m{"estado": "AnuladaConNC"}); err == nil {
		t.Error("pasó a AnuladaConNC sin ninguna NC")
	}
	pend, _ := f.nc(fac, 50000, nil) // PendienteCAE: no cuenta
	if err := f.actualizar(fac, m{"estado": "ConNCParcial"}); err == nil {
		t.Error("pasó a ConNCParcial con una NC sin CAE")
	}
	f.nNC++
	f.facturar(pend, f.nNC)
	if err := f.actualizar(fac, m{"estado": "AnuladaConNC"}); err == nil {
		t.Error("pasó a AnuladaConNC con NC con CAE por $500 de $1.500")
	}
	f.debeActualizar(fac, m{"estado": "ConNCParcial"})
	f.ncFacturada(fac, 100000)
	f.debeActualizar(fac, m{"estado": "AnuladaConNC"})

	// Total de una: FacturadaCAE -> AnuladaConNC directo, y ConNCParcial no vale con Σ = monto.
	g := nuevoFixtureCF(t)
	fac2 := g.debeInsertar(m{})
	g.facturar(fac2, 1)
	g.ncFacturada(fac2, 150000)
	if err := g.actualizar(fac2, m{"estado": "ConNCParcial"}); err == nil {
		t.Error("pasó a ConNCParcial con las NC sumando el total")
	}
	g.debeActualizar(fac2, m{"estado": "AnuladaConNC"})
}

// RF-38 RN-04: el monto y el asociado de una NC no cambian después del alta (si no, se esquivaría el tope).
func TestNCMontoYAsociadoInmutables(t *testing.T) {
	f := nuevoFixtureCF(t)
	fac := f.debeInsertar(m{})
	f.facturar(fac, 1)
	otra := f.debeInsertar(m{})
	f.facturar(otra, 2)
	nc, err := f.nc(fac, 1000, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.actualizar(nc, m{"monto_centavos": 150000}); err == nil {
		t.Error("aceptó cambiar el monto de una NC")
	}
	if err := f.actualizar(nc, m{"cbte_asociado_id": otra}); err == nil {
		t.Error("aceptó cambiar el asociado de una NC")
	}
	// El flujo real sigue andando: la NC toma número y CAE.
	f.facturar(nc, 1)
	if n := contar(t, f.b, "SELECT monto_centavos FROM comprobante_fiscal WHERE id = ?", nc); n != 1000 {
		t.Errorf("monto = %d; quiero 1000", n)
	}
}

// RF-38: bloqueoDeVenta consulta solo eventos abiertos; el índice parcial evita recorrer todo el outbox.
func TestOutboxAbiertosIndice(t *testing.T) {
	b := abrir(t)
	filas, err := b.Lector().QueryContext(t.Context(), `EXPLAIN QUERY PLAN SELECT estado, payload_json, COALESCE(ultimo_error, '') FROM outbox
		WHERE estado <> 'PROCESADO' AND evento IN ('VentaConfirmada', 'VentaFacturacionPedida')
		AND json_extract(payload_json, '$.venta_id') = ? ORDER BY id`, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var plan string
	for filas.Next() {
		var a, c, d int
		var det string
		if err := filas.Scan(&a, &c, &d, &det); err != nil {
			t.Fatal(err)
		}
		plan += det + "\n"
	}
	if !strings.Contains(plan, "outbox_abiertos") {
		t.Errorf("la consulta no usa outbox_abiertos:\n%s", plan)
	}
}
