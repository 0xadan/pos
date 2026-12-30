package main

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// venderOtra suma una venta en efectivo con el catálogo ya sembrado por sembrarVentaEnN (turno abierto).
func venderOtra(t *testing.T, env map[string]string, dir string) {
	t.Helper()
	p := arrancarCaja(t, env, dir)
	p.post("/api/caja/ticket/escanear", map[string]any{
		"codigo": "7799001000011", "origen": "lector", "multiplicador": 1,
	}, 200)
	p.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 113_000, "efectivo_recibido_centavos": 113_000},
	}}, 200)
	apagar(t, p.e)
}

func ventasEn(t *testing.T, dir string) int {
	t.Helper()
	raw, err := sql.Open("sqlite", dir+"/pos.db")
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	var n int
	if err := raw.QueryRow(`SELECT count(*) FROM venta WHERE estado = 'Confirmada'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// RF-74, RNF-12: volver atrás o restaurar con ventas posteriores al backup no las borra sin avisar: dice cuántas son y
// pide escribir RECUPERAR. Sin esa palabra no toca nada.
func TestRestaurarBackup_AvisaLoQueSePierde(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	sembrarVentaEnN(t, env, dir)
	var out, errOut bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env),
		nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
		t.Fatalf("crear-backup: %v", err)
	}
	ruta := archivosBackup(t, dirBackups)[0]
	venderOtra(t, env, dir)

	for _, args := range [][]string{{"--volver-atras", ruta}, {ruta}} {
		for _, respuestas := range [][]string{{pinBueno, frasePruebaAct, "si"}, {pinBueno, frasePruebaAct}} {
			var out, errOut bufferSeguro
			err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso(respuestas...), args, &out, &errOut)
			if err == nil {
				t.Fatalf("%v sin confirmar: restauró igual", args)
			}
			if len(respuestas) == 3 && !errors.Is(err, errRestauracionSinConfirmar) {
				t.Errorf("err = %v; quiero errRestauracionSinConfirmar", err)
			}
			if !strings.Contains(out.String(), "Ventas cobradas: 1") || strings.Contains(out.String(), "Facturas") {
				t.Errorf("aviso = %q; quiero 1 venta y ninguna factura", out.String())
			}
			if restos, _ := filepath.Glob(filepath.Join(dir, ".restauracion-*")); len(restos) != 0 {
				t.Errorf("quedó el backup descifrado en disco: %v", restos)
			}
			if n := ventasEn(t, dir); n != 2 {
				t.Fatalf("sin confirmar quedaron %d ventas; quiero 2", n)
			}
		}
	}

	var ok, okErr bufferSeguro
	if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, " recuperar"),
		[]string{"--volver-atras", ruta}, &ok, &okErr); err != nil {
		t.Fatalf("confirmado = %v", err)
	}
	if n := ventasEn(t, dir); n != 1 {
		t.Errorf("tras volver atrás hay %d ventas; quiero 1", n)
	}
}

// RF-74: sin nada posterior no pregunta (la vuelta atrás de siempre) y una tabla que el backup viejo no tenía cuenta 0.
func TestPosterioresAlBackup(t *testing.T) {
	abrir := func(esquema string) *sql.DB {
		b, err := sql.Open("sqlite", "file:"+t.TempDir()+"/x.db")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { b.Close() })
		if _, err := b.Exec(esquema); err != nil {
			t.Fatal(err)
		}
		return b
	}
	const esquema = `CREATE TABLE venta (id INTEGER PRIMARY KEY, estado TEXT, fecha_hora TEXT, total_final_centavos INTEGER);
		INSERT INTO venta (estado, fecha_hora, total_final_centavos) VALUES ('Confirmada', 'lunes', 100), ('EnCurso', 'lunes', 0);`
	viejo := abrir(esquema + `INSERT INTO venta (estado, fecha_hora, total_final_centavos) VALUES ('Confirmada', 'martes', 200);`)
	if p, err := posterioresAlBackup(t.Context(), viejo, viejo); err != nil || p != (perdidas{}) {
		t.Errorf("misma base = %+v, %v; quiero nada", p, err)
	}
	// Misma cantidad e ids que el backup, pero otra venta: se había restaurado un backup anterior y se siguió vendiendo.
	otra := abrir(esquema + `INSERT INTO venta (estado, fecha_hora, total_final_centavos) VALUES ('Confirmada', 'miércoles', 200);`)
	if p, err := posterioresAlBackup(t.Context(), otra, viejo); err != nil || p != (perdidas{Ventas: 1}) {
		t.Errorf("otra línea de datos = %+v, %v; quiero 1 venta", p, err)
	}
	// Con número y sin CAE cuenta (pudo llegar a ARCA); sin número, no.
	actual := abrir(esquema + `INSERT INTO venta (estado, fecha_hora, total_final_centavos) VALUES
			('Confirmada', 'martes', 200), ('DevueltaParcial', 'jueves', 1), ('Anulada', 'jueves', 2), ('Pausada', 'jueves', 3);
		CREATE TABLE comprobante_fiscal (id INTEGER PRIMARY KEY, created_at TEXT, cuit TEXT, punto_venta INTEGER, tipo_cbte INTEGER, numero INTEGER, cae TEXT);
		INSERT INTO comprobante_fiscal (created_at, cuit, punto_venta, tipo_cbte, numero, cae) VALUES
			('jueves', '20', 1, 11, 5, '7012'), ('jueves', '20', 1, 11, 6, NULL), ('jueves', '20', 1, 11, NULL, NULL);
		CREATE TABLE movimiento_cc (id INTEGER PRIMARY KEY, created_at TEXT);
		INSERT INTO movimiento_cc (created_at) VALUES ('jueves');`)
	if p, err := posterioresAlBackup(t.Context(), actual, viejo); err != nil || p != (perdidas{Ventas: 2, Facturas: 2, Cuenta: 1}) {
		t.Errorf("posteriores = %+v, %v; quiero 2 ventas, 2 facturas y 1 movimiento de cuenta", p, err)
	}
}
