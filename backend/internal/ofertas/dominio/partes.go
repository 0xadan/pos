package dominio

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Estados de una oferta que miran los carteles (el servicio guarda el estado como texto). Solo se imprime una ACTIVA.
const (
	EstadoOfertaActiva     = "ACTIVA"
	EstadoOfertaFinalizada = "FINALIZADA"
)

// ProductoCartel es un producto del cartel.
type ProductoCartel struct {
	ProductoID        int64   `json:"producto_id"`
	Nombre            string  `json:"nombre"`
	CantidadMilesimas int64   `json:"cantidad_milesimas"`
	Pesable           bool    `json:"pesable"`
	Presentacion      *string `json:"presentacion"`
	CodigoBarras      *string `json:"codigo_barras"`
	// PrecioNormalCentavos es el precio normal vigente (por kilo si es pesable); ImporteCentavos es
	// precio normal × cantidad (dinero.ImporteLinea).
	PrecioNormalCentavos int64 `json:"precio_normal_centavos"`
	ImporteCentavos      int64 `json:"importe_centavos"`
}

// PrecioUnidad es el precio por kilo o litro y por 100 g o ml (RF-16). Llevando es N en una oferta por
// cantidad (el precio de cada unidad llevando N); null en las demás.
type PrecioUnidad struct {
	Unidad            string `json:"unidad"` // "KG" o "L"
	PorUnidadCentavos int64  `json:"por_unidad_centavos"`
	Por100Centavos    int64  `json:"por_100_centavos"`
	Llevando          *int64 `json:"llevando"`
	// Solo en una oferta por kilo (propuesta 0130): qué va en grande ("KG" o, en fiambrería, "100") y el precio
	// normal y el ahorro de los 100 g (los del kilo son antes_centavos y ahorro_centavos); null en las demás y si
	// no hay ahorro.
	Destacar             *string `json:"destacar"`
	AntesPor100Centavos  *int64  `json:"antes_por_100_centavos"`
	AhorroPor100Centavos *int64  `json:"ahorro_por_100_centavos"`
}

// VigenciaCartel es la vigencia de la oferta tal como la dice el cartel.
type VigenciaCartel struct {
	Desde string `json:"desde"` // UTC, RFC 3339
	Hasta string `json:"hasta"`
	Dias  int64  `json:"dias"` // días locales de Buenos Aires, de desde a hasta inclusive
	// DiasSemana son los días elegidos (1 = lunes … 7 = domingo); vacía = todos los días.
	DiasSemana []int  `json:"dias_semana"`
	SoloHoy    bool   `json:"solo_hoy"`
	Texto      string `json:"texto"`
}

// Modelos son los modelos del lienzo del Dueño que le sirven a la oferta (vacíos, nunca null).
type Modelos struct {
	Vertical   []string `json:"vertical"`
	Horizontal []string `json:"horizontal"`
	Tira       []string `json:"tira"`
	A4         []string `json:"a4"`
}

// EscalonCartel es un renglón del cartel de una escalera: desde cuántas unidades y a cuánto cada una.
type EscalonCartel struct {
	CantidadDesde  int64 `json:"cantidad_desde"`
	PrecioCentavos int64 `json:"precio_centavos"`
}

// CategoriaCartel es la categoría que nombran el cartel y la publicación de una oferta por categoría.
type CategoriaCartel struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
}

// PartesCartel es todo lo que dice un cartel de oferta, calculado al centavo (RF-16, CP-73).
// Lo que no aplica va nil.
type PartesCartel struct {
	OfertaID          int64            `json:"oferta_id"`
	Version           string           `json:"version"`
	Tipo              string           `json:"tipo"`
	Estado            string           `json:"estado"`
	VigenteAhora      bool             `json:"vigente_ahora"`
	Titulo            string           `json:"titulo"`
	Banda             string           `json:"banda"`
	Comercio          string           `json:"comercio"`
	Productos         []ProductoCartel `json:"productos"`
	PrecioCentavos    *int64           `json:"precio_centavos"`
	AntesCentavos     *int64           `json:"antes_centavos"`
	AhorroCentavos    *int64           `json:"ahorro_centavos"`
	Porcentaje        *int64           `json:"porcentaje"` // entero, redondeado para abajo
	CadaUnaCentavos   *int64           `json:"cada_una_centavos"`
	Condicion         *string          `json:"condicion"`
	DescuentoCentavos *int64           `json:"descuento_centavos"`
	DescuentoPB       *int64           `json:"descuento_pb"`
	PrecioUnidad      *PrecioUnidad    `json:"precio_unidad"`
	Vigencia          VigenciaCartel   `json:"vigencia"`
	Modelos           Modelos          `json:"modelos"`
	// Escalones es solo de la escalera, de menor a mayor cantidad; en los demás tipos no va.
	Escalones []EscalonCartel `json:"escalones,omitempty"`
	// Categoria es solo de la oferta por categoría, que no lleva productos ni precios; en los demás tipos no va.
	Categoria *CategoriaCartel `json:"categoria,omitempty"`
	// MontoMinimoCentavos es solo de la oferta por monto, que tampoco lleva productos ni precios.
	MontoMinimoCentavos *int64 `json:"monto_minimo_centavos,omitempty"`
	// ModeloPredeterminado es el que se usa siempre (clave fija o "subido:<id>"); null = el último usado (ADR 0082).
	ModeloPredeterminado *string `json:"modelo_predeterminado"`

	// ActualizadaEn es el updated_at de la oferta (entra en la versión; no se expone).
	ActualizadaEn string `json:"-"`
}

