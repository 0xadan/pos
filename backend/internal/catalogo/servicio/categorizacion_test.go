// RF-62 y HU-05 @PC-1 "Categorización asistida": "nada se guarda sin mi
// confirmación". Aplicar lo confirmado (plan T-PC1-07, "Reglas de diseño",
// Aplicar; no bloqueantes 9, 11 y 12):
//   - una transacción; un error de base revierte todo;
//   - categorías nuevas una sola vez por rubro y nombre (MismoNombre), con
//     margen 3000 pb; si hay una activa con ese nombre, se reutiliza;
//   - categoría o marca actuales distintas de las de la base → "cambiado";
//   - baja, genérico, categoría/rubro inactivo, datos inválidos o sin
//     cambios → "invalido"; el resto del lote se aplica igual;
//   - marca nil = no cambia;
//   - sin HISTORIAL_PRECIO ni LOG_AUDITORIA (RN-21 no lo lista).
//
// SQLite en t.TempDir() y reloj falso. T-PC1-07 (b).
package servicio_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
)

const msjCambiado = "El producto cambió mientras revisabas. Volvé a pedir la sugerencia."

// sinMarca es un NORMAL de Almacén/General sin marca.
func (e *entorno) sinMarca(ref, nombre string) dominio.Producto {
	e.t.Helper()
	d := e.yerba(ref)
	d.Nombre, d.Marca = nombre, nil
	return e.crear(d)
}

func (e *entorno) leer(id int64) dominio.Producto {
	e.t.Helper()
	p, err := e.svc.Producto(e.t.Context(), id)
	if err != nil {
		e.t.Fatalf("Producto(%d): %v", id, err)
	}
	return p
}

// intacto exige que el producto siga igual que antes.
func (e *entorno) intacto(antes dominio.Producto) {
	e.t.Helper()
	if despues := e.leer(antes.ID); !reflect.DeepEqual(despues, antes) {
		e.t.Errorf("el producto %d cambió:\nantes   %+v\ndespués %+v", antes.ID, antes, despues)
	}
}

func marcaDe(p dominio.Producto) string {
	if p.Marca == nil {
		return ""
	}
	return *p.Marca
}

// cambio arma un ítem a partir del producto tal como está.
func cambio(p dominio.Producto) dominio.CambioCategorizacion {
	return dominio.CambioCategorizacion{ProductoID: p.ID, CategoriaIDActual: p.CategoriaID, MarcaActual: marcaDe(p)}
}

func conCategoria(c dominio.CambioCategorizacion, id int64) dominio.CambioCategorizacion {
	c.CategoriaID = &id
	return c
}

func conNueva(c dominio.CambioCategorizacion, rubroID int64, nombre string) dominio.CambioCategorizacion {
	c.CategoriaNueva = &dominio.CategoriaNueva{RubroID: rubroID, Nombre: nombre}
	return c
}

func conMarca(c dominio.CambioCategorizacion, m string) dominio.CambioCategorizacion {
	c.Marca = &m
	return c
}

func (e *entorno) aplicar(items ...dominio.CambioCategorizacion) dominio.ResultadoCategorizacion {
	e.t.Helper()
	res, err := e.svc.AplicarCategorizacion(e.t.Context(), items)
	if err != nil {
		e.t.Fatalf("AplicarCategorizacion = %v", err)
	}
	return res
}

func (e *entorno) contarRegistro() (historial, auditoria int) {
	return e.contar("SELECT count(*) FROM historial_precio"), e.contar("SELECT count(*) FROM log_auditoria")
}

