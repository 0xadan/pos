// ABM de RUBRO y CATEGORIA (RF-54 parte PC-1). Criterio 20: nombres únicos
// entre activos sin distinguir mayúsculas (resolución 9: sí los acentos;
// categoría dentro de su rubro); no se da de baja con hijos activos;
// reactivar exige padre activo y sin choques (plan "Reglas del servicio").
// Criterio 11: activo = deleted_at nulo. T-PC1-05 (a).
package servicio_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
)

func nombresRubros(rs []dominio.Rubro) []string {
	var n []string
	for _, r := range rs {
		n = append(n, r.Nombre)
	}
	slices.Sort(n)
	return n
}

// Decisión del Dueño: los cuatro rubros iniciales.
func TestRubros_Iniciales(t *testing.T) {
	e := nuevoEntorno(t, true)
	rs, err := e.svc.Rubros(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	if got, quiero := nombresRubros(rs), []string{"Almacén", "Fiambrería", "Panadería", "Verdulería"}; !slices.Equal(got, quiero) {
		t.Errorf("rubros = %v; quiero %v", got, quiero)
	}
	for _, r := range rs {
		if !r.Activo || r.DeletedAt != nil {
			t.Errorf("rubro inicial %s no activo", r.Nombre)
		}
	}
	cs, err := e.svc.Categorias(t.Context(), e.rubro("Almacén"), false)
	if err != nil {
		t.Fatal(err)
	}
	var n []string
	for _, c := range cs {
		n = append(n, c.Nombre)
		if c.MargenObjetivoPB != 3000 {
			t.Errorf("categoría %s margen %d; quiero 3000", c.Nombre, c.MargenObjetivoPB)
		}
	}
	slices.Sort(n)
	if !slices.Equal(n, []string{"Almacén", "General"}) {
		t.Errorf("categorías de Almacén = %v; quiero [Almacén General]", n)
	}
	todas, _ := e.svc.Categorias(t.Context(), 0, false)
	if len(todas) != 5 {
		t.Errorf("Categorias(0) = %d; quiero las 5 iniciales", len(todas))
	}
}

// Criterio 20 resolución 9: únicos sin distinguir mayúsculas (incluidas las
// acentuadas, que NOCASE no cubre), pero el acento distingue.
func TestRubros_NombreUnico_Resolucion9(t *testing.T) {
	e := nuevoEntorno(t, true)
	r, err := e.svc.CrearRubro(t.Context(), "  Bebidas ")
	if err != nil {
		t.Fatal(err)
	}
	if r.Nombre != "Bebidas" || !r.Activo || !r.CreatedAt.Equal(inicio) {
		t.Errorf("CrearRubro = %+v", r)
	}
	for _, rep := range []string{"bebidas", "BEBIDAS", "VERDULERÍA", "almacén", "PANADERÍA"} {
		_, err := e.svc.CrearRubro(t.Context(), rep)
		quiereCodigo(t, err, "nombre_repetido")
	}
	if _, err := e.svc.CrearRubro(t.Context(), "Verduleria"); err != nil {
		t.Errorf("'Verduleria' sin acento: %v; quiero aceptado (resolución 9)", err)
	}
	for _, malo := range []string{"", "   ", strings.Repeat("a", 101)} {
		_, err := e.svc.CrearRubro(t.Context(), malo)
		quiereCodigo(t, err, "datos_invalidos")
	}

	// Modificar: a un nombre ajeno choca; a sí mismo en mayúsculas no.
	_, err = e.svc.ModificarRubro(t.Context(), r.ID, "Almacén")
	quiereCodigo(t, err, "nombre_repetido")
	e.reloj.Avanzar(time.Minute)
	m, err := e.svc.ModificarRubro(t.Context(), r.ID, "BEBIDAS")
	if err != nil {
		t.Fatalf("renombrar Bebidas → BEBIDAS: %v", err)
	}
	if m.Nombre != "BEBIDAS" || !m.UpdatedAt.Equal(e.reloj.Ahora()) {
		t.Errorf("ModificarRubro = %+v", m)
	}
	_, err = e.svc.ModificarRubro(t.Context(), 99999, "X")
	quiereCodigo(t, err, "no_existe")
	_, err = e.svc.Rubro(t.Context(), 99999)
	quiereCodigo(t, err, "no_existe")
}

// Criterio 20: no se da de baja un rubro con categorías activas; sin hijos
// activos sí. Reactivar exige que no choque el nombre.
func TestRubros_BajaYReactivar(t *testing.T) {
	e := nuevoEntorno(t, true)
	quiereCodigo(t, e.svc.BajaRubro(t.Context(), e.rubro("Almacén")), "tiene_activos")

	r, _ := e.svc.CrearRubro(t.Context(), "Bebidas")
	c, err := e.svc.CrearCategoria(t.Context(), dominio.DatosCategoria{RubroID: r.ID, Nombre: "Gaseosas", MargenObjetivoPB: 3500})
	if err != nil {
		t.Fatal(err)
	}
	quiereCodigo(t, e.svc.BajaRubro(t.Context(), r.ID), "tiene_activos")
	if err := e.svc.BajaCategoria(t.Context(), c.ID); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	if err := e.svc.BajaRubro(t.Context(), r.ID); err != nil {
		t.Fatalf("baja de rubro sin categorías activas: %v", err)
	}
	b, _ := e.svc.Rubro(t.Context(), r.ID)
	if b.Activo || b.DeletedAt == nil || !b.DeletedAt.Equal(e.reloj.Ahora()) {
		t.Errorf("rubro de baja = %+v", b)
	}
	activos, _ := e.svc.Rubros(t.Context(), false)
	if slices.Contains(nombresRubros(activos), "Bebidas") {
		t.Error("Rubros(false) incluye uno de baja")
	}
	todos, _ := e.svc.Rubros(t.Context(), true)
	if !slices.Contains(nombresRubros(todos), "Bebidas") {
		t.Error("Rubros(true) no incluye el de baja")
	}

	// El nombre queda libre; reactivar el viejo choca.
	nuevo, err := e.svc.CrearRubro(t.Context(), "bebidas")
	if err != nil {
		t.Fatalf("nombre de un rubro de baja: %v", err)
	}
	quiereCodigo(t, e.svc.ReactivarRubro(t.Context(), r.ID), "nombre_repetido")
	if err := e.svc.BajaRubro(t.Context(), nuevo.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.ReactivarRubro(t.Context(), r.ID); err != nil {
		t.Errorf("reactivar sin choque: %v", err)
	}
	quiereCodigo(t, e.svc.BajaRubro(t.Context(), 99999), "no_existe")
}

// Criterio 20: categoría única dentro de su rubro; margen 0–1.000.000 pb
// (resolución 13); no se da de baja con productos activos; reactivar exige
// rubro activo y sin choques.
func TestCategorias_ABM(t *testing.T) {
	e := nuevoEntorno(t, true)
	almacen := e.rubro("Almacén")
	c, err := e.svc.CrearCategoria(t.Context(), dominio.DatosCategoria{RubroID: almacen, Nombre: " Bebidas ", MargenObjetivoPB: 3500})
	if err != nil {
		t.Fatal(err)
	}
	if c.Nombre != "Bebidas" || c.RubroID != almacen || c.MargenObjetivoPB != 3500 || !c.Activo {
		t.Errorf("CrearCategoria = %+v", c)
	}
	_, err = e.svc.CrearCategoria(t.Context(), dominio.DatosCategoria{RubroID: almacen, Nombre: "GENERAL"})
	quiereCodigo(t, err, "nombre_repetido")
	if _, err := e.svc.CrearCategoria(t.Context(), dominio.DatosCategoria{RubroID: e.rubro("Fiambrería"), Nombre: "General"}); err != nil {
		t.Errorf("'General' en otro rubro: %v; quiero aceptada", err)
	}
	_, err = e.svc.CrearCategoria(t.Context(), dominio.DatosCategoria{RubroID: almacen, Nombre: "X", MargenObjetivoPB: 1_000_001})
	quiereCodigo(t, err, "datos_invalidos")
	if _, err := e.svc.CrearCategoria(t.Context(), dominio.DatosCategoria{RubroID: 99999, Nombre: "X"}); err == nil {
		t.Error("categoría en un rubro inexistente aceptada")
	}

	m, err := e.svc.ModificarCategoria(t.Context(), c.ID, dominio.DatosCategoria{RubroID: almacen, Nombre: "Bebidas", MargenObjetivoPB: 4000})
	if err != nil || m.MargenObjetivoPB != 4000 {
		t.Errorf("ModificarCategoria = %+v, %v", m, err)
	}
	_, err = e.svc.ModificarCategoria(t.Context(), 99999, dominio.DatosCategoria{RubroID: almacen, Nombre: "Y"})
	quiereCodigo(t, err, "no_existe")

	// Con un producto activo no se da de baja; con el producto de baja, sí.
	d := e.yerba("7790895000997")
	d.Nombre = "Agua mineral 2 l"
	d.CategoriaID = c.ID
	p := e.crear(d)
	quiereCodigo(t, e.svc.BajaCategoria(t.Context(), c.ID), "tiene_activos")
	if err := e.svc.BajaProducto(t.Context(), p.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.BajaCategoria(t.Context(), c.ID); err != nil {
		t.Fatalf("baja de categoría con productos de baja: %v", err)
	}
	if cs, _ := e.svc.Categorias(t.Context(), almacen, false); len(cs) != 2 {
		t.Errorf("Categorias(Almacén, sin bajas) = %d; quiero 2", len(cs))
	}
	if cs, _ := e.svc.Categorias(t.Context(), almacen, true); len(cs) != 3 {
		t.Errorf("Categorias(Almacén, con bajas) = %d; quiero 3", len(cs))
	}

	// Reactivar con choque de nombre.
	otra, err := e.svc.CrearCategoria(t.Context(), dominio.DatosCategoria{RubroID: almacen, Nombre: "bebidas"})
	if err != nil {
		t.Fatalf("nombre de una categoría de baja: %v", err)
	}
	quiereCodigo(t, e.svc.ReactivarCategoria(t.Context(), c.ID), "nombre_repetido")
	if err := e.svc.BajaCategoria(t.Context(), otra.ID); err != nil {
		t.Fatal(err)
	}

	// Reactivar con el rubro de baja: padre_inactivo.
	r, _ := e.svc.CrearRubro(t.Context(), "Limpieza")
	lc, _ := e.svc.CrearCategoria(t.Context(), dominio.DatosCategoria{RubroID: r.ID, Nombre: "Lavandina"})
	if err := e.svc.BajaCategoria(t.Context(), lc.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.BajaRubro(t.Context(), r.ID); err != nil {
		t.Fatal(err)
	}
	quiereCodigo(t, e.svc.ReactivarCategoria(t.Context(), lc.ID), "padre_inactivo")

	if err := e.svc.ReactivarCategoria(t.Context(), c.ID); err != nil {
		t.Errorf("reactivar Bebidas sin choque: %v", err)
	}
}
