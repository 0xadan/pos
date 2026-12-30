// RF-95 RF-14 RN-06 RN-18: vectores compartidos del ticket con ofertas. Go es la referencia: arma cada ticket siguiendo
// el orden del servicio de la caja, y el motor del celular (frontend/src/celular/lib/ofertas) tiene que dar lo mismo,
// renglón por renglón. Regenerar a mano:
//
//	go test ./internal/pos/dominio -run TestVectoresTicket -args -actualizar-tickets
package dominio_test

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"time"

	ofertas "pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

var actualizarTickets = flag.Bool("actualizar-tickets", false, "reescribe testdata/ofertas/ticket.json")

const rutaVectoresTicket = "../../../../testdata/ofertas/ticket.json"

// Las formas de la copia del celular (frontend/src/celular/lib/copia.ts).
type vCodigo struct {
	Codigo     string `json:"codigo"`
	Unidades   int64  `json:"unidades_por_pack"`
	PrecioPack *int64 `json:"precio_pack_centavos"`
}

type vProducto struct {
	ID      int64     `json:"id"`
	Nombre  string    `json:"nombre"`
	Tipo    string    `json:"tipo"`
	Precio  *int64    `json:"precio_centavos"`
	Codigos []vCodigo `json:"codigos"`
}

type vItemOferta struct {
	ProductoID int64  `json:"producto_id"`
	Cantidad   int64  `json:"cantidad_milesimas"`
	Rol        string `json:"rol"`
}

type vOferta struct {
	ID                int64         `json:"id"`
	Titulo            string        `json:"titulo"`
	Tipo              string        `json:"tipo"`
	PrecioCentavos    int64         `json:"precio_centavos"`
	CantidadMinima    int64         `json:"cantidad_minima"`
	DescuentoCentavos int64         `json:"descuento_centavos"`
	DescuentoPB       int64         `json:"descuento_pb"`
	VigenciaDesde     string        `json:"vigencia_desde"`
	VigenciaHasta     string        `json:"vigencia_hasta"`
	DiasSemana        []int         `json:"dias_semana"`
	Mezcla            bool          `json:"mezcla"`
	Items             []vItemOferta `json:"items"`
}

type vRenglon struct {
	Tipo            string `json:"tipo"`
	ProductoID      *int64 `json:"producto_id"`
	OfertaID        *int64 `json:"oferta_id"`
	AjustaA         *int   `json:"ajusta_a"`
	Descripcion     string `json:"descripcion"`
	Cantidad        int64  `json:"cantidad_milesimas"`
	UnidadesPorPack int64  `json:"unidades_por_pack"`
	PrecioUnitario  int64  `json:"precio_unitario_centavos"`
	Importe         int64  `json:"importe_centavos"`
	PorImporte      bool   `json:"por_importe"`
}

// vPaso es una acción sobre el ticket y cómo tiene que quedar. «aplicar» puede traer los renglones de partida.
type vPaso struct {
	Op            string      `json:"op"` // sumar, uno, restar, quitar, aplicar
	Ahora         string      `json:"ahora"`
	Producto      int64       `json:"producto,omitempty"`
	Codigo        string      `json:"codigo,omitempty"`
	Multiplicador int64       `json:"multiplicador,omitempty"`
	Gramos        int64       `json:"gramos,omitempty"`
	Importe       int64       `json:"importe,omitempty"`
	Posicion      int         `json:"posicion"`
	Renglones     []vRenglon  `json:"renglones,omitempty"`
	Error         bool        `json:"error,omitempty"`
	Quedan        *[]vRenglon `json:"quedan,omitempty"`
	Total         int64       `json:"total"`
}

type vCaso struct {
	Nombre    string      `json:"nombre"`
	Agrupar   bool        `json:"agrupar"`
	Productos []vProducto `json:"productos"`
	Ofertas   []vOferta   `json:"ofertas"`
	Pasos     []vPaso     `json:"pasos"`
}

var errTope = errors.New("fuera de lo que la PC acepta al pasar la venta")

// vOfertaTicket convierte como el adaptador de ofertas, con la vigencia del servicio de la caja.
func vOfertaTicket(t *testing.T, c *vCaso, o vOferta, ahora time.Time) dominio.OfertaTicket {
	t.Helper()
	desde, err1 := time.Parse(time.RFC3339Nano, o.VigenciaDesde)
	hasta, err2 := time.Parse(time.RFC3339Nano, o.VigenciaHasta)
	dias, err3 := ofertas.MascaraDias(o.DiasSemana)
	if err := errors.Join(err1, err2, err3); err != nil {
		t.Fatal(err)
	}
	out := dominio.OfertaTicket{ID: o.ID, Titulo: o.Titulo, Tipo: dominio.TipoOferta(o.Tipo), PrecioCentavos: dinero.Centavos(o.PrecioCentavos),
		CantidadMinima: o.CantidadMinima, DescuentoCentavos: dinero.Centavos(o.DescuentoCentavos),
		DescuentoPB: dinero.PuntosBasicos(o.DescuentoPB), VigenciaDesde: desde, VigenciaHasta: hasta, Mezcla: o.Mezcla,
		Vigente: !ahora.Before(desde) && !ahora.After(hasta) && ofertas.Oferta{DiasSemana: dias}.RigeEn(ahora, reloj.ZonaAR())}
	for _, it := range o.Items {
		item := dominio.ItemOfertaTicket{ProductoID: it.ProductoID, Rol: dominio.RolOferta(it.Rol), CantidadMilesimas: dinero.Milesimas(it.Cantidad)}
		for _, p := range c.Productos {
			if p.ID == it.ProductoID && p.Precio != nil {
				item.PrecioNormalCentavos, item.Pesable = dinero.Centavos(*p.Precio), p.Tipo == "PESABLE"
			}
		}
		out.Items = append(out.Items, item)
	}
	return out
}