// RF-62 HU-05: de tres sugeridos, el Dueño confirma dos; solo esos cambian.
func TestAplicar_SoloSubconjunto_HU05(t *testing.T) {
	e := nuevoEntorno(t, true)
	almacen := e.rubro("Almacén")
	catAlmacen := e.categoria("Almacén", "Almacén")
	yerba := e.sinMarca("4001", "Yerba Playadito 1kg")
	leche := e.sinMarca("4002", "Leche entera 1L")
	galletitas := e.sinMarca("4003", "Galletitas Criollitas")
	e.reloj.Avanzar(time.Hour)
	ahora := e.reloj.Ahora().UTC().Truncate(time.Millisecond)

	res := e.aplicar(
		conMarca(conCategoria(cambio(yerba), catAlmacen), "Playadito"),
		conNueva(cambio(leche), almacen, "Lácteos"),
	)
	if !reflect.DeepEqual(res.Aplicados, []int64{yerba.ID, leche.ID}) || len(res.Rechazados) != 0 {
		t.Fatalf("resultado = %+v; quiero aplicados %d y %d", res, yerba.ID, leche.ID)
	}
	if len(res.CategoriasCreadas) != 1 {
		t.Fatalf("categorías creadas = %+v; quiero 1 (Lácteos)", res.CategoriasCreadas)
	}
	nueva := res.CategoriasCreadas[0]
	if nueva.ID <= 0 || nueva.RubroID != almacen || nueva.Nombre != "Lácteos" || nueva.MargenObjetivoPB != 3000 || !nueva.Activo {
		t.Errorf("categoría creada = %+v; quiero Almacén/Lácteos activa con 3000 pb", nueva)
	}
	if got := e.contar("SELECT count(*) FROM categoria WHERE id = ? AND rubro_id = ? AND nombre = 'Lácteos' AND margen_objetivo_pb = 3000 AND deleted_at IS NULL",
		nueva.ID, almacen); got != 1 {
		t.Errorf("la categoría Lácteos no está en la base como se devolvió")
	}

	y := e.leer(yerba.ID)
	if y.CategoriaID != catAlmacen || marcaDe(y) != "Playadito" || !y.UpdatedAt.Equal(ahora) {
		t.Errorf("yerba = categoría %d, marca %q, updated_at %v; quiero %d, Playadito, %v", y.CategoriaID, marcaDe(y), y.UpdatedAt, catAlmacen, ahora)
	}
	if !reflect.DeepEqual(y.Precios(), yerba.Precios()) || y.Nombre != yerba.Nombre || !y.PrecioActualizadoEn.Equal(yerba.PrecioActualizadoEn) {
		t.Errorf("la yerba cambió algo más que categoría y marca: %+v", y)
	}
	l := e.leer(leche.ID)
	if l.CategoriaID != nueva.ID || l.Marca != nil {
		t.Errorf("leche = categoría %d, marca %v; quiero %d sin marca", l.CategoriaID, l.Marca, nueva.ID)
	}
	e.intacto(galletitas)
}

// RF-62, no bloqueante 9: la misma categoría nueva en dos ítems se crea una vez.
func TestAplicar_CategoriaNuevaUnaVez(t *testing.T) {
	e := nuevoEntorno(t, true)
	almacen := e.rubro("Almacén")
	leche := e.sinMarca("4002", "Leche entera 1L")
	yogur := e.sinMarca("4004", "Yogur bebible 1L")
	antes := e.contar("SELECT count(*) FROM categoria")

	res := e.aplicar(conNueva(cambio(leche), almacen, "Lácteos"), conNueva(cambio(yogur), almacen, "  LÁCTEOS "))
	if len(res.Aplicados) != 2 || len(res.CategoriasCreadas) != 1 {
		t.Fatalf("resultado = %+v; quiero 2 aplicados y 1 categoría creada", res)
	}
	if n := e.contar("SELECT count(*) FROM categoria"); n != antes+1 {
		t.Errorf("categorías = %d; quiero %d (una sola nueva)", n, antes+1)
	}
	id := res.CategoriasCreadas[0].ID
	if e.leer(leche.ID).CategoriaID != id || e.leer(yogur.ID).CategoriaID != id {
		t.Error("los dos productos no quedaron en la misma categoría nueva")
	}
	if e.contar("SELECT count(*) FROM categoria WHERE id = ? AND margen_objetivo_pb = 3000", id) != 1 {
		t.Error("la categoría nueva no tiene margen 3000 pb")
	}

	t.Run("mismo nombre en otro rubro es otra categoría", func(t *testing.T) {
		queso := e.sinMarca("4005", "Queso cremoso")
		res := e.aplicar(conNueva(cambio(queso), e.rubro("Fiambrería"), "Lácteos"))
		if len(res.CategoriasCreadas) != 1 || res.CategoriasCreadas[0].ID == id || res.CategoriasCreadas[0].RubroID != e.rubro("Fiambrería") {
			t.Errorf("resultado = %+v; quiero una Lácteos nueva en Fiambrería", res)
		}
	})
}

