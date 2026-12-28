package http

import (
	"context"
	"net/http"
	"strconv"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Grupos de precio (T-DIS-23, RF-93, ADR 0081). Todas las rutas son solo del Dueño (permisos.Vedadas).

// grupoSalida es el grupo G del contrato: costo y margen son null con el grupo vacío (el margen, también sin costo).
type grupoSalida struct {
	ID                  int64  `json:"id"`
	Nombre              string `json:"nombre"`
	CostoCentavos       *int64 `json:"costo_centavos"`
	CostoReal           bool   `json:"costo_real"`
	MargenPB            *int64 `json:"margen_pb"`
	PrecioVentaCentavos *int64 `json:"precio_venta_centavos"`
	CantidadProductos   int    `json:"cantidad_productos"`
	CreatedAt           string `json:"created_at"`
	UpdatedAt           string `json:"updated_at"`
}

func salidaGrupo(g dominio.GrupoPrecio) grupoSalida {
	return grupoSalida{
		ID: g.ID, Nombre: g.Nombre, CostoCentavos: plano(g.CostoCentavos), CostoReal: g.CostoReal,
		MargenPB: plano(g.MargenPB), PrecioVentaCentavos: plano(g.PrecioVentaCentavos),
		CantidadProductos: g.CantidadProductos, CreatedAt: fecha(g.CreatedAt), UpdatedAt: fecha(g.UpdatedAt),
	}
}

type grupoListaSalida struct {
	grupoSalida
	ProductosMuestra []string `json:"productos_muestra"`
}

type productoDeGrupoSalida struct {
	ID                  int64   `json:"id"`
	Nombre              string  `json:"nombre"`
	CodigoPrincipal     *string `json:"codigo_principal"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	CostoCentavos       int64   `json:"costo_centavos"`
	StockMilesimas      *int64  `json:"stock_milesimas"`
}

type grupoDetalleSalida struct {
	grupoSalida
	desgloseGrupoSalida
	Productos []productoDeGrupoSalida `json:"productos"`
}

// desgloseGrupoSalida es el costo sin impuestos del grupo, con los mismos nombres que en el producto (RF-92).
type desgloseGrupoSalida struct {
	CostoNetoCentavos     *int64  `json:"costo_neto_centavos"`
	CostoImpuestosIDs     []int64 `json:"costo_impuestos_ids"`
	CostoIVAPB            *int64  `json:"costo_iva_pb"`
	CostoOtrosImpuestosPB *int64  `json:"costo_otros_impuestos_pb"`
}

func salidaDesglose(d *servicio.DesgloseGrupo) desgloseGrupoSalida {
	out := desgloseGrupoSalida{CostoImpuestosIDs: []int64{}}
	if d == nil {
		return out
	}
	out.CostoNetoCentavos = plano(d.Neto)
	if d.ImpuestosID != nil {
		out.CostoImpuestosIDs = d.ImpuestosID
	}
	if p := d.Porcentajes; p != nil {
		iva, otros := int64(p.IVAPB), int64(p.OtrosPB)
		out.CostoIVAPB, out.CostoOtrosImpuestosPB = &iva, &otros
	}
	return out
}

// grupoConProductoSalida es la respuesta de sumar: el grupo y el producto ya actualizado.
type grupoConProductoSalida struct {
	grupoSalida
	Producto productoSalida `json:"producto"`
}

func (m *manejador) listarGruposPrecio(w http.ResponseWriter, r *http.Request) {
	gs, err := m.svc.GruposPrecio(r.Context(), r.URL.Query().Get("buscar"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]grupoListaSalida, 0, len(gs))
	for _, g := range gs {
		out = append(out, grupoListaSalida{grupoSalida: salidaGrupo(g.GrupoPrecio), ProductosMuestra: g.ProductosMuestra})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"grupos": out})
}

func (m *manejador) crearGrupoPrecio(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Nombre     string `json:"nombre"`
		ProductoID *int64 `json:"producto_id"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	if e.ProductoID != nil && *e.ProductoID <= 0 {
		invalido(w, "Ese producto no existe.")
		return
	}
	g, err := m.svc.CrearGrupo(r.Context(), e.Nombre, e.ProductoID)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaGrupo(g))
}

