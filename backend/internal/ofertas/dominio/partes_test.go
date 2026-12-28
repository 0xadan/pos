// RF-16, CP-73 (T-PC6-18, tanda 1): partes de un cartel de oferta calculadas al centavo.
//
// API que se prueba (ofertas/dominio, partes.go y presentacion.go):
//
//	type EntradaPartes struct { OfertaID int64; Oferta Oferta; Estado string; ActualizadaEn, Ahora time.Time; Comercio string; Zona *time.Location }
//	func ArmarPartes(e EntradaPartes) (PartesCartel, error)
//	func Version(p PartesCartel) string          // 16 hex; no mira p.Version
//	func VersionLista(versiones []string) string // 16 hex
//	func Presentacion(contenidoMilesimas int64, unidad string) string
package dominio_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

var ahoraPartes = utc("2026-12-22T15:00:00Z")

func itemP(id int64, nombre string, normal int64, cant dinero.Milesimas) dominio.ItemOferta {
	return dominio.ItemOferta{ProductoID: id, Nombre: nombre, Rol: dominio.RolItem, CantidadMilesimas: cant,
		TipoProducto: dominio.TipoProductoNormal, PrecioNormalCentavos: dinero.Centavos(normal)}
}

func entrada(t *testing.T, o dominio.Oferta) dominio.EntradaPartes {
	t.Helper()
	if o.VigenciaDesde.IsZero() {
		o.VigenciaDesde, o.VigenciaHasta = utc("2026-12-20T03:00:00Z"), utc("2026-12-31T03:00:00Z")
	}
	o.Titulo = "Oferta de prueba"
	return dominio.EntradaPartes{OfertaID: 7, Oferta: o, Estado: "ACTIVA", ActualizadaEn: utc("2026-12-19T12:00:00Z"),
		Ahora: ahoraPartes, Comercio: "Almacén Don Pepe", Zona: zonaBA(t)}
}

func armar(t *testing.T, e dominio.EntradaPartes) dominio.PartesCartel {
	t.Helper()
	p, err := dominio.ArmarPartes(e)
	if err != nil {
		t.Fatalf("ArmarPartes: %v", err)
	}
	return p
}

func ent(v int64) *int64 { return &v }

func igualEnt(a, b *int64) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }

// RF-16 T-PC5-03 (decisión 11b): cada producto trae su precio normal y su importe (precio × cantidad,
// mitad lejos de cero), también en CRUZADA y PRECIO.
func TestPartesCartel_PrecioPorProducto(t *testing.T) {
	pesable := func(precio int64, gramos dinero.Milesimas) dominio.ItemOferta {
		it := itemP(1, "Jamón", precio, gramos)
		it.TipoProducto = dominio.TipoProductoPesable
		return it
	}
	casos := []struct {
		nombre          string
		o               dominio.Oferta
		precio, importe int64
	}{
		{"pesable 100 g", dominio.Oferta{Tipo: dominio.TipoCombo, PrecioCentavos: 100000, Items: []dominio.ItemOferta{pesable(1200000, 100)}}, 1200000, 120000},
		{"pesable 123 g redondea", dominio.Oferta{Tipo: dominio.TipoCombo, PrecioCentavos: 100000, Items: []dominio.ItemOferta{pesable(1234567, 123)}}, 1234567, 151852},
		{"unidad x2", dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 100000, Items: []dominio.ItemOferta{itemP(1, "Yerba", 150000, 2000)}}, 150000, 300000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := armar(t, entrada(t, c.o))
			if g := p.Productos[0]; g.PrecioNormalCentavos != c.precio || g.ImporteCentavos != c.importe {
				t.Errorf("precio %d e importe %d; quiero %d y %d", g.PrecioNormalCentavos, g.ImporteCentavos, c.precio, c.importe)
			}
		})
	}
	t.Run("CRUZADA", func(t *testing.T) {
		disp, comp := itemP(1, "Fideos", 100000, 1000), itemP(2, "Salsa", 50000, 3000)
		disp.Rol, comp.Rol = dominio.RolDisparador, dominio.RolComplemento
		p := armar(t, entrada(t, dominio.Oferta{Tipo: dominio.TipoCruzada, DescuentoPB: 1500, Items: []dominio.ItemOferta{disp, comp}}))
		if p.Productos[0].PrecioNormalCentavos != 100000 || p.Productos[0].ImporteCentavos != 100000 ||
			p.Productos[1].PrecioNormalCentavos != 50000 || p.Productos[1].ImporteCentavos != 150000 {
			t.Errorf("productos = %+v", p.Productos)
		}
	})
}

