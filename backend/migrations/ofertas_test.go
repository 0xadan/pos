// RF-14 RN-18 RN-25 7.2 (OFERTA, OFERTA_ITEM, OFERTA_AVISO) @PC-5 T-PC5-01 (tanda 2a):
// migración 0039_ofertas.sql, solo hacia adelante (0006 no se toca).
//
// NOTA PARA dev-backend: el runner (db/migrar.go) exige numeración sin huecos desde 0001 y esta
// rama llega hasta 0037. La 0039 está reservada (reservar.py) y la 0038 es de otro carril: estas
// pruebas no inventan una 0038; quedan rojas hasta que la 0038 entre a la rama (merge) y no antes.
//
// Contrato fijado (todas STRICT, fechas con db.Fecha, dinero en centavos):
//
//	oferta (id, titulo, tipo PRECIO|CANTIDAD|COMBO|CRUZADA, estado BORRADOR|ACTIVA|FINALIZADA,
//	  origen MANUAL|SUGERIDA|ASISTENTE (def. MANUAL), precio_centavos NULL, cantidad_minima NULL,
//	  descuento_centavos NULL, descuento_pb NULL, margen_minimo_pb 0..10000, vigencia_desde,
//	  vigencia_hasta, publicada_en NULL, imagen_path NULL, asistente_paso_id NULL (sin REFERENCES),
//	  created_at, updated_at, deleted_at NULL)
//	  CHECK: PRECIO/CANTIDAD/COMBO precio_centavos > 0 y sin descuentos; CANTIDAD cantidad_minima >= 2;
//	  CRUZADA exactamente uno de descuento_centavos > 0 o descuento_pb 1..9999 y sin precio;
//	  vigencia_desde < vigencia_hasta. Sin DELETE; FINALIZADA es final.
//	oferta_item (oferta_id, producto_id, cantidad_milesimas > 0, rol ITEM|DISPARADOR|COMPLEMENTO,
//	  PK (oferta_id, producto_id))
//	oferta_aviso (id, oferta_id, venta_id, mostrado_en, aceptado 0|1, usuario_id, created_at,
//	  UNIQUE (venta_id, oferta_id)); solo agregado: sin DELETE, aceptado solo 0 -> 1.
//	item_venta.oferta_id: índice parcial (WHERE oferta_id IS NOT NULL) y trigger BEFORE INSERT que
//	  rechaza un oferta_id inexistente (sin reconstruir la tabla).
package migrations_test

import (
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

var hastaOferta = db.Fecha(time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC))

const altaOferta = `INSERT INTO oferta (titulo, tipo, estado, precio_centavos, cantidad_minima, descuento_centavos,
	descuento_pb, margen_minimo_pb, vigencia_desde, vigencia_hasta, created_at, updated_at)
	VALUES ('Oferta', ?, ?, ?, ?, ?, ?, 1500, ?, ?, ?, ?)`

// ofertaDe inserta una oferta con los valores dados (nil = NULL).
func ofertaDe(t *testing.T, b *db.Base, tipo, estado string, precio, cantMin, descC, descPB any, desde, hasta string) error {
	t.Helper()
	_, err := b.Escritor().ExecContext(t.Context(), altaOferta, tipo, estado, precio, cantMin, descC, descPB, desde, hasta, ahora, ahora)
	return err
}

func ofertaValida(t *testing.T, b *db.Base, tipo string) int64 {
	t.Helper()
	switch tipo {
	case "CANTIDAD":
		return debeAndar(t, b, altaOferta, tipo, "ACTIVA", 350000, 2, nil, nil, ahora, hastaOferta, ahora, ahora)
	case "CRUZADA":
		return debeAndar(t, b, altaOferta, tipo, "ACTIVA", nil, nil, 50000, nil, ahora, hastaOferta, ahora, ahora)
	}
	return debeAndar(t, b, altaOferta, tipo, "ACTIVA", 350000, nil, nil, nil, ahora, hastaOferta, ahora, ahora)
}

