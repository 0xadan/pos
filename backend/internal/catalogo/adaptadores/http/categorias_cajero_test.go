package http_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/operador"
)

// RN-21 RF-62 (SIM-20261229 G1): ninguna ruta le deja al Cajero cambiar la categoría o la marca de un producto, ni
// crear, modificar, dar de baja o reactivar una categoría. El servicio lo rechaza también sin pasar por las rutas.
func TestHTTP_Cajero_NoCambiaCategorias(t *testing.T) {
	a := nuevaAPI(t, true)
	general, destino := a.categoria("Almacén", "General"), a.categoria("Almacén", "Almacén")
	rubro := num(t, a.pedir("GET", fmt.Sprintf("/api/categorias/%d", general), nil).quiere(t, 200).objeto(t), "rubro_id")
	y := a.yerba("4001")
	y["marca"] = nil
	pid := id(t, a.pedir("POST", "/api/productos", y).quiere(t, 201).objeto(t))
	vacia := id(t, a.pedir("POST", "/api/categorias", map[string]any{"rubro_id": rubro, "nombre": "Vacía", "margen_objetivo_pb": 3000}).
		quiere(t, 201).objeto(t))
	antes := a.fotoCategorias()

	nueva := map[string]any{"rubro_id": rubro, "nombre": "Del cajero"}
	a.como(operador.RolCajero, false)
	for _, p := range []struct {
		metodo, ruta string
		cuerpo       any
	}{
		{"POST", rutaAplicar, map[string]any{"items": []any{item(pid, general, nil, map[string]any{"categoria_id": destino, "marca": "Otra"})}}},
		{"POST", rutaAplicar, map[string]any{"items": []any{item(pid, general, nil, map[string]any{"categoria_nueva": nueva})}}},
		{"POST", "/api/categorias", map[string]any{"rubro_id": rubro, "nombre": "Del cajero", "margen_objetivo_pb": 3000}},
		{"PUT", fmt.Sprintf("/api/categorias/%d", vacia), map[string]any{"rubro_id": rubro, "nombre": "Otra", "margen_objetivo_pb": 3000}},
		{"POST", fmt.Sprintf("/api/categorias/%d/baja", vacia), nil},
		{"POST", fmt.Sprintf("/api/categorias/%d/reactivar", vacia), nil},
	} {
		if r := a.pedir(p.metodo, p.ruta, p.cuerpo); r.codigo != http.StatusForbidden {
			t.Errorf("%s %s = %d %s; quiero 403", p.metodo, p.ruta, r.codigo, r.cuerpo)
		}
	}

	ctx := operador.Con(t.Context(), operador.Operador{UsuarioID: a.dueno + 1, Rol: operador.RolCajero})
	_, errAplicar := a.svc.AplicarCategorizacion(ctx, []dominio.CambioCategorizacion{{ProductoID: pid, CategoriaIDActual: general, CategoriaID: &destino}})
	for nombre, err := range map[string]error{
		"aplicar": errAplicar, "baja": a.svc.BajaCategoria(ctx, vacia), "reactivar": a.svc.ReactivarCategoria(ctx, vacia),
	} {
		if e, ok := errors.AsType[*dominio.Error](err); !ok || e.Codigo != "sin_permiso" {
			t.Errorf("servicio, %s: %v; quiero sin_permiso", nombre, err)
		}
	}
	if despues := a.fotoCategorias(); despues != antes {
		t.Errorf("cambió algo:\nantes   %s\ndespués %s", antes, despues)
	}

	// Control: el Dueño sí puede.
	a.como(operador.RolDueno, true)
	a.pedir("POST", rutaAplicar, map[string]any{"items": []any{item(pid, general, nil, map[string]any{"categoria_id": destino})}}).quiere(t, 200)
	a.pedir("POST", fmt.Sprintf("/api/categorias/%d/baja", vacia), nil).quiere(t, 204)
	a.pedir("POST", fmt.Sprintf("/api/categorias/%d/reactivar", vacia), nil).quiere(t, 204)
}

// fotoCategorias es el estado de las categorías y de la categoría y la marca de cada producto.
func (a *api) fotoCategorias() string {
	a.t.Helper()
	var cats, prods string
	if err := a.base.Lector().QueryRowContext(a.t.Context(), `SELECT
		(SELECT group_concat(id || ':' || nombre || ':' || (deleted_at IS NULL)) FROM categoria),
		(SELECT group_concat(id || ':' || categoria_id || ':' || COALESCE(marca, '-')) FROM producto)`).Scan(&cats, &prods); err != nil {
		a.t.Fatal(err)
	}
	return cats + " | " + prods
}
