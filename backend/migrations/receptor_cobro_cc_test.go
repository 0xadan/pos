// RN-09 RN-11 CP-08 CP-47 @PC-3 HU-08 (T-PC3-12): migración 0022_receptor_cobro_cc.sql.
// Contrato (02-plan.md, "Migración 0022"): movimiento_cc suma receptor_doc_tipo, receptor_doc_nro y
// receptor_condicion_iva; todo NULL o todo presente con la forma de la 0021 (DNI 7-8 dígitos; CUIT/CUIL 11 dígitos;
// condición > 0); solo en tipo = 'PAGO'; y el trigger movimiento_cc_inmutable cubre las tres columnas nuevas.
package migrations_test

import (
	"testing"

	"pos/backend/internal/shared/db"
)

type fixtureReceptorCC struct {
	b                  *db.Base
	turno, usuario, id int64
}

func nuevoFixtureReceptorCC(t *testing.T) *fixtureReceptorCC {
	t.Helper()
	b := abrir(t)
	f := &fixtureReceptorCC{b: b}
	f.usuario = nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	f.turno = nuevoTurno(t, b, f.usuario, caja, 0, ahora)
	f.id = debeAndar(t, b, `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES ('Juan Pérez', 0, 1, ?, ?)`, ahora, ahora)
	return f
}

// mov inserta un movimiento del tipo dado con las tres columnas de receptor (nil = NULL).
func (f *fixtureReceptorCC) mov(t *testing.T, tipo string, monto int64, tp any, nro any, cond any) (int64, error) {
	t.Helper()
	r, err := f.b.Escritor().ExecContext(t.Context(), `INSERT INTO movimiento_cc
		(cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at,
		 receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva)
		VALUES (?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?)`, f.id, f.turno, f.usuario, tipo, monto, ahora, ahora, tp, nro, cond)
	if err != nil {
		return 0, err
	}
	id, _ := r.LastInsertId()
	return id, nil
}

// RN-09: un cobro de cuenta sin receptor (todo NULL) y uno con la forma correcta se aceptan.
func TestMigracion0022_ReceptorForma(t *testing.T) {
	f := nuevoFixtureReceptorCC(t)
	if _, err := f.mov(t, "PAGO", -500_000, nil, nil, nil); err != nil {
		t.Fatalf("PAGO sin receptor (Consumidor Final, hoy): %v", err)
	}
	for nombre, c := range map[string][3]any{
		"DNI de 7":   {96, "1234567", 5},
		"DNI de 8":   {96, "30123456", 5},
		"CUIT de 11": {80, "20123456786", 6},
		"CUIL de 11": {86, "20123456786", 5},
	} {
		if _, err := f.mov(t, "PAGO", -500_000, c[0], c[1], c[2]); err != nil {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	for nombre, c := range map[string][3]any{
		"solo doc_tipo":                 {96, nil, nil},
		"solo doc_nro":                  {nil, "30123456", nil},
		"sin condición":                 {96, "30123456", nil},
		"doc_tipo 99 (CF no se guarda)": {99, "0", 5},
		"DNI de 6 dígitos":              {96, "123456", 5},
		"DNI de 9 dígitos":              {96, "123456789", 5},
		"DNI con letras":                {96, "3012345a", 5},
		"CUIT de 10 dígitos":            {80, "2012345678", 5},
		"CUIL con guiones":              {86, "20-12345678-6", 5},
		"condición 0":                   {96, "30123456", 0},
		"condición negativa":            {96, "30123456", -1},
	} {
		if _, err := f.mov(t, "PAGO", -500_000, c[0], c[1], c[2]); err == nil {
			t.Errorf("se aceptó: %s", nombre)
		}
	}
}

// Solo el abono (PAGO) lleva receptor: un CARGO o un AJUSTE con receptor se rechaza.
func TestMigracion0022_ReceptorSoloEnPago(t *testing.T) {
	f := nuevoFixtureReceptorCC(t)
	if _, err := f.mov(t, "CARGO", 500_000, 96, "30123456", 5); err == nil {
		t.Error("se aceptó un CARGO con receptor")
	}
	if _, err := f.mov(t, "CARGO", 500_000, nil, nil, nil); err != nil {
		t.Errorf("CARGO sin receptor: %v", err)
	}
	if _, err := f.mov(t, "PAGO", -500_000, 96, "30123456", 5); err != nil {
		t.Errorf("PAGO con receptor: %v", err)
	}
}

// El trigger movimiento_cc_inmutable (0007) lista columnas una por una: la 0022 lo recrea y suma las tres de receptor.
func TestMigracion0022_TriggerInmutableCubreReceptor(t *testing.T) {
	f := nuevoFixtureReceptorCC(t)
	con, err := f.mov(t, "PAGO", -500_000, 96, "30123456", 5)
	if err != nil {
		t.Fatal(err)
	}
	sin, err := f.mov(t, "PAGO", -500_000, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for nombre, q := range map[string]string{
		"cambiar doc_tipo":   `UPDATE movimiento_cc SET receptor_doc_tipo = 80 WHERE id = ?`,
		"cambiar doc_nro":    `UPDATE movimiento_cc SET receptor_doc_nro = '27999888' WHERE id = ?`,
		"cambiar condición":  `UPDATE movimiento_cc SET receptor_condicion_iva = 4 WHERE id = ?`,
		"borrar el receptor": `UPDATE movimiento_cc SET receptor_doc_tipo = NULL, receptor_doc_nro = NULL, receptor_condicion_iva = NULL WHERE id = ?`,
	} {
		if err := exec(t, f.b, q, con); err == nil {
			t.Errorf("se pudo %s de un abono ya guardado", nombre)
		}
	}
	if err := exec(t, f.b, `UPDATE movimiento_cc SET receptor_doc_tipo = 96, receptor_doc_nro = '30123456', receptor_condicion_iva = 5 WHERE id = ?`, sin); err == nil {
		t.Error("se pudo agregar un receptor a un abono ya guardado")
	}
	// Lo que ya valía sigue valiendo: la marca de facturado de un CARGO sin facturar y el borrado siguen protegidos.
	if err := exec(t, f.b, `UPDATE movimiento_cc SET monto_centavos = -1 WHERE id = ?`, con); err == nil {
		t.Error("el trigger original dejó de proteger el monto")
	}
	if err := exec(t, f.b, `DELETE FROM movimiento_cc WHERE id = ?`, con); err == nil {
		t.Error("se pudo borrar un movimiento (solo agregado)")
	}
}