// 7.2: 0039 aplicada y registrada; las tablas son STRICT; sin semilla.
func TestMigracionOfertas(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 39 AND nombre = '0039_ofertas.sql'"); n != 1 {
		t.Fatal("falta 0039_ofertas.sql en schema_migraciones")
	}
	for _, tabla := range []string{"oferta", "oferta_item", "oferta_aviso"} {
		if n := contar(t, b, `SELECT count(*) FROM pragma_table_list WHERE schema = 'main' AND name = ? AND strict = 1`, tabla); n != 1 {
			t.Errorf("la tabla %s tiene que ser STRICT", tabla)
		}
		if n := contar(t, b, "SELECT count(*) FROM "+tabla); n != 0 {
			t.Errorf("%s nació con %d filas; quiero 0", tabla, n)
		}
	}
	if n := contar(t, b, `SELECT count(*) FROM sqlite_master WHERE type = 'index' AND tbl_name = 'item_venta'
		AND sql LIKE '%oferta_id%' AND sql LIKE '%WHERE%'`); n != 1 {
		t.Errorf("índices parciales por oferta_id en item_venta = %d; quiero 1", n)
	}
}

// 7.2, RN-18: CHECK por tipo (precio, cantidad mínima, descuento, vigencia, margen, enums).
func TestMigracionOfertas_Checks(t *testing.T) {
	b := abrir(t)
	for _, tipo := range []string{"PRECIO", "CANTIDAD", "COMBO", "CRUZADA"} {
		ofertaValida(t, b, tipo)
	}
	// CRUZADA en porcentaje también vale.
	debeAndar(t, b, altaOferta, "CRUZADA", "BORRADOR", nil, nil, nil, 1000, ahora, hastaOferta, ahora, ahora)
	if n := contar(t, b, "SELECT count(*) FROM oferta WHERE origen = 'MANUAL'"); n != 5 {
		t.Errorf("origen por defecto MANUAL en %d de 5 ofertas", n)
	}
	casos := []struct {
		nombre, tipo, estado  string
		precio, cant, dc, dpb any
		desde, hasta          string
	}{
		{"precio cero", "PRECIO", "ACTIVA", 0, nil, nil, nil, ahora, hastaOferta},
		{"precio negativo", "COMBO", "ACTIVA", -1, nil, nil, nil, ahora, hastaOferta},
		{"precio ausente", "PRECIO", "ACTIVA", nil, nil, nil, nil, ahora, hastaOferta},
		{"PRECIO con descuento en pesos", "PRECIO", "ACTIVA", 100, nil, 50, nil, ahora, hastaOferta},
		{"COMBO con descuento en pb", "COMBO", "ACTIVA", 100, nil, nil, 500, ahora, hastaOferta},
		{"CANTIDAD con 1 unidad", "CANTIDAD", "ACTIVA", 100, 1, nil, nil, ahora, hastaOferta},
		{"CANTIDAD sin cantidad mínima", "CANTIDAD", "ACTIVA", 100, nil, nil, nil, ahora, hastaOferta},
		{"CRUZADA sin descuento", "CRUZADA", "ACTIVA", nil, nil, nil, nil, ahora, hastaOferta},
		{"CRUZADA con los dos descuentos", "CRUZADA", "ACTIVA", nil, nil, 100, 500, ahora, hastaOferta},
		{"CRUZADA pb 0", "CRUZADA", "ACTIVA", nil, nil, nil, 0, ahora, hastaOferta},
		{"CRUZADA pb 10000", "CRUZADA", "ACTIVA", nil, nil, nil, 10000, ahora, hastaOferta},
		{"CRUZADA con precio", "CRUZADA", "ACTIVA", 100, nil, 100, nil, ahora, hastaOferta},
		{"vigencia invertida", "PRECIO", "ACTIVA", 100, nil, nil, nil, hastaOferta, ahora},
		{"vigencia de largo cero", "PRECIO", "ACTIVA", 100, nil, nil, nil, ahora, ahora},
		{"tipo inventado", "REGALO", "ACTIVA", 100, nil, nil, nil, ahora, hastaOferta},
		{"estado inventado", "PRECIO", "PAUSADA", 100, nil, nil, nil, ahora, hastaOferta},
	}
	for _, c := range casos {
		if err := ofertaDe(t, b, c.tipo, c.estado, c.precio, c.cant, c.dc, c.dpb, c.desde, c.hasta); err == nil {
			t.Errorf("%s: aceptó la fila", c.nombre)
		}
	}
	if err := exec(t, b, `INSERT INTO oferta (titulo, tipo, estado, origen, precio_centavos, margen_minimo_pb, vigencia_desde,
		vigencia_hasta, created_at, updated_at) VALUES ('x', 'PRECIO', 'ACTIVA', 'OTRO', 1, 1500, ?, ?, ?, ?)`,
		ahora, hastaOferta, ahora, ahora); err == nil {
		t.Error("aceptó un origen inventado")
	}
	for _, pb := range []int{-1, 10001} {
		if err := exec(t, b, `INSERT INTO oferta (titulo, tipo, estado, precio_centavos, margen_minimo_pb, vigencia_desde,
			vigencia_hasta, created_at, updated_at) VALUES ('x', 'PRECIO', 'ACTIVA', 1, ?, ?, ?, ?, ?)`,
			pb, ahora, hastaOferta, ahora, ahora); err == nil {
			t.Errorf("aceptó margen_minimo_pb %d", pb)
		}
	}
	if err := ofertaDe(t, b, "PRECIO", "ACTIVA", 100, nil, nil, nil, "mañana", hastaOferta); err == nil {
		t.Error("aceptó una vigencia sin formato de fecha")
	}
}

