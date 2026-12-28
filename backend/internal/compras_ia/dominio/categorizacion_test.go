// RF-62 y HU-05 @PC-1 "Categorización asistida": la salida del LLM se valida
// entera antes de mostrarse (plan T-PC1-07, "Reglas de diseño", validación y
// preselección; "Ajustes": producto repetido → sin_sugerencia "invalida").
//   - id fuera del lote: se descarta; id repetido: todas sus filas afuera.
//   - rubro inexistente, categoría vacía o > 100, marca > 60 → "invalida".
//   - producto sin fila → "sin_respuesta".
//   - categoría existente por MismoNombre (sin mayúsculas, con acentos);
//     si no, es nueva (CategoriaID 0).
//   - confianza_pb = pct × 100, recortada a 0–10000.
//   - Preselección: categoría tildada si difiere y la actual es "General";
//     marca tildada si la sugerida no está vacía y la actual sí.
//
// T-PC1-07 (b).
package dominio_test

import (
	"reflect"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/dinero"
)

// Catálogo de prueba: como el inicial (0002) más dos categorías de Almacén.
const generalID int64 = 1

var (
	rubroAlmacen = dominio.RubroCatalogo{ID: 1, Nombre: "Almacén", Categorias: []dominio.CategoriaCatalogo{
		{ID: 1, Nombre: "General"}, {ID: 2, Nombre: "Almacén"}, {ID: 10, Nombre: "Yerbas"}, {ID: 11, Nombre: "Lácteos"},
	}}
	rubroFiambreria = dominio.RubroCatalogo{ID: 2, Nombre: "Fiambrería", Categorias: []dominio.CategoriaCatalogo{
		{ID: 3, Nombre: "Fiambrería"},
	}}
	rubroVerduleria = dominio.RubroCatalogo{ID: 4, Nombre: "Verdulería", Categorias: []dominio.CategoriaCatalogo{
		{ID: 5, Nombre: "Verdulería"},
	}}
	// Panadería (id 3) está dada de baja: no viene en la lista.
	rubrosDePrueba = []dominio.RubroCatalogo{rubroAlmacen, rubroFiambreria, rubroVerduleria}

	yerba = dominio.ProductoCatalogo{ID: 101, Nombre: "Yerba Playadito 1kg", Marca: "", CategoriaID: 1, Categoria: "General", RubroID: 1}
	leche = dominio.ProductoCatalogo{ID: 205, Nombre: "Leche entera 1L", Marca: "La Serenísima", CategoriaID: 1, Categoria: "General", RubroID: 1}
)

func cruda(id, rubro int64, categoria, marca string, pct int) dominio.SugerenciaCruda {
	return dominio.SugerenciaCruda{ProductoID: id, RubroID: rubro, Categoria: categoria, Marca: marca, ConfianzaPct: pct}
}

func sin(id int64, motivo string) dominio.SinSugerencia {
	nombre := yerba.Nombre
	if id == leche.ID {
		nombre = leche.Nombre
	}
	return dominio.SinSugerencia{ProductoID: id, Nombre: nombre, Motivo: motivo}
}

// mismas compara dos listas tratando nil y vacía como iguales.
func mismas[T any](a, b []T) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return reflect.DeepEqual(a, b)
}