// EntradaPartes es lo que hace falta para armar las partes: la oferta con los datos vigentes de sus
// productos, su estado y updated_at, el comercio, la hora y la zona (Buenos Aires).
type EntradaPartes struct {
	OfertaID      int64
	Oferta        Oferta
	Estado        string
	ActualizadaEn time.Time
	Ahora         time.Time
	Comercio      string
	Zona          *time.Location
	// Categoria es la de una oferta por categoría; nil en las demás.
	Categoria *CategoriaCartel
}

func entero(v dinero.Centavos) *int64 { x := int64(v); return &x }

// ArmarPartes calcula las partes del cartel. Pura: sin base ni reloj. Toda división de importes vive
// en shared/dinero.
func ArmarPartes(e EntradaPartes) (PartesCartel, error) {
	o := e.Oferta.ComoUno()
	p := PartesCartel{
		OfertaID: e.OfertaID, Tipo: string(o.Tipo), Estado: e.Estado, Titulo: o.Titulo, Comercio: e.Comercio,
		ActualizadaEn: e.ActualizadaEn.UTC().Format(time.RFC3339Nano),
		Productos:     make([]ProductoCartel, 0, len(o.Items)),
	}
	for _, it := range o.Items {
		pc := ProductoCartel{ProductoID: it.ProductoID, Nombre: it.Nombre, CantidadMilesimas: int64(it.CantidadMilesimas),
			Pesable: it.TipoProducto == TipoProductoPesable, PrecioNormalCentavos: int64(it.PrecioNormalCentavos)}
		imp, err := dinero.ImporteLinea(it.PrecioNormalCentavos, it.CantidadMilesimas)
		if err != nil {
			return PartesCartel{}, err
		}
		pc.ImporteCentavos = int64(imp)
		if !pc.Pesable && it.ContenidoMilesimas > 0 && it.UnidadContenido != "" {
			t := Presentacion(it.ContenidoMilesimas, it.UnidadContenido)
			pc.Presentacion = &t
		}
		if it.CodigoBarras != "" {
			c := it.CodigoBarras
			pc.CodigoBarras = &c
		}
		p.Productos = append(p.Productos, pc)
	}
	p.VigenteAhora = e.Estado == EstadoOfertaActiva && !e.Ahora.Before(o.VigenciaDesde) && e.Ahora.Before(o.VigenciaHasta)
	p.Vigencia = vigenciaPartes(o, e.Zona, p.VigenteAhora)

	switch o.Tipo {
	case TipoPrecio, TipoCantidad, TipoCombo:
		if err := importesPartes(&p, o); err != nil {
			return PartesCartel{}, err
		}
		if err := precioUnidadPartes(&p, o); err != nil {
			return PartesCartel{}, err
		}
	case TipoCruzada:
		c, err := ArmarCartel(o, e.Comercio, e.Zona)
		if err != nil {
			return PartesCartel{}, err
		}
		p.Banda, p.Condicion = "PROMO", &c.Detalle
		if o.DescuentoCentavos > 0 {
			p.DescuentoCentavos = entero(o.DescuentoCentavos)
		}
		if o.DescuentoPB > 0 {
			pb := int64(o.DescuentoPB)
			p.DescuentoPB = &pb
		}
	case TipoEscalera:
		p.Banda = "OFERTA"
		if normal := e.Oferta.menorPrecioNormal(); normal > 0 { // el de «Llevando 1»
			p.AntesCentavos = entero(normal)
		}
		for _, esc := range o.Escalones {
			p.Escalones = append(p.Escalones, EscalonCartel{CantidadDesde: esc.CantidadDesde, PrecioCentavos: int64(esc.PrecioCentavos)})
		}
	case TipoCategoria: // sin precios: la categoría y el porcentaje; quién participa no va en el papel
		if e.Categoria == nil {
			return PartesCartel{}, fmt.Errorf("cartel: falta la categoría de la oferta %d", e.OfertaID)
		}
		pb := int64(o.DescuentoPB)
		p.Banda, p.Categoria, p.DescuentoPB = "OFERTA", e.Categoria, &pb
	case TipoMonto:
		pb, donde := int64(o.DescuentoPB), EnProductosParticipantes
		p.Banda, p.DescuentoPB, p.Condicion = "OFERTA", &pb, &donde
		p.MontoMinimoCentavos = entero(o.MontoMinimoCentavos)
	default:
		return PartesCartel{}, fmt.Errorf("cartel: tipo de oferta desconocido %q", o.Tipo)
	}
	p.Modelos = modelosPartes(p, o)
	p.Version = Version(p)
	return p, nil
}

