// RNF-04: la clave del LLM se guarda cifrada (AES-256-GCM con la clave de
// datos, propósito "llm.clave_api") en la tabla secreto y se descifra
// después de reiniciar (plan T-PC1-07, "Datos"; ADR 0006 y 0009).
// SQLite en t.TempDir(), clave de datos en una carpeta temporal. T-PC1-07 (a).
package sqlite_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/migrations"
)

const (
	centinela = "CLAVE-CENTINELA-T07"
	proposito = "llm.clave_api"
)

var (
	inicio = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	luego  = inicio.Add(90 * time.Minute)
)

// entorno es una carpeta de datos con pos.db y secretos/clave-datos.
type entorno struct {
	t        *testing.T
	dir      string
	base     *db.Base
	cifrador *cifrado.Cifrador
	almacen  *sqlite.AlmacenClave
}

func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	dir := t.TempDir()
	sec := filepath.Join(dir, "secretos")
	if err := os.Mkdir(sec, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := cifrado.GenerarClave(sec); err != nil {
		t.Fatal(err)
	}
	e := &entorno{t: t, dir: dir}
	e.abrir()
	return e
}

// abrir (re)abre la base y arma cifrador y almacén desde el disco, como un
// arranque nuevo del servidor.
func (e *entorno) abrir() {
	e.t.Helper()
	b, err := db.Abrir(e.t.Context(), filepath.Join(e.dir, "pos.db"), migrations.Archivos)
	if err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(func() { _ = b.Cerrar() })
	clave, err := cifrado.CargarClave(filepath.Join(e.dir, "secretos"))
	if err != nil {
		e.t.Fatal(err)
	}
	c, err := cifrado.NuevoCifrador(clave)
	if err != nil {
		e.t.Fatal(err)
	}
	e.base, e.cifrador, e.almacen = b, c, sqlite.NuevoAlmacenClave(c)
}

func (e *entorno) cerrar() {
	e.t.Helper()
	if err := e.base.Cerrar(); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entorno) guardar(c string, ahora time.Time) bool {
	e.t.Helper()
	var reemplazo bool
	err := e.base.EnTransaccion(e.t.Context(), func(tx db.Ejecutor) error {
		var err error
		reemplazo, err = e.almacen.Guardar(e.t.Context(), tx, registro.Secreto(c), ahora)
		return err
	})
	if err != nil {
		e.t.Fatalf("Guardar: %v", err)
	}
	return reemplazo
}

func (e *entorno) borrar() bool {
	e.t.Helper()
	var habia bool
	err := e.base.EnTransaccion(e.t.Context(), func(tx db.Ejecutor) error {
		var err error
		habia, err = e.almacen.Borrar(e.t.Context(), tx)
		return err
	})
	if err != nil {
		e.t.Fatalf("Borrar: %v", err)
	}
	return habia
}

type fila struct{ valor, creado, actualizado string }

// filas devuelve las filas de secreto con el propósito de la IA.
func (e *entorno) filas() []fila {
	e.t.Helper()
	rows, err := e.base.Lector().QueryContext(e.t.Context(),
		"SELECT valor_cifrado, created_at, updated_at FROM secreto WHERE proposito = ?", proposito)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var fs []fila
	for rows.Next() {
		var f fila
		if err := rows.Scan(&f.valor, &f.creado, &f.actualizado); err != nil {
			e.t.Fatal(err)
		}
		fs = append(fs, f)
	}
	return fs
}

// RNF-04: en la base (y en los archivos de SQLite) no está la clave en
// claro; después de cerrar y reabrir base y cifrador se descifra igual.
func TestAlmacen_GuardaCifradoYReinicio(t *testing.T) {
	e := nuevoEntorno(t)
	if e.guardar(centinela, inicio) {
		t.Error("Guardar la primera vez dijo reemplazo = true")
	}
	fs := e.filas()
	if len(fs) != 1 {
		t.Fatalf("hay %d filas de %s; quiero 1", len(fs), proposito)
	}
	if !strings.HasPrefix(fs[0].valor, "v1:") || strings.Contains(fs[0].valor, centinela) {
		t.Errorf("valor_cifrado = %q; quiero v1:… sin la clave en claro", fs[0].valor)
	}
	if fs[0].creado != db.Fecha(inicio) || fs[0].actualizado != db.Fecha(inicio) {
		t.Errorf("fechas = %q, %q; quiero %q", fs[0].creado, fs[0].actualizado, db.Fecha(inicio))
	}
	// Se descifra con el propósito acordado (ADR 0006).
	plano, err := e.cifrador.Descifrar(fs[0].valor, proposito)
	if err != nil || string(plano) != centinela {
		t.Errorf("Descifrar(%s) = %q, %v; quiero la clave", proposito, plano, err)
	}

	got, err := e.almacen.Leer(t.Context(), e.base.Lector())
	if err != nil || string(got) != centinela {
		t.Fatalf("Leer = %v; quiero la clave guardada", err)
	}

	e.cerrar()
	for _, n := range []string{"pos.db", "pos.db-wal", "pos.db-shm"} {
		b, err := os.ReadFile(filepath.Join(e.dir, n))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(b, []byte(centinela)) {
			t.Errorf("%s tiene la clave en claro", n)
		}
	}

	e.abrir()
	got, err = e.almacen.Leer(t.Context(), e.base.Lector())
	if err != nil || string(got) != centinela {
		t.Errorf("Leer después de reiniciar = %v; quiero la clave guardada", err)
	}
}

