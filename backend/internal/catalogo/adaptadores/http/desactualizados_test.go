// RF-45 RF-36 RN-21 @PC-6 HU-15 "Panel del Dueño" (parte de precio), T-PC6-05 Tanda 2: API de
// precios desactualizados y nota de vencimiento, con SQLite temporal y reloj falso.
//
// Contrato (02-plan.md «Contrato de la API»; el servicio asume FijarDiasPrecioDesactualizado(func() int)):
//
//	GET /api/productos/desactualizados?desde=&limite= (solo Dueño) → 200 {dias, actualizado_antes_de, total,
//	    productos:[{producto_id, nombre, marca|null, referencia|null, tipo, categoria_id, categoria_nombre,
//	    rubro_nombre, precio_venta_centavos|null, precio_kg_centavos|null, precio_actualizado_en, dias_sin_cambio}]}
//	PUT /api/productos/{id}/nota-vencimiento {"nota_vencimiento": string|null} → 200 producto completo
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	catalogohttp "pos/backend/internal/catalogo/adaptadores/http"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/servidor"
)

const unDia = 24 * time.Hour

// mensajeDe lee el mensaje del error JSON.
func mensajeDe(t *testing.T, r respuesta) string {
	t.Helper()
	var c struct {
		Error struct{ Mensaje string } `json:"error"`
	}
	if err := json.Unmarshal(r.cuerpo, &c); err != nil {
		t.Fatalf("error no es JSON: %q", r.cuerpo)
	}
	return c.Error.Mensaje
}

func rutaDesact(q string) string { return "/api/productos/desactualizados" + q }

func rutaNota(id int64) string { return fmt.Sprintf("/api/productos/%d/nota-vencimiento", id) }

// RF-45 HU-15: forma del JSON y validación de query.
func TestHTTP_Desactualizados(t *testing.T) {
	a := nuevaAPI(t, true)
	a.svc.FijarDiasPrecioDesactualizado(func() int { return 30 })
	arroz := a.yerba("4001")
	arroz["nombre"], arroz["marca"], arroz["precio_venta_centavos"] = "Arroz 1kg", nil, 250000
	pa := a.pedir("POST", "/api/productos", arroz).quiere(t, http.StatusCreated).objeto(t)
	a.reloj.Avanzar(35 * unDia)
	reciente := a.yerba("4002")
	reciente["nombre"] = "Yerba reciente"
	a.pedir("POST", "/api/productos", reciente).quiere(t, http.StatusCreated)
	a.reloj.Avanzar(10 * unDia)

	r := a.pedir("GET", rutaDesact(""), nil).quiere(t, 200).objeto(t)
	if num(t, r, "dias") != 30 || num(t, r, "total") != 1 {
		t.Errorf("respuesta = %v; quiero dias 30, total 1", r)
	}
	if r["actualizado_antes_de"] != "2026-12-15T12:00:00.000Z" && r["actualizado_antes_de"] != "2026-12-15T12:00:00Z" {
		t.Errorf("actualizado_antes_de = %v; quiero 2026-12-15T12:00:00Z (alta + 45 d − 30 d)", r["actualizado_antes_de"])
	}
	ps, _ := r["productos"].([]any)
	if len(ps) != 1 {
		t.Fatalf("productos = %v; quiero 1", r["productos"])
	}
	p, _ := ps[0].(map[string]any)
	if num(t, p, "producto_id") != id(t, pa) || p["nombre"] != "Arroz 1kg" || p["marca"] != nil ||
		p["referencia"] != "4001" || p["tipo"] != "NORMAL" || num(t, p, "precio_venta_centavos") != 250000 ||
		p["precio_kg_centavos"] != nil || num(t, p, "dias_sin_cambio") != 45 ||
		num(t, p, "categoria_id") != a.categoria("Almacén", "General") ||
		p["categoria_nombre"] != "General" || p["rubro_nombre"] != "Almacén" {
		t.Errorf("producto = %v", p)
	}
	if p["precio_actualizado_en"] != "2026-11-30T12:00:00.000Z" && p["precio_actualizado_en"] != "2026-11-30T12:00:00Z" {
		t.Errorf("precio_actualizado_en = %v; quiero la hora del alta en UTC", p["precio_actualizado_en"])
	}

	// limite=1 sirve para el aviso «hay N»: total no cambia.
	if r := a.pedir("GET", rutaDesact("?limite=1&desde=0"), nil).quiere(t, 200).objeto(t); num(t, r, "total") != 1 {
		t.Errorf("limite=1: %v", r)
	}
	for _, q := range []string{"?limite=0", "?limite=501", "?desde=-1", "?limite=abc", "?desde=1.5"} {
		r := a.pedir("GET", rutaDesact(q), nil)
		r.quiereError(t, http.StatusBadRequest, "datos_invalidos")
		if m := mensajeDe(t, r); m != "Ese número no es válido." {
			t.Errorf("%s: mensaje %q", q, m)
		}
	}
	for _, q := range []string{"?limite=1", "?limite=500", "?desde=0"} {
		a.pedir("GET", rutaDesact(q), nil).quiere(t, 200)
	}
}

