// RF-14 (la oferta es una entidad con reglas por tipo), huecos 5 y 6 del
// análisis (descuento fijo o porcentaje, productos admitidos), RN-25 (margen
// mínimo 0..10000 pb), RNF-12: pruebas puras de tabla del dominio ofertas.
// T-PC5-01, tanda 1 (hoy fallan: el paquete no existe).
//
// Contrato que asumen estas pruebas (backend/internal/ofertas/dominio/{oferta,piso,errores}.go):
//
//	type Error struct{ Codigo, Mensaje string }   // Error() = Codigo + ": " + Mensaje
//	const CodigoDatosInvalidos = "datos_invalidos"
//
//	type TipoOferta string // TipoPrecio="PRECIO", TipoCantidad="CANTIDAD", TipoCombo="COMBO", TipoCruzada="CRUZADA"
//	type Rol string        // RolItem="ITEM", RolDisparador="DISPARADOR", RolComplemento="COMPLEMENTO"
//	const (TipoProductoNormal = "NORMAL"; TipoProductoPesable = "PESABLE"; TipoProductoPrecioLibre = "PRECIO_LIBRE")
//
//	type ItemOferta struct {
//		ProductoID           int64
//		Nombre               string
//		Rol                  Rol
//		CantidadMilesimas    dinero.Milesimas // unidades (1000 = 1) o gramos (pesable: 1 = 1 g)
//		TipoProducto         string           // TipoProducto*
//		PrecioNormalCentavos dinero.Centavos  // por unidad o por kg
//		CostoCentavos        dinero.Centavos  // por unidad o por kg; vale solo si CostoReal
//		CostoReal            bool
//		MargenEstimadoPB     dinero.PuntosBasicos // margen del producto o de su categoría (RN-17)
//	}
//	type Oferta struct { // ceros = ausente
//		Titulo            string
//		Tipo              TipoOferta
//		PrecioCentavos    dinero.Centavos      // PRECIO, CANTIDAD (por N unidades), COMBO
//		CantidadMinima    int64                // CANTIDAD: N
//		DescuentoCentavos dinero.Centavos      // CRUZADA, por juego
//		DescuentoPB       dinero.PuntosBasicos // CRUZADA, 1..9999
//		MargenMinimoPB    dinero.PuntosBasicos
//		VigenciaDesde     time.Time
//		VigenciaHasta     time.Time
//		Items             []ItemOferta
//	}
//	// Valida la forma por tipo (sin tocar la base). Devuelve *Error datos_invalidos
//	// con el primer mensaje que corresponda, o nil.
//	func (o Oferta) Validar() error
//
// Piso y simulador: ver piso_test.go.
package dominio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

var (
	desde = time.Date(2026, 12, 15, 3, 0, 0, 0, time.UTC)
	hasta = time.Date(2026, 12, 31, 2, 59, 59, 0, time.UTC)
)

func itemNormal(id int64, rol dominio.Rol, cant int64, precio int64) dominio.ItemOferta {
	return dominio.ItemOferta{ProductoID: id, Nombre: "P", Rol: rol, CantidadMilesimas: dinero.Milesimas(cant),
		TipoProducto: dominio.TipoProductoNormal, PrecioNormalCentavos: dinero.Centavos(precio), CostoReal: true}
}

func baseOferta(tipo dominio.TipoOferta) dominio.Oferta {
	o := dominio.Oferta{Titulo: "Oferta", Tipo: tipo, MargenMinimoPB: 1500, VigenciaDesde: desde, VigenciaHasta: hasta}
	switch tipo {
	case dominio.TipoPrecio:
		o.PrecioCentavos = 180_000
		o.Items = []dominio.ItemOferta{itemNormal(50, dominio.RolItem, 1000, 200_000)}
	case dominio.TipoCantidad:
		o.PrecioCentavos, o.CantidadMinima = 350_000, 2
		o.Items = []dominio.ItemOferta{itemNormal(50, dominio.RolItem, 1000, 200_000)}
	case dominio.TipoCombo:
		o.PrecioCentavos = 300_001
		o.Items = []dominio.ItemOferta{itemNormal(51, dominio.RolItem, 1000, 180_000), itemNormal(52, dominio.RolItem, 1000, 150_000)}
	case dominio.TipoCruzada:
		o.DescuentoCentavos = 30_000
		queso := itemNormal(61, dominio.RolComplemento, 100, 1_200_000)
		queso.TipoProducto = dominio.TipoProductoPesable
		o.Items = []dominio.ItemOferta{itemNormal(60, dominio.RolDisparador, 1000, 100_000), queso}
	}
	return o
}