// RNF-04, decisión 15: reemplazar deja una sola fila, conserva created_at,
// mueve updated_at y el cifrado cambia (nonce nuevo).
func TestAlmacen_Reemplazo(t *testing.T) {
	e := nuevoEntorno(t)
	e.guardar(centinela, inicio)
	antes := e.filas()[0]

	const otra = "OTRA-CLAVE-CENTINELA"
	if !e.guardar(otra, luego) {
		t.Error("Guardar sobre una clave existente dijo reemplazo = false")
	}
	fs := e.filas()
	if len(fs) != 1 {
		t.Fatalf("hay %d filas; quiero 1", len(fs))
	}
	if fs[0].creado != antes.creado || fs[0].actualizado != db.Fecha(luego) {
		t.Errorf("fechas = %q, %q; quiero created_at %q y updated_at %q", fs[0].creado, fs[0].actualizado, antes.creado, db.Fecha(luego))
	}
	if fs[0].valor == antes.valor {
		t.Error("el valor cifrado no cambió")
	}
	got, err := e.almacen.Leer(t.Context(), e.base.Lector())
	if err != nil || string(got) != otra {
		t.Errorf("Leer = %v; quiero la clave nueva", err)
	}

	// La misma clave otra vez también es reemplazo.
	if !e.guardar(otra, luego.Add(time.Minute)) {
		t.Error("Guardar la misma clave dijo reemplazo = false")
	}
}

// Decisión 15: borrar quita la fila; sin clave, Borrar dice que no había.
func TestAlmacen_Borrar(t *testing.T) {
	e := nuevoEntorno(t)
	if e.borrar() {
		t.Error("Borrar sin clave dijo habia = true")
	}
	e.guardar(centinela, inicio)
	if !e.borrar() {
		t.Error("Borrar con clave dijo habia = false")
	}
	if n := len(e.filas()); n != 0 {
		t.Errorf("quedan %d filas después de borrar", n)
	}
	if _, err := e.almacen.Leer(t.Context(), e.base.Lector()); !errors.Is(err, dominio.ErrSinClave) {
		t.Errorf("Leer después de borrar = %v; quiero ErrSinClave", err)
	}
	if e.borrar() {
		t.Error("Borrar dos veces dijo habia = true la segunda")
	}
}

// decodificar saca los bytes de un valor "v1:…" (ADR 0006).
func decodificar(t *testing.T, v string) []byte {
	t.Helper()
	crudo, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(v, "v1:"))
	if err != nil {
		t.Fatal(err)
	}
	return crudo
}

// RNF-04, ADR 0006: un valor cifrado con otro propósito o alterado da
// cifrado.ErrSecretoDanado, sin la clave ni el valor en el error.
func TestAlmacen_Danada(t *testing.T) {
	casos := []struct {
		nombre string
		valor  func(e *entorno, original string) string
	}{
		{"otro propósito", func(e *entorno, _ string) string {
			v, err := e.cifrador.Cifrar([]byte(centinela), "otro.proposito")
			if err != nil {
				e.t.Fatal(err)
			}
			return v
		}},
		{"un byte alterado", func(e *entorno, original string) string {
			crudo := decodificar(e.t, original)
			crudo[len(crudo)/2] ^= 0x01
			return "v1:" + base64.RawURLEncoding.EncodeToString(crudo)
		}},
		{"truncado", func(e *entorno, original string) string {
			crudo := decodificar(e.t, original)
			return "v1:" + base64.RawURLEncoding.EncodeToString(crudo[:len(crudo)-3])
		}},
		{"de otra instalación", func(e *entorno, _ string) string {
			c, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
			if err != nil {
				e.t.Fatal(err)
			}
			v, err := c.Cifrar([]byte(centinela), proposito)
			if err != nil {
				e.t.Fatal(err)
			}
			return v
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			e.guardar(centinela, inicio)
			nuevo := c.valor(e, e.filas()[0].valor)
			if _, err := e.base.Escritor().ExecContext(t.Context(),
				"UPDATE secreto SET valor_cifrado = ? WHERE proposito = ?", nuevo, proposito); err != nil {
				t.Fatal(err)
			}
			got, err := e.almacen.Leer(t.Context(), e.base.Lector())
			if !errors.Is(err, cifrado.ErrSecretoDanado) {
				t.Fatalf("Leer = %v; quiero ErrSecretoDanado", err)
			}
			if string(got) != "" {
				t.Error("Leer devolvió una clave junto con el error")
			}
			if strings.Contains(err.Error(), centinela) || strings.Contains(err.Error(), nuevo) {
				t.Errorf("el error lleva la clave o el valor cifrado: %q", err)
			}
		})
	}
}

// RNF-04: sin fila, Leer da dominio.ErrSinClave.
func TestAlmacen_SinClave(t *testing.T) {
	e := nuevoEntorno(t)
	got, err := e.almacen.Leer(t.Context(), e.base.Lector())
	if !errors.Is(err, dominio.ErrSinClave) {
		t.Fatalf("Leer sin clave = %v; quiero ErrSinClave", err)
	}
	if string(got) != "" {
		t.Error("Leer sin clave devolvió algo")
	}
	// Otro propósito en la tabla no cuenta como la clave de la IA.
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"INSERT INTO secreto (proposito, valor_cifrado, created_at, updated_at) VALUES ('otro.secreto', 'v1:AAAA', ?, ?)",
		db.Fecha(inicio), db.Fecha(inicio)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.almacen.Leer(t.Context(), e.base.Lector()); !errors.Is(err, dominio.ErrSinClave) {
		t.Errorf("Leer con otro propósito en la tabla = %v; quiero ErrSinClave", err)
	}
}