// modeloEscalera es el cartel propio de la escalera. No está en ModelosFijos: no se elimina ni se predetermina, y un
// modelo subido no la reemplaza.
const modeloEscalera = "escalera"

// modeloCategoria es el cartel propio de la oferta por categoría (80 mm y A4), con las mismas reglas que el de la escalera.
const modeloCategoria = "categoria"

// modeloMonto es el cartel propio de la oferta por monto (80 mm y A4).
const modeloMonto = "monto"

// CartelPropio dice si el tipo tiene solo su cartel: no admite modelos subidos ni predeterminado.
func CartelPropio(t TipoOferta) bool { return t == TipoEscalera || EnPorcentaje(t) }

// Topes que acotan las multiplicaciones del cartel (los mismos de Validar y de la migración 0055).
const (
	maxCantidadMinima = 100_000
	maxContenidoNeto  = 1_000_000
)

// importesPartes llena precio, antes, ahorro, porcentaje y cada una (decisión 11: con ahorro ≤ 0 no hay
// antes, ahorro ni %; con % < 1 no hay %).
func importesPartes(p *PartesCartel, o Oferta) error {
	p.PrecioCentavos = entero(o.PrecioCentavos)
	var antes dinero.Centavos
	switch o.Tipo {
	case TipoPrecio:
		p.Banda = "OFERTA"
		if len(o.Items) > 0 {
			antes = o.Items[0].PrecioNormalCentavos
		}
	case TipoCantidad:
		// Mismo tope que Validar (2..100.000): N×1000 y N×contenido (≤ 1.000.000) no desbordan int64.
		if o.CantidadMinima < 2 || o.CantidadMinima > maxCantidadMinima {
			return fmt.Errorf("cartel: cantidad mínima fuera de rango %d", o.CantidadMinima)
		}
		p.Banda = "LLEVANDO " + strconv.FormatInt(o.CantidadMinima, 10)
		if len(o.Items) > 0 {
			var err error
			if antes, err = dinero.ImporteLinea(o.Items[0].PrecioNormalCentavos, dinero.Milesimas(o.CantidadMinima*1000)); err != nil {
				return err
			}
		}
		cada, err := dinero.PrecioCadaUna(o.PrecioCentavos, o.CantidadMinima)
		if err != nil {
			return err
		}
		p.CadaUnaCentavos = entero(cada)
	case TipoCombo:
		p.Banda = "COMBO"
		for _, it := range o.Items {
			imp, err := dinero.ImporteLinea(it.PrecioNormalCentavos, it.CantidadMilesimas)
			if err != nil {
				return err
			}
			antes += imp
		}
	}
	ahorro := antes - o.PrecioCentavos
	if ahorro <= 0 {
		return nil
	}
	p.AntesCentavos, p.AhorroCentavos = entero(antes), entero(ahorro)
	pct, err := dinero.PorcentajeHaciaAbajo(ahorro, antes)
	if err != nil {
		return err
	}
	if pct >= 1 {
		p.Porcentaje = &pct
	}
	return nil
}