// 7.2: oferta_item con PK, rol, cantidad > 0 y producto existente.
func TestMigracionOfertas_Items(t *testing.T) {
	b := abrir(t)
	prod, _ := productoNormalDePrueba(t, b)
	of := ofertaValida(t, b, "PRECIO")
	const alta = `INSERT INTO oferta_item (oferta_id, producto_id, cantidad_milesimas, rol) VALUES (?, ?, ?, ?)`
	debeAndar(t, b, alta, of, prod, 1000, "ITEM")
	if err := exec(t, b, alta, of, prod, 1000, "ITEM"); err == nil {
		t.Error("aceptó el mismo producto dos veces en la oferta")
	}
	otra := ofertaValida(t, b, "CRUZADA")
	for _, rol := range []string{"DISPARADOR", "COMPLEMENTO"} {
		p2 := debeAndar(t, b, `INSERT INTO producto (nombre, categoria_id, tipo, costo_centavos, costo_real,
			precio_venta_centavos, precio_actualizado_en, activo, created_at, updated_at)
			SELECT 'P '||?, categoria_id, 'NORMAL', 1, 1, 2, ?, 1, ?, ? FROM producto WHERE id = ?`, rol, ahora, ahora, ahora, prod)
		debeAndar(t, b, alta, otra, p2, 100, rol)
	}
	casos := []struct {
		nombre   string
		of, p, c any
		rol      string
	}{
		{"cantidad cero", otra, prod, 0, "ITEM"},
		{"cantidad negativa", otra, prod, -5, "ITEM"},
		{"rol inventado", otra, prod, 1000, "EXTRA"},
		{"oferta inexistente", 9999, prod, 1000, "ITEM"},
		{"producto inexistente", otra, 9999, 1000, "ITEM"},
	}
	for _, c := range casos {
		if err := exec(t, b, alta, c.of, c.p, c.c, c.rol); err == nil {
			t.Errorf("%s: aceptó la fila", c.nombre)
		}
	}
}

// RN-21: una oferta no se borra y una FINALIZADA no vuelve atrás; BORRADOR -> ACTIVA -> FINALIZADA sí.
func TestMigracionOfertas_SinDeleteYFinalizadaFinal(t *testing.T) {
	b := abrir(t)
	id := debeAndar(t, b, altaOferta, "PRECIO", "BORRADOR", 350000, nil, nil, nil, ahora, hastaOferta, ahora, ahora)
	debeAndar(t, b, "UPDATE oferta SET estado = 'ACTIVA', updated_at = ? WHERE id = ?", luego, id)
	debeAndar(t, b, "UPDATE oferta SET estado = 'FINALIZADA', updated_at = ? WHERE id = ?", luego, id)
	for _, estado := range []string{"ACTIVA", "BORRADOR"} {
		if err := exec(t, b, "UPDATE oferta SET estado = ? WHERE id = ?", estado, id); err == nil {
			t.Errorf("FINALIZADA volvió a %s", estado)
		}
	}
	if err := exec(t, b, "DELETE FROM oferta WHERE id = ?", id); err == nil {
		t.Error("se borró una oferta")
	}
	if n := contar(t, b, "SELECT count(*) FROM oferta"); n != 1 {
		t.Errorf("ofertas = %d; quiero 1", n)
	}
}

