package dominio

import (
	"cmp"
	"slices"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Participantes de una oferta en porcentaje (RF-14, RN-31, CP-134, CP-135): cada producto pasa el piso por su cuenta,
// sobre 1 unidad o 1 kg.

// Motivo dice por qué un producto quedó afuera.
type Motivo string

const (
	MotivoSinCosto        Motivo = "SIN_COSTO"
	MotivoNoLlegaAlMargen Motivo = "NO_LLEGA_AL_MARGEN"
	MotivoNoCubreComision Motivo = "NO_CUBRE_COMISION"
	MotivoNoAdmitido      Motivo = "NO_ADMITIDO" // precio libre o sin precio
	MotivoOtraCategoria   Motivo = "OTRA_CATEGORIA"
	MotivoDadoDeBaja      Motivo = "DADO_DE_BAJA"
	MotivoPrecioLibre     Motivo = "PRECIO_LIBRE" // solo en la oferta por monto, que mira todo el catálogo
)

// EvaluarParaOferta es EvaluarProducto con los datos de o: en la de monto el de precio libre tiene su propio motivo.
func EvaluarParaOferta(it ItemOferta, o Oferta, c ComisionAlta) ProductoEvaluado {
	p := EvaluarProducto(it, o.DescuentoPB, o.MargenMinimoPB, c)
	if o.Tipo == TipoMonto && it.TipoProducto == TipoProductoPrecioLibre {
		p.Motivo = MotivoPrecioLibre
	}
	return p
}

// ComisionAlta es la comisión más alta cargada (ver pagos).
type ComisionAlta struct {
	PB       dinero.PuntosBasicos
	Medio    string
	CuotasPB dinero.PuntosBasicos // en cuotas: solo para mostrarla
}

// ProductoEvaluado es un producto contra el piso. Los punteros van en nil si no hay precio con qué calcular.
type ProductoEvaluado struct {
	ProductoID           int64
	Nombre               string
	PorKilo              bool
	PrecioCentavos       dinero.Centavos
	PrecioOfertaCentavos dinero.Centavos
	CostoCentavos        *dinero.Centavos
	MargenCentavos       *dinero.Centavos
	ConComisionCentavos  *dinero.Centavos      // el margen menos la comisión
	MargenPB             *dinero.PuntosBasicos // sobre costo; nil si el costo es 0
	CostoEstimado        bool                  // se muestra, pero no habilita
	Participa            bool
	Motivo               Motivo
}

// EvaluarProducto mira el piso de un producto. Con varios motivos manda sin costo, después margen y después comisión.
func EvaluarProducto(it ItemOferta, descuentoPB, margenPB dinero.PuntosBasicos, c ComisionAlta) ProductoEvaluado {
	p := ProductoEvaluado{ProductoID: it.ProductoID, Nombre: it.Nombre, PorKilo: it.TipoProducto == TipoProductoPesable,
		PrecioCentavos: it.PrecioNormalCentavos, Motivo: MotivoNoAdmitido}
	if it.TipoProducto == TipoProductoPrecioLibre || it.PrecioNormalCentavos <= 0 {
		return p
	}
	p.PrecioOfertaCentavos = p.PrecioCentavos - dinero.DescuentoTruncado(p.PrecioCentavos, descuentoPB)
	p.Motivo = MotivoSinCosto
	costo, estimado, err := CostoUnitario(it)
	if err != nil {
		return p
	}
	margen := p.PrecioOfertaCentavos - costo
	p.CostoCentavos, p.MargenCentavos, p.CostoEstimado = &costo, &margen, estimado
	if costo > 0 {
		if pb, err := dinero.ProporcionPB(margen, costo); err == nil {
			p.MargenPB = &pb
		}
	}
	// Ante un número que no entra, el producto no participa.
	comision, errComision := dinero.AplicarPorcentaje(p.PrecioOfertaCentavos, c.PB)
	if errComision == nil {
		con := margen - comision
		p.ConComisionCentavos = &con
	}
	requerido, errMargen := dinero.MargenRequerido(costo, margenPB)
	switch {
	case estimado:
	case errMargen != nil || margen < requerido:
		p.Motivo = MotivoNoLlegaAlMargen
	case errComision != nil || margen < comision:
		p.Motivo = MotivoNoCubreComision
	default:
		p.Motivo, p.Participa = "", true
	}
	return p
}

// evaluarParticipantes es la del participante que menos deja, por porcentaje. Sin participantes no cumple el piso.
func evaluarParticipantes(o Oferta) (Evaluacion, error) {
	var peor *ProductoEvaluado
	var deCual ItemOferta
	for _, it := range o.Participantes {
		p := EvaluarProducto(it, o.DescuentoPB, o.MargenMinimoPB, ComisionAlta{})
		if p.MargenCentavos != nil && (peor == nil || compararMargen(p, *peor) < 0) {
			peor, deCual = &p, it
		}
	}
	var ev Evaluacion
	if peor == nil {
		return ev, nil
	}
	requerido, err := dinero.MargenRequerido(*peor.CostoCentavos, o.MargenMinimoPB)
	if err != nil {
		return ev, err
	}
	ev = Evaluacion{
		PrecioNormalCentavos: deCual.PrecioNormalCentavos, PrecioOfertaCentavos: peor.PrecioOfertaCentavos,
		DescuentoCentavos:  deCual.PrecioNormalCentavos - peor.PrecioOfertaCentavos,
		CostoTotalCentavos: *peor.CostoCentavos, CostoEstimado: peor.CostoEstimado,
		MargenCentavos: *peor.MargenCentavos, MargenPB: peor.MargenPB,
		MargenSinOfertaCentavos: deCual.PrecioNormalCentavos - *peor.CostoCentavos,
		MargenRequeridoCentavos: requerido, CumplePiso: *peor.MargenCentavos >= requerido,
	}
	if seguro := ev.MargenSinOfertaCentavos - requerido; seguro > 0 {
		ev.DescuentoMaximoSeguroCentavos = seguro
	}
	return ev, ev.ventasExtra()
}

// compararMargen ordena por el porcentaje sobre costo; sin porcentaje (costo 0) es el que más deja.
func compararMargen(a, b ProductoEvaluado) int {
	switch {
	case a.MargenPB == nil && b.MargenPB == nil:
		return 0
	case a.MargenPB == nil:
		return 1
	case b.MargenPB == nil:
		return -1
	}
	return cmp.Compare(*a.MargenPB, *b.MargenPB)
}

// FilaParticipante es el último cambio guardado de un producto en la oferta.
type FilaParticipante struct {
	ID         int64
	ProductoID int64
	Participa  bool
	Participo  bool // alguna vez entró
	SubioCosto bool
	Motivo     Motivo
	CreadoEn   time.Time
}

// Situacion es cómo está hoy un producto frente a lo guardado.
type Situacion string

const (
	SituacionParticipa      Situacion = "PARTICIPA"
	SituacionNoCumple       Situacion = "NO_CUMPLE"
	SituacionNuevo          Situacion = "NUEVO"
	SituacionVuelveACumplir Situacion = "VUELVE_A_CUMPLIR"
)

// Afuera es un producto que no participa.
type Afuera struct {
	ProductoEvaluado
	Situacion  Situacion
	SalioEn    *time.Time // si entró alguna vez y tiene la salida guardada
	SubioCosto bool
}

// Resumen es la lista de una oferta.
type Resumen struct {
	Total          int
	Participan     int
	UltimaSalidaID int64
	MenosDejan     []ProductoEvaluado // hasta 5
	MasDeja        *ProductoEvaluado
	Afuera         []Afuera // salidos del último al primero, después por motivo y al final los que se pueden sumar (por monto, ver SumarPrimero)
	ParaSumar      int      // los que esperan «Sumarlo»
	PorMotivo      map[Motivo]int
}

const maxMenosDejan = 5

// Resumir cruza la evaluación de hoy con lo guardado (por producto). Nadie vuelve solo: pide «Sumarlo» (CP-135).
func Resumir(evaluados []ProductoEvaluado, vigentes map[int64]FilaParticipante) Resumen {
	r := Resumen{Total: len(evaluados), PorMotivo: map[Motivo]int{}}
	for _, f := range vigentes {
		if !f.Participa && f.Participo {
			r.UltimaSalidaID = max(r.UltimaSalidaID, f.ID)
		}
	}
	var participan []ProductoEvaluado
	for _, e := range evaluados {
		f, guardado := vigentes[e.ProductoID]
		if e.Participa && guardado && f.Participa {
			participan = append(participan, e)
			continue
		}
		// De otra categoría o de baja y de vuelta: cuenta como nuevo.
		seFue := f.Motivo == MotivoOtraCategoria || f.Motivo == MotivoDadoDeBaja
		a := Afuera{ProductoEvaluado: e, Situacion: SituacionNoCumple}
		switch {
		case !e.Participa:
		case !guardado || seFue:
			a.Situacion = SituacionNuevo
		default:
			a.Situacion = SituacionVuelveACumplir
		}
		if guardado && !f.Participa && f.Participo && !seFue {
			a.SalioEn, a.SubioCosto = &f.CreadoEn, f.SubioCosto
		}
		r.Afuera = append(r.Afuera, a)
		if a.Situacion == SituacionNoCumple {
			r.PorMotivo[a.Motivo]++
		} else {
			r.ParaSumar++
		}
	}
	r.Participan = len(participan)
	slices.SortStableFunc(participan, compararMargen)
	if n := len(participan); n > 0 {
		r.MenosDejan = participan[:min(n, maxMenosDejan)]
		mas := participan[n-1]
		r.MasDeja = &mas
	}
	grupo := func(a Afuera) int {
		switch {
		case a.Situacion != SituacionNoCumple:
			return 2
		case a.SalioEn != nil:
			return 0
		}
		return 1
	}
	// Orden de la lista, como en las láminas; no es la prioridad con que se elige el motivo.
	motivos := []Motivo{MotivoNoCubreComision, MotivoNoLlegaAlMargen, MotivoSinCosto, MotivoPrecioLibre, MotivoNoAdmitido}
	slices.SortStableFunc(r.Afuera, func(a, b Afuera) int {
		g := grupo(a)
		if c := cmp.Compare(g, grupo(b)); c != 0 {
			return c
		}
		switch g {
		case 0:
			return cmp.Compare(vigentes[b.ProductoID].ID, vigentes[a.ProductoID].ID)
		case 1:
			return cmp.Compare(slices.Index(motivos, a.Motivo), slices.Index(motivos, b.Motivo))
		}
		return 0
	})
	return r
}

// SumarPrimero sube los que esperan «Sumarlo» sin cambiar el orden del resto. Es para la oferta por monto, que mira
// todo el catálogo; la de categoría los deja al final.
func SumarPrimero(afuera []Afuera) {
	slices.SortStableFunc(afuera, func(a, b Afuera) int {
		return cmp.Compare(ordenSumar(a), ordenSumar(b))
	})
}

func ordenSumar(a Afuera) int {
	if a.Situacion != SituacionNoCumple {
		return 0
	}
	return 1
}