// RF-62: una categoría nueva con el nombre de una activa del rubro la
// reutiliza; una de baja con ese nombre no se reactiva: se crea otra.
func TestAplicar_ReutilizaActiva(t *testing.T) {
	e := nuevoEntorno(t, true)
	almacen := e.rubro("Almacén")
	catAlmacen := e.categoria("Almacén", "Almacén")
	leche := e.sinMarca("4002", "Leche entera 1L")
	antes := e.contar("SELECT count(*) FROM categoria")

	res := e.aplicar(conNueva(cambio(leche), almacen, "ALMACÉN"))
	if len(res.Aplicados) != 1 || len(res.CategoriasCreadas) != 0 {
		t.Fatalf("resultado = %+v; quiero aplicado sin crear categorías", res)
	}
	if e.leer(leche.ID).CategoriaID != catAlmacen {
		t.Error("no quedó en la categoría Almacén existente")
	}
	if n := e.contar("SELECT count(*) FROM categoria"); n != antes {
		t.Errorf("categorías = %d; quiero %d", n, antes)
	}

	t.Run("de baja no se reutiliza", func(t *testing.T) {
		vieja, err := e.svc.CrearCategoria(t.Context(), dominio.DatosCategoria{RubroID: almacen, Nombre: "Viejas", MargenObjetivoPB: 2500})
		if err != nil {
			t.Fatal(err)
		}
		if err := e.svc.BajaCategoria(t.Context(), vieja.ID); err != nil {
			t.Fatal(err)
		}
		yerba := e.sinMarca("4001", "Yerba Playadito 1kg")
		res := e.aplicar(conNueva(cambio(yerba), almacen, "Viejas"))
		if len(res.Aplicados) != 1 || len(res.CategoriasCreadas) != 1 || res.CategoriasCreadas[0].ID == vieja.ID {
			t.Fatalf("resultado = %+v; quiero una «Viejas» nueva (no la de baja %d)", res, vieja.ID)
		}
		if e.contar("SELECT count(*) FROM categoria WHERE id = ? AND deleted_at IS NOT NULL", vieja.ID) != 1 {
			t.Error("se reactivó la categoría de baja")
		}
	})
}

// RF-62, no bloqueante 11: si el producto cambió desde la sugerencia, no se
// aplica y se avisa; los demás sí. Una categoría nueva que nadie usa no se crea.
func TestAplicar_Cambiado(t *testing.T) {
	e := nuevoEntorno(t, true)
	almacen := e.rubro("Almacén")
	catAlmacen := e.categoria("Almacén", "Almacén")
	yerba := e.sinMarca("4001", "Yerba Playadito 1kg")
	leche := e.sinMarca("4002", "Leche entera 1L")
	conPlayadito := e.crear(e.yerba("4003")) // marca Playadito
	galletitas := e.sinMarca("4004", "Galletitas Criollitas")
	categoriasAntes := e.contar("SELECT count(*) FROM categoria")

	catVieja := cambio(yerba)
	catVieja.CategoriaIDActual = catAlmacen // en la base está en General
	marcaVieja := cambio(leche)
	marcaVieja.MarcaActual = "La Serenísima" // en la base no tiene marca
	sinMarcaVieja := cambio(conPlayadito)
	sinMarcaVieja.MarcaActual = "" // en la base dice Playadito

	res := e.aplicar(
		conCategoria(catVieja, catAlmacen),
		conNueva(marcaVieja, almacen, "Lácteos"),
		conMarca(conCategoria(sinMarcaVieja, catAlmacen), "Otra"),
		conCategoria(cambio(galletitas), catAlmacen),
	)
	if !reflect.DeepEqual(res.Aplicados, []int64{galletitas.ID}) {
		t.Errorf("aplicados = %v; quiero solo %d", res.Aplicados, galletitas.ID)
	}
	if len(res.Rechazados) != 3 {
		t.Fatalf("rechazados = %+v; quiero 3", res.Rechazados)
	}
	for i, p := range []dominio.Producto{yerba, leche, conPlayadito} {
		r := res.Rechazados[i]
		if r.ProductoID != p.ID || r.Motivo != dominio.MotivoCambiado || r.Mensaje != msjCambiado {
			t.Errorf("rechazo %d = %+v; quiero %d %q %q", i, r, p.ID, dominio.MotivoCambiado, msjCambiado)
		}
		e.intacto(p)
	}
	if len(res.CategoriasCreadas) != 0 || e.contar("SELECT count(*) FROM categoria") != categoriasAntes {
		t.Errorf("se creó una categoría que ningún producto usa: %+v", res.CategoriasCreadas)
	}
}

