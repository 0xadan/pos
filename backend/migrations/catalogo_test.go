// 7.2 (PRODUCTO, CODIGO_BARRA, HISTORIAL_PRECIO, RUBRO, CATEGORIA, PROVEEDOR),
// RF-59 (genéricos iniciales), RN-17 (márgenes y costo estimado), RN-20
// (rangos reservados 01–09 y 100–399), RN-21 y RF-37 (HISTORIAL_PRECIO de solo
// agregado). Plan T-PC1-05 (a), "Migración 0002_catalogo.sql" y resoluciones
// 10, 12, 13 y 14.
package migrations_test

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// Hash de 0001_inicial.sql tal como quedó en T-PC1-03/04: una migración
// aplicada no se edita nunca (CLAUDE.md, Convenciones).
const sha0001 = "d65c859929e46661e258703815812345b7193b51c31a6f8be2985b291f6ffa8a"

// 7.2 RNF-14: 0002 no toca 0001.
func TestCatalogo_0001Intacta(t *testing.T) {
	b, err := os.ReadFile("0001_inicial.sql")
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(b)
	if got := hex.EncodeToString(h[:]); got != sha0001 {
		t.Errorf("0001_inicial.sql cambió (sha256 %s); las migraciones aplicadas no se editan", got)
	}
	if _, err := os.Stat("0002_catalogo.sql"); err != nil {
		t.Errorf("falta 0002_catalogo.sql: %v", err)
	}
}

// columnasDe devuelve las columnas de una tabla.
func columnasDe(t *testing.T, b *db.Base, tabla string) map[string]columna {
	t.Helper()
	filas, err := b.Escritor().QueryContext(t.Context(),
		`SELECT name, type, "notnull", pk FROM pragma_table_info(?)`, tabla)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	hay := map[string]columna{}
	for filas.Next() {
		var c columna
		if err := filas.Scan(&c.nombre, &c.tipo, &c.notNull, &c.pk); err != nil {
			t.Fatal(err)
		}
		hay[c.nombre] = c
	}
	return hay
}

// 7.2 y plan: columnas de las seis tablas (foto_path llegó con 0038, nota_vencimiento con T-PC6-05,
// controla_stock y stock_milesimas con 0054_stock_opcional, T-PC6-04).
func TestCatalogo_Columnas(t *testing.T) {
	b := abrir(t)
	fechas := []columna{
		{"created_at", "TEXT", 1, 0},
		{"updated_at", "TEXT", 1, 0},
		{"deleted_at", "TEXT", 0, 0},
	}
	tablas := map[string]struct {
		cols   []columna
		exacta bool
	}{
		"rubro": {append([]columna{
			{"id", "INTEGER", -1, 1},
			{"nombre", "TEXT", 1, 0},
			{"color", "TEXT", 0, 0}, // migración 0069_rubro_caja_stock_minimo (RF-54)
			{"boton_en_caja", "INTEGER", 1, 0},
		}, fechas...), true},
		"categoria": {append([]columna{
			{"id", "INTEGER", -1, 1},
			{"rubro_id", "INTEGER", 1, 0},
			{"nombre", "TEXT", 1, 0},
			{"margen_objetivo_pb", "INTEGER", 1, 0},
			{"controla_stock", "INTEGER", 1, 0}, // migración 0054_stock_opcional (RF-19)
		}, fechas...), true},
		"proveedor": {append([]columna{
			{"id", "INTEGER", -1, 1},
			{"nombre", "TEXT", 1, 0},
			{"cuit", "TEXT", 0, 0},
			{"telefono", "TEXT", 0, 0},
			{"contacto", "TEXT", 0, 0},
			{"dias_visita", "TEXT", 0, 0},
			{"costo_sin_impuestos", "INTEGER", 1, 0}, // migración 0058_proveedor_impuestos (RF-92)
			{"iva_pb", "INTEGER", 1, 0},
			{"otros_impuestos_pb", "INTEGER", 1, 0},
			{"pedido_minimo_centavos", "INTEGER", 0, 0}, // migración 0062_compra_pago_pedido_minimo (RF-66)
			{"rubro", "TEXT", 0, 0},                     // migración 0094_proveedor_rubro (RF-66)
			{"notas", "TEXT", 0, 0},
			{"activo", "INTEGER", 1, 0},
		}, fechas...), true},
		"producto": {append([]columna{
			{"id", "INTEGER", -1, 1},
			{"referencia", "TEXT", 0, 0},
			{"nombre", "TEXT", 1, 0},
			{"marca", "TEXT", 0, 0},
			{"categoria_id", "INTEGER", 1, 0},
			{"proveedor_id", "INTEGER", 0, 0},
			{"tipo", "TEXT", 1, 0},
			{"codigo_generico", "TEXT", 0, 0},
			{"plu", "INTEGER", 0, 0},
			{"costo_centavos", "INTEGER", 1, 0},
			{"costo_real", "INTEGER", 1, 0},
			{"precio_venta_centavos", "INTEGER", 0, 0},
			{"precio_kg_centavos", "INTEGER", 0, 0},
			{"margen_estimado_pb", "INTEGER", 0, 0},
			{"precio_actualizado_en", "TEXT", 1, 0},
			{"activo", "INTEGER", 1, 0},
			{"foto_path", "TEXT", 0, 0},              // migración 0038 (RF-56)
			{"nota_vencimiento", "TEXT", 0, 0},       // migración provisoria 0050 (RF-36), sin uso desde 0127
			{"controla_stock", "INTEGER", 1, 0},      // migración 0054_stock_opcional (RF-19)
			{"stock_milesimas", "INTEGER", 1, 0},     // migración 0054_stock_opcional (RF-19)
			{"contenido_milesimas", "INTEGER", 0, 0}, // migración 0055_carteles_contenido_neto (RF-16)
			{"unidad_contenido", "TEXT", 0, 0},       // migración 0055_carteles_contenido_neto (RF-16)
			{"grupo_precio_id", "INTEGER", 0, 0},     // migración 0061_grupo_precio (RF-93)
			{"costo_neto_centavos", "INTEGER", 0, 0}, // migración 0063_impuestos_compra (RF-92)
			{"costo_impuestos_ids", "TEXT", 0, 0},
			{"costo_iva_pb", "INTEGER", 0, 0}, // migración 0086_costo_porcentajes (RF-92)
			{"costo_otros_pb", "INTEGER", 0, 0},
			{"stock_excluido", "INTEGER", 1, 0},         // migración 0087_stock_excluido (RF-19)
			{"stock_minimo_milesimas", "INTEGER", 0, 0}, // migración 0069_rubro_caja_stock_minimo (RF-18, RF-19)
			{"vence_el", "TEXT", 0, 0},                  // migración 0127_producto_vence_el (RF-36, propuesta 0143)
		}, fechas...), true},
		// Borrado real (parte b): no se exige el juego exacto de columnas.
		"codigo_barra": {[]columna{
			{"codigo", "TEXT", -1, 1},
			{"producto_id", "INTEGER", 1, 0},
			{"unidades_por_pack", "INTEGER", 1, 0},
			{"precio_pack_centavos", "INTEGER", 0, 0},
		}, false},
		"historial_precio": {[]columna{
			{"id", "INTEGER", -1, 1},
			{"producto_id", "INTEGER", 1, 0},
			{"usuario_id", "INTEGER", 1, 0},
			{"campo", "TEXT", 1, 0},
			{"valor_anterior_centavos", "INTEGER", 0, 0},
			{"valor_nuevo_centavos", "INTEGER", 0, 0},
			{"origen", "TEXT", 1, 0},
			{"fecha_hora", "TEXT", 1, 0},
			{"created_at", "TEXT", 1, 0},
			{"compra_id", "INTEGER", 0, 0},
		}, true},
	}
	for tabla, q := range tablas {
		t.Run(tabla, func(t *testing.T) {
			hay := columnasDe(t, b, tabla)
			if len(hay) == 0 {
				t.Fatalf("no existe la tabla %s", tabla)
			}
			if q.exacta && len(hay) != len(q.cols) {
				var nombres []string
				for n := range hay {
					nombres = append(nombres, n)
				}
				slices.Sort(nombres)
				t.Errorf("%s tiene %d columnas %v; quiero %d", tabla, len(hay), nombres, len(q.cols))
			}
			for _, c := range q.cols {
				h, ok := hay[c.nombre]
				if !ok {
					t.Errorf("falta %s.%s", tabla, c.nombre)
					continue
				}
				if !strings.EqualFold(h.tipo, c.tipo) {
					t.Errorf("%s.%s es %s; quiero %s", tabla, c.nombre, h.tipo, c.tipo)
				}
				if c.notNull >= 0 && h.notNull != c.notNull {
					t.Errorf("%s.%s notnull = %d; quiero %d", tabla, c.nombre, h.notNull, c.notNull)
				}
				if h.pk != c.pk {
					t.Errorf("%s.%s pk = %d; quiero %d", tabla, c.nombre, h.pk, c.pk)
				}
			}
		})
	}
	if n := contar(t, b, "SELECT count(*) FROM pragma_foreign_key_check"); n != 0 {
		t.Errorf("foreign_key_check: %d filas con claves rotas después de migrar", n)
	}
}

