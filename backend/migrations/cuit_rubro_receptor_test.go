// RF-54 RN-09 RN-11 RN-16 CP-08 CP-28 @PC-3 HU-08 (T-PC3-05, tanda 2a): migración 0021_cuit_rubro_receptor.sql.
// Contrato (02-plan.md, "Migración 0021"): tablas cuit_rubro y arca_condicion_iva; columnas receptor_doc_tipo,
// receptor_doc_nro, receptor_condicion_iva y receptor_tope_centavos en venta, con triggers por estado.
package migrations_test

import (
	"testing"

	"pos/backend/internal/shared/db"
)

const cuitRubroPrueba = "20123456786"

type fixtureReceptor struct {
	b                          *db.Base
	turno, usuario, caja       int64
	rubroAlmacen, rubroFiambre int64
}

func nuevoFixtureReceptor(t *testing.T) *fixtureReceptor {
	t.Helper()
	b := abrir(t)
	f := &fixtureReceptor{b: b}
	f.usuario = nuevoUsuario(t, b)
	f.caja = cajaPC(t, b)
	f.turno = nuevoTurno(t, b, f.usuario, f.caja, 0, ahora)
	debeAndar(t, b, `INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at)
		VALUES (?, 'Almacén', ?, ?)`, cuitRubroPrueba, ahora, ahora)
	f.rubroAlmacen = idRubro(t, b, "Almacén")
	f.rubroFiambre = idRubro(t, b, "Fiambrería")
	return f
}

func idRubro(t *testing.T, b *db.Base, nombre string) int64 {
	t.Helper()
	var id int64
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM rubro WHERE nombre = ?", nombre).Scan(&id); err != nil {
		t.Fatalf("rubro %s: %v", nombre, err)
	}
	return id
}

func (f *fixtureReceptor) venta(t *testing.T, n int64, estado string) int64 {
	t.Helper()
	return nuevaVenta(t, f.b, n, f.turno, f.usuario, f.caja, estado)
}

func (f *fixtureReceptor) receptor(t *testing.T, venta int64, tipo any, nro any, cond any) error {
	t.Helper()
	return exec(t, f.b, `UPDATE venta SET receptor_doc_tipo = ?, receptor_doc_nro = ?, receptor_condicion_iva = ? WHERE id = ?`,
		tipo, nro, cond, venta)
}

// Tablas nuevas: PK, FK, rubro dado de baja, caché de condiciones.
func TestMigracion0021_CuitRubro_PK_FK_RN16(t *testing.T) {
	f := nuevoFixtureReceptor(t)
	alta := func(cuit string, rubro int64) error {
		return exec(t, f.b, `INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, ?, ?)`, cuit, rubro, ahora)
	}
	if err := alta(cuitRubroPrueba, f.rubroAlmacen); err != nil {
		t.Fatalf("alta válida: %v", err)
	}
	for nombre, err := range map[string]error{
		"par repetido":      alta(cuitRubroPrueba, f.rubroAlmacen),
		"CUIT inexistente":  alta("27123456780", f.rubroAlmacen),
		"rubro inexistente": alta(cuitRubroPrueba, 9999),
	} {
		if err == nil {
			t.Errorf("se aceptó: %s", nombre)
		}
	}
	debeAndar(t, f.b, `UPDATE rubro SET deleted_at = ? WHERE id = ?`, ahora, f.rubroFiambre)
	if err := alta(cuitRubroPrueba, f.rubroFiambre); err == nil {
		t.Error("se habilitó un rubro dado de baja")
	}
	// Es configuración: el PUT reemplaza la lista, así que DELETE se admite.
	if err := exec(t, f.b, `DELETE FROM cuit_rubro WHERE cuit = ?`, cuitRubroPrueba); err != nil {
		t.Errorf("DELETE de configuración: %v", err)
	}
}

func TestMigracion0021_CondicionesIVA_Cache(t *testing.T) {
	f := nuevoFixtureReceptor(t)
	alta := func(id any, desc string) error {
		return exec(t, f.b, `INSERT INTO arca_condicion_iva (id, descripcion, actualizado_at) VALUES (?, ?, ?)`, id, desc, ahora)
	}
	if err := alta(5, "Consumidor Final"); err != nil {
		t.Fatalf("alta válida: %v", err)
	}
	if alta(5, "Otra") == nil {
		t.Error("id repetido aceptado")
	}
	if alta("cinco", "x") == nil {
		t.Error("id no entero aceptado (STRICT)")
	}
	// La caché se reemplaza entera en una transacción.
	if err := exec(t, f.b, `DELETE FROM arca_condicion_iva`); err != nil {
		t.Fatalf("vaciar la caché: %v", err)
	}
	if err := alta(1, "IVA Responsable Inscripto"); err != nil {
		t.Fatalf("reponer: %v", err)
	}
}

