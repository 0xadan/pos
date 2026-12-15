package herramientas

import (
	"context"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/dinero"
)

// Catalogo es la lectura de catalogo/servicio de precios y etiquetas.
type Catalogo interface {
	Historial(ctx context.Context, id int64) ([]catdominio.HistorialPrecio, error)
	Etiquetas(ctx context.Context, estado catdominio.EstadoEtiqueta) ([]catdominio.Etiqueta, error)
}

type dtoProductoBuscado struct {
	ProductoID       int64  `json:"producto_id"`
	Nombre           string `json:"nombre"`
	Marca            string `json:"marca,omitempty"`
	Rubro            string `json:"rubro,omitempty"`
	Categoria        string `json:"categoria,omitempty"`
	Tipo             string `json:"tipo"`
	PrecioCentavos   *int64 `json:"precio_centavos,omitempty"`
	Precio           string `json:"precio,omitempty"`
	PrecioKgCentavos *int64 `json:"precio_kg_centavos,omitempty"`
	PrecioKg         string `json:"precio_kg,omitempty"`
}

func opcionalImporte(c *dinero.Centavos) (*int64, string) {
	if c == nil {
		return nil, ""
	}
	v := int64(*c)
	return &v, texto(*c)
}

func buscarProducto(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrBuscarProducto,
		"Busca productos por nombre, marca o código y devuelve su precio de venta (hasta 20).",
		[]dominio.Parametro{{Nombre: "texto", Descripcion: "nombre, marca o código", Tipo: dominio.TipoTexto, Obligatorio: true}},
		func(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
			r, err := d.Buscador.BuscarParaConsultor(ctx, a.Texto("texto"))
			if err != nil {
				return dominio.Resultado{}, err
			}
			filas, rec := recortar(r.Filas, maxFilasBuscar)
			out := make([]dtoProductoBuscado, 0, len(filas))
			for _, f := range filas {
				p := dtoProductoBuscado{ProductoID: f.ProductoID, Nombre: f.Nombre, Rubro: f.RubroNombre, Categoria: f.CategoriaNombre, Tipo: f.Tipo}
				if f.Marca != nil {
					p.Marca = *f.Marca
				}
				p.PrecioCentavos, p.Precio = opcionalImporte(f.PrecioVentaCentavos)
				p.PrecioKgCentavos, p.PrecioKg = opcionalImporte(f.PrecioKgCentavos)
				out = append(out, p)
			}
			return dominio.Resultado{Datos: map[string]any{"productos": out, "hay_mas": rec || r.HayMas}, Filas: len(out), Recortado: rec || r.HayMas}, nil
		})
}

type dtoCambioPrecio struct {
	Fecha            string `json:"fecha"`
	Campo            string `json:"campo"`
	AnteriorCentavos *int64 `json:"anterior_centavos,omitempty"`
	Anterior         string `json:"anterior,omitempty"`
	NuevoCentavos    *int64 `json:"nuevo_centavos,omitempty"`
	Nuevo            string `json:"nuevo,omitempty"`
	Origen           string `json:"origen"`
}

func historialPrecioCosto(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrHistorialPrecioCosto,
		"Historial de cambios de precio de venta, precio por kg y costo de un producto (los últimos 50).",
		[]dominio.Parametro{{Nombre: "producto_id", Descripcion: "id del producto", Tipo: dominio.TipoEntero, Obligatorio: true, Min: 1, Max: 1 << 53}},
		func(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
			id, _ := a.Entero("producto_id")
			hs, err := d.Catalogo.Historial(ctx, id)
			if err != nil {
				return dominio.Resultado{}, err
			}
			rec := len(hs) > maxFilasHist
			if rec {
				hs = hs[len(hs)-maxFilasHist:]
			}
			out := make([]dtoCambioPrecio, 0, len(hs))
			for _, h := range hs {
				c := dtoCambioPrecio{Fecha: fechaHora(h.FechaHora), Campo: string(h.Campo), Origen: string(h.Origen)}
				c.AnteriorCentavos, c.Anterior = opcionalImporte(h.ValorAnteriorCentavos)
				c.NuevoCentavos, c.Nuevo = opcionalImporte(h.ValorNuevoCentavos)
				out = append(out, c)
			}
			return dominio.Resultado{Datos: map[string]any{"producto_id": id, "cambios": out}, Filas: len(out), Recortado: rec}, nil
		})
}

type dtoEtiqueta struct {
	ProductoID     int64  `json:"producto_id"`
	Nombre         string `json:"nombre"`
	Motivo         string `json:"motivo"`
	PrecioCentavos *int64 `json:"precio_centavos,omitempty"`
	Precio         string `json:"precio,omitempty"`
}

func etiquetasPendientes(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrEtiquetasPendientes,
		"Etiquetas de góndola que están pendientes de imprimir (hasta 100).", nil,
		func(ctx context.Context, _ dominio.Argumentos) (dominio.Resultado, error) {
			es, err := d.Catalogo.Etiquetas(ctx, catdominio.EtiquetaPendiente)
			if err != nil {
				return dominio.Resultado{}, err
			}
			es, rec := recortar(es, maxFilasEtiq)
			out := make([]dtoEtiqueta, 0, len(es))
			for _, e := range es {
				x := dtoEtiqueta{ProductoID: e.ProductoID, Nombre: e.Nombre, Motivo: string(e.Motivo)}
				x.PrecioCentavos, x.Precio = opcionalImporte(e.PrecioCentavos)
				out = append(out, x)
			}
			return dominio.Resultado{Datos: map[string]any{"etiquetas": out}, Filas: len(out), Recortado: rec}, nil
		})
}
