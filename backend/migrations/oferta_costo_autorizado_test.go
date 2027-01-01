// RN-25, migración 0153: a las ofertas ya forzadas con PIN se les anota el costo del día en que se autorizaron.
package migrations_test

import (
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func TestMigracion0153_CostoAutorizado(t *testing.T) {
	previas := fstest.MapFS{}
	nombres, err := fs.Glob(migrations.Archivos, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range nombres {
		if nombre >= "0153" {
			continue
		}
		raw, err := fs.ReadFile(migrations.Archivos, nombre)
		if err != nil {
			t.Fatal(err)
		}
		previas[nombre] = &fstest.MapFile{Data: raw}
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	usuario, disp := nuevoUsuario(t, b), cajaPC(t, b)
	const antes, autorizada = "2026-11-20T12:00:00.000Z", "2026-11-25T12:00:00.000Z"
	categoria := contar(t, b, "SELECT min(id) FROM categoria")
	producto := func(nombre string, costo int) int64 {
		return debeAndar(t, b, `INSERT INTO producto (nombre, categoria_id, tipo, precio_venta_centavos, costo_centavos, costo_real, activo,
			precio_actualizado_en, created_at, updated_at) VALUES (?, ?, 'NORMAL', 200000, ?, 1, 1, ?, ?, ?)`, nombre, categoria, costo, antes, antes, antes)
	}
	historial := func(prod int64, campo string, de, a int, cuando string) {
		debeAndar(t, b, `INSERT INTO historial_precio (producto_id, usuario_id, campo, valor_anterior_centavos, valor_nuevo_centavos, origen, fecha_hora, created_at)
			VALUES (?, ?, ?, ?, ?, 'COMPRA', ?, ?)`, prod, usuario, campo, de, a, cuando, cuando)
	}
	oferta := func(forzada int, prod int64) int64 {
		id := debeAndar(t, b, `INSERT INTO oferta (titulo, tipo, estado, precio_centavos, margen_minimo_pb, vigencia_desde, vigencia_hasta,
			created_at, updated_at, bajo_piso_autorizada) VALUES ('Oferta', 'PRECIO', 'ACTIVA', 165000, 1500, ?, ?, ?, ?, ?)`, antes, luego, antes, antes, forzada)
		debeAndar(t, b, "INSERT INTO oferta_item (oferta_id, producto_id, cantidad_milesimas, rol) VALUES (?, ?, 1000, 'ITEM')", id, prod)
		if forzada == 1 {
			debeAndar(t, b, `INSERT INTO log_auditoria (usuario_id, autorizado_por, dispositivo_id, accion, entidad, entidad_id, detalle_json, fecha_hora, created_at)
				VALUES (?, ?, ?, 'OFERTA_BAJO_PISO', 'oferta', ?, '{}', ?, ?)`, usuario, usuario, disp, id, autorizada, autorizada)
		}
		return id
	}
	quieto := producto("Sin cambios", 170000)
	historial(quieto, "COSTO", 160000, 170000, antes)
	subio := producto("Subió dos veces", 190000)
	historial(subio, "COSTO", 160000, 170000, antes)
	historial(subio, "PRECIO", 210000, 200000, ahora)
	historial(subio, "COSTO", 170000, 180000, ahora)
	historial(subio, "COSTO", 180000, 190000, luego)
	sinCambio, conSuba, comun := oferta(1, quieto), oferta(1, subio), oferta(0, quieto)
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err = db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	for id, quiero := range map[int64]int{sinCambio: 170000, conSuba: 170000} {
		if n := contar(t, b, "SELECT costo_centavos FROM oferta_costo_autorizado WHERE oferta_id = ?", id); n != quiero {
			t.Errorf("oferta %d: costo autorizado = %d; quiero %d", id, n, quiero)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM oferta_costo_autorizado WHERE oferta_id = ?", comun); n != 0 {
		t.Errorf("la que no se forzó tiene %d costos; quiero 0", n)
	}
	if exec(t, b, "INSERT INTO oferta_costo_autorizado (oferta_id, producto_id, costo_centavos) VALUES (?, ?, -1)", comun, quieto) == nil {
		t.Error("aceptó un costo negativo")
	}
}