// RF-62 HU-05
func TestValidarSugerencias(t *testing.T) {
	lote := []dominio.ProductoCatalogo{yerba, leche}
	// sugYerba arma la sugerencia validada de la yerba (en General, sin marca).
	sugYerba := func(rubroID int64, rubro string, catID int64, cat, marca string, pb dinero.PuntosBasicos) dominio.Sugerencia {
		return dominio.Sugerencia{
			Producto: yerba, RubroID: rubroID, Rubro: rubro, CategoriaID: catID, Categoria: cat, Marca: marca,
			ConfianzaPB: pb, AplicarCategoria: catID != yerba.CategoriaID, AplicarMarca: marca != "",
		}
	}
	lecheSinRespuesta := sin(205, dominio.MotivoSinRespuesta)
	cien := strings.Repeat("ñ", 100)
	sesenta := strings.Repeat("ñ", 60)

	casos := []struct {
		nombre string
		crudas []dominio.SugerenciaCruda
		ok     []dominio.Sugerencia
		sin    []dominio.SinSugerencia
	}{
		{
			nombre: "las dos válidas",
			crudas: []dominio.SugerenciaCruda{
				cruda(101, 1, "Yerbas", "Playadito", 90),
				cruda(205, 1, "Lácteos", "La Serenísima", 75),
			},
			ok: []dominio.Sugerencia{
				sugYerba(1, "Almacén", 10, "Yerbas", "Playadito", 9000),
				{Producto: leche, RubroID: 1, Rubro: "Almacén", CategoriaID: 11, Categoria: "Lácteos", Marca: "La Serenísima",
					ConfianzaPB: 7500, AplicarCategoria: true, AplicarMarca: false},
			},
		},
		{
			nombre: "orden de la respuesta distinto al del lote",
			crudas: []dominio.SugerenciaCruda{
				cruda(205, 1, "Lácteos", "", 75),
				cruda(101, 1, "Yerbas", "", 90),
			},
			ok: []dominio.Sugerencia{
				sugYerba(1, "Almacén", 10, "Yerbas", "", 9000),
				{Producto: leche, RubroID: 1, Rubro: "Almacén", CategoriaID: 11, Categoria: "Lácteos", ConfianzaPB: 7500, AplicarCategoria: true},
			},
		},
		{
			nombre: "producto sin fila → sin_respuesta",
			crudas: nil,
			sin:    []dominio.SinSugerencia{sin(101, dominio.MotivoSinRespuesta), lecheSinRespuesta},
		},
		{
			nombre: "id fuera del lote se descarta",
			crudas: []dominio.SugerenciaCruda{cruda(999, 1, "Yerbas", "", 90), cruda(101, 1, "Yerbas", "", 90), cruda(0, 1, "Yerbas", "", 90)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 10, "Yerbas", "", 9000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "id repetido descarta todas sus filas",
			crudas: []dominio.SugerenciaCruda{
				cruda(101, 1, "Yerbas", "Playadito", 90),
				cruda(205, 1, "Lácteos", "", 75),
				cruda(101, 1, "Almacén", "", 60),
			},
			ok: []dominio.Sugerencia{
				{Producto: leche, RubroID: 1, Rubro: "Almacén", CategoriaID: 11, Categoria: "Lácteos", ConfianzaPB: 7500, AplicarCategoria: true},
			},
			sin: []dominio.SinSugerencia{sin(101, dominio.MotivoInvalida)},
		},
		{
			nombre: "id repetido aunque las filas sean iguales",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "Yerbas", "", 90), cruda(101, 1, "Yerbas", "", 90)},
			sin:    []dominio.SinSugerencia{sin(101, dominio.MotivoInvalida), lecheSinRespuesta},
		},
		{
			nombre: "rubro inexistente",
			crudas: []dominio.SugerenciaCruda{cruda(101, 99, "Yerbas", "", 90)},
			sin:    []dominio.SinSugerencia{sin(101, dominio.MotivoInvalida), lecheSinRespuesta},
		},
		{
			nombre: "rubro dado de baja (no está en la lista)",
			crudas: []dominio.SugerenciaCruda{cruda(101, 3, "Panadería", "", 90)},
			sin:    []dominio.SinSugerencia{sin(101, dominio.MotivoInvalida), lecheSinRespuesta},
		},
		{
			nombre: "rubro cero",
			crudas: []dominio.SugerenciaCruda{cruda(101, 0, "Yerbas", "", 90)},
			sin:    []dominio.SinSugerencia{sin(101, dominio.MotivoInvalida), lecheSinRespuesta},
		},
		{
			nombre: "categoría vacía",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "", "", 90)},
			sin:    []dominio.SinSugerencia{sin(101, dominio.MotivoInvalida), lecheSinRespuesta},
		},
		{
			nombre: "categoría en blanco",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "   ", "", 90)},
			sin:    []dominio.SinSugerencia{sin(101, dominio.MotivoInvalida), lecheSinRespuesta},
		},
		{
			nombre: "categoría nueva de 100 letras",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, cien, "", 90)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 0, cien, "", 9000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "categoría de 101 letras",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, cien+"a", "", 90)},
			sin:    []dominio.SinSugerencia{sin(101, dominio.MotivoInvalida), lecheSinRespuesta},
		},
		{
			nombre: "marca de 60 letras",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "Yerbas", sesenta, 90)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 10, "Yerbas", sesenta, 9000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "marca de 61 letras",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "Yerbas", sesenta+"a", 90)},
			sin:    []dominio.SinSugerencia{sin(101, dominio.MotivoInvalida), lecheSinRespuesta},
		},
		{
			nombre: "categoría y marca se recortan",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "  Yerbas  ", "  Playadito ", 90)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 10, "Yerbas", "Playadito", 9000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "categoría existente sin distinguir mayúsculas",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "YERBAS", "", 90)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 10, "Yerbas", "", 9000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "categoría existente con mayúscula acentuada",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "LÁCTEOS", "", 90)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 11, "Lácteos", "", 9000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "sin acento es otra categoría (nueva)",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "Lacteos", "", 90)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 0, "Lacteos", "", 9000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "nombre parecido es nueva",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "Yerba", "", 90)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 0, "Yerba", "", 9000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "categoría de otro rubro es nueva en el rubro sugerido",
			crudas: []dominio.SugerenciaCruda{cruda(101, 4, "Yerbas", "", 90)},
			ok:     []dominio.Sugerencia{sugYerba(4, "Verdulería", 0, "Yerbas", "", 9000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "confianza negativa → 0",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "Yerbas", "", -5)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 10, "Yerbas", "", 0)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "confianza 0",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "Yerbas", "", 0)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 10, "Yerbas", "", 0)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "confianza 50",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "Yerbas", "", 50)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 10, "Yerbas", "", 5000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "confianza 100",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "Yerbas", "", 100)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 10, "Yerbas", "", 10000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
		{
			nombre: "confianza 150 → 10000",
			crudas: []dominio.SugerenciaCruda{cruda(101, 1, "Yerbas", "", 150)},
			ok:     []dominio.Sugerencia{sugYerba(1, "Almacén", 10, "Yerbas", "", 10000)},
			sin:    []dominio.SinSugerencia{lecheSinRespuesta},
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			ok, sinSug := dominio.ValidarSugerencias(lote, rubrosDePrueba, c.crudas, generalID)
			if !mismas(ok, c.ok) {
				t.Errorf("sugerencias =\n %+v\nquiero\n %+v", ok, c.ok)
			}
			if !mismas(sinSug, c.sin) {
				t.Errorf("sin sugerencia = %+v; quiero %+v", sinSug, c.sin)
			}
		})
	}

	t.Run("lote vacío", func(t *testing.T) {
		ok, sinSug := dominio.ValidarSugerencias(nil, rubrosDePrueba, []dominio.SugerenciaCruda{cruda(101, 1, "Yerbas", "", 90)}, generalID)
		if len(ok) != 0 || len(sinSug) != 0 {
			t.Errorf("= %+v, %+v; quiero nada", ok, sinSug)
		}
	})
	t.Run("no modifica la entrada", func(t *testing.T) {
		l := []dominio.ProductoCatalogo{yerba, leche}
		cr := []dominio.SugerenciaCruda{cruda(101, 1, "  YERBAS ", " Playadito ", 150)}
		copiaCr := append([]dominio.SugerenciaCruda(nil), cr...)
		dominio.ValidarSugerencias(l, rubrosDePrueba, cr, generalID)
		if !reflect.DeepEqual(l, []dominio.ProductoCatalogo{yerba, leche}) || !reflect.DeepEqual(cr, copiaCr) {
			t.Error("ValidarSugerencias modificó el lote o las crudas")
		}
	})
}