// 7.2 RNF-15: todas las fechas del catálogo con el CHECK de formato de 0001.
func TestCatalogo_FormatoDeFecha(t *testing.T) {
	b := abrir(t)
	columnas := map[string][]string{
		"rubro":            {"created_at", "updated_at", "deleted_at"},
		"categoria":        {"created_at", "updated_at", "deleted_at"},
		"proveedor":        {"created_at", "updated_at", "deleted_at"},
		"producto":         {"precio_actualizado_en", "created_at", "updated_at", "deleted_at"},
		"historial_precio": {"fecha_hora", "created_at"},
	}
	for tabla, cols := range columnas {
		var esquema string
		if err := b.Escritor().QueryRowContext(t.Context(),
			"SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = ?", tabla).Scan(&esquema); err != nil {
			t.Errorf("tabla %s: %v", tabla, err)
			continue
		}
		for _, c := range cols {
			if !strings.Contains(esquema, c+" GLOB '"+patronFecha+"'") {
				t.Errorf("%s.%s sin CHECK de formato de fecha", tabla, c)
			}
		}
	}
}

// Decisiones del Dueño (ESTADO.md): rubros Almacén, Fiambrería, Panadería y
// Verdulería; una categoría homónima en cada uno y "General" en Almacén;
// margen objetivo 3000 pb provisorio.
func TestCatalogo_RubrosYCategoriasIniciales(t *testing.T) {
	b := abrir(t)
	filas, err := b.Escritor().QueryContext(t.Context(),
		"SELECT nombre, created_at, updated_at FROM rubro WHERE deleted_at IS NULL ORDER BY nombre")
	if err != nil {
		t.Fatal(err)
	}
	var rubros []string
	for filas.Next() {
		var n, c, u string
		if err := filas.Scan(&n, &c, &u); err != nil {
			t.Fatal(err)
		}
		rubros = append(rubros, n)
		for _, f := range []string{c, u} {
			if _, err := db.LeerFecha(f); err != nil {
				t.Errorf("rubro %s: %v", n, err)
			}
		}
	}
	filas.Close()
	if quiero := []string{"Almacén", "Fiambrería", "Panadería", "Verdulería"}; !slices.Equal(rubros, quiero) {
		t.Errorf("rubros = %v; quiero %v", rubros, quiero)
	}
	if n := contar(t, b, "SELECT count(*) FROM rubro"); n != 4 {
		t.Errorf("rubro tiene %d filas; quiero 4", n)
	}

	filas, err = b.Escritor().QueryContext(t.Context(), `SELECT r.nombre || '/' || c.nombre, c.margen_objetivo_pb
		FROM categoria c JOIN rubro r ON r.id = c.rubro_id WHERE c.deleted_at IS NULL ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var cats []string
	for filas.Next() {
		var n string
		var m int64
		if err := filas.Scan(&n, &m); err != nil {
			t.Fatal(err)
		}
		cats = append(cats, n)
		if m != 3000 {
			t.Errorf("categoría %s con margen %d pb; quiero 3000 (provisorio)", n, m)
		}
	}
	quiero := []string{"Almacén/Almacén", "Almacén/General", "Fiambrería/Fiambrería", "Panadería/Panadería", "Verdulería/Verdulería"}
	if !slices.Equal(cats, quiero) {
		t.Errorf("categorías = %v; quiero %v", cats, quiero)
	}
	if n := contar(t, b, "SELECT count(*) FROM categoria"); n != 5 {
		t.Errorf("categoria tiene %d filas; quiero 5", n)
	}
}

// RF-59 RN-17 HU-01 (precondición "genérico 02 Pan"): genéricos 01–06 de
// PRECIO_LIBRE con 3000 pb, costo estimado 0, activos; 07–09 no se crean
// (criterio 25). Rubros: 01 Fiambrería; 02, 03 Panadería; 04 Verdulería;
// 05, 06 Almacén en la categoría «Almacén» (resolución 10).
func TestCatalogo_GenericosIniciales(t *testing.T) {
	b := abrir(t)
	quiero := map[string][2]string{ // código → {nombre, rubro/categoría}
		"01": {"Fiambres", "Fiambrería/Fiambrería"},
		"02": {"Pan", "Panadería/Panadería"},
		"03": {"Facturas", "Panadería/Panadería"},
		"04": {"Verdulería", "Verdulería/Verdulería"},
		"05": {"Huevos", "Almacén/Almacén"},
		"06": {"Oferta", "Almacén/Almacén"},
	}
	filas, err := b.Escritor().QueryContext(t.Context(), `SELECT p.codigo_generico, p.nombre, r.nombre || '/' || c.nombre,
			p.tipo, p.margen_estimado_pb, p.costo_centavos, p.costo_real, p.activo,
			p.precio_venta_centavos IS NULL, p.precio_kg_centavos IS NULL, p.plu IS NULL, p.referencia IS NULL,
			p.deleted_at IS NULL, p.precio_actualizado_en
		FROM producto p JOIN categoria c ON c.id = p.categoria_id JOIN rubro r ON r.id = c.rubro_id
		ORDER BY p.codigo_generico`)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	vistos := map[string]bool{}
	for filas.Next() {
		var (
			cod, nombre, cat, tipo, actualizado string
			margen, costo, costoReal, activo    int64
			sinPrecio, sinKg, sinPLU, sinRef    bool
			sinBaja                             bool
		)
		if err := filas.Scan(&cod, &nombre, &cat, &tipo, &margen, &costo, &costoReal, &activo,
			&sinPrecio, &sinKg, &sinPLU, &sinRef, &sinBaja, &actualizado); err != nil {
			t.Fatal(err)
		}
		vistos[cod] = true
		q, ok := quiero[cod]
		if !ok {
			t.Errorf("genérico %s (%s) no está en la tabla inicial", cod, nombre)
			continue
		}
		if nombre != q[0] || cat != q[1] {
			t.Errorf("genérico %s = %s en %s; quiero %s en %s", cod, nombre, cat, q[0], q[1])
		}
		if tipo != "PRECIO_LIBRE" || margen != 3000 || costo != 0 || costoReal != 0 || activo != 1 || !sinBaja {
			t.Errorf("genérico %s: tipo=%s margen=%d costo=%d costo_real=%d activo=%d sin_baja=%v; quiero PRECIO_LIBRE, 3000, 0, 0, 1, true",
				cod, tipo, margen, costo, costoReal, activo, sinBaja)
		}
		if !sinPrecio || !sinKg || !sinPLU || !sinRef {
			t.Errorf("genérico %s con precio, precio/kg, PLU o referencia", cod)
		}
		if _, err := db.LeerFecha(actualizado); err != nil {
			t.Errorf("genérico %s: %v", cod, err)
		}
	}
	for cod := range quiero {
		if !vistos[cod] {
			t.Errorf("falta el genérico %s", cod)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM producto"); n != 6 {
		t.Errorf("producto tiene %d filas; quiero solo los 6 genéricos", n)
	}
	for _, tabla := range []string{"proveedor", "codigo_barra", "historial_precio"} {
		if n := contar(t, b, "SELECT count(*) FROM "+tabla); n != 0 {
			t.Errorf("%s tiene %d filas; quiero 0", tabla, n)
		}
	}
}

// idCategoria busca una categoría activa por rubro y nombre.
func idCategoria(t *testing.T, b *db.Base, rubro, nombre string) int64 {
	t.Helper()
	var id int64
	err := b.Escritor().QueryRowContext(t.Context(), `SELECT c.id FROM categoria c JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = ? AND c.nombre = ? AND c.deleted_at IS NULL`, rubro, nombre).Scan(&id)
	if err != nil {
		t.Fatalf("categoría %s/%s: %v", rubro, nombre, err)
	}
	return id
}

// columnasProducto fija el orden del INSERT de prueba.
var columnasProducto = []string{
	"referencia", "nombre", "marca", "categoria_id", "tipo", "codigo_generico", "plu",
	"costo_centavos", "costo_real", "precio_venta_centavos", "precio_kg_centavos",
	"margen_estimado_pb", "precio_actualizado_en", "activo", "created_at", "updated_at", "deleted_at",
}

// omitir marca una columna que no va en el INSERT (para probar DEFAULT).
type omitir struct{}

// insertarProducto inserta un NORMAL válido con los cambios de cambios.
func insertarProducto(t *testing.T, b *db.Base, cambios map[string]any) (int64, error) {
	t.Helper()
	v := map[string]any{
		"referencia": nil, "nombre": "Yerba Playadito 1 kg", "marca": "Playadito",
		"categoria_id": idCategoria(t, b, "Almacén", "General"), "tipo": "NORMAL",
		"codigo_generico": nil, "plu": nil, "costo_centavos": 0, "costo_real": 0,
		"precio_venta_centavos": 450000, "precio_kg_centavos": nil, "margen_estimado_pb": nil,
		"precio_actualizado_en": ahora, "activo": 1, "created_at": ahora, "updated_at": ahora, "deleted_at": nil,
	}
	for k, x := range cambios {
		if _, ok := v[k]; !ok {
			t.Fatalf("columna de prueba desconocida %q", k)
		}
		v[k] = x
	}
	var cols, marcas []string
	var args []any
	for _, c := range columnasProducto {
		if _, ok := v[c].(omitir); ok {
			continue
		}
		cols = append(cols, c)
		marcas = append(marcas, "?")
		args = append(args, v[c])
	}
	r, err := b.Escritor().ExecContext(t.Context(), fmt.Sprintf("INSERT INTO producto (%s) VALUES (%s)",
		strings.Join(cols, ", "), strings.Join(marcas, ", ")), args...)
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// pesable y libre son los cambios base para un PESABLE y un PRECIO_LIBRE válidos.
func pesable(extra map[string]any) map[string]any {
	m := map[string]any{"nombre": "Jamón cocido", "tipo": "PESABLE", "plu": 101,
		"precio_venta_centavos": nil, "precio_kg_centavos": 1_200_000}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func libre(extra map[string]any) map[string]any {
	m := map[string]any{"nombre": "Genérico de prueba", "tipo": "PRECIO_LIBRE", "codigo_generico": "07",
		"precio_venta_centavos": nil, "margen_estimado_pb": 3000}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

// 7.2 RN-20 criterios 4, 5, 6, 13 y 15, resoluciones 12 y 13: CHECKs de producto.
func TestCatalogo_ProductoChecks(t *testing.T) {
	veinte := "12345678901234567890"
	aceptados := []struct {
		nombre  string
		cambios map[string]any
	}{
		{"NORMAL mínimo", nil},
		{"NORMAL a $0", map[string]any{"precio_venta_centavos": 0}},
		{"costo por defecto 0", map[string]any{"costo_centavos": omitir{}}},
		{"referencia 1 dígito", map[string]any{"referencia": "1"}},
		{"referencia 10", map[string]any{"referencia": "10"}},
		{"referencia 00", map[string]any{"referencia": "00"}},
		{"referencia 099", map[string]any{"referencia": "099"}},
		{"referencia 400", map[string]any{"referencia": "400"}},
		{"referencia 0100", map[string]any{"referencia": "0100"}},
		{"referencia 20 dígitos", map[string]any{"referencia": veinte}},
		{"costo real", map[string]any{"costo_centavos": 300000, "costo_real": 1}},
		{"margen 0", map[string]any{"margen_estimado_pb": 0}},
		{"margen tope 1.000.000", map[string]any{"margen_estimado_pb": 1_000_000}},
		{"PESABLE PLU 100", pesable(map[string]any{"plu": 100})},
		{"PESABLE PLU 399", pesable(map[string]any{"plu": 399})},
		{"PRECIO_LIBRE 07", libre(nil)},
		{"PRECIO_LIBRE 09", libre(map[string]any{"codigo_generico": "09"})},
		{"dado de baja", map[string]any{"activo": 0, "deleted_at": ahora}},
	}
	for _, c := range aceptados {
		t.Run("acepta "+c.nombre, func(t *testing.T) {
			b := abrir(t)
			if _, err := insertarProducto(t, b, c.cambios); err != nil {
				t.Errorf("se rechazó un producto válido: %v", err)
			}
		})
	}

	rechazados := []struct {
		nombre  string
		cambios map[string]any
	}{
		{"referencia 01 (genérico)", map[string]any{"referencia": "01"}},
		{"referencia 05 (genérico)", map[string]any{"referencia": "05"}},
		{"referencia 09 (genérico)", map[string]any{"referencia": "09"}},
		{"referencia 100 (PLU)", map[string]any{"referencia": "100"}},
		{"referencia 250 (PLU)", map[string]any{"referencia": "250"}},
		{"referencia 399 (PLU)", map[string]any{"referencia": "399"}},
		{"referencia vacía", map[string]any{"referencia": ""}},
		{"referencia 21 dígitos", map[string]any{"referencia": veinte + "1"}},
		{"referencia con letra", map[string]any{"referencia": "12a"}},
		{"referencia con espacio", map[string]any{"referencia": " 123"}},
		{"referencia negativa", map[string]any{"referencia": "-5"}},
		{"referencia dígitos de ancho completo", map[string]any{"referencia": "１２"}},
		{"tipo desconocido", map[string]any{"tipo": "OTRO"}},
		{"tipo en minúsculas", map[string]any{"tipo": "normal"}},
		{"NORMAL sin precio", map[string]any{"precio_venta_centavos": nil}},
		{"NORMAL con genérico", map[string]any{"codigo_generico": "07"}},
		{"NORMAL con PLU", map[string]any{"plu": 150}},
		{"NORMAL con precio/kg", map[string]any{"precio_kg_centavos": 100}},
		{"PRECIO_LIBRE sin genérico", libre(map[string]any{"codigo_generico": nil})},
		{"PRECIO_LIBRE con precio", libre(map[string]any{"precio_venta_centavos": 1000})},
		{"PRECIO_LIBRE con precio/kg", libre(map[string]any{"precio_kg_centavos": 1000})},
		{"PRECIO_LIBRE con PLU", libre(map[string]any{"plu": 150})},
		{"PRECIO_LIBRE sin margen (criterio 16)", libre(map[string]any{"margen_estimado_pb": nil})},
		{"genérico 00", libre(map[string]any{"codigo_generico": "00"})},
		{"genérico 10", libre(map[string]any{"codigo_generico": "10"})},
		{"genérico de un dígito", libre(map[string]any{"codigo_generico": "7"})},
		{"genérico con letra", libre(map[string]any{"codigo_generico": "0a"})},
		{"PESABLE sin PLU", pesable(map[string]any{"plu": nil})},
		{"PESABLE PLU 99", pesable(map[string]any{"plu": 99})},
		{"PESABLE PLU 400", pesable(map[string]any{"plu": 400})},
		{"PESABLE sin precio/kg", pesable(map[string]any{"precio_kg_centavos": nil})},
		{"PESABLE con precio por unidad", pesable(map[string]any{"precio_venta_centavos": 1000})},
		{"PESABLE con genérico", pesable(map[string]any{"codigo_generico": "07"})},
		{"costo negativo", map[string]any{"costo_centavos": -1}},
		{"costo NULL", map[string]any{"costo_centavos": nil}},
		{"precio negativo", map[string]any{"precio_venta_centavos": -1}},
		{"precio/kg negativo", pesable(map[string]any{"precio_kg_centavos": -1})},
		{"margen negativo", map[string]any{"margen_estimado_pb": -1}},
		{"margen 1.000.001", map[string]any{"margen_estimado_pb": 1_000_001}},
		{"precio texto (STRICT)", map[string]any{"precio_venta_centavos": "mil"}},
		{"costo_real 2", map[string]any{"costo_real": 2}},
		{"activo 2", map[string]any{"activo": 2}},
		{"activo 0 sin deleted_at (resolución 12)", map[string]any{"activo": 0}},
		{"activo 1 con deleted_at (resolución 12)", map[string]any{"deleted_at": ahora}},
		{"categoría inexistente", map[string]any{"categoria_id": 99999}},
		{"categoría NULL", map[string]any{"categoria_id": nil}},
		{"proveedor inexistente", map[string]any{"proveedor_id": 99999}},
		{"nombre NULL", map[string]any{"nombre": nil}},
		{"precio_actualizado_en fuera de formato", map[string]any{"precio_actualizado_en": "2026-11-30 12:00:00"}},
		{"created_at fuera de formato", map[string]any{"created_at": "2026-11-30T12:00:00Z"}},
	}
	b := abrir(t)
	antes := contar(t, b, "SELECT count(*) FROM producto")
	for _, c := range rechazados {
		t.Run("rechaza "+c.nombre, func(t *testing.T) {
			if _, ok := c.cambios["proveedor_id"]; ok {
				// proveedor_id no está en columnasProducto: va aparte.
				err := exec(t, b, `INSERT INTO producto (nombre, categoria_id, proveedor_id, tipo, precio_venta_centavos,
					precio_actualizado_en, activo, created_at, updated_at) VALUES ('X', ?, 99999, 'NORMAL', 1, ?, 1, ?, ?)`,
					idCategoria(t, b, "Almacén", "General"), ahora, ahora, ahora)
				if err == nil {
					t.Error("se aceptó un proveedor inexistente")
				}
				return
			}
			if _, err := insertarProducto(t, b, c.cambios); err == nil {
				t.Errorf("se aceptó: %v", c.cambios)
			}
		})
	}
	if n := contar(t, b, "SELECT count(*) FROM producto"); n != antes {
		t.Errorf("quedaron %d productos nuevos de inserciones inválidas", n-antes)
	}
}

// 7.2 y plan: margen objetivo de categoría ≥ 0 y ≤ 1.000.000 (resolución 13);
// nombres de rubro y categoría NOT NULL; FK al rubro.
func TestCatalogo_RubroCategoriaChecks(t *testing.T) {
	b := abrir(t)
	var almacen int64
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM rubro WHERE nombre = 'Almacén'").Scan(&almacen); err != nil {
		t.Fatal(err)
	}
	debeAndar(t, b, `INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at) VALUES (?, 'Tope', 1000000, ?, ?)`, almacen, ahora, ahora)
	debeAndar(t, b, `INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at) VALUES (?, 'Cero', 0, ?, ?)`, almacen, ahora, ahora)

	malas := []struct {
		nombre string
		sql    string
		args   []any
	}{
		{"categoría margen negativo", `INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at) VALUES (?, 'X', -1, ?, ?)`, []any{almacen, ahora, ahora}},
		{"categoría margen 1.000.001", `INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at) VALUES (?, 'X', 1000001, ?, ?)`, []any{almacen, ahora, ahora}},
		{"categoría rubro inexistente", `INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at) VALUES (99999, 'X', 0, ?, ?)`, []any{ahora, ahora}},
		{"categoría sin nombre", `INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at) VALUES (?, NULL, 0, ?, ?)`, []any{almacen, ahora, ahora}},
		{"categoría fecha mala", `INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at) VALUES (?, 'X', 0, 'ayer', ?)`, []any{almacen, ahora}},
		{"rubro sin nombre", `INSERT INTO rubro (nombre, created_at, updated_at) VALUES (NULL, ?, ?)`, []any{ahora, ahora}},
		{"rubro fecha mala", `INSERT INTO rubro (nombre, created_at, updated_at) VALUES ('X', ?, '2026-11-30')`, []any{ahora}},
	}
	for _, m := range malas {
		t.Run(m.nombre, func(t *testing.T) {
			if err := exec(t, b, m.sql, m.args...); err == nil {
				t.Errorf("se aceptó: %s", m.sql)
			}
		})
	}
}

// 7.2: referencia, código genérico y PLU únicos entre productos activos; un
// producto dado de baja no choca (criterio 11, resolución 4).
func TestCatalogo_UnicosEntreActivos(t *testing.T) {
	casos := []struct {
		nombre string
		base   map[string]any
		otro   map[string]any
	}{
		{"referencia", map[string]any{"referencia": "7790387000013"}, map[string]any{"referencia": "7790387000013", "nombre": "Otra yerba"}},
		{"PLU", pesable(nil), pesable(map[string]any{"nombre": "Jamón crudo"})},
		{"código genérico", libre(nil), libre(map[string]any{"nombre": "Otro genérico"})},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			b := abrir(t)
			id, err := insertarProducto(t, b, c.base)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := insertarProducto(t, b, c.otro); err == nil {
				t.Fatalf("se aceptaron dos productos activos con el mismo %s", c.nombre)
			}
			debeAndar(t, b, "UPDATE producto SET activo = 0, deleted_at = ? WHERE id = ?", luego, id)
			if _, err := insertarProducto(t, b, c.otro); err != nil {
				t.Errorf("con el primero dado de baja se rechazó el mismo %s: %v", c.nombre, err)
			}
			if err := exec(t, b, "UPDATE producto SET activo = 1, deleted_at = NULL WHERE id = ?", id); err == nil {
				t.Errorf("se reactivó un producto con el %s de otro activo", c.nombre)
			}
		})
	}

	t.Run("genérico inicial 02 dado de baja libera el código", func(t *testing.T) {
		b := abrir(t)
		if _, err := insertarProducto(t, b, libre(map[string]any{"codigo_generico": "02"})); err == nil {
			t.Fatal("se aceptó un segundo genérico 02 activo")
		}
		debeAndar(t, b, "UPDATE producto SET activo = 0, deleted_at = ? WHERE codigo_generico = '02'", luego)
		if _, err := insertarProducto(t, b, libre(map[string]any{"codigo_generico": "02", "nombre": "Pan casero"})); err != nil {
			t.Errorf("con el 02 inicial dado de baja se rechazó otro 02: %v", err)
		}
	})

	if n := contar(t, abrir(t), "SELECT count(*) FROM pragma_index_list('producto') WHERE \"unique\" = 1 AND partial = 1"); n < 3 {
		t.Errorf("producto tiene %d índices únicos parciales; quiero al menos 3 (referencia, genérico, PLU)", n)
	}
}

// 7.2 criterio 20: nombre de rubro único entre los no borrados, sin
// distinguir mayúsculas ASCII (NOCASE); categoría única dentro de su rubro.
func TestCatalogo_NombresUnicos(t *testing.T) {
	b := abrir(t)
	if err := exec(t, b, "INSERT INTO rubro (nombre, created_at, updated_at) VALUES ('almacén', ?, ?)", ahora, ahora); err == nil {
		t.Error("se aceptó el rubro 'almacén' con 'Almacén' activo")
	}
	id := debeAndar(t, b, "INSERT INTO rubro (nombre, created_at, updated_at) VALUES ('Bebidas', ?, ?)", ahora, ahora)
	if err := exec(t, b, "INSERT INTO rubro (nombre, created_at, updated_at) VALUES ('BEBIDAS', ?, ?)", ahora, ahora); err == nil {
		t.Error("se aceptó 'BEBIDAS' con 'Bebidas' activo")
	}
	debeAndar(t, b, "UPDATE rubro SET deleted_at = ? WHERE id = ?", luego, id)
	debeAndar(t, b, "INSERT INTO rubro (nombre, created_at, updated_at) VALUES ('Bebidas', ?, ?)", ahora, ahora)

	almacen := idCategoria(t, b, "Almacén", "General")
	var rubroAlmacen, rubroFiambreria int64
	_ = b.Escritor().QueryRowContext(t.Context(), "SELECT rubro_id FROM categoria WHERE id = ?", almacen).Scan(&rubroAlmacen)
	_ = b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM rubro WHERE nombre = 'Fiambrería'").Scan(&rubroFiambreria)
	if err := exec(t, b, "INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at) VALUES (?, 'general', 0, ?, ?)", rubroAlmacen, ahora, ahora); err == nil {
		t.Error("se aceptó la categoría 'general' en Almacén con 'General' activa")
	}
	debeAndar(t, b, "INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at) VALUES (?, 'General', 0, ?, ?)", rubroFiambreria, ahora, ahora)
}

// RN-21 RF-37 7.2: HISTORIAL_PRECIO es de solo agregado (sin UPDATE, DELETE
// ni reemplazo); campo y origen del enum de 7.2; anterior ≠ nuevo; NULL = no aplicaba.
func TestCatalogo_HistorialSoloAgregado(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	prod, err := insertarProducto(t, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	ins := `INSERT INTO historial_precio (producto_id, usuario_id, campo, valor_anterior_centavos, valor_nuevo_centavos, origen, fecha_hora, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	id := debeAndar(t, b, ins, prod, usuario, "PRECIO", 450000, 480000, "MANUAL", ahora, ahora)
	for _, campo := range []string{"PRECIO_KG", "COSTO"} {
		debeAndar(t, b, ins, prod, usuario, campo, 1, 2, "MANUAL", ahora, ahora)
	}
	for _, origen := range []string{"AUMENTO_MASIVO", "COMPRA", "IMPORTACION", "BOLETA_IA"} {
		debeAndar(t, b, ins, prod, usuario, "PRECIO", 1, 2, origen, ahora, ahora)
	}
	debeAndar(t, b, ins, prod, usuario, "PRECIO", 450000, nil, "MANUAL", ahora, ahora) // cambio de tipo
	debeAndar(t, b, ins, prod, usuario, "PRECIO_KG", nil, 900000, "MANUAL", ahora, ahora)

	malas := []struct {
		nombre string
		args   []any
	}{
		{"campo desconocido", []any{prod, usuario, "PRECIO_PACK", 1, 2, "MANUAL", ahora, ahora}},
		{"origen desconocido", []any{prod, usuario, "PRECIO", 1, 2, "OTRO", ahora, ahora}},
		{"anterior igual a nuevo", []any{prod, usuario, "PRECIO", 5, 5, "MANUAL", ahora, ahora}},
		{"ambos NULL", []any{prod, usuario, "PRECIO", nil, nil, "MANUAL", ahora, ahora}},
		{"producto inexistente", []any{99999, usuario, "PRECIO", 1, 2, "MANUAL", ahora, ahora}},
		{"usuario inexistente", []any{prod, 99999, "PRECIO", 1, 2, "MANUAL", ahora, ahora}},
		{"fecha mala", []any{prod, usuario, "PRECIO", 1, 2, "MANUAL", "hoy", ahora}},
	}
	for _, m := range malas {
		t.Run(m.nombre, func(t *testing.T) {
			if err := exec(t, b, ins, m.args...); err == nil {
				t.Errorf("se aceptó un historial con %s", m.nombre)
			}
		})
	}

	bloqueadas := []struct {
		nombre, sql string
		args        []any
	}{
		{"UPDATE", "UPDATE historial_precio SET valor_nuevo_centavos = 1 WHERE id = ?", []any{id}},
		{"DELETE", "DELETE FROM historial_precio WHERE id = ?", []any{id}},
		{"INSERT OR REPLACE", `INSERT OR REPLACE INTO historial_precio (id, producto_id, usuario_id, campo, valor_anterior_centavos, valor_nuevo_centavos, origen, fecha_hora, created_at)
			VALUES (?, ?, ?, 'PRECIO', 1, 2, 'MANUAL', ?, ?)`, []any{id, prod, usuario, ahora, ahora}},
		{"REPLACE", `REPLACE INTO historial_precio (id, producto_id, usuario_id, campo, valor_anterior_centavos, valor_nuevo_centavos, origen, fecha_hora, created_at)
			VALUES (?, ?, ?, 'PRECIO', 1, 2, 'MANUAL', ?, ?)`, []any{id, prod, usuario, ahora, ahora}},
		{"UPSERT", `INSERT INTO historial_precio (id, producto_id, usuario_id, campo, valor_anterior_centavos, valor_nuevo_centavos, origen, fecha_hora, created_at)
			VALUES (?, ?, ?, 'PRECIO', 1, 2, 'MANUAL', ?, ?) ON CONFLICT(id) DO UPDATE SET valor_nuevo_centavos = 7`, []any{id, prod, usuario, ahora, ahora}},
	}
	for _, c := range bloqueadas {
		t.Run(c.nombre, func(t *testing.T) {
			err := exec(t, b, c.sql, c.args...)
			if err == nil {
				t.Fatalf("se permitió %s en historial_precio", c.nombre)
			}
			if !strings.Contains(err.Error(), "solo agregado") {
				t.Errorf("error %q; quiero que diga \"solo agregado\"", err)
			}
		})
	}
	if n := contar(t, b, "SELECT count(*) FROM historial_precio WHERE id = ? AND valor_anterior_centavos = 450000 AND valor_nuevo_centavos = 480000", id); n != 1 {
		t.Error("la fila de historial cambió o desapareció")
	}
}

