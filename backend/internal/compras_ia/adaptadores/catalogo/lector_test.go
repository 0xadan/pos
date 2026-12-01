// RF-62 y HU-05 @PC-1 "Categorización asistida": lo que la IA lee del
// catálogo (plan T-PC1-07, "Interfaces", LectorCatalogo; no bloqueante 5).
//   - "General" es la categoría "General" del rubro "Almacén".
//   - Productos: solo activos, nunca genéricos 01–09; filtro por categoría
//     (0 = todas); paginación por id con desde_id exclusivo y siguiente.
//     Un lote puede traer menos que el límite (riesgo del plan: genéricos).
//   - Rubros activos con sus categorías activas, ordenados por id.
//
// El lector lee a través del servicio del catálogo (no escribe). SQLite en
// t.TempDir(); los datos se cargan por SQL. T-PC1-07 (b).
package catalogo_test

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catservicio "pos/backend/internal/catalogo/servicio"
	lectorcat "pos/backend/internal/compras_ia/adaptadores/catalogo"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
	"pos/backend/migrations"
)

const fecha = "2026-12-01T12:00:00.000Z"

type entorno struct {
	t      *testing.T
	base   *db.Base
	lector *lectorcat.Lector
}

func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	svc := catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, auditoria.NuevoServicio(r, b, catservicio.Acciones()...))
	return &entorno{t: t, base: b, lector: lectorcat.NuevoLector(svc)}
}

func (e *entorno) exec(q string, args ...any) int64 {
	e.t.Helper()
	res, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...)
	if err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	id, _ := res.LastInsertId()
	return id
}

func (e *entorno) id(q string, args ...any) int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&id); err != nil {
		e.t.Fatalf("%s %v: %v", q, args, err)
	}
	return id
}

func (e *entorno) rubro(nombre string) int64 {
	return e.id("SELECT id FROM rubro WHERE nombre = ? AND deleted_at IS NULL", nombre)
}

func (e *entorno) categoria(rubro, nombre string) int64 {
	return e.id(`SELECT c.id FROM categoria c JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = ? AND c.nombre = ? AND c.deleted_at IS NULL`, rubro, nombre)
}

func (e *entorno) nuevaCategoria(rubroID int64, nombre string, deBaja bool) int64 {
	var baja any
	if deBaja {
		baja = fecha
	}
	return e.exec(`INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at, deleted_at)
		VALUES (?, ?, 3000, ?, ?, ?)`, rubroID, nombre, fecha, fecha, baja)
}

// producto inserta un NORMAL a $1.000 (marca "" = NULL).
func (e *entorno) producto(nombre, marca string, categoriaID int64, activo bool) int64 {
	var m, baja any
	if marca != "" {
		m = marca
	}
	act := 1
	if !activo {
		act, baja = 0, fecha
	}
	return e.exec(`INSERT INTO producto (nombre, marca, categoria_id, tipo, precio_venta_centavos,
		precio_actualizado_en, activo, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, 'NORMAL', 100000, ?, ?, ?, ?, ?)`, nombre, m, categoriaID, fecha, act, fecha, fecha, baja)
}

// generico inserta un PRECIO_LIBRE con código genérico.
func (e *entorno) generico(nombre, codigo string, categoriaID int64) int64 {
	return e.exec(`INSERT INTO producto (nombre, categoria_id, tipo, codigo_generico, margen_estimado_pb,
		precio_actualizado_en, activo, created_at, updated_at)
		VALUES (?, ?, 'PRECIO_LIBRE', ?, 3000, ?, 1, ?, ?)`, nombre, categoriaID, codigo, fecha, fecha, fecha)
}

// RF-62: "General" es la de Almacén aunque otro rubro tenga una "General".
func TestLector_General(t *testing.T) {
	e := nuevoEntorno(t)
	e.nuevaCategoria(e.rubro("Verdulería"), "General", false)
	got, err := e.lector.CategoriaGeneral(t.Context())
	if err != nil {
		t.Fatalf("CategoriaGeneral = %v", err)
	}
	if quiero := e.categoria("Almacén", "General"); got != quiero {
		t.Errorf("CategoriaGeneral = %d; quiero %d (Almacén/General)", got, quiero)
	}
}