// RF-62 HU-05: la preselección nunca pisa un valor ya cargado.
func TestPreseleccion(t *testing.T) {
	enAlmacen := dominio.ProductoCatalogo{ID: 300, Nombre: "Arroz Gallo 1kg", CategoriaID: 2, Categoria: "Almacén", RubroID: 1}
	enGeneral := dominio.ProductoCatalogo{ID: 300, Nombre: "Arroz Gallo 1kg", CategoriaID: 1, Categoria: "General", RubroID: 1}
	conMarca := func(p dominio.ProductoCatalogo, m string) dominio.ProductoCatalogo { p.Marca = m; return p }

	casos := []struct {
		nombre                     string
		producto                   dominio.ProductoCatalogo
		cruda                      dominio.SugerenciaCruda
		aplicarCategoria, aplicarM bool
	}{
		{"General → otra existente: tildada", enGeneral, cruda(300, 1, "Almacén", "", 80), true, false},
		{"General → nueva: tildada", enGeneral, cruda(300, 1, "Arroces", "", 80), true, false},
		{"General → otro rubro: tildada", enGeneral, cruda(300, 4, "Verdulería", "", 80), true, false},
		{"General → General: destildada", enGeneral, cruda(300, 1, "general", "", 80), false, false},
		{"no General → otra: destildada", enAlmacen, cruda(300, 1, "Yerbas", "", 80), false, false},
		{"no General → nueva: destildada", enAlmacen, cruda(300, 1, "Arroces", "", 80), false, false},
		{"no General → la misma: destildada", enAlmacen, cruda(300, 1, "Almacén", "", 80), false, false},
		{"marca vacía → nueva: tildada", enAlmacen, cruda(300, 1, "Almacén", "Gallo", 80), false, true},
		{"marca vacía → vacía: destildada", enGeneral, cruda(300, 1, "Almacén", "", 80), true, false},
		{"marca cargada → otra: destildada", conMarca(enGeneral, "Molinos"), cruda(300, 1, "Almacén", "Gallo", 80), true, false},
		{"marca cargada → igual: destildada", conMarca(enGeneral, "Gallo"), cruda(300, 1, "Almacén", "Gallo", 80), true, false},
		{"marca cargada → vacía: destildada", conMarca(enGeneral, "Gallo"), cruda(300, 1, "Almacén", "", 80), true, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			ok, sinSug := dominio.ValidarSugerencias([]dominio.ProductoCatalogo{c.producto}, rubrosDePrueba,
				[]dominio.SugerenciaCruda{c.cruda}, generalID)
			if len(ok) != 1 || len(sinSug) != 0 {
				t.Fatalf("= %+v, %+v; quiero una sugerencia", ok, sinSug)
			}
			if ok[0].Producto != c.producto {
				t.Errorf("Producto = %+v; quiero el del lote %+v", ok[0].Producto, c.producto)
			}
			if ok[0].AplicarCategoria != c.aplicarCategoria || ok[0].AplicarMarca != c.aplicarM {
				t.Errorf("aplicar categoría/marca = %v/%v; quiero %v/%v",
					ok[0].AplicarCategoria, ok[0].AplicarMarca, c.aplicarCategoria, c.aplicarM)
			}
		})
	}
}