// vOfertasDelTicket es Aplicables: las vigentes de la última cargada a la primera, y las ya puestas.
func vOfertasDelTicket(t *testing.T, c *vCaso, v *dominio.Venta, ahora time.Time) []dominio.OfertaTicket {
	t.Helper()
	todas := make([]dominio.OfertaTicket, 0, len(c.Ofertas))
	for _, o := range c.Ofertas {
		todas = append(todas, vOfertaTicket(t, c, o, ahora))
	}
	slices.SortFunc(todas, func(a, b dominio.OfertaTicket) int { return cmp.Compare(b.ID, a.ID) })
	var out []dominio.OfertaTicket
	for _, o := range todas {
		if o.Vigente {
			out = append(out, o)
		}
	}
	for _, it := range v.Items {
		if it.OfertaID == nil || it.CantidadMilesimas <= 0 || slices.ContainsFunc(out, func(o dominio.OfertaTicket) bool { return o.ID == *it.OfertaID }) {
			continue
		}
		if i := slices.IndexFunc(todas, func(o dominio.OfertaTicket) bool { return o.ID == *it.OfertaID }); i >= 0 {
			out = append(out, todas[i])
		}
	}
	return out
}

func vVigentes(l []dominio.OfertaTicket) []dominio.OfertaTicket {
	return slices.DeleteFunc(slices.Clone(l), func(o dominio.OfertaTicket) bool { return !o.Vigente })
}

func vProductoDe(c *vCaso, id int64) vProducto {
	i := slices.IndexFunc(c.Productos, func(p vProducto) bool { return p.ID == id })
	return c.Productos[i]
}

func vProductoTicket(p vProducto, codigo string) dominio.ProductoTicket {
	out := dominio.ProductoTicket{ProductoID: p.ID, Nombre: p.Nombre, Tipo: p.Tipo, UnidadesPorPack: 1}
	if p.Precio != nil {
		precio := dinero.Centavos(*p.Precio)
		if p.Tipo == "PESABLE" {
			out.PrecioKgCentavos = &precio
		} else {
			out.PrecioVentaCentavos = &precio
		}
	}
	for _, k := range p.Codigos {
		if k.Codigo == codigo {
			out.UnidadesPorPack = k.Unidades
			if k.PrecioPack != nil {
				pack := dinero.Centavos(*k.PrecioPack)
				out.PrecioPackCentavos = &pack
			}
		}
	}
	return out
}

// vSumar es EscanearCodigo y sus hermanas: ofertas del ticket, oferta del renglón que nace, sumar y aplicar.
func vSumar(t *testing.T, c *vCaso, v *dominio.Venta, p vPaso, prod dominio.ProductoTicket, veces int64, ahora time.Time) error {
	t.Helper()
	todas := vOfertasDelTicket(t, c, v, ahora)
	var err error
	switch prod.Tipo {
	case "PESABLE":
		if (p.Gramos == 0) == (p.Importe == 0) {
			return errors.New("gramos o importe")
		}
		prod = prod.ConOfertaPorKilo(vVigentes(todas), p.Importe != 0)
		if p.Importe != 0 {
			_, err = v.AgregarPesablePorImporte(prod, dinero.Centavos(p.Importe), ahora)
		} else {
			_, err = v.AgregarPesablePorGramos(prod, dinero.Milesimas(p.Gramos), ahora)
		}
	case "PRECIO_LIBRE":
		_, err = v.AgregarGenerico(prod, dinero.Centavos(p.Importe), veces, ahora)
	default:
		_, _, err = v.AgregarProducto(prod.ConOferta(vVigentes(todas)), veces, c.Agrupar, ahora)
	}
	if err != nil {
		return err
	}
	if _, err := v.AplicarOfertas(todas, ahora); err != nil {
		return err
	}
	if v.TotalFinalCentavos > dinero.MaxImporteCentavos || len(vRenglones(v)) > 500 {
		return errTope
	}
	return nil
}