// RF-45: el plazo se puede elegir en la consulta, sin cambiar la configuración.
func TestHTTP_Desactualizados_Plazo(t *testing.T) {
	a := nuevaAPI(t, true)
	a.svc.FijarDiasPrecioDesactualizado(func() int { return 30 })
	a.pedir("POST", "/api/productos", a.yerba("4001")).quiere(t, http.StatusCreated)
	a.reloj.Avanzar(45 * unDia)
	for q, total := range map[string]int64{"?dias=15": 1, "?dias=90": 0, "": 1} {
		r := a.pedir("GET", rutaDesact(q), nil).quiere(t, 200).objeto(t)
		quiero := map[string]int64{"?dias=15": 15, "?dias=90": 90, "": 30}[q]
		if num(t, r, "dias") != quiero || num(t, r, "total") != total {
			t.Errorf("%q: %v", q, r)
		}
	}
	for _, q := range []string{"?dias=0", "?dias=3651", "?dias=x"} {
		a.pedir("GET", rutaDesact(q), nil).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	}
}

// RF-36: guardar, borrar, errores y la nota en GET /api/productos/{id} y en el listado.
func TestHTTP_NotaVencimiento(t *testing.T) {
	a := nuevaAPI(t, true)
	p := a.pedir("POST", "/api/productos", a.yerba("4002")).quiere(t, http.StatusCreated).objeto(t)
	pid := id(t, p)
	if v, ok := p["nota_vencimiento"]; !ok || v != nil {
		t.Errorf("el alta debe traer nota_vencimiento: null; trae %v (presente %v)", v, ok)
	}

	a.reloj.Avanzar(time.Hour)
	g := a.pedir("PUT", rutaNota(pid), map[string]any{"nota_vencimiento": "  vence 20/1, 6 unidades "}).quiere(t, 200).objeto(t)
	if g["nota_vencimiento"] != "vence 20/1, 6 unidades" || id(t, g) != pid || g["nombre"] != "Yerba Playadito 1 kg" ||
		g["precio_actualizado_en"] != p["precio_actualizado_en"] {
		t.Errorf("PUT nota = %v; quiero el producto completo con la nota y el mismo precio_actualizado_en", g)
	}
	if v := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t); v["nota_vencimiento"] != "vence 20/1, 6 unidades" {
		t.Errorf("GET producto = %v", v["nota_vencimiento"])
	}
	l := a.pedir("GET", "/api/productos", nil).quiere(t, 200).lista(t)
	visto := false
	for _, f := range l {
		if num(t, f, "id") == pid {
			visto = true
			if f["nota_vencimiento"] != "vence 20/1, 6 unidades" {
				t.Errorf("listado: nota = %v", f["nota_vencimiento"])
			}
		}
	}
	if !visto {
		t.Errorf("el producto %d no está en el listado", pid)
	}

	// El PUT completo del producto no la borra.
	c := cuerpoDe(a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t))
	c["nombre"] = "Yerba Playadito 1 kg x2"
	a.pedir("PUT", fmt.Sprintf("/api/productos/%d", pid), c).quiere(t, 200)
	if v := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t); v["nota_vencimiento"] != "vence 20/1, 6 unidades" {
		t.Errorf("tras el PUT completo la nota = %v", v["nota_vencimiento"])
	}

	// Borrar: null, "" y espacios.
	for _, borrar := range []any{nil, "", "   "} {
		a.pedir("PUT", rutaNota(pid), map[string]any{"nota_vencimiento": "Vence 5/2"}).quiere(t, 200)
		g := a.pedir("PUT", rutaNota(pid), map[string]any{"nota_vencimiento": borrar}).quiere(t, 200).objeto(t)
		if g["nota_vencimiento"] != nil {
			t.Errorf("borrar con %#v: nota = %v", borrar, g["nota_vencimiento"])
		}
	}

	// 120 letras entra; 121 no.
	a.pedir("PUT", rutaNota(pid), map[string]any{"nota_vencimiento": strings.Repeat("ñ", 120)}).quiere(t, 200)
	r := a.pedir("PUT", rutaNota(pid), map[string]any{"nota_vencimiento": strings.Repeat("ñ", 121)})
	r.quiereError(t, http.StatusBadRequest, "datos_invalidos")
	if m := mensajeDe(t, r); m != "La nota de vencimiento puede tener hasta 120 letras." {
		t.Errorf("mensaje = %q", m)
	}
	if v := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t); v["nota_vencimiento"] != strings.Repeat("ñ", 120) {
		t.Errorf("la nota rechazada no debe cambiar la anterior")
	}

	// Otros errores.
	r = a.pedir("PUT", rutaNota(pid), `{"nota_vencimiento": 5}`)
	r.quiereError(t, http.StatusBadRequest, "datos_invalidos")
	if m := mensajeDe(t, r); m != "Hay un dato que no es válido." {
		t.Errorf("tipo equivocado: mensaje %q", m)
	}
	a.pedir("PUT", rutaNota(pid), "{no es json").quiereError(t, http.StatusBadRequest, "datos_invalidos")
	r = a.pedir("PUT", "/api/productos/abc/nota-vencimiento", map[string]any{"nota_vencimiento": "x"})
	r.quiereError(t, http.StatusBadRequest, "datos_invalidos")
	if m := mensajeDe(t, r); m != "Ese número no es válido." {
		t.Errorf("id inválido: mensaje %q", m)
	}
	r = a.pedir("PUT", rutaNota(9999), map[string]any{"nota_vencimiento": "x"})
	r.quiereError(t, http.StatusNotFound, "no_existe")
	if m := mensajeDe(t, r); m != "Eso no existe." {
		t.Errorf("404: mensaje %q", m)
	}
}