func ventaConOferta(t *testing.T, b *db.Base) (venta, prod, rubro int64) {
	t.Helper()
	usuario := nuevoUsuario(t, b)
	turno := nuevoTurno(t, b, usuario, 1, 0, ahora)
	prod, rubro = productoNormalDePrueba(t, b)
	venta = nuevaVenta(t, b, 1, turno, usuario, 1, "EnCurso")
	return venta, prod, rubro
}

// RF-84: OFERTA_AVISO, uno por oferta y venta, de solo agregado; aceptado solo sube.
func TestMigracionOfertas_Aviso(t *testing.T) {
	b := abrir(t)
	venta, _, _ := ventaConOferta(t, b)
	of := ofertaValida(t, b, "CRUZADA")
	var usuario int64
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM usuario LIMIT 1").Scan(&usuario); err != nil {
		t.Fatal(err)
	}
	const alta = `INSERT INTO oferta_aviso (oferta_id, venta_id, mostrado_en, aceptado, usuario_id, created_at) VALUES (?, ?, ?, ?, ?, ?)`
	id := debeAndar(t, b, alta, of, venta, ahora, 0, usuario, ahora)
	if err := exec(t, b, alta, of, venta, ahora, 0, usuario, ahora); err == nil {
		t.Error("aceptó un segundo aviso de la misma oferta en la misma venta")
	}
	if err := exec(t, b, alta, of, 9999, ahora, 0, usuario, ahora); err == nil {
		t.Error("aceptó una venta inexistente")
	}
	if err := exec(t, b, alta, 9999, venta, ahora, 0, usuario, ahora); err == nil {
		t.Error("aceptó una oferta inexistente")
	}
	if err := exec(t, b, alta, of, venta+1, ahora, 2, usuario, ahora); err == nil {
		t.Error("aceptó aceptado = 2")
	}
	debeAndar(t, b, "UPDATE oferta_aviso SET aceptado = 1 WHERE id = ?", id)
	if err := exec(t, b, "UPDATE oferta_aviso SET aceptado = 0 WHERE id = ?", id); err == nil {
		t.Error("aceptado volvió de 1 a 0")
	}
	if err := exec(t, b, "UPDATE oferta_aviso SET mostrado_en = ? WHERE id = ?", luego, id); err == nil {
		t.Error("se cambió mostrado_en (registro de solo agregado)")
	}
	if err := exec(t, b, "DELETE FROM oferta_aviso WHERE id = ?", id); err == nil {
		t.Error("se borró un aviso")
	}
}

// Hueco 14: item_venta.oferta_id sin REFERENCES (0006), pero un trigger rechaza ids que no existen.
func TestMigracionOfertas_ItemVentaOfertaID(t *testing.T) {
	b := abrir(t)
	venta, prod, rubro := ventaConOferta(t, b)
	of := ofertaValida(t, b, "CANTIDAD")
	const alta = `INSERT INTO item_venta (venta_id, producto_id, rubro_id, oferta_id, tipo, descripcion,
		cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos,
		costo_estimado, devuelto_milesimas, created_at)
		VALUES (?, ?, ?, ?, 'PRODUCTO', 'Yogur', 2000, 1, 200000, 400000, 100000, 0, 0, ?)`
	debeAndar(t, b, alta, venta, prod, rubro, of, ahora)
	debeAndar(t, b, alta, venta, prod, rubro, nil, ahora)
	err := exec(t, b, alta, venta, prod, rubro, of+100, ahora)
	if err == nil {
		t.Fatal("aceptó un oferta_id inexistente")
	}
	if n := contar(t, b, "SELECT count(*) FROM item_venta WHERE oferta_id = ?", of); n != 1 {
		t.Errorf("líneas con la oferta = %d; quiero 1", n)
	}
}