// RF-62, no bloqueante 11: ítems inválidos se informan y no se aplican; el
// resto del lote sí.
func TestAplicar_Invalidos(t *testing.T) {
	type preparar func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto)
	casos := []struct {
		nombre string
		prep   preparar
	}{
		{"producto de baja", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			p := e.sinMarca("4010", "Fideos")
			if err := e.svc.BajaProducto(e.t.Context(), p.ID); err != nil {
				e.t.Fatal(err)
			}
			p = e.leer(p.ID)
			return conCategoria(cambio(p), e.categoria("Almacén", "Almacén")), &p
		}},
		{"genérico", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			p := e.leer(e.generico("05"))
			return conCategoria(cambio(p), e.categoria("Almacén", "General")), &p
		}},
		{"categoría inexistente", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			p := e.sinMarca("4010", "Fideos")
			return conCategoria(cambio(p), 99999), &p
		}},
		{"categoría de baja", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			c, err := e.svc.CrearCategoria(e.t.Context(), dominio.DatosCategoria{RubroID: e.rubro("Almacén"), Nombre: "Viejas", MargenObjetivoPB: 3000})
			if err != nil {
				e.t.Fatal(err)
			}
			if err := e.svc.BajaCategoria(e.t.Context(), c.ID); err != nil {
				e.t.Fatal(err)
			}
			p := e.sinMarca("4010", "Fideos")
			return conCategoria(cambio(p), c.ID), &p
		}},
		{"categoría nueva en rubro de baja", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			r, err := e.svc.CrearRubro(e.t.Context(), "Kiosco")
			if err != nil {
				e.t.Fatal(err)
			}
			if err := e.svc.BajaRubro(e.t.Context(), r.ID); err != nil {
				e.t.Fatal(err)
			}
			p := e.sinMarca("4010", "Fideos")
			return conNueva(cambio(p), r.ID, "Golosinas"), &p
		}},
		{"categoría nueva en rubro inexistente", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			p := e.sinMarca("4010", "Fideos")
			return conNueva(cambio(p), 99999, "Golosinas"), &p
		}},
		{"categoría nueva sin nombre", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			p := e.sinMarca("4010", "Fideos")
			return conNueva(cambio(p), e.rubro("Almacén"), "   "), &p
		}},
		{"categoría nueva de 101 letras", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			p := e.sinMarca("4010", "Fideos")
			return conNueva(cambio(p), e.rubro("Almacén"), strings.Repeat("ñ", 101)), &p
		}},
		{"marca de 61 letras", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			p := e.sinMarca("4010", "Fideos")
			return conMarca(conCategoria(cambio(p), e.categoria("Almacén", "Almacén")), strings.Repeat("ñ", 61)), &p
		}},
		{"sin cambios (misma categoría, sin marca)", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			p := e.sinMarca("4010", "Fideos")
			return conCategoria(cambio(p), p.CategoriaID), &p
		}},
		{"sin cambios (misma categoría y marca)", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			p := e.crear(e.yerba("4010"))
			return conMarca(conCategoria(cambio(p), p.CategoriaID), "Playadito"), &p
		}},
		{"categoria_id y categoria_nueva juntos", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			p := e.sinMarca("4010", "Fideos")
			return conNueva(conCategoria(cambio(p), e.categoria("Almacén", "Almacén")), e.rubro("Almacén"), "Pastas"), &p
		}},
		{"ninguno", func(e *entorno) (dominio.CambioCategorizacion, *dominio.Producto) {
			p := e.sinMarca("4010", "Fideos")
			return cambio(p), &p
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t, true)
			bueno := e.sinMarca("4001", "Yerba Playadito 1kg")
			item, antes := c.prep(e)
			categorias := e.contar("SELECT count(*) FROM categoria")

			res := e.aplicar(item, conCategoria(cambio(bueno), e.categoria("Almacén", "Almacén")))
			if !reflect.DeepEqual(res.Aplicados, []int64{bueno.ID}) {
				t.Errorf("aplicados = %v; quiero solo el bueno %d", res.Aplicados, bueno.ID)
			}
			if len(res.Rechazados) != 1 || res.Rechazados[0].ProductoID != antes.ID ||
				res.Rechazados[0].Motivo != dominio.MotivoInvalido || strings.TrimSpace(res.Rechazados[0].Mensaje) == "" {
				t.Errorf("rechazados = %+v; quiero %d invalido con mensaje", res.Rechazados, antes.ID)
			}
			if len(res.CategoriasCreadas) != 0 || e.contar("SELECT count(*) FROM categoria") != categorias {
				t.Errorf("se creó una categoría: %+v", res.CategoriasCreadas)
			}
			e.intacto(*antes)
		})
	}

	t.Run("producto inexistente", func(t *testing.T) {
		e := nuevoEntorno(t, true)
		res := e.aplicar(dominio.CambioCategorizacion{ProductoID: 99999, CategoriaIDActual: e.categoria("Almacén", "General"),
			CategoriaID: ptr(e.categoria("Almacén", "Almacén"))})
		if len(res.Aplicados) != 0 || len(res.Rechazados) != 1 || res.Rechazados[0].ProductoID != 99999 {
			t.Errorf("resultado = %+v; quiero rechazado", res)
		}
	})
}