// vPasoEnVenta hace el paso sobre v; con error, v queda a medias y se descarta (la transacción de la caja).
func vPasoEnVenta(t *testing.T, c *vCaso, v *dominio.Venta, p vPaso, ahora time.Time) error {
	t.Helper()
	activas := func() []dominio.ItemVenta {
		return slices.DeleteFunc(slices.Clone(v.Items), func(it dominio.ItemVenta) bool { return it.CantidadMilesimas <= 0 })
	}
	switch p.Op {
	case "sumar":
		veces := p.Multiplicador
		if veces == 0 {
			veces = 1
		}
		return vSumar(t, c, v, p, vProductoTicket(vProductoDe(c, p.Producto), p.Codigo), veces, ahora)
	case "aplicar":
		_, err := v.AplicarOfertas(vOfertasDelTicket(t, c, v, ahora), ahora)
		return err
	}
	l := activas()
	if p.Posicion >= len(l) {
		return errors.New("no existe")
	}
	it := l[p.Posicion]
	if p.Op == "uno" {
		linea, err := v.ItemSumable(it.ID)
		if err != nil {
			return err
		}
		prod := vProductoDe(c, *linea.ProductoID)
		codigo := ""
		if linea.UnidadesPorPack > 1 {
			var packs []dominio.PackTicket
			for _, k := range prod.Codigos {
				if k.Unidades == linea.UnidadesPorPack && k.PrecioPack != nil {
					packs = append(packs, dominio.PackTicket{Codigo: k.Codigo, PrecioCentavos: dinero.Centavos(*k.PrecioPack)})
				}
			}
			if codigo, err = dominio.ElegirPack(packs, linea.PrecioUnitarioCentavos); err != nil || codigo == "" {
				return errors.New("no se puede sumar")
			}
		}
		return vSumar(t, c, v, p, vProductoTicket(prod, codigo), 1, ahora)
	}
	var err error
	if p.Op == "quitar" {
		_, err = v.QuitarItem(it.ID)
	} else {
		_, err = v.SuprimirItem(it.ID)
	}
	if err != nil {
		return err
	}
	_, err = v.AplicarOfertas(vOfertasDelTicket(t, c, v, ahora), ahora)
	return err
}

func vRenglones(v *dominio.Venta) []vRenglon {
	posicion := map[int64]int{}
	var activas []dominio.ItemVenta
	for _, it := range v.Items {
		if it.CantidadMilesimas > 0 {
			posicion[it.ID] = len(activas)
			activas = append(activas, it)
		}
	}
	out := make([]vRenglon, 0, len(activas))
	for _, it := range activas {
		r := vRenglon{Tipo: string(it.Tipo), ProductoID: it.ProductoID, OfertaID: it.OfertaID, Descripcion: it.Descripcion,
			Cantidad: int64(it.CantidadMilesimas), UnidadesPorPack: it.UnidadesPorPack, PrecioUnitario: int64(it.PrecioUnitarioCentavos),
			Importe: int64(it.ImporteCentavos), PorImporte: it.PorImporte}
		if it.ItemAjustadoID != nil {
			p := posicion[*it.ItemAjustadoID]
			r.AjustaA = &p
		}
		out = append(out, r)
	}
	return out
}

func vVenta(t *testing.T, renglones []vRenglon) *dominio.Venta {
	t.Helper()
	v := &dominio.Venta{Estado: dominio.VentaEnCurso}
	for i, r := range renglones {
		it := dominio.ItemVenta{ID: int64(i + 1), Tipo: dominio.TipoItem(r.Tipo), ProductoID: r.ProductoID, OfertaID: r.OfertaID,
			Descripcion: r.Descripcion, CantidadMilesimas: dinero.Milesimas(r.Cantidad), UnidadesPorPack: r.UnidadesPorPack,
			PrecioUnitarioCentavos: dinero.Centavos(r.PrecioUnitario), ImporteCentavos: dinero.Centavos(r.Importe), PorImporte: r.PorImporte}
		if r.AjustaA != nil {
			id := int64(*r.AjustaA + 1)
			it.ItemAjustadoID = &id
		}
		v.Items = append(v.Items, it)
	}
	if err := v.RecalcularTotales(); err != nil {
		t.Fatal(err)
	}
	return v
}

// vResolver completa lo que tiene que dar cada paso, y controla que la PC aceptaría pasar cada ticket (RN-28).
func vResolver(t *testing.T, c *vCaso) {
	t.Helper()
	renglones := []vRenglon{}
	for i := range c.Pasos {
		p := &c.Pasos[i]
		ahora, err := time.Parse(time.RFC3339Nano, p.Ahora)
		if err != nil {
			t.Fatal(err)
		}
		if p.Renglones != nil {
			renglones = p.Renglones
		}
		v := vVenta(t, renglones)
		if err := vPasoEnVenta(t, c, v, *p, ahora); err != nil {
			p.Error = true
		} else {
			renglones = vRenglones(v)
		}
		quedan := renglones
		p.Quedan = &quedan
		p.Total = 0
		for _, r := range renglones {
			p.Total += r.Importe
		}
		if p.Total > 0 {
			vValidar(t, c.Nombre, renglones, p.Total, ahora)
		}
	}
}