func (m *manejador) verGrupoPrecio(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	g, err := m.svc.GrupoPrecioConProductos(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := grupoDetalleSalida{grupoSalida: salidaGrupo(g.GrupoPrecio), desgloseGrupoSalida: salidaDesglose(g.Desglose), Productos: make([]productoDeGrupoSalida, 0, len(g.Productos))}
	for _, p := range g.Productos {
		var stock *int64
		if p.ControlaStockEfectivo {
			v := int64(p.StockMilesimas)
			stock = &v
		}
		out.Productos = append(out.Productos, productoDeGrupoSalida{
			ID: p.ID, Nombre: p.Nombre, CodigoPrincipal: p.CodigoPrincipal,
			PrecioVentaCentavos: plano(p.PrecioVentaCentavos), CostoCentavos: int64(p.CostoCentavos), StockMilesimas: stock,
		})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) modificarGrupoPrecio(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		Nombre              string `json:"nombre"`
		PrecioVentaCentavos *int64 `json:"precio_venta_centavos"`
		CostoCentavos       *int64 `json:"costo_centavos"`
		ConfirmarGrupo      bool   `json:"confirmar_grupo"`
		MandarEtiquetas     *bool  `json:"mandar_etiquetas"`
		// RF-92: con costo_neto_centavos presente se cambia el desglose (null lo borra).
		CostoNetoCentavos     opcionalNulo[int64] `json:"costo_neto_centavos"`
		CostoImpuestosIDs     []int64             `json:"costo_impuestos_ids"`
		CostoIVAPB            *int64              `json:"costo_iva_pb"`
		CostoOtrosImpuestosPB *int64              `json:"costo_otros_impuestos_pb"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	var desglose *servicio.DesgloseGrupo
	if e.CostoNetoCentavos.Presente {
		desglose = &servicio.DesgloseGrupo{Neto: convertir[dinero.Centavos](e.CostoNetoCentavos.Valor),
			ImpuestosID: e.CostoImpuestosIDs, Porcentajes: porcentajesCosto(e.CostoIVAPB, e.CostoOtrosImpuestosPB)}
	}
	g, err := m.svc.ModificarGrupo(conEtiquetas(r, e.MandarEtiquetas), id, servicio.DatosGrupo{
		Nombre:              e.Nombre,
		PrecioVentaCentavos: convertir[dinero.Centavos](e.PrecioVentaCentavos),
		CostoCentavos:       convertir[dinero.Centavos](e.CostoCentavos),
		ConfirmarGrupo:      e.ConfirmarGrupo,
		Desglose:            desglose,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	ficha, err := m.svc.GrupoPrecioConProductos(r.Context(), g.ID)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, struct {
		grupoSalida
		desgloseGrupoSalida
	}{salidaGrupo(g), salidaDesglose(ficha.Desglose)})
}

func (m *manejador) borrarGrupoPrecio(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.BorrarGrupo(r.Context(), id))
	}
}

func (m *manejador) sumarAGrupoPrecio(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		ProductoID          int64 `json:"producto_id"`
		ConfirmarDiferencia bool  `json:"confirmar_diferencia"`
		MandarEtiquetas     *bool `json:"mandar_etiquetas"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.ProductoID <= 0 {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	g, p, err := m.svc.SumarAGrupo(conEtiquetas(r, e.MandarEtiquetas), id, e.ProductoID, e.ConfirmarDiferencia)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, grupoConProductoSalida{grupoSalida: salidaGrupo(g), Producto: salidaProducto(p)})
}

func (m *manejador) sacarDeGrupoPrecio(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	pid, err := strconv.ParseInt(r.PathValue("producto_id"), 10, 64)
	if err != nil || pid <= 0 {
		invalido(w, "Ese número no es válido.")
		return
	}
	g, err := m.svc.SacarDeGrupo(r.Context(), id, pid)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaGrupo(g))
}

// conEtiquetas aplica «Mandar las etiquetas a la cola» (ausente = sí).
func conEtiquetas(r *http.Request, mandar *bool) context.Context {
	if mandar != nil && !*mandar {
		return servicio.SinEtiquetas(r.Context())
	}
	return r.Context()
}