// precioUnidadPartes llena el precio por kg o litro de un producto con contenido neto (PRECIO y
// CANTIDAD) o de un pesable (el precio ya es por kg). COMBO y CRUZADA no llevan.
func precioUnidadPartes(p *PartesCartel, o Oferta) error {
	if o.Tipo == TipoCombo || len(o.Items) != 1 {
		return nil
	}
	it := o.Items[0]
	var medida int64
	var unidad string
	var llevando *int64
	switch {
	case it.TipoProducto == TipoProductoPesable && o.Tipo == TipoPrecio:
		medida, unidad = 1000, "KG" // el precio de la oferta es por kg
	case it.ContenidoMilesimas > 0 && it.UnidadContenido != "" && it.TipoProducto != TipoProductoPesable:
		n := int64(1)
		if o.Tipo == TipoCantidad {
			n = o.CantidadMinima
			llevando = &n
		}
		if it.ContenidoMilesimas > maxContenidoNeto {
			return fmt.Errorf("cartel: contenido neto fuera de rango %d", it.ContenidoMilesimas)
		}
		medida = n * it.ContenidoMilesimas
		unidad = "KG"
		if it.UnidadContenido == "ML" {
			unidad = "L"
		}
	default:
		return nil
	}
	m, err := dinero.PrecioPorMedida(o.PrecioCentavos, medida)
	if err != nil {
		return err
	}
	p.PrecioUnidad = &PrecioUnidad{Unidad: unidad, PorUnidadCentavos: int64(m.PorMil), Por100Centavos: int64(m.PorCien), Llevando: llevando}
	if !o.PorKilo() {
		return nil
	}
	destacar := "KG"
	if o.DestacaCien() {
		destacar = "100"
	}
	p.PrecioUnidad.Destacar = &destacar
	if p.AntesCentavos != nil {
		antes, err := dinero.PrecioPorMedida(dinero.Centavos(*p.AntesCentavos), 1000)
		if err != nil {
			return err
		}
		// Redondeados, los 100 g pueden quedar iguales con y sin oferta: ahí no hay «antes» ni ahorro que mostrar.
		if ahorro := antes.PorCien - m.PorCien; ahorro > 0 {
			p.PrecioUnidad.AntesPor100Centavos = entero(antes.PorCien)
			p.PrecioUnidad.AhorroPor100Centavos = entero(ahorro)
		}
	}
	return nil
}

// vigenciaPartes arma la vigencia: días locales de Buenos Aires de desde a hasta inclusive.
func vigenciaPartes(o Oferta, zona *time.Location, vigente bool) VigenciaCartel {
	d := o.VigenciaDesde.In(zona)
	h := ultimoDiaVigencia(o.VigenciaHasta, zona)
	dia := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	dias := int64(dia(h).Sub(dia(d))/(24*time.Hour)) + 1
	if dias < 1 {
		dias = 1
	}
	return VigenciaCartel{
		Desde: o.VigenciaDesde.UTC().Format(time.RFC3339), Hasta: o.VigenciaHasta.UTC().Format(time.RFC3339),
		Dias: dias, DiasSemana: ListaDias(o.DiasSemana), SoloHoy: dias == 1 && vigente, Texto: vigenciaCartel(o, zona),
	}
}

// modelosPartes dice qué modelos del lienzo le sirven a la oferta (decisión 11: se apagan los que
// necesitan un ahorro o un porcentaje que no hay).
func modelosPartes(p PartesCartel, o Oferta) Modelos {
	m := Modelos{Vertical: []string{}, Horizontal: []string{}, Tira: []string{}, A4: []string{}}
	conAhorro := p.AhorroCentavos != nil && p.Porcentaje != nil
	if o.Tipo == TipoEscalera { // un solo cartel, el de 80 mm vertical
		m.Vertical = append(m.Vertical, modeloEscalera)
		return m
	}
	if o.Tipo == TipoCategoria {
		m.Vertical, m.A4 = append(m.Vertical, modeloCategoria), append(m.A4, modeloCategoria)
		return m
	}
	if o.Tipo == TipoMonto {
		m.Vertical, m.A4 = append(m.Vertical, modeloMonto), append(m.A4, modeloMonto)
		return m
	}
	if o.Tipo == TipoCruzada {
		if p.DescuentoPB != nil {
			m.A4 = append(m.A4, "porcentaje")
		}
		m.A4 = append(m.A4, "condicion")
	} else {
		ochenta := []string{"precio_gigante", "semana"}
		if conAhorro {
			ochenta = append(ochenta, "estrella", "antes_ahora", "cinta")
		}
		m.Vertical, m.Horizontal = append(m.Vertical, ochenta...), append(m.Horizontal, ochenta...)
		m.A4 = append(m.A4, "precio")
		if p.Porcentaje != nil {
			m.A4 = append(m.A4, "porcentaje")
		}
		switch o.Tipo {
		case TipoPrecio:
			m.Tira = append(m.Tira, "estante", "verduleria") // la primera sirve para cualquier rubro (propuesta 0134)
			if len(o.Items) == 1 && o.Items[0].TipoProducto == TipoProductoPesable {
				m.A4 = append(m.A4, "pesable")
			}
		case TipoCantidad:
			if len(o.Items) == 1 && o.CantidadMinima == 2 {
				normal := o.Items[0].PrecioNormalCentavos
				if o.PrecioCentavos == normal { // 2 por el precio de 1
					m.Tira = append(m.Tira, "dos_por_uno")
					m.A4 = append(m.A4, "dos_por_uno")
				}
				if p.AhorroCentavos != nil && 2**p.AhorroCentavos == int64(normal) { // la segunda sale la mitad
					m.A4 = append(m.A4, "segunda_al_50")
				}
			}
		case TipoCombo:
			m.Tira = append(m.Tira, "combo")
			m.A4 = append(m.A4, "fiambreria")
		}
	}
	if p.Vigencia.SoloHoy {
		m.A4 = append(m.A4, "solo_hoy")
	}
	return m
}