func vValidar(t *testing.T, nombre string, renglones []vRenglon, total int64, ahora time.Time) {
	t.Helper()
	recibido := dinero.Centavos(total)
	venta := dominio.VentaContingencia{Clave: "vector-contingencia-0001", Hora: ahora, UsuarioID: 1, Total: recibido,
		Medio: dominio.MedioEfectivo, Recibido: &recibido}
	for _, r := range renglones {
		venta.Renglones = append(venta.Renglones, dominio.RenglonContingencia{Tipo: dominio.TipoItem(r.Tipo), ProductoID: r.ProductoID,
			OfertaID: r.OfertaID, AjustaA: r.AjustaA, Descripcion: r.Descripcion, Cantidad: dinero.Milesimas(r.Cantidad),
			UnidadesPorPack: r.UnidadesPorPack, PrecioUnitario: dinero.Centavos(r.PrecioUnitario), Importe: dinero.Centavos(r.Importe),
			PorImporte: r.PorImporte})
	}
	if err := venta.Validar(ahora); err != nil {
		t.Fatalf("%s: la PC no aceptaría %+v: %v", nombre, renglones, err)
	}
}

// ---- Casos escritos (los de las pruebas de ofertas) ----

const vAhora = "2026-12-15T12:00:00.000Z"

func vP(id int64, nombre, tipo string, precio int64, codigos ...vCodigo) vProducto {
	p := vProducto{ID: id, Nombre: nombre, Tipo: tipo, Codigos: codigos}
	if precio >= 0 {
		p.Precio = &precio
	}
	if p.Codigos == nil {
		p.Codigos = []vCodigo{}
	}
	return p
}

func vO(id int64, tipo string, precio int64, items ...vItemOferta) vOferta {
	return vOferta{ID: id, Titulo: fmt.Sprintf("Oferta %d", id), Tipo: tipo, PrecioCentavos: precio, DiasSemana: []int{},
		VigenciaDesde: "2026-12-01T03:00:00.000Z", VigenciaHasta: "2027-01-31T02:59:59.999Z", Items: items}
}

func vIt(producto, cantidad int64, rol string) vItemOferta {
	return vItemOferta{ProductoID: producto, Cantidad: cantidad, Rol: rol}
}

func vUno(producto int64) vItemOferta { return vIt(producto, 1000, "ITEM") }

func vLleva(id, producto, n, precio int64) vOferta {
	o := vO(id, "CANTIDAD", precio, vUno(producto))
	o.CantidadMinima = n
	return o
}

func vSuma(producto, veces int64) vPaso {
	return vPaso{Op: "sumar", Ahora: vAhora, Producto: producto, Multiplicador: veces}
}

func vPesa(producto, gramos, importe int64) vPaso {
	return vPaso{Op: "sumar", Ahora: vAhora, Producto: producto, Gramos: gramos, Importe: importe}
}

func vEn(ahora string, p vPaso) vPaso { p.Ahora = ahora; return p }

func vSaca(op string, posicion int) vPaso { return vPaso{Op: op, Ahora: vAhora, Posicion: posicion} }

// vLinea es un renglón puesto a mano, para partir de un ticket que sumando no se arma.
func vLinea(producto int64, oferta int64, unidades, precio int64) vRenglon {
	r := vRenglon{Tipo: "PRODUCTO", ProductoID: &producto, Descripcion: "P", Cantidad: unidades * 1000, UnidadesPorPack: 1,
		PrecioUnitario: precio, Importe: unidades * precio}
	if oferta != 0 {
		r.OfertaID = &oferta
	}
	return r
}

func vPesada(producto, oferta, gramos, precioKg int64) vRenglon {
	r := vLinea(producto, oferta, 1, precioKg)
	imp, _ := dinero.ImporteLinea(dinero.Centavos(precioKg), dinero.Milesimas(gramos))
	r.Tipo, r.Cantidad, r.Importe = "PESABLE", gramos, int64(imp)
	return r
}

func vAplica(renglones ...vRenglon) vPaso {
	return vPaso{Op: "aplicar", Ahora: vAhora, Renglones: renglones}
}

