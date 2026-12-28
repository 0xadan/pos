package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// filtroEntrada es el filtro del aumento masivo (cero o "" = sin ese filtro).
type filtroEntrada struct {
	CategoriaID int64  `json:"categoria_id"`
	RubroID     int64  `json:"rubro_id"`
	Marca       string `json:"marca"`
	ProveedorID int64  `json:"proveedor_id"`
}

// aumentoEntrada es el cuerpo de POST /api/catalogo/aumento/previsualizar.
type aumentoEntrada struct {
	Filtro        filtroEntrada `json:"filtro"`
	Tipo          string        `json:"tipo"`
	ValorPB       int64         `json:"valor_pb"`
	ValorCentavos int64         `json:"valor_centavos"`
	// MultiploCentavos es el redondeo elegido (ausente = el configurado; 0 = sin redondear).
	MultiploCentavos *int64 `json:"multiplo_centavos"`
	AumentarCosto    bool   `json:"aumentar_costo"`
}

// aplicarAumentoEntrada es el cuerpo de POST /api/catalogo/aumento.
type aplicarAumentoEntrada struct {
	aumentoEntrada
	Huella string `json:"huella"`
}

func (e aumentoEntrada) pedido() dominio.PedidoAumento {
	return dominio.PedidoAumento{
		Filtro: dominio.FiltroAumento{CategoriaID: e.Filtro.CategoriaID, RubroID: e.Filtro.RubroID,
			Marca: e.Filtro.Marca, ProveedorID: e.Filtro.ProveedorID},
		Tipo:          dominio.TipoAumento(e.Tipo),
		ValorPB:       dinero.PuntosBasicos(e.ValorPB),
		ValorCentavos: dinero.Centavos(e.ValorCentavos),
		Multiplo:      convertir[dinero.Centavos](e.MultiploCentavos),
		AumentarCosto: e.AumentarCosto,
	}
}

type filaAumentoSalida struct {
	ProductoID      int64  `json:"producto_id"`
	Nombre          string `json:"nombre"`
	Campo           string `json:"campo"`
	AntesCentavos   int64  `json:"antes_centavos"`
	DespuesCentavos int64  `json:"despues_centavos"`
	// Costo antes y después (iguales sin «Aumentar también el costo») y el pack que mantiene su precio.
	CostoAntesCentavos   int64 `json:"costo_antes_centavos"`
	CostoDespuesCentavos int64 `json:"costo_despues_centavos"`
	PackUnidades         *int  `json:"pack_unidades"`
	// GrupoPrecioNombre es el grupo de precio del producto (RF-93); null = sin grupo.
	GrupoPrecioNombre *string `json:"grupo_precio_nombre"`
}

type vistaAumentoSalida struct {
	Filas            []filaAumentoSalida `json:"filas"`
	PacksConPrecio   int                 `json:"packs_con_precio"`
	MultiploCentavos int64               `json:"multiplo_centavos"`
	Huella           string              `json:"huella"`
}

// previsualizarAumento responde las filas antes/después y la huella. RF-13.
func (m *manejador) previsualizarAumento(w http.ResponseWriter, r *http.Request) {
	var e aumentoEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	v, err := m.svc.PrevisualizarAumento(r.Context(), e.pedido())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := vistaAumentoSalida{Filas: make([]filaAumentoSalida, 0, len(v.Filas)), PacksConPrecio: v.PacksConPrecio,
		MultiploCentavos: int64(v.MultiploCentavos), Huella: v.Huella}
	for _, f := range v.Filas {
		var grupo *string
		if f.GrupoPrecioID != 0 {
			grupo = &f.GrupoNombre
		}
		var pack *int
		if f.PackUnidades > 0 {
			pack = &f.PackUnidades
		}
		out.Filas = append(out.Filas, filaAumentoSalida{f.ProductoID, f.Nombre, string(f.Campo),
			int64(f.AntesCentavos), int64(f.DespuesCentavos), int64(f.CostoAntes), int64(f.CostoDespues), pack, grupo})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// aplicarAumento aplica el lote si la huella sigue vigente. RF-13.
func (m *manejador) aplicarAumento(w http.ResponseWriter, r *http.Request) {
	var e aplicarAumentoEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	res, err := m.svc.AplicarAumento(r.Context(), e.pedido(), e.Huella)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]int{"cambiados": res.Cambiados})
}

// precioSugeridoEntrada es el cuerpo de POST /api/catalogo/precio-sugerido.
type precioSugeridoEntrada struct {
	CostoCentavos int64 `json:"costo_centavos"`
	CategoriaID   int64 `json:"categoria_id"`
	// MargenPB es el margen propio (opcional, T-DIS-13): si viene, gana sobre el de la categoría.
	MargenPB *int64 `json:"margen_pb"`
}

type precioSugeridoSalida struct {
	PrecioCentavos   int64 `json:"precio_centavos"`
	MargenPB         int64 `json:"margen_pb"`
	MultiploCentavos int64 `json:"multiplo_centavos"`
	// «Cómo sale el precio» (RF-40): margen en pesos, el precio antes de redondear y lo que sumó el redondeo.
	MargenCentavos       int64 `json:"margen_centavos"`
	SinRedondearCentavos int64 `json:"sin_redondear_centavos"`
	RedondeoCentavos     int64 `json:"redondeo_centavos"`
}

// precioSugerido calcula costo + margen propio o de la categoría (RF-40, decisión 9).
func (m *manejador) precioSugerido(w http.ResponseWriter, r *http.Request) {
	var e precioSugeridoEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	var margen *dinero.PuntosBasicos
	if e.MargenPB != nil {
		pb := dinero.PuntosBasicos(*e.MargenPB)
		margen = &pb
	}
	s, err := m.svc.PrecioSugerido(r.Context(), dinero.Centavos(e.CostoCentavos), e.CategoriaID, margen)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, precioSugeridoSalida{int64(s.PrecioCentavos), int64(s.MargenPB), int64(s.MultiploCentavos),
		int64(s.MargenCentavos), int64(s.SinRedondearCentavos), int64(s.RedondeoCentavos)})
}
