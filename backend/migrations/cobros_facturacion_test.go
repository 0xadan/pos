// RF-81 RN-23 RN-23.3 ADR 0044 @PC-3 HU-08 (T-PC3-11, tanda 1): migración 0031_facturacion_cobros_recibidos.sql.
//
// Contrato que fija esta prueba:
//
//	cuenta_cobro suma facturar_automatico INTEGER NOT NULL DEFAULT 0 (0/1), facturar_desde TEXT NULL (UTC),
//	rubro_id INTEGER NULL REFERENCES rubro; CHECK: facturar_automatico = 1 exige facturar_desde y rubro_id.
//	Índice único parcial comprobante_fiscal(cobro_recibido_id) WHERE tipo_cbte = 11 AND estado <> 'Descartado'.
//	El trigger comprobante_fiscal_nc_alta (0026) se recrea: una NC (tipo 13) acepta como asociado una factura de cobro
//	recibido (venta_id NULL) si la NC lleva el mismo cobro_recibido_id y mismo CUIT/PV/receptor, con el mismo tope de saldo;
//	la NC de venta sigue como antes (cobro_recibido_id NULL).
package migrations_test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func TestMigracion0031_Aplicada(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 31 AND nombre = '0031_facturacion_cobros_recibidos.sql'"); n != 1 {
		t.Fatal("falta 0031_facturacion_cobros_recibidos.sql en schema_migraciones")
	}
	for _, c := range []string{"facturar_automatico", "facturar_desde", "rubro_id"} {
		if n := contar(t, b, "SELECT count(*) FROM pragma_table_info('cuenta_cobro') WHERE name = ?", c); n != 1 {
			t.Errorf("cuenta_cobro sin la columna %s", c)
		}
	}
}