func vCasosEscritos() []vCaso {
	const (
		yogur, fideo, salsa, pan, queso, generico, pack, sinPrecio = 50, 51, 52, 60, 61, 70, 80, 90
		comun, zero, light                                         = 501, 502, 503
	)
	precioPack := int64(1_000_000)
	productos := []vProducto{
		vP(yogur, "Yogur", "NORMAL", 200_000), vP(fideo, "Fideos", "NORMAL", 180_000), vP(salsa, "Salsa", "NORMAL", 150_000),
		vP(pan, "Pan", "NORMAL", 100_000), vP(queso, "Queso", "PESABLE", 1_200_000), vP(generico, "Almacén", "PRECIO_LIBRE", -1),
		vP(pack, "Gaseosa", "NORMAL", 200_000, vCodigo{"100", 1, nil}, vCodigo{"600", 6, &precioPack}, vCodigo{"1200", 12, nil}),
		vP(sinPrecio, "Sin precio", "PESABLE", -1),
		vP(comun, "Cola", "NORMAL", 200_000), vP(zero, "Zero", "NORMAL", 200_000), vP(light, "Light", "NORMAL", 200_000),
	}
	var casos []vCaso
	caso := func(nombre string, of []vOferta, pasos ...vPaso) {
		if of == nil {
			of = []vOferta{}
		}
		casos = append(casos, vCaso{Nombre: nombre, Agrupar: true, Productos: productos, Ofertas: of, Pasos: pasos})
	}
	yog := vLleva(7, yogur, 2, 350_000)
	combo := vO(8, "COMBO", 300_001, vUno(fideo), vUno(salsa))
	cruzada := vO(9, "CRUZADA", 0, vIt(pan, 1000, "DISPARADOR"), vIt(queso, 100, "COMPLEMENTO"))
	cruzada.DescuentoCentavos = 30_000
	porciento := cruzada
	porciento.DescuentoCentavos, porciento.DescuentoPB = 0, 1000
	grande := cruzada
	grande.DescuentoCentavos = 300_000

	caso("cantidad de a una, sacar y volver", []vOferta{yog}, vSuma(yogur, 1), vSuma(yogur, 1), vSuma(yogur, 1), vSuma(yogur, 1),
		vSaca("restar", 0), vSaca("uno", 0), vSaca("quitar", 0))
	caso("cantidad: el descuento de la oferta no se saca a mano", []vOferta{yog}, vSuma(yogur, 2), vSaca("restar", 1), vSaca("quitar", 1))
	caso("precio de oferta", []vOferta{vO(3, "PRECIO", 180_000, vUno(yogur))}, vSuma(yogur, 1), vSuma(yogur, 3))
	caso("precio mayor o igual al normal no aplica", []vOferta{vO(3, "PRECIO", 250_000, vUno(yogur)), vO(4, "COMBO", 330_000, vUno(fideo), vUno(salsa))},
		vSuma(yogur, 1), vSuma(fideo, 1), vSuma(salsa, 1))
	caso("combo con reparto exacto y varios juegos", []vOferta{combo}, vSuma(fideo, 1), vSuma(salsa, 1), vSuma(fideo, 1), vSuma(salsa, 2))
	caso("cruzada con pesable", []vOferta{cruzada}, vPesa(queso, 100, 0), vSuma(pan, 1), vSuma(pan, 1), vPesa(queso, 250, 0), vSaca("quitar", 1))
	caso("cruzada: acumulados truncados", []vOferta{cruzada}, vSuma(pan, 1), vPesa(queso, 60, 0), vPesa(queso, 70, 0))
	caso("cruzada en porcentaje", []vOferta{porciento}, vSuma(pan, 1), vPesa(queso, 100, 0), vPesa(queso, 0, 123_333))
	caso("cruzada: el renglón nunca en cero", []vOferta{grande}, vSuma(pan, 1), vPesa(queso, 100, 0))
	corta := cruzada
	corta.VigenciaHasta = "2026-12-15T12:30:00.000Z"
	caso("cruzada terminada: conserva y no agranda", []vOferta{corta}, vSuma(pan, 1), vPesa(queso, 100, 0),
		vEn("2026-12-15T12:30:00.001Z", vSuma(pan, 1)), vEn("2026-12-15T13:00:00.000Z", vPesa(queso, 100, 0)),
		vEn("2026-12-15T13:00:00.000Z", vSaca("quitar", 0)), vEn("2026-12-15T13:00:00.000Z", vSuma(pan, 1)))
	finalizada, otra := yog, vLleva(2, yogur, 2, 300_000)
	finalizada.ID, finalizada.VigenciaHasta = 1, "2026-12-14T00:00:00.000Z"
	caso("la puesta terminada no se suma con la nueva", []vOferta{finalizada, otra}, vAplica(vLinea(yogur, 1, 2, 200_000)))
	caso("cruzada sobre renglón con oferta no descuenta", []vOferta{cruzada}, vAplica(vLinea(pan, 0, 1, 100_000), vPesada(queso, 5, 100, 1_200_000)))

	// Se pisan.
	for _, x := range []struct {
		lineas []int64
		precio int64
	}{{[]int64{1}, 180_000}, {[]int64{2}, 180_000}, {[]int64{3}, 180_000}, {[]int64{1, 1}, 180_000}, {[]int64{4}, 150_000},
		{[]int64{2, 3}, 180_000}, {[]int64{2}, 175_000}} {
		var l []vRenglon
		for _, n := range x.lineas {
			l = append(l, vLinea(yogur, 0, n, 200_000))
		}
		caso(fmt.Sprintf("se pisan %v a %d", x.lineas, x.precio), []vOferta{vO(2, "PRECIO", x.precio, vUno(yogur)), vLleva(3, yogur, 2, 350_000)}, vAplica(l...))
	}
	termina := vO(2, "PRECIO", 180_000, vUno(yogur))
	corto := vLleva(3, yogur, 2, 350_000)
	corto.VigenciaHasta = "2026-12-15T13:00:00.000Z"
	caso("al terminar una de las dos, la otra sigue en el renglón libre", []vOferta{termina, corto}, vSuma(yogur, 1),
		vEn("2026-12-15T14:00:00.000Z", vSuma(yogur, 1)))
	panBarato := vO(10, "PRECIO", 80_000, vUno(pan))
	caso("cruzada contra precio", []vOferta{cruzada, panBarato}, vSuma(pan, 1), vPesa(queso, 100, 0))
	dos := cruzada
	dos.Items = append(slices.Clone(cruzada.Items), vIt(salsa, 1000, "COMPLEMENTO"))
	panFideos := vO(10, "COMBO", 270_000, vUno(pan), vUno(fideo))
	caso("cruzada con dos complementos y combo", []vOferta{dos, panFideos}, vSuma(pan, 1), vSuma(salsa, 1), vPesa(queso, 100, 0), vSuma(fideo, 1))
	caso("combo que se pisa con precio", []vOferta{combo, vO(20, "PRECIO", 170_000, vUno(fideo))}, vSuma(fideo, 1), vSuma(salsa, 1))

	// Menos juegos de los que entran (ADR 0098).
	menos := []vOferta{vLleva(1, pan, 3, 200_000), vLleva(2, pan, 2, 138_000)}
	var pasos []vPaso
	for range 10 {
		pasos = append(pasos, vSuma(pan, 1))
	}
	caso("menos juegos conviene más", menos, pasos...)

	// Grupo de precio.
	grupo := vLleva(9, comun, 2, 350_000)
	grupo.Mezcla, grupo.Items = true, []vItemOferta{vUno(comun), vUno(zero), vUno(light)}
	caso("grupo mezcla sabores", []vOferta{grupo}, vSuma(comun, 1), vSuma(zero, 1), vSuma(light, 1), vSuma(comun, 2), vSaca("quitar", 0))
	sinMezcla := grupo
	sinMezcla.Mezcla = false
	caso("sin grupo no mezcla", []vOferta{sinMezcla}, vSuma(comun, 1), vSuma(zero, 1), vSuma(comun, 1))
	surtido := vLleva(1, comun, 3, 204_000)
	surtido.Mezcla, surtido.Items = true, []vItemOferta{vUno(comun), vUno(zero)}
	caso("grupo que se pisa, en los dos órdenes", []vOferta{surtido, vO(2, "PRECIO", 93_000, vUno(comun))},
		vSuma(zero, 2), vSuma(comun, 2), vSaca("quitar", 0), vSuma(zero, 2))

	// Por kilo.
	q17, q15, q15b := vO(1, "PRECIO", 1_000_000, vUno(queso)), vO(2, "PRECIO", 900_000, vUno(queso)), vO(3, "PRECIO", 900_000, vUno(queso))
	caso("por kilo, una", []vOferta{q17}, vPesa(queso, 250, 0), vPesa(queso, 0, 500_000), vPesa(queso, 250, 0), vSaca("restar", 0))
	caso("por kilo, dos", []vOferta{q17, q15}, vPesa(queso, 333, 0), vPesa(queso, 0, 500_001))
	caso("por kilo, empate", []vOferta{q15b, q15}, vPesa(queso, 0, 500_000))
	finQ := q17
	finQ.VigenciaHasta = "2026-12-15T12:30:00.000Z"
	caso("por kilo terminada conserva lo puesto", []vOferta{finQ, q15b}, vPesa(queso, 100, 0), vEn("2026-12-15T13:00:00.000Z", vPesa(queso, 100, 0)))

	// Packs, genéricos, pesables y lo que no se puede.
	caso("pack con precio propio, sin precio propio y suelto", []vOferta{vLleva(7, pack, 2, 350_000)},
		vPaso{Op: "sumar", Ahora: vAhora, Producto: pack, Codigo: "600"}, vPaso{Op: "sumar", Ahora: vAhora, Producto: pack, Codigo: "1200"},
		vPaso{Op: "sumar", Ahora: vAhora, Producto: pack, Codigo: "100"}, vSuma(pack, 3), vSaca("uno", 0), vSaca("uno", 1), vSaca("restar", 1))
	caso("genérico", nil, vPaso{Op: "sumar", Ahora: vAhora, Producto: generico, Importe: 123_456, Multiplicador: 3},
		vPaso{Op: "sumar", Ahora: vAhora, Producto: generico, Importe: 123_456}, vSaca("uno", 0), vSaca("restar", 0),
		vPaso{Op: "sumar", Ahora: vAhora, Producto: generico})
	caso("lo que se rechaza", nil, vPesa(sinPrecio, 100, 0), vPesa(queso, 0, 1), vPesa(queso, 1_000_001, 0), vPesa(queso, 100, 100),
		vSuma(yogur, 1001), vSaca("restar", 4), vPesa(queso, 1, 0), vSaca("uno", 0))
	caso("tope del total", nil, vPaso{Op: "sumar", Ahora: vAhora, Producto: generico, Importe: 9_000_000_000},
		vPaso{Op: "sumar", Ahora: vAhora, Producto: generico, Importe: 9_000_000_000})

	// Productos que no entran exactos en un entero de 53 bits.
	caros := []vProducto{vP(1, "Caro A", "NORMAL", 3_333_333_331), vP(2, "Caro B", "NORMAL", 2_999_999_999), vP(3, "Caro kilo", "PESABLE", 9_999_999_999)}
	kilo := vO(2, "CRUZADA", 0, vIt(1, 1000, "DISPARADOR"), vIt(3, 7, "COMPLEMENTO"))
	kilo.DescuentoPB = 9_999
	casos = append(casos, vCaso{Nombre: "importes grandes", Agrupar: true, Productos: caros,
		Ofertas: []vOferta{vO(1, "COMBO", 1_000_000_007, vUno(1), vUno(2)), kilo},
		Pasos:   []vPaso{vSuma(1, 1), vSuma(2, 1), vSuma(1, 1), vPesa(3, 13, 0), vPesa(3, 999, 0)}})

	// Vigencia y días en Buenos Aires: 2026-12-28 es lunes, y la medianoche de allá son las 03:00 UTC.
	lunes := vO(1, "PRECIO", 150_000, vUno(yogur))
	lunes.DiasSemana = []int{1}
	domingo := vO(2, "PRECIO", 160_000, vUno(salsa))
	domingo.DiasSemana = []int{7}
	desde := vO(3, "PRECIO", 90_000, vUno(pan))
	desde.VigenciaDesde, desde.VigenciaHasta = "2026-12-28T03:00:00.000Z", "2026-12-28T03:00:00.000Z"
	for _, a := range []string{"2026-12-28T02:59:59.999Z", "2026-12-28T03:00:00.000Z", "2026-12-28T03:00:00.001Z", "2026-12-29T02:59:59.999Z",
		"2026-12-29T03:00:00.000Z"} {
		caso("días y vigencia "+a, []vOferta{lunes, domingo, desde}, vEn(a, vSuma(yogur, 1)), vEn(a, vSuma(salsa, 1)), vEn(a, vSuma(pan, 1)))
	}

	return casos
}