// RF-14 huecos 5 y 6: cada tipo valida su forma con el mensaje exacto del contrato.
func TestOferta_ValidarPorTipo(t *testing.T) {
	casos := []struct {
		nombre string
		tipo   dominio.TipoOferta
		mutar  func(o *dominio.Oferta)
		quiere string // "" = válida
	}{
		{"PRECIO válida", dominio.TipoPrecio, func(o *dominio.Oferta) {}, ""},
		{"CANTIDAD válida", dominio.TipoCantidad, func(o *dominio.Oferta) {}, ""},
		{"COMBO válido", dominio.TipoCombo, func(o *dominio.Oferta) {}, ""},
		{"CRUZADA válida con pesable de complemento", dominio.TipoCruzada, func(o *dominio.Oferta) {}, ""},
		{"CRUZADA válida en porcentaje", dominio.TipoCruzada, func(o *dominio.Oferta) { o.DescuentoCentavos, o.DescuentoPB = 0, 1000 }, ""},
		{"CRUZADA con descuento igual al complemento ($1.200) es válida", dominio.TipoCruzada, func(o *dominio.Oferta) { o.DescuentoCentavos = 120_000 }, ""},
		{"margen 0 es válido", dominio.TipoPrecio, func(o *dominio.Oferta) { o.MargenMinimoPB = 0 }, ""},
		{"margen 10000 es válido", dominio.TipoPrecio, func(o *dominio.Oferta) { o.MargenMinimoPB = 10_000 }, ""},

		{"sin título", dominio.TipoPrecio, func(o *dominio.Oferta) { o.Titulo = "   " }, "Poné un título."},
		{"tipo inválido", dominio.TipoPrecio, func(o *dominio.Oferta) { o.Tipo = "OTRA" }, "Elegí un tipo de oferta válido."},
		{"vigencia que termina cuando empieza", dominio.TipoPrecio, func(o *dominio.Oferta) { o.VigenciaHasta = o.VigenciaDesde }, "La vigencia tiene que terminar después de empezar."},
		{"vigencia al revés", dominio.TipoPrecio, func(o *dominio.Oferta) { o.VigenciaHasta = o.VigenciaDesde.Add(-time.Hour) }, "La vigencia tiene que terminar después de empezar."},
		{"margen negativo", dominio.TipoPrecio, func(o *dominio.Oferta) { o.MargenMinimoPB = -1 }, "El margen mínimo va de 0 a 10000."},
		{"margen 10001", dominio.TipoPrecio, func(o *dominio.Oferta) { o.MargenMinimoPB = 10_001 }, "El margen mínimo va de 0 a 10000."},

		{"PRECIO con dos productos", dominio.TipoPrecio, func(o *dominio.Oferta) { o.Items = append(o.Items, itemNormal(51, dominio.RolItem, 1000, 100)) }, "Una oferta de precio lleva un solo producto."},
		{"PRECIO sin productos", dominio.TipoPrecio, func(o *dominio.Oferta) { o.Items = nil }, "Una oferta de precio lleva un solo producto."},
		{"PRECIO en $0", dominio.TipoPrecio, func(o *dominio.Oferta) { o.PrecioCentavos = 0 }, "El precio de la oferta tiene que ser mayor a $0."},
		{"PRECIO con descuento cargado", dominio.TipoPrecio, func(o *dominio.Oferta) { o.DescuentoCentavos = 100 }, "Indicá el descuento en pesos o en porcentaje, no los dos."},

		// L1: sin esto frenaba recién la base y daba «Algo falló».
		{"PRECIO con cantidad mínima cargada", dominio.TipoPrecio, func(o *dominio.Oferta) { o.CantidadMinima = 1 }, "La cantidad mínima solo va en una oferta por cantidad."},
		{"PRECIO con cantidad mínima negativa", dominio.TipoPrecio, func(o *dominio.Oferta) { o.CantidadMinima = -1 }, "La cantidad mínima solo va en una oferta por cantidad."},
		{"COMBO con cantidad mínima cargada", dominio.TipoCombo, func(o *dominio.Oferta) { o.CantidadMinima = 2 }, "La cantidad mínima solo va en una oferta por cantidad."},
		{"CRUZADA con cantidad mínima cargada", dominio.TipoCruzada, func(o *dominio.Oferta) { o.CantidadMinima = 2 }, "La cantidad mínima solo va en una oferta por cantidad."},

		{"CANTIDAD con 1 unidad mínima", dominio.TipoCantidad, func(o *dominio.Oferta) { o.CantidadMinima = 1 }, "Una oferta por cantidad lleva un producto y 2 o más unidades."},
		{"CANTIDAD con dos productos", dominio.TipoCantidad, func(o *dominio.Oferta) { o.Items = append(o.Items, itemNormal(51, dominio.RolItem, 1000, 100)) }, "Una oferta por cantidad lleva un producto y 2 o más unidades."},
		{"CANTIDAD con cantidad desmedida", dominio.TipoCantidad, func(o *dominio.Oferta) { o.CantidadMinima = 1 << 62 }, "Esa cantidad es demasiado grande."},
		{"CANTIDAD en $0", dominio.TipoCantidad, func(o *dominio.Oferta) { o.PrecioCentavos = 0 }, "El precio de la oferta tiene que ser mayor a $0."},

		{"COMBO con un solo producto", dominio.TipoCombo, func(o *dominio.Oferta) { o.Items = o.Items[:1] }, "Un combo lleva al menos dos productos distintos."},
		{"COMBO con el mismo producto dos veces", dominio.TipoCombo, func(o *dominio.Oferta) { o.Items[1].ProductoID = o.Items[0].ProductoID }, "Un combo lleva al menos dos productos distintos."},
		{"COMBO en $0", dominio.TipoCombo, func(o *dominio.Oferta) { o.PrecioCentavos = 0 }, "El precio de la oferta tiene que ser mayor a $0."},
		{"COMBO con un pesable", dominio.TipoCombo, func(o *dominio.Oferta) { o.Items[1].TipoProducto = dominio.TipoProductoPesable }, "Los productos por peso solo van en una oferta de precio o en una venta cruzada."},
		{"CANTIDAD con un pesable", dominio.TipoCantidad, func(o *dominio.Oferta) { o.Items[0].TipoProducto = dominio.TipoProductoPesable }, "Los productos por peso solo van en una oferta de precio o en una venta cruzada."},

		{"CRUZADA sin disparador", dominio.TipoCruzada, func(o *dominio.Oferta) { o.Items = o.Items[1:] }, "Una venta cruzada lleva al menos un disparador y un complemento."},
		{"CRUZADA sin complemento", dominio.TipoCruzada, func(o *dominio.Oferta) { o.Items = o.Items[:1] }, "Una venta cruzada lleva al menos un disparador y un complemento."},
		{"CRUZADA con los dos descuentos", dominio.TipoCruzada, func(o *dominio.Oferta) { o.DescuentoPB = 1000 }, "Indicá el descuento en pesos o en porcentaje, no los dos."},
		{"CRUZADA sin descuento", dominio.TipoCruzada, func(o *dominio.Oferta) { o.DescuentoCentavos = 0 }, "Indicá el descuento en pesos o en porcentaje, no los dos."},
		{"CRUZADA con descuento mayor al complemento ($1.200,01)", dominio.TipoCruzada, func(o *dominio.Oferta) { o.DescuentoCentavos = 120_001 }, "El descuento no puede ser mayor que el precio del complemento."},
		{"CRUZADA con precio fijo cargado", dominio.TipoCruzada, func(o *dominio.Oferta) { o.PrecioCentavos = 100 }, "Indicá el descuento en pesos o en porcentaje, no los dos."},

		{"producto de precio libre", dominio.TipoPrecio, func(o *dominio.Oferta) { o.Items[0].TipoProducto = dominio.TipoProductoPrecioLibre }, "Un producto de precio libre no puede ir en una oferta."},
		{"precio libre en una cruzada", dominio.TipoCruzada, func(o *dominio.Oferta) { o.Items[0].TipoProducto = dominio.TipoProductoPrecioLibre }, "Un producto de precio libre no puede ir en una oferta."},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			o := baseOferta(c.tipo)
			c.mutar(&o)
			err := o.Validar()
			if c.quiere == "" {
				if err != nil {
					t.Fatalf("tenía que ser válida: %v", err)
				}
				return
			}
			var e *dominio.Error
			if !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos || e.Mensaje != c.quiere {
				t.Fatalf("err = %v; quiero datos_invalidos %q", err, c.quiere)
			}
		})
	}
}
