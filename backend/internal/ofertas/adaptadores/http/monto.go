package http

import (
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
)

// La oferta por monto (RF-14, RN-31): el ticket de ejemplo y «Cómo le fue».

type lineaEjemploSalida struct {
	Descripcion       string  `json:"descripcion"`
	CantidadMilesimas int64   `json:"cantidad_milesimas"`
	Pesable           bool    `json:"pesable"`
	ImporteCentavos   int64   `json:"importe_centavos"`
	DescuentoCentavos int64   `json:"descuento_centavos"`
	Motivo            *string `json:"motivo"` // null = recibe el descuento
	GanaCentavos      int64   `json:"gana_centavos"`
}

type ejemploSalida struct {
	Lineas                   []lineaEjemploSalida `json:"lineas"`
	TotalCentavos            int64                `json:"total_centavos"`
	BaseCentavos             int64                `json:"base_centavos"`
	DescuentoCentavos        int64                `json:"descuento_centavos"`
	PagaCentavos             int64                `json:"paga_centavos"`
	GanaCentavos             int64                `json:"gana_centavos"`
	GanaPB                   *int64               `json:"gana_pb"`
	SinDescuentoGanaCentavos int64                `json:"sin_descuento_gana_centavos"`
	ConComisionGanaCentavos  int64                `json:"con_comision_gana_centavos"`
}

func aEjemplo(e *dominio.EjemploMonto) *ejemploSalida {
	if e == nil {
		return nil
	}
	s := &ejemploSalida{Lineas: make([]lineaEjemploSalida, 0, len(e.Lineas)), TotalCentavos: int64(e.TotalCentavos),
		BaseCentavos: int64(e.BaseCentavos), DescuentoCentavos: int64(e.DescuentoCentavos), PagaCentavos: int64(e.PagaCentavos),
		GanaCentavos: int64(e.GanaCentavos), SinDescuentoGanaCentavos: int64(e.SinDescuentoGanaCentavos),
		ConComisionGanaCentavos: int64(e.ConComisionGanaCentavos)}
	if e.GanaPB != nil {
		v := int64(*e.GanaPB)
		s.GanaPB = &v
	}
	for _, l := range e.Lineas {
		s.Lineas = append(s.Lineas, lineaEjemploSalida{Descripcion: l.Descripcion, CantidadMilesimas: int64(l.CantidadMilesimas),
			Pesable: l.Pesable, ImporteCentavos: int64(l.ImporteCentavos), DescuentoCentavos: int64(l.DescuentoCentavos),
			Motivo: texto(string(l.Motivo)), GanaCentavos: int64(l.GanaCentavos)})
	}
	return s
}

type resultadoMontoSalida struct {
	Tickets            int   `json:"tickets"`
	Dias               int   `json:"dias"`
	AntesTickets       int   `json:"antes_tickets"`
	AntesDias          int   `json:"antes_dias"`
	ConDescuento       int   `json:"con_descuento"`
	DescontadoCentavos int64 `json:"descontado_centavos"`
}

func aResultadoMonto(m *servicio.ResultadoMonto) *resultadoMontoSalida {
	if m == nil {
		return nil
	}
	return &resultadoMontoSalida{Tickets: m.Tickets, Dias: m.Dias, AntesTickets: m.AntesTickets, AntesDias: m.AntesDia,
		ConDescuento: m.ConDescuento, DescontadoCentavos: int64(m.Descontado)}
}