func ids(ps []dominio.ProductoCatalogo) []int64 {
	out := make([]int64, len(ps))
	for i, p := range ps {
		out[i] = p.ID
	}
	return out
}

// RF-62 HU-05: activos, sin genéricos, por categoría y paginados.
func TestLector_Productos(t *testing.T) {
	e := nuevoEntorno(t)
	almacen := e.rubro("Almacén")
	general := e.categoria("Almacén", "General")
	catAlmacen := e.categoria("Almacén", "Almacén")

	yerba := e.producto("Yerba Playadito 1kg", "", general, true)
	leche := e.producto("Leche entera 1L", "La Serenísima", general, true)
	arroz := e.producto("Arroz Gallo 1kg", "Gallo", catAlmacen, true)
	e.producto("Fideos de baja", "", general, false)
	g07 := e.generico("Genérico 07", "07", general)
	galletitas := e.producto("Galletitas Criollitas", "", general, true)
	g08 := e.generico("Genérico 08", "08", general)

	t.Run("General", func(t *testing.T) {
		got, sig, err := e.lector.ProductosACategorizar(t.Context(), general, 0, 100)
		if err != nil {
			t.Fatalf("ProductosACategorizar = %v", err)
		}
		quiero := []dominio.ProductoCatalogo{
			{ID: yerba, Nombre: "Yerba Playadito 1kg", Marca: "", CategoriaID: general, Categoria: "General", RubroID: almacen},
			{ID: leche, Nombre: "Leche entera 1L", Marca: "La Serenísima", CategoriaID: general, Categoria: "General", RubroID: almacen},
			{ID: galletitas, Nombre: "Galletitas Criollitas", Marca: "", CategoriaID: general, Categoria: "General", RubroID: almacen},
		}
		if !reflect.DeepEqual(got, quiero) {
			t.Errorf("productos =\n %+v\nquiero\n %+v", got, quiero)
		}
		if sig != nil {
			t.Errorf("siguiente = %d; quiero nil (no hay más)", *sig)
		}
	})

	t.Run("todas las categorías (0)", func(t *testing.T) {
		got, _, err := e.lector.ProductosACategorizar(t.Context(), 0, 0, 100)
		if err != nil {
			t.Fatal(err)
		}
		if g := ids(got); !reflect.DeepEqual(g, []int64{yerba, leche, arroz, galletitas}) {
			t.Errorf("ids = %v; quiero %v (sin baja ni genéricos 01–08)", g, []int64{yerba, leche, arroz, galletitas})
		}
		for _, p := range got {
			if p.ID == arroz && (p.Categoria != "Almacén" || p.CategoriaID != catAlmacen || p.Marca != "Gallo" || p.RubroID != almacen) {
				t.Errorf("arroz = %+v", p)
			}
		}
	})

	t.Run("otra categoría", func(t *testing.T) {
		got, _, err := e.lector.ProductosACategorizar(t.Context(), catAlmacen, 0, 100)
		if err != nil {
			t.Fatal(err)
		}
		// En Almacén/Almacén están los genéricos 05 y 06 del inicio: no salen.
		if g := ids(got); !reflect.DeepEqual(g, []int64{arroz}) {
			t.Errorf("ids = %v; quiero [%d]", g, arroz)
		}
	})

	t.Run("desde_id exclusivo", func(t *testing.T) {
		got, _, err := e.lector.ProductosACategorizar(t.Context(), general, yerba, 100)
		if err != nil {
			t.Fatal(err)
		}
		if g := ids(got); !reflect.DeepEqual(g, []int64{leche, galletitas}) {
			t.Errorf("ids = %v; quiero %v", g, []int64{leche, galletitas})
		}
	})

	for _, limite := range []int{1, 2} {
		t.Run("paginación de a "+string(rune('0'+limite)), func(t *testing.T) {
			var todos []int64
			desde := int64(0)
			for vuelta := 0; ; vuelta++ {
				if vuelta > 10 {
					t.Fatal("la paginación no termina")
				}
				got, sig, err := e.lector.ProductosACategorizar(t.Context(), general, desde, limite)
				if err != nil {
					t.Fatal(err)
				}
				if len(got) > limite {
					t.Fatalf("página de %d; el límite es %d", len(got), limite)
				}
				for _, p := range got {
					if p.ID <= desde {
						t.Errorf("id %d no es mayor que desde_id %d", p.ID, desde)
					}
					if p.ID == g07 || p.ID == g08 {
						t.Errorf("salió el genérico %d", p.ID)
					}
				}
				todos = append(todos, ids(got)...)
				if sig == nil {
					break
				}
				if *sig <= desde || (len(got) > 0 && *sig < got[len(got)-1].ID) {
					t.Fatalf("siguiente = %d con desde %d y página %v", *sig, desde, ids(got))
				}
				desde = *sig
			}
			if !reflect.DeepEqual(todos, []int64{yerba, leche, galletitas}) {
				t.Errorf("recorrido = %v; quiero %v", todos, []int64{yerba, leche, galletitas})
			}
		})
	}

	t.Run("no escribe", func(t *testing.T) {
		var n int
		if err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT count(*) FROM producto WHERE updated_at <> ?", fecha).Scan(&n); err != nil {
			t.Fatal(err)
		}
		antes := n
		if _, _, err := e.lector.ProductosACategorizar(t.Context(), general, 0, 100); err != nil {
			t.Fatal(err)
		}
		if err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT count(*) FROM producto WHERE updated_at <> ?", fecha).Scan(&n); err != nil || n != antes {
			t.Errorf("cambió updated_at de algún producto (%d → %d, %v)", antes, n, err)
		}
	})
}

