package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Pendientes del rediseño de Productos (T-PC6-22, ADR 0086). Los permisos están en shared/permisos.

func (m *manejador) paraRevisar(w http.ResponseWriter, r *http.Request) {
	filas, err := m.svc.ParaRevisar(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type fila struct {
		Filtro   string `json:"filtro"`
		Cantidad int    `json:"cantidad"`
		Texto    string `json:"texto"`
	}
	out := make([]fila, 0, len(filas))
	for _, f := range filas {
		out = append(out, fila(f))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) resumenVentas(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	res, err := m.svc.ResumenVentasProducto(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"vendido_mes_milesimas": int64(res.VendidoMes), "ultima_compra": res.UltimaCompra,
	})
}

func (m *manejador) stockInicial(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		CantidadMilesimas int64 `json:"cantidad_milesimas"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	m.sinCuerpo(w, r, m.svc.FijarStockInicial(r.Context(), id, dinero.Milesimas(e.CantidadMilesimas)))
}

func (m *manejador) stockMinimo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		Unidades opcionalNulo[int64] `json:"unidades"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil || !e.Unidades.Presente {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	m.sinCuerpo(w, r, m.svc.FijarStockMinimo(r.Context(), id, e.Unidades.Valor))
}

func (m *manejador) resumenRubros(w http.ResponseWriter, r *http.Request) {
	rs, err := m.svc.ResumenRubros(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type fila struct {
		ID          int64   `json:"id"`
		Color       *string `json:"color"`
		BotonEnCaja bool    `json:"boton_en_caja"`
		Productos   int     `json:"productos"`
		Categorias  int     `json:"categorias"`
		NoBorrable  *string `json:"no_borrable"`
	}
	out := make([]fila, 0, len(rs))
	for _, x := range rs {
		var motivo *string
		if x.NoBorrable != "" {
			motivo = &x.NoBorrable
		}
		out = append(out, fila{ID: x.ID, Color: x.Color, BotonEnCaja: x.BotonEnCaja, Productos: x.Productos,
			Categorias: x.Categorias, NoBorrable: motivo})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) ajustesRubro(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		Color       opcionalNulo[string] `json:"color"`
		BotonEnCaja *bool                `json:"boton_en_caja"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil || !e.Color.Presente || e.BotonEnCaja == nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	m.sinCuerpo(w, r, m.svc.ModificarAjustesRubro(r.Context(), id, e.Color.Valor, *e.BotonEnCaja))
}

func (m *manejador) borrarRubro(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.BorrarRubro(r.Context(), id))
	}
}

func (m *manejador) juntarEnGrupo(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Nombre          string  `json:"nombre"`
		ProductoIDs     []int64 `json:"producto_ids"`
		PrecioCentavos  int64   `json:"precio_centavos"`
		MandarEtiquetas *bool   `json:"mandar_etiquetas"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	id, err := m.svc.JuntarEnGrupo(conEtiquetas(r, e.MandarEtiquetas), e.Nombre, e.ProductoIDs, dinero.Centavos(e.PrecioCentavos))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (m *manejador) gruposSugeridos(w http.ResponseWriter, r *http.Request) {
	gs, err := m.svc.GruposSugeridos(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type fila struct {
		Nombre      string  `json:"nombre"`
		Detalle     string  `json:"detalle"`
		ProductoIDs []int64 `json:"producto_ids"`
	}
	out := make([]fila, 0, len(gs))
	for _, g := range gs {
		out = append(out, fila(g))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) gruposConCostoNuevo(w http.ResponseWriter, r *http.Request) {
	gs, err := m.svc.GruposConCostoNuevo(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type fila struct {
		CostoAnteriorCentavos  int64  `json:"costo_anterior_centavos"`
		CostoNuevoCentavos     int64  `json:"costo_nuevo_centavos"`
		FechaCompra            string `json:"fecha_compra"`
		PrecioSugeridoCentavos int64  `json:"precio_sugerido_centavos"`
	}
	out := make(map[string]fila, len(gs))
	for _, g := range gs {
		out[strconv.FormatInt(g.GrupoID, 10)] = fila{int64(g.Anterior), int64(g.Nuevo), g.FechaCompra, int64(g.PrecioSugerido)}
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}