func cuentaDelCobro(t *testing.T, f *fixtureCF, cobro int64) int64 {
	t.Helper()
	var id int64
	if err := f.b.Escritor().QueryRowContext(t.Context(), "SELECT cuenta_cobro_id FROM cobro_recibido WHERE id = ?", cobro).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// RF-81: apagada de fábrica; activar exige facturar_desde y rubro; pausar no los pide.
func TestMigracion0031_CheckActivoExigeDesdeYRubro(t *testing.T) {
	f := nuevoFixtureCF(t)
	cta := cuentaDelCobro(t, f, f.cobroRecibido())
	if n := contar(t, f.b, "SELECT facturar_automatico FROM cuenta_cobro WHERE id = ?", cta); n != 0 {
		t.Fatalf("facturar_automatico por defecto = %d; quiero 0 (apagado de fábrica)", n)
	}
	rubro := contar(t, f.b, "SELECT id FROM rubro ORDER BY id LIMIT 1")
	if err := exec(t, f.b, "UPDATE cuenta_cobro SET facturar_automatico = 1 WHERE id = ?", cta); err == nil {
		t.Error("activó sin facturar_desde ni rubro")
	}
	if err := exec(t, f.b, "UPDATE cuenta_cobro SET facturar_automatico = 1, facturar_desde = ? WHERE id = ?", ahora, cta); err == nil {
		t.Error("activó sin rubro")
	}
	if err := exec(t, f.b, "UPDATE cuenta_cobro SET facturar_automatico = 1, rubro_id = ? WHERE id = ?", rubro, cta); err == nil {
		t.Error("activó sin facturar_desde")
	}
	if err := exec(t, f.b, "UPDATE cuenta_cobro SET facturar_automatico = 2, facturar_desde = ?, rubro_id = ? WHERE id = ?", ahora, rubro, cta); err == nil {
		t.Error("aceptó facturar_automatico = 2")
	}
	if err := exec(t, f.b, "UPDATE cuenta_cobro SET facturar_automatico = 1, facturar_desde = ?, rubro_id = ? WHERE id = ?", ahora, rubro, cta); err != nil {
		t.Errorf("activar con desde y rubro: %v", err)
	}
	if err := exec(t, f.b, "UPDATE cuenta_cobro SET facturar_automatico = 0 WHERE id = ?", cta); err != nil {
		t.Errorf("pausar: %v", err)
	}
	if err := exec(t, f.b, "UPDATE cuenta_cobro SET rubro_id = 99999 WHERE id = ?", cta); err == nil {
		t.Error("aceptó un rubro inexistente")
	}
}

func (f *fixtureCF) facturaDeCobro(cobro int64, cols m) (int64, error) {
	datos := m{"venta_id": nil, "pago_id": nil, "cobro_recibido_id": cobro, "monto_centavos": 150000}
	for k, v := range cols {
		datos[k] = v
	}
	return f.insertar(datos)
}

// RN-23.3: a lo sumo una factura vigente (tipo 11 no Descartado) por cobro; la Descartada libera el cupo.
func TestMigracion0031_UnaFacturaVigentePorCobro(t *testing.T) {
	f := nuevoFixtureCF(t)
	cobro := f.cobroRecibido()
	primera, err := f.facturaDeCobro(cobro, nil)
	if err != nil {
		t.Fatalf("primera factura del cobro: %v", err)
	}
	if _, err := f.facturaDeCobro(cobro, nil); err == nil {
		t.Fatal("aceptó una segunda factura vigente del mismo cobro")
	}
	if _, err := f.facturaDeCobro(f.cobroRecibido(), nil); err != nil {
		t.Errorf("otro cobro debería poder facturarse: %v", err)
	}
	f.debeActualizar(primera, m{"estado": "RechazadaARCA"})
	if _, err := f.facturaDeCobro(cobro, nil); err == nil {
		t.Error("aceptó una segunda factura con la primera RechazadaARCA (sigue vigente)")
	}
	f.debeActualizar(primera, m{"estado": "Descartado"})
	if _, err := f.facturaDeCobro(cobro, nil); err != nil {
		t.Errorf("con la primera Descartado debería entrar otra (el rechazo de refacturar es del servicio): %v", err)
	}
}

// ADR 0044 + 12′: la NC de una factura de cobro recibido entra con el mismo cobro_recibido_id, con tope de saldo.
func TestMigracion0031_NCDeCobroRecibido(t *testing.T) {
	f := nuevoFixtureCF(t)
	cobro := f.cobroRecibido()
	fac := f.debeInsertar(m{"venta_id": nil, "pago_id": nil, "cobro_recibido_id": cobro})
	f.facturar(fac, 1)
	nc := func(monto int, cols m) (int64, error) {
		datos := m{"tipo_cbte": 13, "venta_id": nil, "pago_id": nil, "cobro_recibido_id": cobro, "cbte_asociado_id": fac,
			"cuit": cuitA, "punto_venta": 1, "monto_centavos": monto}
		for k, v := range cols {
			datos[k] = v
		}
		return f.insertar(datos)
	}
	if _, err := nc(100000, nil); err != nil {
		t.Fatalf("NC de $1.000 sobre $1.500: %v", err)
	}
	if _, err := nc(50001, nil); err == nil {
		t.Error("aceptó una NC que deja la suma en $1.500,01")
	}
	if _, err := nc(50000, nil); err != nil {
		t.Errorf("rechazó una NC que completa exactamente el monto: %v", err)
	}
	if _, err := nc(1, nil); err == nil {
		t.Error("aceptó otra NC con el saldo agotado")
	}
}

// Precisión 2: una NC con otro cobro_recibido_id que su factura, sin él, o mezclando venta y cobro, se rechaza.
func TestMigracion0031_NCDeCobroRechazaMezclas(t *testing.T) {
	f := nuevoFixtureCF(t)
	cobro, otro := f.cobroRecibido(), f.cobroRecibido()
	fac := f.debeInsertar(m{"venta_id": nil, "pago_id": nil, "cobro_recibido_id": cobro})
	f.facturar(fac, 1)
	base := m{"tipo_cbte": 13, "venta_id": nil, "pago_id": nil, "cbte_asociado_id": fac, "cuit": cuitA, "punto_venta": 1, "monto_centavos": 1000}
	con := func(extra m) error {
		d := m{}
		for k, v := range base {
			d[k] = v
		}
		for k, v := range extra {
			d[k] = v
		}
		_, err := f.insertar(d)
		return err
	}
	if err := con(m{"cobro_recibido_id": otro}); err == nil {
		t.Error("aceptó una NC con el cobro_recibido_id de otro cobro")
	}
	if err := con(nil); err == nil {
		t.Error("aceptó una NC de factura de cobro sin cobro_recibido_id")
	}
	if err := con(m{"cobro_recibido_id": cobro, "venta_id": f.ventas[0]}); err == nil {
		t.Error("aceptó una NC mixta (venta y cobro)")
	}
	if err := con(m{"cobro_recibido_id": cobro}); err != nil {
		t.Errorf("la NC válida del cobro: %v", err)
	}
}

// La NC de una factura de venta no admite cobro_recibido_id (y sigue andando como antes).
func TestMigracion0031_NCDeVentaSigueIgual(t *testing.T) {
	f := nuevoFixtureCF(t)
	fac := f.debeInsertar(m{})
	f.facturar(fac, 1)
	if _, err := f.nc(fac, 50000, m{"cobro_recibido_id": f.cobroRecibido()}); err == nil {
		t.Error("aceptó una NC de venta con cobro_recibido_id")
	}
	if _, err := f.nc(fac, 50000, nil); err != nil {
		t.Errorf("NC de venta de siempre: %v", err)
	}
}

// RNF-14: 0031 se aplica sobre una base 0001-0030 con cuentas, cobros, facturas y NC de venta existentes.
func TestMigracion0031_SobreBaseConDatos(t *testing.T) {
	previas := fstest.MapFS{}
	entradas, err := fs.ReadDir(migrations.Archivos, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if e.Name() >= "0031" {
			continue
		}
		raw, err := fs.ReadFile(migrations.Archivos, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		previas[e.Name()] = &fstest.MapFile{Data: raw}
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	usuario := nuevoUsuario(t, vieja)
	caja := cajaPC(t, vieja)
	turno := nuevoTurno(t, vieja, usuario, caja, 0, ahora)
	venta := nuevaVenta(t, vieja, 1, turno, usuario, caja, "Confirmada")
	debeAndar(t, vieja, `INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at) VALUES (?, 'Almacén', ?, ?)`, cuitA, ahora, ahora)
	pago := debeAndar(t, vieja, `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, created_at) VALUES (?, ?, 'TRANSFERENCIA', 150000, ?)`, venta, turno, ahora)
	fac := debeAndar(t, vieja, `INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
		condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at) VALUES (?, ?, ?, 1, 11, 99, '0', 5, 150000, 'PendienteCAE', 0, ?, ?)`,
		venta, pago, cuitA, ahora, ahora)
	debeAndar(t, vieja, `UPDATE comprobante_fiscal SET numero = 1, fecha_cbte = '2026-11-29' WHERE id = ?`, fac)
	debeAndar(t, vieja, `UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '70123456780001', cae_vto = '2026-12-09' WHERE id = ?`, fac)
	cta := debeAndar(t, vieja, `INSERT INTO cuenta_cobro (cuit, tipo, nombre, token_cifrado, mp_user_id, admite_transferencia, created_at, updated_at)
		VALUES (?, 'MP', 'MP vieja', 'v1:a', '2001', 1, ?, ?)`, cuitA, ahora, ahora)
	cobro := debeAndar(t, vieja, `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES (?, 'mp:1', 150000, ?, 'TRANSFERENCIA_CVU', 'ARevisar', ?)`, cta, ahora, ahora)
	debeAndar(t, vieja, `INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, cbte_asociado_id, estado, intentos, created_at, updated_at) VALUES (?, ?, 1, 13, 99, '0', 5, 50000, ?, 'PendienteCAE', 0, ?, ?)`,
		venta, cuitA, fac, ahora, ahora)
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("aplicar 0031 sobre base con datos: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	if n := contar(t, b, "SELECT count(*) FROM cuenta_cobro WHERE id = ? AND facturar_automatico = 0 AND facturar_desde IS NULL AND rubro_id IS NULL", cta); n != 1 {
		t.Error("la cuenta existente tiene que quedar apagada y sin desde ni rubro")
	}
	if n := contar(t, b, "SELECT count(*) FROM cobro_recibido WHERE id = ? AND estado = 'ARevisar'", cobro); n != 1 {
		t.Error("el cobro existente cambió")
	}
	if n := contar(t, b, "SELECT count(*) FROM comprobante_fiscal WHERE venta_id = ?", venta); n != 2 {
		t.Errorf("comprobantes de la venta = %d; quiero 2 (factura y NC)", n)
	}
	// El tope de la NC de venta existente sigue contando con el trigger nuevo: 500 + 1.001 > 1.500.
	if err := exec(t, b, `INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, cbte_asociado_id, estado, intentos, created_at, updated_at) VALUES (?, ?, 1, 13, 99, '0', 5, 100001, ?, 'PendienteCAE', 0, ?, ?)`,
		venta, cuitA, fac, ahora, ahora); err == nil {
		t.Error("el trigger recreado dejó pasar una NC de venta por encima del saldo")
	}
}

// D1 (revisión ronda 1): el índice por cobro (no parcial por estado) existe y lo usa la búsqueda por cobro_recibido_id.
func TestMigracion0031_IndiceDeLecturaPorCobro(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM sqlite_master WHERE type = 'index' AND name = 'comprobante_fiscal_cobro'"); n != 1 {
		t.Fatal("falta el índice comprobante_fiscal_cobro")
	}
	filas, err := b.Lector().QueryContext(t.Context(), `EXPLAIN QUERY PLAN SELECT id FROM comprobante_fiscal WHERE cobro_recibido_id = 1 AND tipo_cbte = 11`)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var usa bool
	for filas.Next() {
		var a, b2, c int
		var det string
		if err := filas.Scan(&a, &b2, &c, &det); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(det, "USING INDEX comprobante_fiscal_cobro") {
			usa = true
		}
	}
	if !usa {
		t.Error("la búsqueda por cobro_recibido_id no usa el índice comprobante_fiscal_cobro")
	}
}