// ---- Tickets al azar ----

func vCasoAlAzar(azar *rand.Rand, n int) vCaso {
	entre := func(a, b int64) int64 { return a + azar.Int64N(b-a+1) }
	base := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC).Add(time.Duration(entre(0, 96)) * time.Hour)
	if azar.IntN(3) == 0 { // al borde de la medianoche de Buenos Aires
		base = time.Date(2026, 12, 28, 2, 59, 0, 0, time.UTC).Add(time.Duration(entre(0, 2)) * time.Minute)
	}
	fecha := func(t time.Time) string { return t.Format("2006-01-02T15:04:05.000Z") }
	c := vCaso{Nombre: fmt.Sprintf("al azar %d", n), Agrupar: azar.IntN(8) > 0, Ofertas: []vOferta{}}
	redondos := azar.IntN(2) == 0
	precio := func() int64 {
		if redondos {
			return entre(5, 30) * 10_000
		}
		return entre(1_001, 399_999)
	}
	for id := int64(1); id <= 4; id++ {
		c.Productos = append(c.Productos, vP(id, fmt.Sprintf("Producto %d", id), "NORMAL", precio()))
	}
	if azar.IntN(2) == 0 { // 2 o 3 sabores al mismo precio
		for i := 1; i < 2+azar.IntN(2); i++ {
			c.Productos[i].Precio = c.Productos[0].Precio
		}
	}
	propio := precio() * 5
	c.Productos[3].Codigos = []vCodigo{{"601", 6, &propio}, {"1201", 12, nil}}
	c.Productos = append(c.Productos, vP(5, "Fiambre", "PESABLE", entre(100_001, 2_000_000)), vP(6, "Queso", "PESABLE", entre(10, 200)*10_000),
		vP(7, "Varios", "PRECIO_LIBRE", -1))
	alguno := func() vProducto { return c.Productos[azar.IntN(6)] }
	rebaja := func(normal int64) int64 { return max(1, normal*entre(55, 99)/100) }
	for id := int64(1); id <= entre(1, 7); id++ {
		a, b := alguno(), alguno()
		for b.ID == a.ID {
			b = alguno()
		}
		cant := func(p vProducto) int64 {
			if p.Tipo == "PESABLE" {
				return entre(1, 6) * 50
			}
			return entre(1, 2) * 1000
		}
		o := vO(id*10+entre(0, 9), "PRECIO", rebaja(*a.Precio), vUno(a.ID))
		switch azar.IntN(5) {
		case 1:
			m := entre(2, 4)
			o.Tipo, o.CantidadMinima, o.PrecioCentavos = "CANTIDAD", m, rebaja(m**a.Precio)
			if a.ID <= 3 && azar.IntN(3) > 0 {
				o.Mezcla, o.Items = true, nil
				for p := int64(1); p <= entre(2, 3); p++ {
					o.Items = append(o.Items, vUno(p))
				}
				o.PrecioCentavos = rebaja(m * *c.Productos[0].Precio)
			}
		case 2:
			ca, cb := cant(a), cant(b)
			normal := *a.Precio*ca/1000 + *b.Precio*cb/1000
			o.Tipo, o.PrecioCentavos, o.Items = "COMBO", rebaja(normal), []vItemOferta{vIt(a.ID, ca, "ITEM"), vIt(b.ID, cb, "ITEM")}
		case 3, 4:
			cb := cant(b)
			o.Tipo, o.PrecioCentavos = "CRUZADA", 0
			o.Items = []vItemOferta{vIt(a.ID, cant(a), "DISPARADOR"), vIt(b.ID, cb, "COMPLEMENTO")}
			if azar.IntN(2) == 0 {
				o.DescuentoPB = entre(100, 9_000)
			} else {
				o.DescuentoCentavos = max(1, *b.Precio*cb/1000*entre(5, 120)/100)
			}
		}
		if azar.IntN(3) == 0 {
			o.VigenciaDesde = fecha(base.Add(-time.Duration(entre(0, 3)) * 24 * time.Hour))
		}
		switch azar.IntN(6) {
		case 0: // termina con el ticket abierto
			o.VigenciaHasta = fecha(base.Add(time.Duration(entre(0, 6)) * time.Minute))
		case 1: // empieza con el ticket abierto
			o.VigenciaDesde = fecha(base.Add(time.Duration(entre(1, 4)) * time.Minute))
		}
		if azar.IntN(5) == 0 {
			for d := 1; d <= 7; d++ {
				if azar.IntN(2) == 0 {
					o.DiasSemana = append(o.DiasSemana, d)
				}
			}
		}
		c.Ofertas = append(c.Ofertas, o)
	}
	for i := range entre(3, 12) {
		p := vPaso{Op: "sumar", Ahora: fecha(base.Add(time.Duration(i) * time.Minute))}
		switch r := azar.IntN(12); {
		case r == 0:
			p.Op, p.Posicion = "restar", azar.IntN(5)
		case r == 1:
			p.Op, p.Posicion = "quitar", azar.IntN(5)
		case r == 2:
			p.Op, p.Posicion = "uno", azar.IntN(5)
		default:
			prod := c.Productos[azar.IntN(len(c.Productos))]
			p.Producto = prod.ID
			switch prod.Tipo {
			case "PESABLE":
				if azar.IntN(3) == 0 {
					p.Importe = entre(1_000, 500_000)
				} else {
					p.Gramos = entre(1, 16) * 50
					if azar.IntN(2) == 0 {
						p.Gramos = entre(1, 900)
					}
				}
			case "PRECIO_LIBRE":
				p.Importe, p.Multiplicador = entre(1, 500_000), entre(1, 3)
			default:
				p.Multiplicador = entre(1, 4)
				if azar.IntN(6) == 0 {
					p.Multiplicador = entre(5, 30)
				}
				if len(prod.Codigos) > 0 && azar.IntN(2) == 0 {
					p.Codigo = prod.Codigos[azar.IntN(len(prod.Codigos))].Codigo
					p.Multiplicador = 1
				}
			}
		}
		c.Pasos = append(c.Pasos, p)
	}
	return c
}

func vGenerar(t *testing.T) []byte {
	t.Helper()
	casos := vCasosEscritos()
	azar := rand.New(rand.NewPCG(20261230, 95))
	for i := range 350 {
		casos = append(casos, vCasoAlAzar(azar, i))
	}
	var out bytes.Buffer
	out.WriteString("[\n")
	for i := range casos {
		vResolver(t, &casos[i])
		linea, err := json.Marshal(casos[i])
		if err != nil {
			t.Fatal(err)
		}
		if i > 0 {
			out.WriteString(",\n")
		}
		out.Write(linea)
	}
	out.WriteString("\n]\n")
	return out.Bytes()
}

func TestVectoresTicket_RF95(t *testing.T) {
	quiero := vGenerar(t)
	if *actualizarTickets {
		if err := os.WriteFile(rutaVectoresTicket, quiero, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	hay, err := os.ReadFile(rutaVectoresTicket)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(hay, quiero) {
		t.Fatal("testdata/ofertas/ticket.json no está al día: regeneralo con -args -actualizar-tickets y revisá el cambio")
	}
}