// 7.2 criterio 11: los maestros del catálogo tienen borrado lógico; un DELETE
// se rechaza en la base (triggers *_sin_delete).
func TestCatalogo_MaestrosSinDelete(t *testing.T) {
	b := abrir(t)
	prov := debeAndar(t, b, `INSERT INTO proveedor (nombre, activo, created_at, updated_at) VALUES ('Distribuidora Sur', 1, ?, ?)`, ahora, ahora)
	prod, err := insertarProducto(t, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	rubro := debeAndar(t, b, "INSERT INTO rubro (nombre, created_at, updated_at) VALUES ('Bebidas', ?, ?)", ahora, ahora)
	cat := debeAndar(t, b, "INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at) VALUES (?, 'Gaseosas', 0, ?, ?)", rubro, ahora, ahora)

	casos := []struct {
		tabla string
		id    int64
	}{{"producto", prod}, {"categoria", cat}, {"rubro", rubro}, {"proveedor", prov}}
	for _, c := range casos {
		t.Run(c.tabla, func(t *testing.T) {
			if err := exec(t, b, "DELETE FROM "+c.tabla+" WHERE id = ?", c.id); err == nil {
				t.Errorf("se permitió DELETE en %s", c.tabla)
			}
			if n := contar(t, b, "SELECT count(*) FROM "+c.tabla+" WHERE id = ?", c.id); n != 1 {
				t.Errorf("la fila de %s desapareció", c.tabla)
			}
			var trig int
			if err := b.Escritor().QueryRowContext(t.Context(),
				"SELECT count(*) FROM sqlite_schema WHERE type = 'trigger' AND name = ?", c.tabla+"_sin_delete").Scan(&trig); err != nil || trig != 1 {
				t.Errorf("falta el trigger %s_sin_delete", c.tabla)
			}
		})
	}
}

// Revisión (a) hallazgo 4, 7.2 criterio 11: un maestro del catálogo no se
// pisa con INSERT OR REPLACE / REPLACE ni se "inserta" en silencio con INSERT
// OR IGNORE sobre un id existente, ni en la conexión del programa ni en una
// sin recursive_triggers (como la consola sqlite3). HISTORIAL_PRECIO
// (RN-21, RF-37) tampoco, sin recursive_triggers.
func TestCatalogo_SinReemplazo(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	usuario := nuevoUsuario(t, b)
	rubro := debeAndar(t, b, "INSERT INTO rubro (nombre, created_at, updated_at) VALUES ('Bebidas', ?, ?)", ahora, ahora)
	cat := debeAndar(t, b, "INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at) VALUES (?, 'Gaseosas', 0, ?, ?)", rubro, ahora, ahora)
	prov := debeAndar(t, b, "INSERT INTO proveedor (nombre, activo, created_at, updated_at) VALUES ('Distribuidora Sur', 1, ?, ?)", ahora, ahora)
	prod, err := insertarProducto(t, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	hist := debeAndar(t, b, `INSERT INTO historial_precio (producto_id, usuario_id, campo, valor_anterior_centavos,
		valor_nuevo_centavos, origen, fecha_hora, created_at) VALUES (?, ?, 'PRECIO', 1, 2, 'MANUAL', ?, ?)`, prod, usuario, ahora, ahora)

	otra, err := sql.Open("sqlite", (&url.URL{Scheme: "file", OmitHost: true, Path: ruta}).String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = otra.Close() })
	var recursivos int
	if err := otra.QueryRowContext(t.Context(), "PRAGMA recursive_triggers").Scan(&recursivos); err != nil || recursivos != 0 {
		t.Fatalf("recursive_triggers = %d, %v; la conexión tiene que tenerlo apagado", recursivos, err)
	}

	type caso struct {
		tabla, columnas, valores string
		id                       int64
		args                     []any
		maestro                  bool
	}
	casos := []caso{
		{"rubro", "nombre, created_at, updated_at", "'Pisado', ?, ?", rubro, []any{ahora, ahora}, true},
		{"categoria", "rubro_id, nombre, margen_objetivo_pb, created_at, updated_at", "?, 'Pisado', 0, ?, ?", cat, []any{rubro, ahora, ahora}, true},
		{"proveedor", "nombre, activo, created_at, updated_at", "'Pisado', 1, ?, ?", prov, []any{ahora, ahora}, true},
		{"producto", "nombre, categoria_id, tipo, precio_venta_centavos, precio_actualizado_en, activo, created_at, updated_at",
			"'Pisado', ?, 'NORMAL', 1, ?, 1, ?, ?", prod, []any{cat, ahora, ahora, ahora}, true},
		{"historial_precio", "producto_id, usuario_id, campo, valor_anterior_centavos, valor_nuevo_centavos, origen, fecha_hora, created_at",
			"?, ?, 'PRECIO', 7, 8, 'MANUAL', ?, ?", hist, []any{prod, usuario, ahora, ahora}, false},
	}
	conexiones := []struct {
		nombre string
		c      *sql.DB
	}{{"programa", b.Escritor()}, {"sin recursive_triggers", otra}}
	for _, cn := range conexiones {
		for _, c := range casos {
			if !c.maestro && cn.c == b.Escritor() {
				continue // el historial con la conexión del programa ya lo cubre _HistorialSoloAgregado
			}
			for _, verbo := range []string{"INSERT OR REPLACE", "REPLACE", "INSERT OR IGNORE"} {
				t.Run(cn.nombre+"/"+c.tabla+"/"+verbo, func(t *testing.T) {
					q := fmt.Sprintf("%s INTO %s (id, %s) VALUES (?, %s)", verbo, c.tabla, c.columnas, c.valores)
					if _, err := cn.c.ExecContext(t.Context(), q, append([]any{c.id}, c.args...)...); err == nil {
						t.Errorf("se aceptó %s sobre %s %d", verbo, c.tabla, c.id)
					}
				})
			}
		}
	}
	for _, tabla := range []string{"rubro", "categoria", "proveedor", "producto"} {
		if n := contar(t, b, "SELECT count(*) FROM "+tabla+" WHERE nombre = 'Pisado'"); n != 0 {
			t.Errorf("%s quedó pisado", tabla)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM historial_precio WHERE id = ? AND valor_nuevo_centavos = 2", hist); n != 1 {
		t.Error("el historial quedó pisado")
	}
}

// Revisión (a) hallazgo 5, RF-37: el COSTO siempre aplica (NOT NULL en
// producto), así que su historial no admite NULL en ningún extremo.
func TestCatalogo_HistorialCostoSinNULL(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	prod, err := insertarProducto(t, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	ins := `INSERT INTO historial_precio (producto_id, usuario_id, campo, valor_anterior_centavos, valor_nuevo_centavos, origen, fecha_hora, created_at)
		VALUES (?, ?, 'COSTO', ?, ?, 'MANUAL', ?, ?)`
	debeAndar(t, b, ins, prod, usuario, 0, 800000, ahora, ahora)
	for _, m := range [][2]any{{nil, 800000}, {800000, nil}} {
		if err := exec(t, b, ins, prod, usuario, m[0], m[1], ahora, ahora); err == nil {
			t.Errorf("se aceptó COSTO %v→%v", m[0], m[1])
		}
	}
}

// Revisión (a) hallazgo 6, RF-66: textos del proveedor con tope (teléfono 40,
// contacto 100, días de visita 100, en caracteres).
func TestCatalogo_ProveedorTopesDeTexto(t *testing.T) {
	b := abrir(t)
	ins := "INSERT INTO proveedor (nombre, %s, activo, created_at, updated_at) VALUES (?, ?, 1, ?, ?)"
	topes := map[string]int{"telefono": 40, "contacto": 100, "dias_visita": 100}
	i := 0
	for col, tope := range topes {
		i++
		debeAndar(t, b, fmt.Sprintf(ins, col), fmt.Sprintf("Prov %d", i), strings.Repeat("ñ", tope), ahora, ahora)
		if err := exec(t, b, fmt.Sprintf(ins, col), fmt.Sprintf("Otro %d", i), strings.Repeat("a", tope+1), ahora, ahora); err == nil {
			t.Errorf("se aceptó %s de %d caracteres (tope %d)", col, tope+1, tope)
		}
	}
}

// 7.2 CODIGO_BARRA, RF-34, criterios 4 y 13, resolución 5: CHECKs del código
// (solo dígitos 1–20, fuera de 01–09 y 100–399), unidades ≥ 1 (1 por
// defecto), precio de pack ≥ 0 solo con más de una unidad, producto que
// exista y código único (PK). T-PC1-05 (b).
func TestCatalogo_CodigoBarraChecks(t *testing.T) {
	b := abrir(t)
	prod, err := insertarProducto(t, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	ins := `INSERT INTO codigo_barra (codigo, producto_id, unidades_por_pack, precio_pack_centavos, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`
	debeAndar(t, b, ins, "7790387000013", prod, 1, nil, ahora, ahora)
	debeAndar(t, b, ins, "17790387000010", prod, 6, 2_500_000, ahora, ahora)
	debeAndar(t, b, ins, "27790387000017", prod, 2, 0, ahora, ahora)
	debeAndar(t, b, ins, "12345678901234567890", prod, 1, nil, ahora, ahora)
	for _, cod := range []string{"1", "00", "10", "099", "400", "0100"} {
		debeAndar(t, b, ins, cod, prod, 1, nil, ahora, ahora)
	}
	debeAndar(t, b, `INSERT INTO codigo_barra (codigo, producto_id, created_at, updated_at) VALUES ('7790387000020', ?, ?, ?)`, prod, ahora, ahora)
	if n := contar(t, b, "SELECT unidades_por_pack FROM codigo_barra WHERE codigo = '7790387000020'"); n != 1 {
		t.Errorf("unidades_por_pack por defecto = %d; quiero 1", n)
	}

	rechazos := []struct {
		nombre   string
		codigo   any
		producto any
		unidades any
		precio   any
	}{
		{"repetido (PK)", "7790387000013", prod, 1, nil},
		{"genérico 01", "01", prod, 1, nil},
		{"genérico 09", "09", prod, 1, nil},
		{"PLU 100", "100", prod, 1, nil},
		{"PLU 399", "399", prod, 1, nil},
		{"vacío", "", prod, 1, nil},
		{"21 dígitos", "123456789012345678901", prod, 1, nil},
		{"con letras", "77903870000AB", prod, 1, nil},
		{"con espacio", " 7790387000037", prod, 1, nil},
		{"nulo", nil, prod, 1, nil},
		{"cero unidades", "7790387000051", prod, 0, nil},
		{"precio con una unidad", "7790387000068", prod, 1, 45000},
		{"precio negativo", "7790387000075", prod, 6, -1},
		{"producto inexistente", "7790387000082", 99999, 1, nil},
	}
	for _, c := range rechazos {
		t.Run(c.nombre, func(t *testing.T) {
			if err := exec(t, b, ins, c.codigo, c.producto, c.unidades, c.precio, ahora, ahora); err == nil {
				t.Errorf("se aceptó el código %v", c.codigo)
			}
		})
	}
	if err := exec(t, b, "UPDATE codigo_barra SET precio_pack_centavos = 100 WHERE codigo = '7790387000013'"); err == nil {
		t.Error("se aceptó precio de pack en un código de una unidad")
	}
}

// ADR 0007, RF-34: quitar un código es DELETE real (no es un maestro con
// baja lógica, no tiene trigger _sin_delete). T-PC1-05 (b).
func TestCatalogo_CodigoBarraDeleteReal(t *testing.T) {
	b := abrir(t)
	prod, err := insertarProducto(t, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	debeAndar(t, b, `INSERT INTO codigo_barra (codigo, producto_id, created_at, updated_at) VALUES ('7790387000013', ?, ?, ?)`, prod, ahora, ahora)
	if err := exec(t, b, "DELETE FROM codigo_barra WHERE codigo = '7790387000013'"); err != nil {
		t.Fatalf("DELETE de un código: %v; quiero que ande", err)
	}
	if n := contar(t, b, "SELECT count(*) FROM codigo_barra"); n != 0 {
		t.Errorf("codigo_barra = %d filas; quiero 0", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM sqlite_schema WHERE type = 'trigger' AND tbl_name = 'codigo_barra'"); n != 0 {
		t.Errorf("codigo_barra tiene %d triggers; quiero ninguno", n)
	}
	// El producto queda (baja lógica aparte).
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE id = ?", prod); n != 1 {
		t.Error("se borró el producto")
	}
}

// 7.2 PROVEEDOR, RF-66, resoluciones 6 y 12: CUIT NULL u 11 dígitos sin
// guiones; activo = 0 si y solo si deleted_at no es nulo; nombre 1–100 y
// único entre activos (NOCASE, el servicio cubre los acentos); notas ≤ 500.
// T-PC1-05 (b).
func TestCatalogo_ProveedorChecks(t *testing.T) {
	b := abrir(t)
	ins := `INSERT INTO proveedor (nombre, cuit, notas, activo, created_at, updated_at, deleted_at) VALUES (?, ?, ?, ?, ?, ?, ?)`
	sur := debeAndar(t, b, ins, "Distribuidora Sur", "30712345671", nil, 1, ahora, ahora, nil)
	debeAndar(t, b, ins, "Sin CUIT", nil, strings.Repeat("ñ", 500), 1, ahora, ahora, nil)
	debeAndar(t, b, ins, "De baja", nil, nil, 0, ahora, ahora, luego)

	rechazos := []struct {
		nombre string
		args   []any
	}{
		{"CUIT con guiones", []any{"P1", "30-71234567-1", nil, 1, ahora, ahora, nil}},
		{"CUIT de 10", []any{"P2", "3071234567", nil, 1, ahora, ahora, nil}},
		{"CUIT de 12", []any{"P3", "307123456710", nil, 1, ahora, ahora, nil}},
		{"CUIT con letras", []any{"P4", "3071234567A", nil, 1, ahora, ahora, nil}},
		{"CUIT vacío", []any{"P5", "", nil, 1, ahora, ahora, nil}},
		{"activo con deleted_at", []any{"P6", nil, nil, 1, ahora, ahora, luego}},
		{"inactivo sin deleted_at", []any{"P7", nil, nil, 0, ahora, ahora, nil}},
		{"activo 2", []any{"P8", nil, nil, 2, ahora, ahora, nil}},
		{"nombre vacío", []any{"", nil, nil, 1, ahora, ahora, nil}},
		{"nombre de 101", []any{strings.Repeat("a", 101), nil, nil, 1, ahora, ahora, nil}},
		{"notas de 501", []any{"P9", nil, strings.Repeat("a", 501), 1, ahora, ahora, nil}},
		{"nombre repetido entre activos", []any{"DISTRIBUIDORA SUR", nil, nil, 1, ahora, ahora, nil}},
	}
	for _, c := range rechazos {
		t.Run(c.nombre, func(t *testing.T) {
			if err := exec(t, b, ins, c.args...); err == nil {
				t.Errorf("se aceptó %v", c.args)
			}
		})
	}
	// Con el primero de baja, el nombre queda libre; reactivarlo choca.
	debeAndar(t, b, "UPDATE proveedor SET activo = 0, deleted_at = ? WHERE id = ?", luego, sur)
	debeAndar(t, b, ins, "distribuidora sur", nil, nil, 1, ahora, ahora, nil)
	if err := exec(t, b, "UPDATE proveedor SET activo = 1, deleted_at = NULL WHERE id = ?", sur); err == nil {
		t.Error("se reactivó un proveedor con el nombre de otro activo")
	}
}