// RN-11, dec. 7: el receptor es todo o nada y el documento tiene forma válida; en EnCurso se puede pisar o borrar.
func TestMigracion0021_ReceptorVenta_TodoONada_EnCurso_RN11(t *testing.T) {
	f := nuevoFixtureReceptor(t)
	v := f.venta(t, 1, "EnCurso")
	if n := contar(t, f.b, `SELECT count(*) FROM venta WHERE id = ? AND receptor_doc_tipo IS NULL AND receptor_doc_nro IS NULL
		AND receptor_condicion_iva IS NULL AND receptor_tope_centavos IS NULL`, v); n != 1 {
		t.Fatal("una venta nueva nace sin receptor y sin tope (todo NULL = Consumidor Final)")
	}
	rechaza := func(nombre string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("se aceptó: %s", nombre)
		}
	}
	rechaza("solo doc_tipo", f.receptor(t, v, 96, nil, nil))
	rechaza("solo doc_nro", f.receptor(t, v, nil, "30123456", nil))
	rechaza("sin condición", f.receptor(t, v, 96, "30123456", nil))
	rechaza("doc_tipo 99 (CF no se guarda)", f.receptor(t, v, 99, "0", 5))
	rechaza("DNI de 6 dígitos", f.receptor(t, v, 96, "123456", 5))
	rechaza("DNI de 9 dígitos", f.receptor(t, v, 96, "123456789", 5))
	rechaza("DNI con letras", f.receptor(t, v, 96, "3012345a", 5))
	rechaza("CUIT de 10 dígitos", f.receptor(t, v, 80, "2012345678", 5))
	rechaza("CUIL con guiones", f.receptor(t, v, 86, "20-12345678-6", 5))

	for nombre, c := range map[string][3]any{
		"DNI de 7": {96, "1234567", 5},
		"DNI de 8": {96, "30123456", 5},
		"CUIT":     {80, "20123456786", 6},
		"CUIL":     {86, "20123456786", 5},
	} {
		if err := f.receptor(t, v, c[0], c[1], c[2]); err != nil {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	// En EnCurso el receptor nuevo pisa al anterior y también se puede borrar (dec. 11).
	if err := f.receptor(t, v, 96, "30123456", 5); err != nil {
		t.Fatalf("pisar en EnCurso: %v", err)
	}
	if err := f.receptor(t, v, nil, nil, nil); err != nil {
		t.Fatalf("borrar en EnCurso: %v", err)
	}
}

// Dec. 11 / 2.ª consulta: en EsperandoPago (mixto con un tramo aprobado) NULL→valor se permite, el mismo valor se
// reutiliza y un valor distinto, o volver a NULL, no.
func TestMigracion0021_ReceptorVenta_EsperandoPago_NullAValor_Dec11(t *testing.T) {
	f := nuevoFixtureReceptor(t)
	v := f.venta(t, 1, "EsperandoPago")
	if err := f.receptor(t, v, 96, "30123456", 5); err != nil {
		t.Fatalf("NULL→valor en EsperandoPago: %v", err)
	}
	if err := f.receptor(t, v, 96, "30123456", 5); err != nil {
		t.Errorf("repetir el mismo valor: %v", err)
	}
	if f.receptor(t, v, 96, "30999999", 5) == nil {
		t.Error("cambió el documento en EsperandoPago")
	}
	if f.receptor(t, v, 96, "30123456", 4) == nil {
		t.Error("cambió la condición en EsperandoPago")
	}
	if f.receptor(t, v, nil, nil, nil) == nil {
		t.Error("borró el receptor en EsperandoPago")
	}
}

// Confirmada (y los demás estados finales): el receptor no cambia ni se completa; el paso EsperandoPago→Confirmada
// conserva el que ya estaba.
func TestMigracion0021_ReceptorVenta_Confirmada_Inmutable(t *testing.T) {
	f := nuevoFixtureReceptor(t)
	con := f.venta(t, 1, "EsperandoPago")
	if err := f.receptor(t, con, 96, "30123456", 5); err != nil {
		t.Fatal(err)
	}
	debeAndar(t, f.b, `UPDATE venta SET estado = 'Confirmada' WHERE id = ?`, con)
	if f.receptor(t, con, 96, "30999999", 5) == nil {
		t.Error("cambió el receptor de una Confirmada")
	}
	if f.receptor(t, con, nil, nil, nil) == nil {
		t.Error("borró el receptor de una Confirmada")
	}
	sin := f.venta(t, 2, "Confirmada")
	if f.receptor(t, sin, 96, "30123456", 5) == nil {
		t.Error("completó el receptor de una Confirmada (no hay C posterior)")
	}
	canc := f.venta(t, 3, "Cancelada")
	if f.receptor(t, canc, 96, "30123456", 5) == nil {
		t.Error("completó el receptor de una Cancelada")
	}
}

// Dec. 12: el tope se congela una vez (NULL→valor ≥ 0); 0 es un valor (tope apagado), no ausencia.
func TestMigracion0021_TopeCongelado_Inmutable_Dec12(t *testing.T) {
	f := nuevoFixtureReceptor(t)
	tope := func(v int64, val any) error {
		return exec(t, f.b, `UPDATE venta SET receptor_tope_centavos = ? WHERE id = ?`, val, v)
	}
	v := f.venta(t, 1, "EnCurso")
	if tope(v, -1) == nil {
		t.Error("tope negativo aceptado")
	}
	if err := tope(v, 1_000_000_000); err != nil {
		t.Fatalf("NULL→valor: %v", err)
	}
	if err := tope(v, 1_000_000_000); err != nil {
		t.Errorf("mismo valor: %v", err)
	}
	if tope(v, 2_000_000_000) == nil {
		t.Error("cambió el tope congelado")
	}
	if tope(v, nil) == nil {
		t.Error("descongeló el tope")
	}
	cero := f.venta(t, 2, "EsperandoPago")
	if err := tope(cero, 0); err != nil {
		t.Fatalf("congelar tope 0: %v", err)
	}
	if tope(cero, 1_000_000_000) == nil {
		t.Error("el tope 0 (apagado) se pudo cambiar después")
	}
	// El tope también se congela con la venta en EsperandoPago (el primer comprobante puede nacer ahí).
	esp := f.venta(t, 3, "EsperandoPago")
	if err := tope(esp, 1_000_000_000); err != nil {
		t.Errorf("congelar en EsperandoPago: %v", err)
	}
}