// RF-16 CP-73: antes, ahorro, porcentaje (para abajo) y cada una de los cuatro tipos.
func TestPartesCartel_CuatroTipos(t *testing.T) {
	casos := []struct {
		nombre                              string
		o                                   dominio.Oferta
		banda                               string
		precio, antes, ahorro, pct, cadaUna *int64
	}{
		{"PRECIO $800 sobre $1.000", dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 80000,
			Items: []dominio.ItemOferta{itemP(1, "Fideos", 100000, 1000)}}, "OFERTA", ent(80000), ent(100000), ent(20000), ent(20), nil},
		{"CANTIDAD 3 x $2.500 sobre $1.000", dominio.Oferta{Tipo: dominio.TipoCantidad, CantidadMinima: 3, PrecioCentavos: 250000,
			Items: []dominio.ItemOferta{itemP(1, "Fideos", 100000, 1000)}}, "LLEVANDO 3", ent(250000), ent(300000), ent(50000), ent(16), ent(83333)},
		{"33,99 % baja a 33", dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 6601,
			Items: []dominio.ItemOferta{itemP(1, "Chicle", 10000, 1000)}}, "OFERTA", ent(6601), ent(10000), ent(3399), ent(33), nil},
		{"COMBO $1.500 sobre $1.000 + 2 x $500", dominio.Oferta{Tipo: dominio.TipoCombo, PrecioCentavos: 150000,
			Items: []dominio.ItemOferta{itemP(1, "Fideos", 100000, 1000), itemP(2, "Salsa", 50000, 2000)}}, "COMBO", ent(150000), ent(200000), ent(50000), ent(25), nil},
		{"precio igual al normal: sin antes, ahorro ni %", dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 100000,
			Items: []dominio.ItemOferta{itemP(1, "Fideos", 100000, 1000)}}, "OFERTA", ent(100000), nil, nil, nil, nil},
		{"precio sobre el normal: sin antes, ahorro ni %", dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 120000,
			Items: []dominio.ItemOferta{itemP(1, "Fideos", 100000, 1000)}}, "OFERTA", ent(120000), nil, nil, nil, nil},
		{"ahorro de 0,5 %: sin %, con antes y ahorro", dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 995000,
			Items: []dominio.ItemOferta{itemP(1, "Heladera", 1000000, 1000)}}, "OFERTA", ent(995000), ent(1000000), ent(5000), nil, nil},
		{"CANTIDAD sin ahorro conserva cada una", dominio.Oferta{Tipo: dominio.TipoCantidad, CantidadMinima: 2, PrecioCentavos: 200000,
			Items: []dominio.ItemOferta{itemP(1, "Fideos", 100000, 1000)}}, "LLEVANDO 2", ent(200000), nil, nil, nil, ent(100000)},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := armar(t, entrada(t, c.o))
			if p.Banda != c.banda {
				t.Errorf("banda = %q; quiero %q", p.Banda, c.banda)
			}
			for nombre, par := range map[string][2]*int64{
				"precio": {p.PrecioCentavos, c.precio}, "antes": {p.AntesCentavos, c.antes}, "ahorro": {p.AhorroCentavos, c.ahorro},
				"porcentaje": {p.Porcentaje, c.pct}, "cada una": {p.CadaUnaCentavos, c.cadaUna},
			} {
				if !igualEnt(par[0], par[1]) {
					t.Errorf("%s = %v; quiero %v", nombre, desref(par[0]), desref(par[1]))
				}
			}
			if p.OfertaID != 7 || p.Tipo != string(c.o.Tipo) || p.Estado != "ACTIVA" || p.Comercio != "Almacén Don Pepe" || p.Titulo != "Oferta de prueba" {
				t.Errorf("datos generales = %+v", p)
			}
			if len(p.Version) != 16 {
				t.Errorf("version = %q; quiero 16 hex", p.Version)
			}
		})
	}
	t.Run("CRUZADA: sin precio, antes ni %; condición y descuento tal cual", func(t *testing.T) {
		disp, comp := itemP(1, "Fideos", 100000, 1000), itemP(2, "Salsa", 50000, 1000)
		disp.Rol, comp.Rol = dominio.RolDisparador, dominio.RolComplemento
		p := armar(t, entrada(t, dominio.Oferta{Tipo: dominio.TipoCruzada, DescuentoPB: 1500, Items: []dominio.ItemOferta{disp, comp}}))
		if p.Banda != "PROMO" || p.PrecioCentavos != nil || p.AntesCentavos != nil || p.AhorroCentavos != nil || p.Porcentaje != nil || p.CadaUnaCentavos != nil {
			t.Errorf("CRUZADA con importes: %+v", p)
		}
		if p.DescuentoPB == nil || *p.DescuentoPB != 1500 || p.DescuentoCentavos != nil {
			t.Errorf("descuento = %v pb, %v centavos; quiero 1500 pb", desref(p.DescuentoPB), desref(p.DescuentoCentavos))
		}
		if p.Condicion == nil || *p.Condicion != "Llevando Fideos: 15 % menos en Salsa" {
			t.Errorf("condicion = %v", p.Condicion)
		}
		pesos := armar(t, entrada(t, dominio.Oferta{Tipo: dominio.TipoCruzada, DescuentoCentavos: 20000, Items: []dominio.ItemOferta{disp, comp}}))
		if pesos.DescuentoCentavos == nil || *pesos.DescuentoCentavos != 20000 || pesos.DescuentoPB != nil {
			t.Errorf("descuento en pesos = %v / %v", desref(pesos.DescuentoCentavos), desref(pesos.DescuentoPB))
		}
	})
	t.Run("estado y vigente_ahora", func(t *testing.T) {
		o := dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 80000, Items: []dominio.ItemOferta{itemP(1, "Fideos", 100000, 1000)}}
		e := entrada(t, o)
		if p := armar(t, e); p.Estado != "ACTIVA" || !p.VigenteAhora {
			t.Errorf("activa y en fecha: %q vigente=%v", p.Estado, p.VigenteAhora)
		}
		e.Estado = "BORRADOR"
		if p := armar(t, e); p.VigenteAhora {
			t.Error("un BORRADOR no está vigente")
		}
		e.Estado, e.Ahora = "ACTIVA", utc("2026-12-31T03:00:00Z") // justo en el hasta: ya no vigente
		if p := armar(t, e); p.VigenteAhora {
			t.Error("en el instante del hasta ya no está vigente")
		}
		e.Ahora = utc("2026-12-19T03:00:00Z")
		if p := armar(t, e); p.VigenteAhora {
			t.Error("desde el futuro no está vigente todavía")
		}
	})
}