// RF-62: rubros activos con sus categorías activas, ordenados por id.
func TestLector_Rubros(t *testing.T) {
	e := nuevoEntorno(t)
	almacen, fiambreria, verduleria := e.rubro("Almacén"), e.rubro("Fiambrería"), e.rubro("Verdulería")
	yerbas := e.nuevaCategoria(almacen, "Yerbas", false)
	e.nuevaCategoria(almacen, "Viejas", true)
	e.exec("UPDATE rubro SET deleted_at = ? WHERE nombre = 'Panadería'", fecha)
	// Bebidas es posterior: va última aunque por nombre iría segunda.
	bebidas := e.exec("INSERT INTO rubro (nombre, created_at, updated_at) VALUES ('Bebidas', ?, ?)", fecha, fecha)
	gaseosas := e.nuevaCategoria(bebidas, "Gaseosas", false)

	got, err := e.lector.RubrosConCategorias(t.Context())
	if err != nil {
		t.Fatalf("RubrosConCategorias = %v", err)
	}
	quiero := []dominio.RubroCatalogo{
		{ID: almacen, Nombre: "Almacén", Categorias: []dominio.CategoriaCatalogo{
			{ID: e.categoria("Almacén", "General"), Nombre: "General"},
			{ID: e.categoria("Almacén", "Almacén"), Nombre: "Almacén"},
			{ID: yerbas, Nombre: "Yerbas"},
		}},
		{ID: fiambreria, Nombre: "Fiambrería", Categorias: []dominio.CategoriaCatalogo{
			{ID: e.categoria("Fiambrería", "Fiambrería"), Nombre: "Fiambrería"},
		}},
		{ID: verduleria, Nombre: "Verdulería", Categorias: []dominio.CategoriaCatalogo{
			{ID: e.categoria("Verdulería", "Verdulería"), Nombre: "Verdulería"},
		}},
		{ID: bebidas, Nombre: "Bebidas", Categorias: []dominio.CategoriaCatalogo{{ID: gaseosas, Nombre: "Gaseosas"}}},
	}
	if !reflect.DeepEqual(got, quiero) {
		t.Errorf("rubros =\n %+v\nquiero\n %+v", got, quiero)
	}
	if !slices.IsSortedFunc(got, func(a, b dominio.RubroCatalogo) int { return int(a.ID - b.ID) }) {
		t.Error("los rubros no están ordenados por id")
	}
}
