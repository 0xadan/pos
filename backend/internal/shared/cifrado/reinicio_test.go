// RNF-04 y criterio Acepta 1 de T-PC1-04: "un secreto cifrado se descifra
// después de reiniciar sin pedir la frase". Prueba a21 del plan (parte a).
package cifrado_test

import (
	"path/filepath"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
)

// migracionSecretoPrueba es una tabla de prueba (no es parte de 7.2, hueco 12a).
func migracionSecretoPrueba() fstest.MapFS {
	return fstest.MapFS{"0001_prueba.sql": {Data: []byte(
		"CREATE TABLE secreto_prueba (id INTEGER PRIMARY KEY, valor TEXT NOT NULL) STRICT;\n")}}
}

// Acepta 1 (a21): GenerarClave → Cifrar → guardar en SQLite → cerrar todo →
// instancia nueva con CargarClave desde el mismo secretos/ → Descifrar igual.
// Ni CargarClave ni NuevoCifrador reciben frase ni lector: no hay interacción.
func TestAcepta1_SecretoSobreviveReinicio(t *testing.T) {
	raiz := t.TempDir()
	secretos := nuevaCarpetaSecretos(t)
	rutaBase := filepath.Join(raiz, "pos.db")
	ctx := t.Context()

	var id int64
	{ // Primera "vida" del proceso.
		clave, err := cifrado.GenerarClave(secretos)
		if err != nil {
			t.Fatalf("GenerarClave: %v", err)
		}
		x := nuevoCifrador(t, clave)
		texto := cifrar(t, x, []byte(planoCentinela), propositoLLM)

		base, err := db.Abrir(ctx, rutaBase, migracionSecretoPrueba())
		if err != nil {
			t.Fatal(err)
		}
		r, err := base.Escritor().ExecContext(ctx, "INSERT INTO secreto_prueba (valor) VALUES (?)", texto)
		if err != nil {
			t.Fatal(err)
		}
		id, _ = r.LastInsertId()
		if err := base.Cerrar(); err != nil {
			t.Fatal(err)
		}
	}

	// Segunda "vida": nada en memoria, todo desde disco.
	clave, err := cifrado.CargarClave(secretos)
	if err != nil {
		t.Fatalf("CargarClave después del reinicio: %v", err)
	}
	x := nuevoCifrador(t, clave)
	base, err := db.Abrir(ctx, rutaBase, migracionSecretoPrueba())
	if err != nil {
		t.Fatal(err)
	}
	defer base.Cerrar()
	var texto string
	if err := base.Lector().QueryRowContext(ctx, "SELECT valor FROM secreto_prueba WHERE id = ?", id).Scan(&texto); err != nil {
		t.Fatal(err)
	}
	got, err := x.Descifrar(texto, propositoLLM)
	if err != nil {
		t.Fatalf("Descifrar después del reinicio: %v", err)
	}
	if string(got) != planoCentinela {
		t.Errorf("después del reinicio se descifró %q; quiero %q", got, planoCentinela)
	}
}