func desref(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

// RF-16: precio por kilo o litro y por 100 g/ml; una sola línea, solo con contenido neto o pesable.
func TestPartesCartel_PrecioPorUnidad(t *testing.T) {
	con := func(id int64, normal int64, contenido int64, unidad string) dominio.ItemOferta {
		it := itemP(id, "Producto", normal, 1000)
		it.ContenidoMilesimas, it.UnidadContenido = contenido, unidad
		return it
	}
	casos := []struct {
		nombre       string
		o            dominio.Oferta
		unidad       string // "" = null
		porU, por100 int64
		llevando     *int64
		presentacion *string
	}{
		{"sin contenido", dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 80000, Items: []dominio.ItemOferta{itemP(1, "X", 100000, 1000)}}, "", 0, 0, nil, nil},
		{"500 g a $800", dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 80000, Items: []dominio.ItemOferta{con(1, 100000, 500, "G")}},
			"KG", 160000, 16000, nil, ptr("500 g")},
		{"1,5 L a $3.000", dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 300000, Items: []dominio.ItemOferta{con(1, 400000, 1500, "ML")}},
			"L", 200000, 20000, nil, ptr("1,5 L")},
		{"llevando 3 de 500 g a $2.500", dominio.Oferta{Tipo: dominio.TipoCantidad, CantidadMinima: 3, PrecioCentavos: 250000, Items: []dominio.ItemOferta{con(1, 100000, 500, "G")}},
			"KG", 166667, 16667, ptr(int64(3)), ptr("500 g")},
		{"COMBO sin línea", dominio.Oferta{Tipo: dominio.TipoCombo, PrecioCentavos: 150000, Items: []dominio.ItemOferta{con(1, 100000, 500, "G"), con(2, 100000, 500, "G")}}, "", 0, 0, nil, ptr("500 g")},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := armar(t, entrada(t, c.o))
			if c.unidad == "" {
				if p.PrecioUnidad != nil {
					t.Fatalf("precio_unidad = %+v; quiero null", p.PrecioUnidad)
				}
			} else {
				u := p.PrecioUnidad
				if u == nil || u.Unidad != c.unidad || u.PorUnidadCentavos != c.porU || u.Por100Centavos != c.por100 || !igualEnt(u.Llevando, c.llevando) {
					t.Fatalf("precio_unidad = %+v; quiero %s %d / %d llevando %v", u, c.unidad, c.porU, c.por100, desref(c.llevando))
				}
			}
			if got := p.Productos[0].Presentacion; (got == nil) != (c.presentacion == nil) || (got != nil && *got != *c.presentacion) {
				t.Errorf("presentacion = %v; quiero %v", got, c.presentacion)
			}
		})
	}
	t.Run("pesable: por kg es el precio", func(t *testing.T) {
		jamon := dominio.ItemOferta{ProductoID: 1, Nombre: "Jamón", Rol: dominio.RolItem, CantidadMilesimas: 1000, TipoProducto: dominio.TipoProductoPesable, PrecioNormalCentavos: 1500000}
		p := armar(t, entrada(t, dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 1200000, Items: []dominio.ItemOferta{jamon}}))
		u := p.PrecioUnidad
		if u == nil || u.Unidad != "KG" || u.PorUnidadCentavos != 1200000 || u.Por100Centavos != 120000 || u.Llevando != nil {
			t.Fatalf("precio_unidad = %+v", u)
		}
		if !p.Productos[0].Pesable || p.Productos[0].Presentacion != nil {
			t.Errorf("producto = %+v; quiero pesable sin presentación", p.Productos[0])
		}
	})
	t.Run("código de barras", func(t *testing.T) {
		it := itemP(1, "X", 100000, 1000)
		it.CodigoBarras = "7790387000013"
		p := armar(t, entrada(t, dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 80000, Items: []dominio.ItemOferta{it}}))
		if c := p.Productos[0].CodigoBarras; c == nil || *c != "7790387000013" {
			t.Errorf("codigo_barras = %v", c)
		}
	})
}