// Version resume lo que dice el cartel: importes, productos (id, nombre, cantidad, presentación y
// código de barras), tipo, título, comercio, estado, vigencia y updated_at de la oferta. 16 hex. No mira
// p.Version ni la hora actual: con los mismos datos da lo mismo.
func Version(p PartesCartel) string {
	var b strings.Builder
	num := func(v *int64) string {
		if v == nil {
			return "-"
		}
		return strconv.FormatInt(*v, 10)
	}
	txt := func(v *string) string {
		if v == nil {
			return "-"
		}
		return *v
	}
	fmt.Fprintf(&b, "oferta:%d|tipo:%s|estado:%s|titulo:%q|banda:%s|comercio:%q|desde:%s|hasta:%s|upd:%s\n",
		p.OfertaID, p.Tipo, p.Estado, p.Titulo, p.Banda, p.Comercio, p.Vigencia.Desde, p.Vigencia.Hasta, p.ActualizadaEn)
	if len(p.Vigencia.DiasSemana) > 0 { // sin días elegidos la versión no cambia
		fmt.Fprintf(&b, "dias:%v\n", p.Vigencia.DiasSemana)
	}
	fmt.Fprintf(&b, "imp:%s|%s|%s|%s|%s|%s|%s|%s\n", num(p.PrecioCentavos), num(p.AntesCentavos), num(p.AhorroCentavos),
		num(p.Porcentaje), num(p.CadaUnaCentavos), num(p.DescuentoCentavos), num(p.DescuentoPB), txt(p.Condicion))
	if u := p.PrecioUnidad; u != nil {
		fmt.Fprintf(&b, "unidad:%s|%d|%d|%s\n", u.Unidad, u.PorUnidadCentavos, u.Por100Centavos, num(u.Llevando))
		if u.Destacar != nil { // solo por kilo: la versión de los demás no cambia
			fmt.Fprintf(&b, "kilo:%s|%s\n", *u.Destacar, num(u.AntesPor100Centavos))
		}
	}
	if c := p.Categoria; c != nil { // solo por categoría: la versión de los demás no cambia
		fmt.Fprintf(&b, "categoria:%d|%q\n", c.ID, c.Nombre)
	}
	if m := p.MontoMinimoCentavos; m != nil { // solo por monto: la versión de los demás no cambia
		fmt.Fprintf(&b, "monto:%d\n", *m)
	}
	for _, esc := range p.Escalones { // solo la escalera: la versión de los demás no cambia
		fmt.Fprintf(&b, "escalon:%d|%d\n", esc.CantidadDesde, esc.PrecioCentavos)
	}
	for _, pr := range p.Productos {
		fmt.Fprintf(&b, "prod:%d|%q|%d|%t|%s|%s|%d|%d\n", pr.ProductoID, pr.Nombre, pr.CantidadMilesimas, pr.Pesable, txt(pr.Presentacion), txt(pr.CodigoBarras), pr.PrecioNormalCentavos, pr.ImporteCentavos)
	}
	return hash16(b.String())
}

// VersionLista es la versión de la «Lista de ofertas»: depende de la versión de cada oferta vigente y
// de su orden.
func VersionLista(versiones []string) string { return hash16(strings.Join(versiones, "\n")) }

func hash16(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])[:16]
}