// RN-21 RF-26: el Cajero no ve la lista de desactualizados (403 sin_permiso); sí guarda la nota.
func TestHTTP_Permisos_Desactualizados(t *testing.T) {
	a := nuevaAPI(t, true)
	a.svc.FijarDiasPrecioDesactualizado(func() int { return 30 })
	pid := id(t, a.pedir("POST", "/api/productos", a.yerba("4002")).quiere(t, http.StatusCreated).objeto(t))
	a.reloj.Avanzar(40 * unDia)
	mux := servidor.NuevoMux("v-prueba", catalogohttp.Rutas(a.svc))
	for _, rol := range []string{"CAJERO", "DUENO"} {
		a.mux = conCaja(permisos.Aplicar(usuariosFijos{operador.Operador{UsuarioID: a.dueno, Rol: rol}}, mux))
		r := a.pedir("GET", rutaDesact(""), nil)
		if rol == "CAJERO" {
			r.quiereError(t, http.StatusForbidden, "sin_permiso")
			if m := mensajeDe(t, r); m != "Esto lo puede hacer solo el Dueño." {
				t.Errorf("mensaje = %q", m)
			}
		} else if o := r.quiere(t, 200).objeto(t); num(t, o, "total") != 1 {
			t.Errorf("Dueño: %v", o)
		}
		g := a.pedir("PUT", rutaNota(pid), map[string]any{"nota_vencimiento": "Vence 20/1 (" + rol + ")"}).quiere(t, 200).objeto(t)
		if g["nota_vencimiento"] != "Vence 20/1 ("+rol+")" {
			t.Errorf("%s: nota = %v", rol, g["nota_vencimiento"])
		}
		// El GET de producto sigue permitido al Cajero y trae la nota.
		if v := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t); v["nota_vencimiento"] != "Vence 20/1 ("+rol+")" {
			t.Errorf("%s: GET producto nota = %v", rol, v["nota_vencimiento"])
		}
	}
}