func ptr[T any](v T) *T { return &v }

// RF-16: días locales de Buenos Aires (UTC−3) y «solo hoy».
func TestPartesCartel_DiasYSoloHoy(t *testing.T) {
	o := func(desde, hasta string) dominio.Oferta {
		return dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 80000, VigenciaDesde: utc(desde), VigenciaHasta: utc(hasta),
			Items: []dominio.ItemOferta{itemP(1, "Fideos", 100000, 1000)}}
	}
	casos := []struct {
		nombre     string
		o          dominio.Oferta
		ahora      string
		dias       int64
		soloHoy    bool
		textoVigen string
	}{
		{"un día local exacto", o("2026-12-22T03:00:00Z", "2026-12-23T02:59:59Z"), "2026-12-22T15:00:00Z", 1, true, "Válida el 22/12/2026"},
		{"hasta a medianoche local termina el día anterior", o("2026-12-22T03:00:00Z", "2026-12-23T03:00:00Z"), "2026-12-22T15:00:00Z", 1, true, "Válida el 22/12/2026"},
		{"un segundo después de medianoche local son 2 días", o("2026-12-22T03:00:00Z", "2026-12-23T03:00:01Z"), "2026-12-22T15:00:00Z", 2, false, "Del 22/12/2026 al 23/12/2026"},
		{"23:59 locales del día anterior ya es otro día", o("2026-12-22T02:59:00Z", "2026-12-22T20:00:00Z"), "2026-12-22T15:00:00Z", 2, false, "Del 21/12/2026 al 22/12/2026"},
		{"misma fecha UTC pero día local distinto", o("2026-12-22T01:00:00Z", "2026-12-22T05:00:00Z"), "2026-12-22T04:00:00Z", 2, false, "Del 21/12/2026 al 22/12/2026"},
		{"un solo día pero todavía no empezó", o("2026-12-24T03:00:00Z", "2026-12-25T02:59:59Z"), "2026-12-22T15:00:00Z", 1, false, "Válida el 24/12/2026"},
		{"un solo día pero ya terminó", o("2026-12-20T03:00:00Z", "2026-12-21T02:59:59Z"), "2026-12-22T15:00:00Z", 1, false, "Válida el 20/12/2026"},
		{"semana", o("2026-12-20T03:00:00Z", "2026-12-27T02:59:59Z"), "2026-12-22T15:00:00Z", 7, false, "Del 20/12/2026 al 26/12/2026"},
		{"cruce de año", o("2026-12-31T03:00:00Z", "2027-01-02T02:59:59Z"), "2026-12-31T15:00:00Z", 2, false, "Del 31/12/2026 al 01/01/2027"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := entrada(t, c.o)
			e.Oferta.VigenciaDesde, e.Oferta.VigenciaHasta = c.o.VigenciaDesde, c.o.VigenciaHasta
			e.Ahora = utc(c.ahora)
			p := armar(t, e)
			if p.Vigencia.Dias != c.dias || p.Vigencia.SoloHoy != c.soloHoy || p.Vigencia.Texto != c.textoVigen {
				t.Errorf("vigencia = %+v; quiero %d días, solo_hoy %v, %q", p.Vigencia, c.dias, c.soloHoy, c.textoVigen)
			}
			if p.Vigencia.Desde != c.o.VigenciaDesde.UTC().Format(time.RFC3339) || p.Vigencia.Hasta != c.o.VigenciaHasta.UTC().Format(time.RFC3339) {
				t.Errorf("desde/hasta = %s %s; quiero UTC RFC 3339", p.Vigencia.Desde, p.Vigencia.Hasta)
			}
		})
	}
}

