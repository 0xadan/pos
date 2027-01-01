package herramientas

import (
	"context"

	"pos/backend/internal/compras_ia/dominio"
	ofservicio "pos/backend/internal/ofertas/servicio"
)

// Ofertas es la lectura de ofertas/servicio.
type Ofertas interface {
	Ofertas(ctx context.Context, estado ofservicio.Estado) ([]ofservicio.Oferta, error)
}

type dtoOferta struct {
	ID             int64  `json:"id"`
	Titulo         string `json:"titulo"`
	Tipo           string `json:"tipo"`
	PrecioCentavos int64  `json:"precio_centavos,omitempty"`
	Precio         string `json:"precio,omitempty"`
	// UnidadesMinimas es N de «llevando N pagás $X»: unidades enteras, no milésimas.
	UnidadesMinimas   int64        `json:"unidades_minimas,omitempty"`
	DescuentoCentavos int64        `json:"descuento_centavos,omitempty"`
	Descuento         string       `json:"descuento,omitempty"`
	DescuentoPB       int64        `json:"descuento_pb,omitempty"`
	VigenciaDesde     string       `json:"vigencia_desde,omitempty"`
	VigenciaHasta     string       `json:"vigencia_hasta,omitempty"`
	Escalones         []dtoEscalon `json:"escalones,omitempty"`
	// MontoMinimo es de una oferta por monto: desde qué importe de la compra vale.
	MontoMinimoCentavos int64  `json:"monto_minimo_centavos,omitempty"`
	MontoMinimo         string `json:"monto_minimo,omitempty"`
}

// dtoEscalon es un precio por unidad de una oferta por escalera.
type dtoEscalon struct {
	UnidadesDesde  int64  `json:"unidades_desde"`
	PrecioCentavos int64  `json:"precio_centavos"`
	Precio         string `json:"precio"`
}

func ofertasVigentes(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrOfertasVigentes,
		"Ofertas activas que rigen hoy (título, tipo, precio y vigencia).", nil,
		func(ctx context.Context, _ dominio.Argumentos) (dominio.Resultado, error) {
			os, err := d.Ofertas.Ofertas(ctx, ofservicio.EstadoActiva)
			if err != nil {
				return dominio.Resultado{}, err
			}
			out := []dtoOferta{}
			for _, o := range os {
				if !o.Vigente {
					continue
				}
				x := dtoOferta{ID: o.ID, Titulo: o.Titulo, Tipo: string(o.Tipo), UnidadesMinimas: o.CantidadMinima,
					DescuentoPB: int64(o.DescuentoPB), VigenciaDesde: dia(o.VigenciaDesde), VigenciaHasta: dia(o.VigenciaHasta)}
				if o.PrecioCentavos != 0 {
					x.PrecioCentavos, x.Precio = int64(o.PrecioCentavos), texto(o.PrecioCentavos)
				}
				if o.DescuentoCentavos != 0 {
					x.DescuentoCentavos, x.Descuento = int64(o.DescuentoCentavos), texto(o.DescuentoCentavos)
				}
				if o.MontoMinimoCentavos != 0 {
					x.MontoMinimoCentavos, x.MontoMinimo = int64(o.MontoMinimoCentavos), texto(o.MontoMinimoCentavos)
				}
				for _, e := range o.Escalones {
					x.Escalones = append(x.Escalones, dtoEscalon{UnidadesDesde: e.CantidadDesde,
						PrecioCentavos: int64(e.PrecioCentavos), Precio: texto(e.PrecioCentavos)})
				}
				out = append(out, x)
			}
			out, rec := recortar(out, maxFilasOfer)
			return dominio.Resultado{Datos: map[string]any{"ofertas": out}, Filas: len(out), Recortado: rec}, nil
		})
}
