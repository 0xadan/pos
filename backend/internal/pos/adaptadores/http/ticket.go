package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type itemVentaSalida struct {
	ID                     int64  `json:"id"`
	VentaID                int64  `json:"venta_id"`
	ProductoID             *int64 `json:"producto_id"`
	RubroID                *int64 `json:"rubro_id"`
	OfertaID               *int64 `json:"oferta_id"`
	ItemAjustadoID         *int64 `json:"item_ajustado_id"`
	Tipo                   string `json:"tipo"`
	Descripcion            string `json:"descripcion"`
	CantidadMilesimas      int64  `json:"cantidad_milesimas"`
	UnidadesPorPack        int64  `json:"unidades_por_pack"`
	PrecioUnitarioCentavos int64  `json:"precio_unitario_centavos"`
	ImporteCentavos        int64  `json:"importe_centavos"`
	CostoUnitarioCentavos  int64  `json:"costo_unitario_centavos"`
	CostoEstimado          bool   `json:"costo_estimado"`
	DevueltoMilesimas      int64  `json:"devuelto_milesimas"`
	CreatedAt              string `json:"created_at"`
}

type ventaSalida struct {
	ID                 int64             `json:"id"`
	NumeroTicket       int64             `json:"numero_ticket"`
	TurnoID            int64             `json:"turno_id"`
	UsuarioID          int64             `json:"usuario_id"`
	DispositivoID      int64             `json:"dispositivo_id"`
	ClienteID          *int64            `json:"cliente_id"`
	FechaHora          string            `json:"fecha_hora"`
	TotalBrutoCentavos int64             `json:"total_bruto_centavos"`
	AjustesCentavos    int64             `json:"ajustes_centavos"`
	TotalFinalCentavos int64             `json:"total_final_centavos"`
	Estado             string            `json:"estado"`
	FacturarManual     bool              `json:"facturar_manual"`
	MotivoCancelacion  *string           `json:"motivo_cancelacion"`
	Unidades           int64             `json:"unidades"`
	UltimoItemID       *int64            `json:"ultimo_item_id"`
	CreatedAt          string            `json:"created_at"`
	Items              []itemVentaSalida `json:"items"`
}

type respuestaVenta struct {
	Venta *ventaSalida `json:"venta"`
}

type productoRapidoSalida struct {
	ID                  int64   `json:"id"`
	RubroID             int64   `json:"rubro_id"`
	Nombre              string  `json:"nombre"`
	Marca               *string `json:"marca"`
	CategoriaID         int64   `json:"categoria_id"`
	PrecioVentaCentavos int64   `json:"precio_venta_centavos"`
	CostoCentavos       int64   `json:"costo_centavos"`
	CostoReal           bool    `json:"costo_real"`
	Codigo              string  `json:"codigo"`
}

type respuestaProductoRapido struct {
	Venta    *ventaSalida         `json:"venta"`
	Producto productoRapidoSalida `json:"producto"`
}

func salidaVenta(v *dominio.Venta) *ventaSalida {
	if v == nil {
		return nil
	}
	items := make([]itemVentaSalida, 0, len(v.Items))
	for _, it := range v.Items {
		items = append(items, itemVentaSalida{
			ID:                     it.ID,
			VentaID:                it.VentaID,
			ProductoID:             it.ProductoID,
			RubroID:                it.RubroID,
			OfertaID:               it.OfertaID,
			ItemAjustadoID:         it.ItemAjustadoID,
			Tipo:                   string(it.Tipo),
			Descripcion:            it.Descripcion,
			CantidadMilesimas:      int64(it.CantidadMilesimas),
			UnidadesPorPack:        it.UnidadesPorPack,
			PrecioUnitarioCentavos: int64(it.PrecioUnitarioCentavos),
			ImporteCentavos:        int64(it.ImporteCentavos),
			CostoUnitarioCentavos:  int64(it.CostoUnitarioCentavos),
			CostoEstimado:          it.CostoEstimado,
			DevueltoMilesimas:      int64(it.DevueltoMilesimas),
			CreatedAt:              db.Fecha(it.CreatedAt),
		})
	}
	return &ventaSalida{
		ID:                 v.ID,
		NumeroTicket:       v.NumeroTicket,
		TurnoID:            v.TurnoID,
		UsuarioID:          v.UsuarioID,
		DispositivoID:      v.DispositivoID,
		ClienteID:          v.ClienteID,
		FechaHora:          db.Fecha(v.FechaHora),
		TotalBrutoCentavos: int64(v.TotalBrutoCentavos),
		AjustesCentavos:    int64(v.AjustesCentavos),
		TotalFinalCentavos: int64(v.TotalFinalCentavos),
		Estado:             string(v.Estado),
		FacturarManual:     v.FacturarManual,
		MotivoCancelacion:  v.MotivoCancelacion,
		Unidades:           v.Unidades(),
		UltimoItemID:       v.UltimoItemID,
		CreatedAt:          db.Fecha(v.CreatedAt),
		Items:              items,
	}
}