// RF-16 (precisión 4 de la 2.ª vuelta): la versión cambia con cualquier dato que se imprime.
func TestPartesCartel_VersionCambia(t *testing.T) {
	base := func() dominio.EntradaPartes {
		it := itemP(1, "Fideos", 100000, 1000)
		it.ContenidoMilesimas, it.UnidadContenido, it.CodigoBarras = 500, "G", "7790387000013"
		return entrada(t, dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 80000, Items: []dominio.ItemOferta{it}})
	}
	v0 := armar(t, base()).Version
	if v := armar(t, base()).Version; v != v0 {
		t.Fatalf("mismos datos, versión distinta: %s y %s", v0, v)
	}
	if strings.Trim(v0, "0123456789abcdef") != "" || len(v0) != 16 {
		t.Fatalf("version = %q; quiero 16 hex", v0)
	}
	cambios := map[string]func(*dominio.EntradaPartes){
		"precio":           func(e *dominio.EntradaPartes) { e.Oferta.PrecioCentavos = 79900 },
		"precio normal":    func(e *dominio.EntradaPartes) { e.Oferta.Items[0].PrecioNormalCentavos = 110000 },
		"estado":           func(e *dominio.EntradaPartes) { e.Estado = "FINALIZADA" },
		"vigencia hasta":   func(e *dominio.EntradaPartes) { e.Oferta.VigenciaHasta = e.Oferta.VigenciaHasta.Add(24 * time.Hour) },
		"vigencia desde":   func(e *dominio.EntradaPartes) { e.Oferta.VigenciaDesde = e.Oferta.VigenciaDesde.Add(-24 * time.Hour) },
		"updated_at":       func(e *dominio.EntradaPartes) { e.ActualizadaEn = e.ActualizadaEn.Add(time.Millisecond) },
		"nombre":           func(e *dominio.EntradaPartes) { e.Oferta.Items[0].Nombre = "Fideos Luchetti" },
		"contenido":        func(e *dominio.EntradaPartes) { e.Oferta.Items[0].ContenidoMilesimas = 400 },
		"unidad":           func(e *dominio.EntradaPartes) { e.Oferta.Items[0].UnidadContenido = "ML" },
		"código de barras": func(e *dominio.EntradaPartes) { e.Oferta.Items[0].CodigoBarras = "7790387000020" },
		"producto":         func(e *dominio.EntradaPartes) { e.Oferta.Items[0].ProductoID = 2 },
		"cantidad":         func(e *dominio.EntradaPartes) { e.Oferta.Items[0].CantidadMilesimas = 2000 },
		"título":           func(e *dominio.EntradaPartes) { e.Oferta.Titulo = "otro" },
		"comercio":         func(e *dominio.EntradaPartes) { e.Comercio = "Otro comercio" },
	}
	vistas := map[string]string{}
	for nombre, cambiar := range cambios {
		e := base()
		cambiar(&e)
		p, err := dominio.ArmarPartes(e)
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		if p.Version == v0 {
			t.Errorf("%s: la versión no cambió", nombre)
		}
		if otro, hay := vistas[p.Version]; hay {
			t.Errorf("%s y %s dieron la misma versión", nombre, otro)
		}
		vistas[p.Version] = nombre
	}
	// T-PC5-03 (decisión 11b): el precio normal y el importe de cada producto entran en la versión
	// por sí solos (en un combo cambian sin tocar el resto de las partes impresas).
	for nombre, cambiar := range map[string]func(*dominio.ProductoCartel){
		"precio normal del producto": func(p *dominio.ProductoCartel) { p.PrecioNormalCentavos++ },
		"importe del producto":       func(p *dominio.ProductoCartel) { p.ImporteCentavos++ },
	} {
		p := armar(t, base())
		p.Productos = append([]dominio.ProductoCartel(nil), p.Productos...)
		cambiar(&p.Productos[0])
		if dominio.Version(p) == v0 {
			t.Errorf("%s: la versión no cambió", nombre)
		}
	}
	// El instante «ahora» no entra en la versión (solo cambia vigente_ahora).
	e := base()
	e.Ahora = e.Ahora.Add(time.Hour)
	if v := armar(t, e).Version; v != v0 {
		t.Error("la versión no puede depender de la hora actual")
	}
	// La versión de la lista depende del orden y de cada versión.
	l1 := dominio.VersionLista([]string{"aaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbb"})
	l2 := dominio.VersionLista([]string{"bbbbbbbbbbbbbbbb", "aaaaaaaaaaaaaaaa"})
	l3 := dominio.VersionLista([]string{"aaaaaaaaaaaaaaaa", "cccccccccccccccc"})
	if len(l1) != 16 || l1 == l2 || l1 == l3 || l1 != dominio.VersionLista([]string{"aaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbb"}) {
		t.Errorf("VersionLista: %s %s %s", l1, l2, l3)
	}
}

