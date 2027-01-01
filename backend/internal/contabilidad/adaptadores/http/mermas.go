package http

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/servidor"
)

type mermaSalida struct {
	ID                    int64  `json:"id"`
	ProductoID            int64  `json:"producto_id"`
	Producto              string `json:"producto"`
	Pesable               bool   `json:"pesable"`
	Tipo                  string `json:"tipo"`
	CantidadMilesimas     int64  `json:"cantidad_milesimas"`
	CostoUnitarioCentavos *int64 `json:"costo_unitario_centavos,omitempty"` // los tres de costo, solo para el Dueño (RN-24)
	CostoCentavos         *int64 `json:"costo_centavos,omitempty"`
	CostoReal             *bool  `json:"costo_real,omitempty"`
	Motivo                string `json:"motivo"`
	Usuario               string `json:"usuario"`
	FechaHora             string `json:"fecha_hora"`
}

func (m *manejador) salidaMerma(w http.ResponseWriter, r *http.Request, x dominio.MermaConsumo) (mermaSalida, bool) {
	c, err := x.Costo()
	if err != nil {
		m.responderFallo(w, r, err)
		return mermaSalida{}, false
	}
	out := mermaSalida{ID: x.ID, ProductoID: x.ProductoID, Producto: x.Producto, Pesable: x.Pesable, Tipo: string(x.Tipo),
		CantidadMilesimas: int64(x.Cantidad), Motivo: x.Motivo, Usuario: x.Usuario, FechaHora: db.Fecha(x.FechaHora)}
	if veCostos(r) {
		unitario, costo := int64(x.CostoUnitario), int64(c)
		out.CostoUnitarioCentavos, out.CostoCentavos, out.CostoReal = &unitario, &costo, &x.CostoReal
	}
	return out, true
}

// veCostos: el Cajero registra y ve las bajas, sin costos ni pérdida en pesos (RN-24).
func veCostos(r *http.Request) bool {
	op, ok := operador.De(r.Context())
	return !ok || op.Rol == operador.RolDueno
}

// vistaPreviaMerma: GET /api/mermas/vista-previa?producto_id&cantidad_milesimas (cantidad opcional).
func (m *manejador) vistaPreviaMerma(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	id, err := strconv.ParseInt(q.Get("producto_id"), 10, 64)
	if err != nil {
		m.responderFallo(w, r, dominio.ErrProductoMerma)
		return
	}
	var cantidad *dinero.Milesimas
	if t := q.Get("cantidad_milesimas"); t != "" {
		n, err := strconv.ParseInt(t, 10, 64)
		if err != nil {
			m.responderFallo(w, r, &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "Esa cantidad no es válida."})
			return
		}
		c := dinero.Milesimas(n)
		cantidad = &c
	}
	v, err := m.svc.VistaPreviaMerma(r.Context(), id, cantidad)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	if !veCostos(r) {
		v.Perdida = nil
	}
	servidor.ResponderJSON(w, http.StatusOK, struct {
		Stock   *int64 `json:"stock_milesimas"`
		Queda   *int64 `json:"queda_milesimas"`
		Perdida *int64 `json:"perdida_centavos"`
	}{(*int64)(v.Stock), (*int64)(v.Queda), (*int64)(v.Perdida)})
}

// registrarMerma: POST /api/mermas {"producto_id","tipo":"MERMA|CONSUMO_INTERNO","cantidad_milesimas","motivo","clave_solicitud"?} → 201 (RF-51).
func (m *manejador) registrarMerma(w http.ResponseWriter, r *http.Request) {
	var e struct {
		ProductoID        int64   `json:"producto_id"`
		Tipo              string  `json:"tipo"`
		CantidadMilesimas int64   `json:"cantidad_milesimas"`
		Motivo            string  `json:"motivo"`
		ClaveSolicitud    *string `json:"clave_solicitud"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.ErrProductoMerma)
		return
	}
	tipo, err := dominio.ParsearTipoMerma(e.Tipo)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	x, err := m.svc.RegistrarMerma(r.Context(), dominio.PedidoMerma{ProductoID: e.ProductoID, Tipo: tipo,
		Cantidad: dinero.Milesimas(e.CantidadMilesimas), Motivo: e.Motivo, ClaveSolicitud: e.ClaveSolicitud})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	if s, ok := m.salidaMerma(w, r, x); ok {
		servidor.ResponderJSON(w, http.StatusCreated, s)
	}
}

// listarMermas: GET /api/mermas?desde=AAAA-MM-DD&hasta=AAAA-MM-DD → bajas y resumen del período (RF-51, CP-15).
func (m *manejador) listarMermas(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lista, res, err := m.svc.ListarMermas(r.Context(), q.Get("desde"), q.Get("hasta"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type porProducto struct {
		ProductoID        int64  `json:"producto_id"`
		Producto          string `json:"producto"`
		Pesable           bool   `json:"pesable"`
		Tipo              string `json:"tipo"`
		CantidadMilesimas int64  `json:"cantidad_milesimas"`
		CostoCentavos     *int64 `json:"costo_centavos,omitempty"`
	}
	salida := struct {
		Desde         string        `json:"desde"`
		Hasta         string        `json:"hasta"`
		Mermas        []mermaSalida `json:"mermas"`
		CostoMerma    *int64        `json:"costo_merma_centavos,omitempty"`
		CostoConsumo  *int64        `json:"costo_consumo_centavos,omitempty"`
		CostoTotal    *int64        `json:"costo_total_centavos,omitempty"`
		CostoEstimado *bool         `json:"costo_estimado,omitempty"`
		PorProducto   []porProducto `json:"por_producto"`
	}{Desde: res.Desde, Hasta: res.Hasta, Mermas: make([]mermaSalida, 0, len(lista)),
		PorProducto: make([]porProducto, 0, len(res.PorProducto))}
	costos := veCostos(r)
	if !costos { // por_producto viene ordenado por costo: para el Cajero, por producto
		slices.SortStableFunc(res.PorProducto, func(a, b dominio.MermaProducto) int { return cmp.Compare(a.ProductoID, b.ProductoID) })
	}
	if costos {
		merma, consumo, total := int64(res.CostoMerma), int64(res.CostoConsumo), int64(res.CostoTotal)
		salida.CostoMerma, salida.CostoConsumo, salida.CostoTotal, salida.CostoEstimado = &merma, &consumo, &total, &res.CostoEstimado
	}
	for _, x := range lista {
		s, ok := m.salidaMerma(w, r, x)
		if !ok {
			return
		}
		salida.Mermas = append(salida.Mermas, s)
	}
	for _, p := range res.PorProducto {
		var costo *int64
		if costos {
			c := int64(p.Costo)
			costo = &c
		}
		salida.PorProducto = append(salida.PorProducto, porProducto{p.ProductoID, p.Producto, p.Pesable, string(p.Tipo), int64(p.Cantidad), costo})
	}
	servidor.ResponderJSON(w, http.StatusOK, salida)
}