func salidaProductoRapido(p servicio.ProductoRapidoCreado) productoRapidoSalida {
	return productoRapidoSalida{
		ID:                  p.ID,
		RubroID:             p.RubroID,
		Nombre:              p.Nombre,
		Marca:               p.Marca,
		CategoriaID:         p.CategoriaID,
		PrecioVentaCentavos: int64(p.PrecioVentaCentavos),
		CostoCentavos:       int64(p.CostoCentavos),
		CostoReal:           p.CostoReal,
		Codigo:              p.Codigo,
	}
}

func (m *manejador) verTicket(w http.ResponseWriter, r *http.Request) {
	v, err := m.svc.TicketEnCurso(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(v)})
}

type escanearEntrada struct {
	Codigo          *string `json:"codigo"`
	Origen          *string `json:"origen"`
	Multiplicador   *int64  `json:"multiplicador"`
	ImporteCentavos *int64  `json:"importe_centavos"`
}

func (m *manejador) escanear(w http.ResponseWriter, r *http.Request) {
	var e escanearEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Codigo == nil || e.Origen == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del código no son válidos."))
		return
	}
	mult := int64(1)
	if e.Multiplicador != nil {
		mult = *e.Multiplicador
	}
	var imp *dinero.Centavos
	if e.ImporteCentavos != nil {
		c := dinero.Centavos(*e.ImporteCentavos)
		imp = &c
	}
	v, err := m.svc.EscanearCodigo(r.Context(), servicio.EscanearPedido{
		Codigo:          *e.Codigo,
		Origen:          dominio.OrigenCodigo(*e.Origen),
		Multiplicador:   mult,
		ImporteCentavos: imp,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}

func (m *manejador) suprimirItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Ese ítem no es válido."))
		return
	}
	v, err := m.svc.SuprimirItem(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}

type productoRapidoEntrada struct {
	Codigo              *string `json:"codigo"`
	Nombre              *string `json:"nombre"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	CategoriaID         *int64  `json:"categoria_id"`
	Marca               *string `json:"marca"`
	CostoCentavos       *int64  `json:"costo_centavos"`
	Multiplicador       *int64  `json:"multiplicador"`
}

func (m *manejador) productoRapido(w http.ResponseWriter, r *http.Request) {
	var e productoRapidoEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Codigo == nil || e.Nombre == nil || e.PrecioVentaCentavos == nil || e.CategoriaID == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Faltan datos del producto."))
		return
	}
	var costo dinero.Centavos
	if e.CostoCentavos != nil {
		costo = dinero.Centavos(*e.CostoCentavos)
	}
	mult := int64(1)
	if e.Multiplicador != nil {
		mult = *e.Multiplicador
	}
	res, err := m.svc.CrearProductoRapidoYAgregar(r.Context(), servicio.ProductoRapidoPedido{
		Codigo:              *e.Codigo,
		Nombre:              *e.Nombre,
		PrecioVentaCentavos: dinero.Centavos(*e.PrecioVentaCentavos),
		CategoriaID:         *e.CategoriaID,
		Marca:               e.Marca,
		CostoCentavos:       costo,
		Multiplicador:       mult,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, respuestaProductoRapido{
		Venta:    salidaVenta(&res.Venta),
		Producto: salidaProductoRapido(res.Producto),
	})
}
