// RF-09, RNF-04 @PC-3 (T-PC3-01, tanda 2): migración 0018_cuit_fiscal.sql. No agrega
// columnas (0013 ya las tiene): solo triggers BEFORE INSERT/UPDATE sobre cuit_monotributo que exigen
//   - punto_venta NULL o entre 1 y 99999;
//   - cert_cifrado, clave_privada_cifrada y cert_vence los tres NULL o los tres presentes;
//   - cert_cifrado, clave_privada_cifrada y ta_cifrado con GLOB 'v1:*' (nunca un PEM en claro);
//   - cert_vence en formato UTC con milisegundos (db.Fecha);
//   - ta_cifrado solo si hay certificado.
//
// 0013 no se edita y sus filas quedan intactas.
package migrations_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

const sha0013 = "db22e8b3b92d6e6f4b5aab4797dc2b505c893a7fb4cbef0fd0c445ed0b59658e"

const (
	venceOK = "2027-06-30T03:00:00.000Z"
	v1      = "v1:AAAA"
)

func insertarCuitFiscal(b *db.Base, cuit string, cols map[string]any) error {
	nombres := []string{"cuit", "razon_social", "created_at", "updated_at"}
	args := []any{cuit, "Almacén", ahora, ahora}
	for k, v := range cols {
		nombres = append(nombres, k)
		args = append(args, v)
	}
	q := "INSERT INTO cuit_monotributo (" + strings.Join(nombres, ", ") + ") VALUES (?" + strings.Repeat(", ?", len(nombres)-1) + ")"
	_, err := b.Escritor().ExecContext(context.Background(), q, args...)
	return err
}

func actualizarCuitFiscal(b *db.Base, cuit string, cols map[string]any) error {
	var sets []string
	var args []any
	for k, v := range cols {
		sets = append(sets, k+" = ?")
		args = append(args, v)
	}
	if len(cols) == 0 {
		return nil
	}
	_, err := b.Escritor().ExecContext(context.Background(), "UPDATE cuit_monotributo SET "+strings.Join(sets, ", ")+" WHERE cuit = ?", append(args, cuit)...)
	return err
}

type m = map[string]any

var casosFiscal = []struct {
	nombre string
	cols   m
	ok     bool
}{
	{"sin datos fiscales", m{}, true},
	{"punto de venta 1", m{"punto_venta": 1}, true},
	{"punto de venta 99999", m{"punto_venta": 99999}, true},
	{"punto de venta 0", m{"punto_venta": 0}, false},
	{"punto de venta 100000", m{"punto_venta": 100000}, false},
	{"punto de venta negativo", m{"punto_venta": -1}, false},
	{"certificado completo", m{"cert_cifrado": v1, "clave_privada_cifrada": v1, "cert_vence": venceOK}, true},
	{"solo el certificado", m{"cert_cifrado": v1}, false},
	{"certificado sin clave", m{"cert_cifrado": v1, "cert_vence": venceOK}, false},
	{"clave sin certificado", m{"clave_privada_cifrada": v1, "cert_vence": venceOK}, false},
	{"solo el vencimiento", m{"cert_vence": venceOK}, false},
	{"certificado y clave sin vencimiento", m{"cert_cifrado": v1, "clave_privada_cifrada": v1}, false},
	{"vencimiento sin hora", m{"cert_cifrado": v1, "clave_privada_cifrada": v1, "cert_vence": "2027-06-30"}, false},
	{"vencimiento sin milisegundos", m{"cert_cifrado": v1, "clave_privada_cifrada": v1, "cert_vence": "2027-06-30T03:00:00Z"}, false},
	{"vencimiento con zona -03:00", m{"cert_cifrado": v1, "clave_privada_cifrada": v1, "cert_vence": "2027-06-30T00:00:00.000-03:00"}, false},
	{"certificado en PEM claro", m{"cert_cifrado": "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----", "clave_privada_cifrada": v1, "cert_vence": venceOK}, false},
	{"clave en PEM claro", m{"cert_cifrado": v1, "clave_privada_cifrada": "-----BEGIN PRIV" + "ATE KEY-----\nMIIE", "cert_vence": venceOK}, false},
	{"TA con certificado", m{"cert_cifrado": v1, "clave_privada_cifrada": v1, "cert_vence": venceOK, "ta_cifrado": v1}, true},
	{"TA sin certificado", m{"ta_cifrado": v1}, false},
	{"TA en claro", m{"cert_cifrado": v1, "clave_privada_cifrada": v1, "cert_vence": venceOK, "ta_cifrado": `{"token":"x"}`}, false},
	{"datos fiscales de texto", m{"domicilio": "Av. Siempre Viva 742", "inicio_actividades": "2020-03-01", "iibb": "901", "categoria": "C"}, true},
}