func TestPresentacion(t *testing.T) {
	for _, c := range []struct {
		cont   int64
		unidad string
		quiero string
	}{
		{500, "G", "500 g"}, {1500, "G", "1,5 kg"}, {1000, "G", "1 kg"}, {250, "ML", "250 ml"}, {1500, "ML", "1,5 L"}, {2000, "ML", "2 L"},
		{1, "G", "1 g"}, {999, "ML", "999 ml"}, {1250, "ML", "1,25 L"},
	} {
		if got := dominio.Presentacion(c.cont, c.unidad); got != c.quiero {
			t.Errorf("Presentacion(%d, %s) = %q; quiero %q", c.cont, c.unidad, got, c.quiero)
		}
	}
}

// RF-16: modelos del lienzo que le sirven a cada oferta.
func TestModelosPorTipo(t *testing.T) {
	cant := func(n int64, precio int64, normal int64) dominio.Oferta {
		return dominio.Oferta{Tipo: dominio.TipoCantidad, CantidadMinima: n, PrecioCentavos: dinero.Centavos(precio),
			Items: []dominio.ItemOferta{itemP(1, "Fideos", normal, 1000)}}
	}
	precio := func(precio, normal int64) dominio.Oferta {
		return dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: dinero.Centavos(precio), Items: []dominio.ItemOferta{itemP(1, "Fideos", normal, 1000)}}
	}
	combo := dominio.Oferta{Tipo: dominio.TipoCombo, PrecioCentavos: 150000, Items: []dominio.ItemOferta{itemP(1, "A", 100000, 1000), itemP(2, "B", 100000, 1000)}}
	disp, comp := itemP(1, "A", 100000, 1000), itemP(2, "B", 50000, 1000)
	disp.Rol, comp.Rol = dominio.RolDisparador, dominio.RolComplemento
	cruzadaPct := dominio.Oferta{Tipo: dominio.TipoCruzada, DescuentoPB: 1500, Items: []dominio.ItemOferta{disp, comp}}
	cruzadaPesos := dominio.Oferta{Tipo: dominio.TipoCruzada, DescuentoCentavos: 10000, Items: []dominio.ItemOferta{disp, comp}}

	ochenta := func(extra ...string) []string { return append([]string{"precio_gigante", "semana"}, extra...) }
	todos := []string{"estrella", "antes_ahora", "cinta"}
	casos := []struct {
		nombre           string
		o                dominio.Oferta
		solo80, tira, a4 []string
		soloHoy          bool
	}{
		{"PRECIO con ahorro", precio(80000, 100000), ochenta(todos...), []string{"estante", "verduleria"}, []string{"precio", "porcentaje"}, false},
		{"PRECIO sin ahorro: se apagan los que lo necesitan", precio(100000, 100000), ochenta(), []string{"estante", "verduleria"}, []string{"precio"}, false},
		{"PRECIO con ahorro menor a 1 %", precio(995000, 1000000), ochenta(), []string{"estante", "verduleria"}, []string{"precio"}, false},
		{"CANTIDAD 3 x $2.500 sobre $1.000: sin dos_por_uno", cant(3, 250000, 100000), ochenta(todos...), []string{}, []string{"precio", "porcentaje"}, false},
		{"CANTIDAD 2 x precio normal: dos por uno", cant(2, 100000, 100000), ochenta(todos...), []string{"dos_por_uno"}, []string{"precio", "porcentaje", "dos_por_uno"}, false},
		{"CANTIDAD 2 x un centavo menos que el normal: no es dos por uno", cant(2, 99999, 100000), ochenta(todos...), []string{}, []string{"precio", "porcentaje"}, false},
		{"CANTIDAD 3 al precio normal de uno: no es dos por uno", cant(3, 100000, 100000), ochenta(todos...), []string{}, []string{"precio", "porcentaje"}, false},
		{"CANTIDAD 2 con la segunda al 50 %", cant(2, 150000, 100000), ochenta(todos...), []string{}, []string{"precio", "porcentaje", "segunda_al_50"}, false},
		{"CANTIDAD 2 con la segunda al 51 %", cant(2, 149000, 100000), ochenta(todos...), []string{}, []string{"precio", "porcentaje"}, false},
		{"CANTIDAD 3 con ahorro de la mitad de uno: no es segunda al 50", cant(3, 250000, 100000), ochenta(todos...), []string{}, []string{"precio", "porcentaje"}, false},
		{"COMBO", combo, ochenta(todos...), []string{"combo"}, []string{"precio", "porcentaje", "fiambreria"}, false},
		{"CRUZADA en %: nada en 80 mm ni tira", cruzadaPct, []string{}, []string{}, []string{"porcentaje", "condicion"}, false},
		{"CRUZADA en pesos", cruzadaPesos, []string{}, []string{}, []string{"condicion"}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			m := armar(t, entrada(t, c.o)).Modelos
			quiero := func(v []string) []string { slices.Sort(v); return v }
			for lugar, par := range map[string][2][]string{
				"vertical": {m.Vertical, c.solo80}, "horizontal": {m.Horizontal, c.solo80}, "tira": {m.Tira, c.tira}, "a4": {m.A4, c.a4},
			} {
				got := slices.Clone(par[0])
				if got == nil {
					got = []string{}
				}
				if !reflect.DeepEqual(quiero(got), quiero(slices.Clone(par[1]))) {
					t.Errorf("%s = %v; quiero %v", lugar, par[0], par[1])
				}
			}
		})
	}
	// RF-16 (propuesta 0134): la tira de almacén va primera; «Verdulería» queda para elegirla.
	t.Run("PRECIO: estante es la primera tira", func(t *testing.T) {
		if m := armar(t, entrada(t, precio(80000, 100000))).Modelos; !slices.Equal(m.Tira, []string{"estante", "verduleria"}) {
			t.Errorf("tira = %v; quiero estante y verduleria, en ese orden", m.Tira)
		}
	})
	t.Run("solo_hoy y pesable en A4", func(t *testing.T) {
		o := precio(80000, 100000)
		e := entrada(t, o)
		e.Oferta.VigenciaDesde, e.Oferta.VigenciaHasta = utc("2026-12-22T03:00:00Z"), utc("2026-12-23T02:59:59Z")
		if m := armar(t, e).Modelos; !slices.Contains(m.A4, "solo_hoy") {
			t.Errorf("A4 = %v; quiero solo_hoy", m.A4)
		}
		e.Ahora = utc("2026-12-21T15:00:00Z") // todavía no empezó
		if m := armar(t, e).Modelos; slices.Contains(m.A4, "solo_hoy") {
			t.Errorf("A4 = %v; solo_hoy no corresponde antes de empezar", m.A4)
		}
		jamon := dominio.ItemOferta{ProductoID: 1, Nombre: "Jamón", Rol: dominio.RolItem, CantidadMilesimas: 1000, TipoProducto: dominio.TipoProductoPesable, PrecioNormalCentavos: 1500000}
		p := armar(t, entrada(t, dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 1200000, Items: []dominio.ItemOferta{jamon}}))
		if !slices.Contains(p.Modelos.A4, "pesable") {
			t.Errorf("A4 = %v; quiero pesable", p.Modelos.A4)
		}
	})
}