// RF-62: marca nil no toca la marca cargada.
func TestAplicar_MarcaNullNoCambia(t *testing.T) {
	e := nuevoEntorno(t, true)
	catAlmacen := e.categoria("Almacén", "Almacén")
	p := e.crear(e.yerba("4001"))
	res := e.aplicar(conCategoria(cambio(p), catAlmacen))
	if len(res.Aplicados) != 1 {
		t.Fatalf("resultado = %+v", res)
	}
	if got := e.leer(p.ID); got.CategoriaID != catAlmacen || marcaDe(got) != "Playadito" {
		t.Errorf("producto = categoría %d, marca %q; quiero %d y Playadito", got.CategoriaID, marcaDe(got), catAlmacen)
	}

	t.Run("solo marca, con la categoría actual", func(t *testing.T) {
		q := e.sinMarca("4002", "Leche entera 1L")
		res := e.aplicar(conMarca(conCategoria(cambio(q), q.CategoriaID), "La Serenísima"))
		if len(res.Aplicados) != 1 {
			t.Fatalf("resultado = %+v", res)
		}
		if got := e.leer(q.ID); got.CategoriaID != q.CategoriaID || marcaDe(got) != "La Serenísima" {
			t.Errorf("producto = %+v", got)
		}
	})
}

// RF-62, no bloqueante 11: un error de base en el medio revierte todo el
// lote, también la categoría nueva.
func TestAplicar_ErrorDeBaseRevierteTodo(t *testing.T) {
	e := nuevoEntorno(t, true)
	almacen := e.rubro("Almacén")
	leche := e.sinMarca("4002", "Leche entera 1L")
	yerba := e.sinMarca("4001", "Yerba Playadito 1kg")
	if _, err := e.base.Escritor().ExecContext(t.Context(), fmt.Sprintf(`CREATE TRIGGER prueba_falla BEFORE UPDATE ON producto
		WHEN NEW.id = %d BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`, yerba.ID)); err != nil {
		t.Fatal(err)
	}
	categorias := e.contar("SELECT count(*) FROM categoria")

	_, err := e.svc.AplicarCategorizacion(t.Context(), []dominio.CambioCategorizacion{
		conNueva(cambio(leche), almacen, "Lácteos"),
		conMarca(conCategoria(cambio(yerba), e.categoria("Almacén", "Almacén")), "Playadito"),
	})
	if err == nil {
		t.Fatal("AplicarCategorizacion = nil; quiero el error de la base")
	}
	e.intacto(leche)
	e.intacto(yerba)
	if n := e.contar("SELECT count(*) FROM categoria"); n != categorias {
		t.Errorf("categorías = %d; quiero %d (la nueva se revierte)", n, categorias)
	}
}