// RF-09, RNF-04: los triggers rechazan combinaciones inválidas, al insertar y al actualizar.
func TestMigracion0018_Triggers_RF09_RNF04(t *testing.T) {
	raw, err := os.ReadFile("0018_cuit_fiscal.sql")
	if err != nil {
		t.Fatalf("falta 0018_cuit_fiscal.sql: %v", err)
	}
	suma := sha256.Sum256(raw)
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 18 AND nombre = '0018_cuit_fiscal.sql' AND checksum = ?",
		hex.EncodeToString(suma[:])); n != 1 {
		t.Fatal("falta 0018_cuit_fiscal.sql en schema_migraciones con su sha256")
	}
	for _, trg := range []string{"BEFORE INSERT", "BEFORE UPDATE"} {
		if n := contar(t, b, `SELECT count(*) FROM sqlite_schema WHERE type = 'trigger' AND tbl_name = 'cuit_monotributo' AND sql LIKE '%`+trg+`%' AND name NOT IN
			('cuit_monotributo_sin_reemplazo', 'cuit_monotributo_inmutable', 'cuit_monotributo_sin_delete')`); n == 0 {
			t.Errorf("0018 no agrega ningún trigger %s", trg)
		}
	}

	for i, c := range casosFiscal {
		t.Run("INSERT "+c.nombre, func(t *testing.T) {
			err := insertarCuitFiscal(b, cuitNumero(i), c.cols)
			if c.ok && err != nil {
				t.Errorf("rechazó una combinación válida: %v", err)
			}
			if !c.ok && err == nil {
				t.Error("aceptó una combinación inválida")
			}
		})
		t.Run("UPDATE "+c.nombre, func(t *testing.T) {
			cuit := cuitNumero(100 + i)
			if err := insertarCuitFiscal(b, cuit, m{}); err != nil {
				t.Fatal(err)
			}
			err := actualizarCuitFiscal(b, cuit, c.cols)
			if c.ok && err != nil {
				t.Errorf("rechazó una combinación válida: %v", err)
			}
			if !c.ok && err == nil {
				t.Error("aceptó una combinación inválida")
			}
		})
	}

	t.Run("UPDATE que deja el certificado a medias", func(t *testing.T) {
		cuit := cuitNumero(300)
		if err := insertarCuitFiscal(b, cuit, m{"cert_cifrado": v1, "clave_privada_cifrada": v1, "cert_vence": venceOK, "ta_cifrado": v1}); err != nil {
			t.Fatal(err)
		}
		for nombre, cols := range map[string]m{
			"borrar solo la clave":                  {"clave_privada_cifrada": nil},
			"borrar solo el vencimiento":            {"cert_vence": nil},
			"borrar el certificado con TA guardado": {"cert_cifrado": nil, "clave_privada_cifrada": nil, "cert_vence": nil},
		} {
			if err := actualizarCuitFiscal(b, cuit, cols); err == nil {
				t.Errorf("%s: aceptado", nombre)
			}
		}
		// Reemplazar el certificado completo (y quitar el TA) sí se puede.
		if err := actualizarCuitFiscal(b, cuit, m{"cert_cifrado": "v1:BBBB", "clave_privada_cifrada": "v1:BBBB", "cert_vence": "2028-01-01T03:00:00.000Z", "ta_cifrado": nil}); err != nil {
			t.Errorf("reemplazo completo rechazado: %v", err)
		}
	})

	t.Run("pagos sigue editando la razón social de un CUIT con certificado", func(t *testing.T) {
		cuit := cuitNumero(301)
		if err := insertarCuitFiscal(b, cuit, m{"cert_cifrado": v1, "clave_privada_cifrada": v1, "cert_vence": venceOK, "punto_venta": 5}); err != nil {
			t.Fatal(err)
		}
		if err := exec(t, b, "UPDATE cuit_monotributo SET razon_social = 'Otra razón', updated_at = ? WHERE cuit = ?", luego, cuit); err != nil {
			t.Errorf("UPDATE de razón social: %v", err)
		}
	})
}

// cuitNumero arma un CUIT de 11 dígitos distinto por n (la tabla solo exige 11 dígitos).
func cuitNumero(n int) string { return fmt.Sprintf("20%09d", n) }

// RF-09: 0013 no se edita y las filas existentes antes de 0018 quedan intactas.
func TestMigracion0018_FilasDe0013Intactas_RF09(t *testing.T) {
	raw, err := os.ReadFile("0013_cuentas_cobro_manual.sql")
	if err != nil {
		t.Fatal(err)
	}
	if h := sha256.Sum256(raw); hex.EncodeToString(h[:]) != sha0013 {
		t.Fatalf("0013 cambió (sha256 %x); las migraciones aplicadas no se editan", h)
	}

	// Una base con las migraciones hasta 0017 y filas cargadas con las columnas de 0013.
	hasta17 := fstest.MapFS{}
	err = fs.WalkDir(migrations.Archivos, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".sql") {
			return err
		}
		if p < "0018" {
			b, e := migrations.Archivos.ReadFile(p)
			hasta17[p] = &fstest.MapFile{Data: b}
			return e
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, hasta17)
	if err != nil {
		t.Fatal(err)
	}
	if err := insertarCuitFiscal(b, "20123456786", m{"domicilio": "Calle 1", "punto_venta": 2, "categoria": "B"}); err != nil {
		t.Fatal(err)
	}
	if err := insertarCuitFiscal(b, "27123456780", m{}); err != nil {
		t.Fatal(err)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err = db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("0018 sobre una base con filas: %v", err)
	}
	defer b.Cerrar()
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 18"); n != 1 {
		t.Fatalf("0018 aplicada %d veces; quiero 1", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM cuit_monotributo WHERE (cuit = '20123456786' AND domicilio = 'Calle 1' AND punto_venta = 2 AND categoria = 'B') OR (cuit = '27123456780' AND domicilio IS NULL)"); n != 2 {
		t.Errorf("filas de 0013 intactas = %d; quiero 2", n)
	}
	if err := exec(t, b, "UPDATE cuit_monotributo SET razon_social = 'Nueva', updated_at = ? WHERE cuit = '20123456786'", luego); err != nil {
		t.Errorf("editar una fila previa a 0018: %v", err)
	}
}