// RF-16: fuera de los topes de Validar (N 2..100.000, contenido ≤ 1.000.000) no se arma el cartel, así las
// multiplicaciones N×1000 y N×contenido nunca desbordan.
func TestPartesCartel_TopesSinDesborde(t *testing.T) {
	grande := dominio.Oferta{Tipo: dominio.TipoCantidad, CantidadMinima: 1 << 55, PrecioCentavos: 250000,
		Items: []dominio.ItemOferta{itemP(1, "Fideos", 100000, 1000)}}
	if _, err := dominio.ArmarPartes(entrada(t, grande)); err == nil {
		t.Error("una cantidad mínima absurda tiene que dar error, no un cartel con importes basura")
	}
	it := itemP(1, "Aceite", 100000, 1000)
	it.ContenidoMilesimas, it.UnidadContenido = 1<<40, "ML"
	conContenido := dominio.Oferta{Tipo: dominio.TipoCantidad, CantidadMinima: 100_000, PrecioCentavos: 250000,
		Items: []dominio.ItemOferta{it}}
	if _, err := dominio.ArmarPartes(entrada(t, conContenido)); err == nil {
		t.Error("un contenido neto fuera de rango tiene que dar error")
	}
	it.ContenidoMilesimas = 1_000_000
	conContenido.Items = []dominio.ItemOferta{it}
	if _, err := dominio.ArmarPartes(entrada(t, conContenido)); err != nil {
		t.Errorf("en el tope (100.000 × 1.000.000 ml) arma sin error: %v", err)
	}
}

// RF-14 RF-16 (I55): la vigencia lleva los días elegidos para que el cartel «De la semana» marque solo esos,
// y limitar los días cambia la versión.
func TestPartesCartel_DiasElegidos(t *testing.T) {
	o := dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 100000, Items: []dominio.ItemOferta{itemP(1, "Yerba", 150000, 1000)}}
	todos := armar(t, entrada(t, o))
	o.DiasSemana = 1 << 4 // viernes
	viernes := armar(t, entrada(t, o))
	for _, c := range []struct {
		nombre string
		p      dominio.PartesCartel
		quiero string
	}{{"todos", todos, `[]`}, {"viernes", viernes, `[5]`}} {
		b, err := json.Marshal(c.p.Vigencia)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `"dias_semana":`+c.quiero) {
			t.Errorf("%s: vigencia %s; quiero dias_semana %s", c.nombre, b, c.quiero)
		}
	}
	if todos.Version == viernes.Version {
		t.Error("limitar los días tiene que cambiar la versión")
	}
}