// RN-21, no bloqueante 12: cambiar categoría o marca no deja historial de
// precios ni auditoría, ni toca los precios.
func TestAplicar_SinHistorialNiAuditoria(t *testing.T) {
	e := nuevoEntorno(t, true)
	almacen := e.rubro("Almacén")
	yerba := e.sinMarca("4001", "Yerba Playadito 1kg")
	leche := e.sinMarca("4002", "Leche entera 1L")
	h, a := e.contarRegistro()
	e.reloj.Avanzar(time.Hour)

	res := e.aplicar(
		conMarca(conCategoria(cambio(yerba), e.categoria("Almacén", "Almacén")), "Playadito"),
		conNueva(cambio(leche), almacen, "Lácteos"),
	)
	if len(res.Aplicados) != 2 {
		t.Fatalf("resultado = %+v", res)
	}
	if h2, a2 := e.contarRegistro(); h2 != h || a2 != a {
		t.Errorf("historial %d → %d, auditoría %d → %d; quiero sin filas nuevas", h, h2, a, a2)
	}
	for _, p := range []dominio.Producto{yerba, leche} {
		got := e.leer(p.ID)
		if !reflect.DeepEqual(got.Precios(), p.Precios()) || !got.PrecioActualizadoEn.Equal(p.PrecioActualizadoEn) || got.CostoReal != p.CostoReal {
			t.Errorf("cambiaron los precios de %d: %+v", p.ID, got)
		}
	}
}

// RF-62 (puntos que el plan dejaba abiertos, resueltos por el orquestador):
// marca "" no borra la marca (ítem inválido) y un ítem solo con marca, sin
// categoría, es válido.
func TestAplicar_Marca(t *testing.T) {
	t.Run("marca vacía es inválida y no borra", func(t *testing.T) {
		e := nuevoEntorno(t, true)
		for _, m := range []string{"", "   "} {
			p := e.crear(e.yerba("40" + fmt.Sprint(len(m)+10))) // marca Playadito
			res := e.aplicar(conMarca(cambio(p), m))
			if len(res.Aplicados) != 0 || len(res.Rechazados) != 1 || res.Rechazados[0].Motivo != dominio.MotivoInvalido {
				t.Errorf("marca %q: resultado = %+v; quiero invalido", m, res)
			}
			e.intacto(p)
		}
	})
	t.Run("solo marca, sin categoría", func(t *testing.T) {
		e := nuevoEntorno(t, true)
		p := e.sinMarca("4002", "Leche entera 1L")
		res := e.aplicar(conMarca(cambio(p), "  La Serenísima "))
		if !reflect.DeepEqual(res.Aplicados, []int64{p.ID}) {
			t.Fatalf("resultado = %+v; quiero aplicado", res)
		}
		if got := e.leer(p.ID); got.CategoriaID != p.CategoriaID || marcaDe(got) != "La Serenísima" {
			t.Errorf("producto = categoría %d, marca %q", got.CategoriaID, marcaDe(got))
		}
	})
}

// RF-62: producto repetido, 0 o más de 100 ítems → datos_invalidos sin tocar nada.
func TestAplicar_LoteInvalido(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.sinMarca("4001", "Yerba Playadito 1kg")
	cat := e.categoria("Almacén", "Almacén")
	for nombre, items := range map[string][]dominio.CambioCategorizacion{
		"vacío":    nil,
		"repetido": {conCategoria(cambio(p), cat), conMarca(cambio(p), "Playadito")},
		"101":      make([]dominio.CambioCategorizacion, dominio.MaxItemsCategorizacion+1),
	} {
		t.Run(nombre, func(t *testing.T) {
			_, err := e.svc.AplicarCategorizacion(t.Context(), items)
			if de, ok := errors.AsType[*dominio.Error](err); !ok || de.Codigo != dominio.CodigoDatosInvalidos {
				t.Errorf("AplicarCategorizacion = %v; quiero datos_invalidos", err)
			}
			e.intacto(p)
		})
	}
}
