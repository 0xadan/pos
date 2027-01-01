package http

import (
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

type itemSalida struct {
	ProductoID        int64  `json:"producto_id"`
	Nombre            string `json:"nombre"`
	TipoProducto      string `json:"tipo_producto"`
	CantidadMilesimas int64  `json:"cantidad_milesimas"`
	Rol               string `json:"rol"`
}

// grupoSalida es el grupo de precio de la oferta (propuesta 0144); el nombre va vacío si el grupo ya no existe.
type grupoSalida struct {
	ID                int64  `json:"id"`
	Nombre            string `json:"nombre"`
	CantidadProductos int    `json:"cantidad_productos"`
}

func aGrupo(o dominio.Oferta) *grupoSalida {
	if !o.DeGrupo() {
		return nil
	}
	return &grupoSalida{ID: o.Grupo.ID, Nombre: o.Grupo.Nombre, CantidadProductos: len(o.Items)}
}

type evaluacionSalida struct {
	PrecioNormalCentavos          int64  `json:"precio_normal_centavos"`
	PrecioOfertaCentavos          int64  `json:"precio_oferta_centavos"`
	DescuentoCentavos             int64  `json:"descuento_centavos"`
	CostoTotalCentavos            int64  `json:"costo_total_centavos"`
	CostoEstimado                 bool   `json:"costo_estimado"`
	MargenCentavos                int64  `json:"margen_centavos"`
	MargenPB                      *int64 `json:"margen_pb"`
	MargenSinOfertaCentavos       int64  `json:"margen_sin_oferta_centavos"`
	MargenRequeridoCentavos       int64  `json:"margen_requerido_centavos"`
	CumplePiso                    bool   `json:"cumple_piso"`
	DescuentoMaximoSeguroCentavos int64  `json:"descuento_maximo_seguro_centavos"`
	VentasExtraCada100            *int64 `json:"ventas_extra_cada_100"`
	NoAlcanza                     bool   `json:"no_alcanza"`
	// CostoCompraFecha es el día de la compra de la que sale el costo (T-NUE-83); null sin compra o estimado.
	CostoCompraFecha *string `json:"costo_compra_fecha"`
	// BajoCosto solo va al simular (RN-25).
	BajoCosto *bool `json:"bajo_costo,omitempty"`
	// Escalones es el piso de cada escalón; [] si no es una escalera.
	Escalones []escalonEvaluadoSalida `json:"escalones"`
}

type escalonEvaluadoSalida struct {
	CantidadDesde        int64  `json:"cantidad_desde"`
	PrecioCentavos       int64  `json:"precio_centavos"`
	MargenCentavos       int64  `json:"margen_centavos"`
	MargenPB             *int64 `json:"margen_pb"`
	CumplePiso           bool   `json:"cumple_piso"`
	PrecioMinimoCentavos int64  `json:"precio_minimo_centavos"`
	VecesDecimas         *int64 `json:"veces_decimas"`
}

func aEscalones(es []dominio.Escalon) []escalonJSON {
	out := make([]escalonJSON, 0, len(es))
	for _, e := range es {
		out = append(out, escalonJSON{CantidadDesde: e.CantidadDesde, PrecioCentavos: int64(e.PrecioCentavos)})
	}
	return out
}

// apagadaSalida son los datos de una oferta apagada bajo el costo (RN-25).
type apagadaSalida struct {
	Motivo string `json:"motivo"` // SUBIO_COSTO o BAJO_COSTO
	Desde  string `json:"desde"`
	Grupo  bool   `json:"grupo"`
	// ProductoNombre es el producto que la causa; null = el costo del conjunto (combo, cruzada).
	ProductoNombre *string `json:"producto_nombre"`
	// CostoCentavos es el de una unidad o 1 kg del producto, o el del conjunto si producto_nombre es null.
	CostoCentavos  int64 `json:"costo_centavos"`
	PrecioCentavos int64 `json:"precio_centavos"`
	PorKilo        bool  `json:"por_kilo"`
	CartelSacado   bool  `json:"cartel_sacado"`
}

func aApagada(a *dominio.Apagada, grupo, sacado bool) *apagadaSalida {
	if a == nil {
		return nil
	}
	return &apagadaSalida{Motivo: a.Motivo, Desde: db.Fecha(a.Desde), Grupo: grupo, ProductoNombre: texto(a.ProductoNombre),
		CostoCentavos: int64(a.CostoCentavos), PrecioCentavos: int64(a.PrecioCentavos), PorKilo: a.PorKilo, CartelSacado: sacado}
}

type ofertaSalida struct {
	ID                int64            `json:"id"`
	Titulo            string           `json:"titulo"`
	Tipo              string           `json:"tipo"`
	Estado            string           `json:"estado"`
	Origen            string           `json:"origen"`
	AsistentePasoID   *int64           `json:"asistente_paso_id"`
	PrecioCentavos    *int64           `json:"precio_centavos"`
	CantidadMinima    *int64           `json:"cantidad_minima"`
	DescuentoCentavos *int64           `json:"descuento_centavos"`
	DescuentoPB       *int64           `json:"descuento_pb"`
	MargenMinimoPB    int64            `json:"margen_minimo_pb"`
	VigenciaDesde     string           `json:"vigencia_desde"`
	VigenciaHasta     string           `json:"vigencia_hasta"`
	DiasSemana        []int            `json:"dias_semana"`
	Vigente           bool             `json:"vigente"`
	Escalones         []escalonJSON    `json:"escalones"` // [] si no es una escalera
	Items             []itemSalida     `json:"items"`
	Grupo             *grupoSalida     `json:"grupo"` // null = no es de un grupo
	Evaluacion        evaluacionSalida `json:"evaluacion"`
	CreatedAt         string           `json:"created_at"`
	UpdatedAt         string           `json:"updated_at"`
	// CartelColgado: se imprimió un cartel y no se marcó como sacado (propuesta 0134).
	CartelColgado bool `json:"cartel_colgado"`
	// Apagada: quedó bajo el costo y no rige (RN-25); null = no.
	Apagada *apagadaSalida `json:"apagada"`
	// ArmadaPor es el nombre de quien la dio de alta; null en las anteriores a ese dato (RF-99).
	ArmadaPor *string `json:"armada_por"`
	// SePisaCon son las otras ofertas activas que comparten un producto en esas fechas.
	SePisaCon []pisadaSalida `json:"se_pisa_con,omitempty"`
	// Solo en el detalle: «venías vendiendo» y «necesitás N por día».
	Ritmo *ritmoSalida `json:"ritmo,omitempty"`
	// Solo en la lista: lo vendido en las líneas de la oferta.
	VendidoMilesimas *int64 `json:"vendido_milesimas,omitempty"`
	// Solo en una oferta por categoría (RN-31); null en las demás. Participantes va además null en la lista.
	Categoria     *categoriaSalida     `json:"categoria"`
	Participantes *participantesSalida `json:"participantes"`
	Participan    *int                 `json:"participan"`
	Salidos       *int                 `json:"salidos"`
	// Solo en una oferta por monto; null en las demás. Ejemplo va solo en el detalle.
	MontoMinimo *int64         `json:"monto_minimo_centavos"`
	Ejemplo     *ejemploSalida `json:"ejemplo"`
}

type pisadaSalida struct {
	OfertaID      int64  `json:"oferta_id"`
	Titulo        string `json:"titulo"`
	VigenciaDesde string `json:"vigencia_desde"`
	VigenciaHasta string `json:"vigencia_hasta"`
}

func aPisadas(cs []servicio.Conflicto) []pisadaSalida {
	out := make([]pisadaSalida, 0, len(cs))
	for _, c := range cs {
		out = append(out, pisadaSalida{c.OfertaID, c.Titulo, db.Fecha(c.Desde), db.Fecha(c.Hasta)})
	}
	return out
}

type ritmoSalida struct {
	VendiaPorDiaMilesimas   int64  `json:"vendia_por_dia_milesimas"`
	NecesitaPorDiaMilesimas *int64 `json:"necesita_por_dia_milesimas"`
}

func aRitmo(r *servicio.Ritmo) *ritmoSalida {
	if r == nil {
		return nil
	}
	return &ritmoSalida{VendiaPorDiaMilesimas: int64(r.VendiaPorDia), NecesitaPorDiaMilesimas: nulable(int64(r.NecesitaPorDia))}
}

// texto devuelve nil para la cadena vacía.
func texto(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// nulable devuelve nil para el cero (ausente en la oferta).
func nulable(n int64) *int64 {
	if n == 0 {
		return nil
	}
	return &n
}

func aEvaluacion(e dominio.Evaluacion) evaluacionSalida {
	s := evaluacionSalida{
		PrecioNormalCentavos: int64(e.PrecioNormalCentavos), PrecioOfertaCentavos: int64(e.PrecioOfertaCentavos),
		DescuentoCentavos: int64(e.DescuentoCentavos), CostoTotalCentavos: int64(e.CostoTotalCentavos),
		CostoEstimado: e.CostoEstimado, MargenCentavos: int64(e.MargenCentavos),
		MargenSinOfertaCentavos: int64(e.MargenSinOfertaCentavos), MargenRequeridoCentavos: int64(e.MargenRequeridoCentavos),
		CumplePiso: e.CumplePiso, DescuentoMaximoSeguroCentavos: int64(e.DescuentoMaximoSeguroCentavos),
		VentasExtraCada100: e.VentasExtraCada100, NoAlcanza: e.NoAlcanza,
	}
	if e.MargenPB != nil {
		v := int64(*e.MargenPB)
		s.MargenPB = &v
	}
	s.Escalones = make([]escalonEvaluadoSalida, 0, len(e.Escalones))
	for _, x := range e.Escalones {
		y := escalonEvaluadoSalida{CantidadDesde: x.CantidadDesde, PrecioCentavos: int64(x.PrecioCentavos),
			MargenCentavos: int64(x.MargenCentavos), CumplePiso: x.CumplePiso,
			PrecioMinimoCentavos: int64(x.PrecioMinimoCentavos), VecesDecimas: x.VecesDecimas}
		if x.MargenPB != nil {
			v := int64(*x.MargenPB)
			y.MargenPB = &v
		}
		s.Escalones = append(s.Escalones, y)
	}
	return s
}

func aSalida(o servicio.Oferta) ofertaSalida {
	items := make([]itemSalida, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, itemSalida{ProductoID: it.ProductoID, Nombre: it.Nombre, TipoProducto: it.TipoProducto,
			CantidadMilesimas: int64(it.CantidadMilesimas), Rol: string(it.Rol)})
	}
	x := ofertaSalida{
		ID: o.ID, Titulo: o.Titulo, Tipo: string(o.Tipo), Estado: string(o.Estado), Origen: o.Origen, AsistentePasoID: o.AsistentePasoID,
		PrecioCentavos: nulable(int64(o.PrecioCentavos)), CantidadMinima: nulable(o.CantidadMinima),
		DescuentoCentavos: nulable(int64(o.DescuentoCentavos)), DescuentoPB: nulable(int64(o.DescuentoPB)),
		MargenMinimoPB: int64(o.MargenMinimoPB), VigenciaDesde: db.Fecha(o.VigenciaDesde), VigenciaHasta: db.Fecha(o.VigenciaHasta),
		Vigente: o.Vigente, DiasSemana: dominio.ListaDias(o.DiasSemana), Items: items, Escalones: aEscalones(o.Escalones), Grupo: aGrupo(o.Oferta), Evaluacion: aEvaluacion(o.Evaluacion),
		CreatedAt: db.Fecha(o.CreatedAt), UpdatedAt: db.Fecha(o.UpdatedAt), ArmadaPor: texto(o.ArmadaPor),
		Apagada: aApagada(o.Apagada, o.DeGrupo(), o.CartelSacado), MontoMinimo: nulable(int64(o.MontoMinimoCentavos)),
	}
	if o.Categoria != nil {
		x.Categoria = &categoriaSalida{ID: o.Categoria.ID, Nombre: o.Categoria.Nombre}
	}
	if p := o.Participantes; p != nil {
		participan, salidos := p.Participan, p.Salidos()
		x.Participantes, x.Participan, x.Salidos = aParticipantes(p), &participan, &salidos
	}
	return x
}
