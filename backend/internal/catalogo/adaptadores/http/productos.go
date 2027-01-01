package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/servidor"
)

// MaxLimite es el tope de productos por página (resolución 8); también es el
// valor si no viene limite.
const MaxLimite = 500

// productoEntrada es el cuerpo de POST y PUT (todos los campos; los
// opcionales como null). No hay origen: por HTTP siempre es MANUAL.
type productoEntrada struct {
	Referencia          *string `json:"referencia"`
	Nombre              string  `json:"nombre"`
	Marca               *string `json:"marca"`
	CategoriaID         int64   `json:"categoria_id"`
	ProveedorID         *int64  `json:"proveedor_id"`
	Tipo                string  `json:"tipo"`
	CodigoGenerico      *string `json:"codigo_generico"`
	PLU                 *int64  `json:"plu"`
	CostoCentavos       int64   `json:"costo_centavos"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	PrecioKgCentavos    *int64  `json:"precio_kg_centavos"`
	MargenEstimadoPB    *int64  `json:"margen_estimado_pb"`
	ControlaStock       *bool   `json:"controla_stock"`
	// Contenido neto (RF-16): opcional; ausente = se conserva; null y null = se saca.
	ContenidoMilesimas opcionalNulo[int64]  `json:"contenido_milesimas"`
	UnidadContenido    opcionalNulo[string] `json:"unidad_contenido"`
	// Grupo de precio (RF-93): grupo_precio_id solo en el alta; confirmar_grupo solo en la modificación.
	GrupoPrecioID  *int64 `json:"grupo_precio_id"`
	ConfirmarGrupo bool   `json:"confirmar_grupo"`
	// Costo sin impuestos y los impuestos que se le suman (RF-92): opcionales; sin ellos se guardan en NULL.
	CostoNetoCentavos *int64  `json:"costo_neto_centavos"`
	CostoImpuestosIDs []int64 `json:"costo_impuestos_ids"`
	// Porcentajes sueltos sobre el costo sin impuestos (T-NUE-26): los dos o ninguno, sin costo_impuestos_ids.
	CostoIVAPB            *int64 `json:"costo_iva_pb"`
	CostoOtrosImpuestosPB *int64 `json:"costo_otros_impuestos_pb"`
	// ControlStock es «categoria», «siempre» o «no_controlar» (RF-19); ausente = vale controla_stock.
	ControlStock *string `json:"control_stock"`
	// MandarEtiquetas solo en la modificación: false = el cambio de precio no encola etiquetas (RF-13).
	MandarEtiquetas *bool `json:"mandar_etiquetas"`
	// ClaveSolicitud solo en el alta: repetir el envío devuelve el producto que ya se creó.
	ClaveSolicitud *string `json:"clave_solicitud"`
}

// opcionalNulo distingue «no vino» de «vino null»: el decodificador solo lo llama si la clave está.
type opcionalNulo[T any] struct {
	Presente bool
	Valor    *T
}

func (o *opcionalNulo[T]) UnmarshalJSON(b []byte) error {
	o.Presente = true
	if string(bytes.TrimSpace(b)) == "null" {
		o.Valor = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	o.Valor = &v
	return nil
}

// camposProducto: campo → admite null.
var camposProducto = map[string]bool{
	"referencia": true, "nombre": false, "marca": true, "categoria_id": false, "proveedor_id": true, "tipo": false,
	"codigo_generico": true, "plu": true, "costo_centavos": false, "precio_venta_centavos": true,
	"precio_kg_centavos": true, "margen_estimado_pb": true,
}

func convertir[T ~int64](v *int64) *T {
	if v == nil {
		return nil
	}
	x := T(*v)
	return &x
}

func plano[T ~int64](v *T) *int64 {
	if v == nil {
		return nil
	}
	x := int64(*v)
	return &x
}

// porcentajesCosto arma los porcentajes sueltos; si vino uno solo, el otro es 0.
func porcentajesCosto(iva, otros *int64) *dominio.PorcentajesCosto {
	if iva == nil && otros == nil {
		return nil
	}
	p := &dominio.PorcentajesCosto{}
	if iva != nil {
		p.IVAPB = dinero.PuntosBasicos(*iva)
	}
	if otros != nil {
		p.OtrosPB = dinero.PuntosBasicos(*otros)
	}
	return p
}

func (e productoEntrada) datos() dominio.DatosProducto {
	d := e.datosBase()
	if e.ControlStock != nil {
		siempre, no := *e.ControlStock == dominio.StockSiempre, *e.ControlStock == dominio.StockNoControlar
		d.ControlaStock, d.StockExcluido = &siempre, &no
	}
	return d
}

func (e productoEntrada) datosBase() dominio.DatosProducto {
	return dominio.DatosProducto{
		Referencia:          e.Referencia,
		Nombre:              e.Nombre,
		Marca:               e.Marca,
		CategoriaID:         e.CategoriaID,
		ProveedorID:         e.ProveedorID,
		Tipo:                dominio.Tipo(e.Tipo),
		CodigoGenerico:      e.CodigoGenerico,
		PLU:                 e.PLU,
		CostoCentavos:       dinero.Centavos(e.CostoCentavos),
		PrecioVentaCentavos: convertir[dinero.Centavos](e.PrecioVentaCentavos),
		PrecioKgCentavos:    convertir[dinero.Centavos](e.PrecioKgCentavos),
		MargenEstimadoPB:    convertir[dinero.PuntosBasicos](e.MargenEstimadoPB),
		ControlaStock:       e.ControlaStock,
		ContenidoMilesimas:  e.ContenidoMilesimas.Valor,
		UnidadContenido:     e.UnidadContenido.Valor,
		ContenidoEnPedido:   e.ContenidoMilesimas.Presente || e.UnidadContenido.Presente,
		ConfirmarGrupo:      e.ConfirmarGrupo,
		CostoNetoCentavos:   convertir[dinero.Centavos](e.CostoNetoCentavos),
		CostoImpuestosIDs:   e.CostoImpuestosIDs,
		CostoPorcentajes:    porcentajesCosto(e.CostoIVAPB, e.CostoOtrosImpuestosPB),
	}
}

type productoSalida struct {
	ID                  int64   `json:"id"`
	Referencia          *string `json:"referencia"`
	Nombre              string  `json:"nombre"`
	Marca               *string `json:"marca"`
	CategoriaID         int64   `json:"categoria_id"`
	ProveedorID         *int64  `json:"proveedor_id"`
	Tipo                string  `json:"tipo"`
	CodigoGenerico      *string `json:"codigo_generico"`
	PLU                 *int64  `json:"plu"`
	CostoCentavos       int64   `json:"costo_centavos"`
	CostoReal           bool    `json:"costo_real"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	PrecioKgCentavos    *int64  `json:"precio_kg_centavos"`
	MargenEstimadoPB    *int64  `json:"margen_estimado_pb"`
	PrecioActualizadoEn string  `json:"precio_actualizado_en"`
	Activo              bool    `json:"activo"`
	CreatedAt           string  `json:"created_at"`
	UpdatedAt           string  `json:"updated_at"`
	DeletedAt           *string `json:"deleted_at"`
	FotoURL             *string `json:"foto_url"`
	// Stock opcional (RF-19): la marca propia, si el control rige hoy y el saldo (null si no rige).
	ControlaStock          bool    `json:"controla_stock"`
	ControlaStockEfectivo  bool    `json:"controla_stock_efectivo"`
	ControlStock           string  `json:"control_stock"`
	CategoriaControlaStock bool    `json:"categoria_controla_stock"`
	StockMilesimas         *int64  `json:"stock_milesimas"`
	VenceEl                *string `json:"vence_el"`
	// StockMinimo es «Avisar con», en unidades (null = sin aviso).
	StockMinimo        *int64  `json:"stock_minimo"`
	ContenidoMilesimas *int64  `json:"contenido_milesimas"`
	UnidadContenido    *string `json:"unidad_contenido"`
	// Costo sin impuestos y los impuestos que se le suman (RF-92); null y [] si el costo es el final.
	CostoNetoCentavos *int64  `json:"costo_neto_centavos"`
	CostoImpuestosIDs []int64 `json:"costo_impuestos_ids"`
	// Porcentajes sueltos (T-NUE-26); null si el costo no los usa.
	CostoIVAPB            *int64 `json:"costo_iva_pb"`
	CostoOtrosImpuestosPB *int64 `json:"costo_otros_impuestos_pb"`
	// GrupoPrecio es el grupo de precio del producto (RF-93); null = sin grupo. Sin claves de costo: lo ve el Cajero.
	GrupoPrecio *grupoProductoSalida `json:"grupo_precio"`
}

// grupoProductoSalida es el grupo de un producto: {id, nombre, cantidad_productos}.
type grupoProductoSalida struct {
	ID                int64  `json:"id"`
	Nombre            string `json:"nombre"`
	CantidadProductos int    `json:"cantidad_productos"`
}

func salidaProducto(p dominio.Producto) productoSalida {
	var stock *int64
	if p.ControlaStockEfectivo {
		v := int64(p.StockMilesimas)
		stock = &v
	}
	var minimo *int64
	if p.StockMinimo != nil {
		v := int64(*p.StockMinimo) / 1000
		minimo = &v
	}
	var grupo *grupoProductoSalida
	if g := p.GrupoPrecio; g != nil {
		grupo = &grupoProductoSalida{ID: g.ID, Nombre: g.Nombre, CantidadProductos: g.CantidadProductos}
	}
	var ivaPB, otrosPB *int64
	if c := p.CostoPorcentajes; c != nil {
		iva, otros := int64(c.IVAPB), int64(c.OtrosPB)
		ivaPB, otrosPB = &iva, &otros
	}
	ids := p.CostoImpuestosIDs
	if ids == nil {
		ids = []int64{}
	}
	return productoSalida{
		CostoNetoCentavos:      plano(p.CostoNetoCentavos),
		CostoImpuestosIDs:      ids,
		CostoIVAPB:             ivaPB,
		CostoOtrosImpuestosPB:  otrosPB,
		GrupoPrecio:            grupo,
		StockMinimo:            minimo,
		ControlaStock:          p.ControlaStock,
		ControlaStockEfectivo:  p.ControlaStockEfectivo,
		ControlStock:           p.ModoStock(),
		CategoriaControlaStock: p.CategoriaControlaStock,
		StockMilesimas:         stock,
		ID:                     p.ID,
		Referencia:             p.Referencia,
		Nombre:                 p.Nombre,
		Marca:                  p.Marca,
		CategoriaID:            p.CategoriaID,
		ProveedorID:            p.ProveedorID,
		Tipo:                   string(p.Tipo),
		CodigoGenerico:         p.CodigoGenerico,
		PLU:                    p.PLU,
		CostoCentavos:          int64(p.CostoCentavos),
		CostoReal:              p.CostoReal,
		PrecioVentaCentavos:    plano(p.PrecioVentaCentavos),
		PrecioKgCentavos:       plano(p.PrecioKgCentavos),
		MargenEstimadoPB:       plano(p.MargenEstimadoPB),
		PrecioActualizadoEn:    fecha(p.PrecioActualizadoEn),
		Activo:                 p.Activo,
		CreatedAt:              fecha(p.CreatedAt),
		UpdatedAt:              fecha(p.UpdatedAt),
		DeletedAt:              fechaNula(p.DeletedAt),
		FotoURL:                dominio.URLFoto(p.ID, p.FotoPath),
		VenceEl:                p.VenceEl,
		ContenidoMilesimas:     p.ContenidoMilesimas,
		UnidadContenido:        p.UnidadContenido,
	}
}

type historialSalida struct {
	ID                    int64  `json:"id"`
	ProductoID            int64  `json:"producto_id"`
	UsuarioID             int64  `json:"usuario_id"`
	Campo                 string `json:"campo"`
	ValorAnteriorCentavos *int64 `json:"valor_anterior_centavos"`
	ValorNuevoCentavos    *int64 `json:"valor_nuevo_centavos"`
	Origen                string `json:"origen"`
	FechaHora             string `json:"fecha_hora"`
	// De dónde salió (una compra) y quién lo cambió.
	CompraID     *int64  `json:"compra_id"`
	CompraNumero *string `json:"compra_numero"`
	Proveedor    string  `json:"proveedor,omitempty"`
	Usuario      string  `json:"usuario"`
}

// filtroProductos lee los filtros de la lista (sin la paginación); false si ya respondió 400.
func filtroProductos(w http.ResponseWriter, r *http.Request) (servicio.FiltroProductos, bool) {
	q := r.URL.Query()
	f := servicio.FiltroProductos{Tipo: dominio.Tipo(q.Get("tipo")), Texto: q.Get("texto"), Buscar: q.Get("buscar"), Marca: q.Get("marca")}
	var ok bool
	if f.CategoriaID, ok = enteroParam(w, r, "categoria_id"); !ok {
		return f, false
	}
	if f.RubroID, ok = enteroParam(w, r, "rubro_id"); !ok {
		return f, false
	}
	if f.ProveedorID, ok = enteroParam(w, r, "proveedor_id"); !ok {
		return f, false
	}
	if f.IncluirBajas, ok = booleano(w, r, "incluir_bajas"); !ok {
		return f, false
	}
	if v := q.Get("precio_desde"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			invalido(w, "La fecha no es válida.")
			return f, false
		}
		f.PrecioDesde = t
	}
	// «Para revisar» (ADR 0086): solo el Dueño (sin_costo muestra qué productos no tienen costo). En el celular, el
	// Inicio del Cajero dice qué vence (RF-79).
	if f.Revisar = q.Get("revisar"); f.Revisar != "" && !(f.Revisar == servicio.RevisarPorVencer && esCajeroDeCelular(r)) {
		if op, ok := operador.De(r.Context()); ok && op.Rol != operador.RolDueno {
			servidor.ResponderError(w, http.StatusForbidden, "sin_permiso", "Esto lo puede hacer solo el Dueño.")
			return f, false
		}
	}
	return f, true
}

// productoListaSalida es una fila de GET /api/productos: el producto y su código principal (T-DIS-06). Con
// ?buscar= la lista sale en el orden de la búsqueda de la caja (RF-87) y desde_id es el id de la última fila recibida.
type productoListaSalida struct {
	productoSalida
	CodigoPrincipal *string `json:"codigo_principal"`
	// PrecioOrigen es el origen del último cambio de precio (RF-37); null si no cambió desde el alta.
	PrecioOrigen *dominio.OrigenPrecio `json:"precio_origen"`
}

func (m *manejador) listarProductos(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f, ok := filtroProductos(w, r)
	if !ok {
		return
	}
	f.Limite = MaxLimite
	if f.DesdeID, ok = enteroParam(w, r, "desde_id"); !ok {
		return
	}
	if q.Has("limite") {
		n, ok := enteroParam(w, r, "limite")
		if !ok {
			return
		}
		if n < 1 || n > MaxLimite {
			invalido(w, "El límite va de 1 a 500.")
			return
		}
		f.Limite = int(n)
	}
	ps, err := m.svc.ProductosConCodigo(r.Context(), f)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]productoListaSalida, 0, len(ps))
	for _, p := range ps {
		out = append(out, productoListaSalida{productoSalida: salidaProducto(p.Producto), CodigoPrincipal: p.CodigoPrincipal, PrecioOrigen: p.PrecioOrigen})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// totalProductos es GET /api/productos/total: {"total": n} con los mismos filtros que la lista; desde_id y limite no
// cuentan (contador de la barra lateral, T-DIS-06).
func (m *manejador) totalProductos(w http.ResponseWriter, r *http.Request) {
	f, ok := filtroProductos(w, r)
	if !ok {
		return
	}
	n, err := m.svc.ContarProductos(r.Context(), f)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]int{"total": n})
}

func (m *manejador) verProducto(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	p, err := m.svc.Producto(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	// RF-12: la ficha muestra de dónde salió la foto, si vino de una fuente de códigos.
	out := productoDetalleSalida{productoConOrigenSalida: m.salidaConOrigen(r, p)}
	if a, err := m.svc.AtribucionFoto(r.Context(), id); err == nil && a != nil {
		s := salidaAtribucion(*a)
		out.FotoAtribucion = &s
	}
	if p.ProveedorID != nil && duenoEnCelular(r) {
		prov, err := m.svc.Proveedor(r.Context(), *p.ProveedorID)
		if err != nil {
			m.responderFallo(w, r, err)
			return
		}
		out.ProveedorNombre = prov.Nombre
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// productoConOrigenSalida es PUT /api/productos/{id}, que la ficha muestra al guardar: el producto y el origen de su
// último cambio de precio, como en la lista (RF-37).
type productoConOrigenSalida struct {
	productoSalida
	PrecioOrigen *dominio.OrigenPrecio `json:"precio_origen"`
}

// salidaConOrigen no falla si no se puede leer el origen: es solo para la nota «Cambió…», y al modificar ya se guardó.
func (m *manejador) salidaConOrigen(r *http.Request, p dominio.Producto) productoConOrigenSalida {
	out := productoConOrigenSalida{productoSalida: salidaProducto(p)}
	if o, err := m.svc.OrigenDePrecio(r.Context(), p.ID); err == nil {
		out.PrecioOrigen = o
	}
	return out
}

// productoDetalleSalida es GET /api/productos/{id}: suma la atribución de su foto (null = foto propia o sin foto).
type productoDetalleSalida struct {
	productoConOrigenSalida
	FotoAtribucion *atribucionSalida `json:"foto_atribucion"`
	// ProveedorNombre va solo al Dueño desde un celular, que no tiene abierta la lista de proveedores (T-AND1-02).
	ProveedorNombre string `json:"proveedor_nombre,omitempty"`
}

func (m *manejador) crearProducto(w http.ResponseWriter, r *http.Request) {
	var e productoEntrada
	if !leerCompleto(w, r, &e, camposProducto, "controla_stock", "contenido_milesimas", "unidad_contenido", "grupo_precio_id", "confirmar_grupo", "costo_neto_centavos", "costo_impuestos_ids", "costo_iva_pb", "costo_otros_impuestos_pb", "control_stock", "clave_solicitud") {
		return
	}
	if !controlStockValido(w, e.ControlStock) {
		return
	}
	var (
		p   dominio.Producto
		err error
	)
	switch {
	case e.ClaveSolicitud != nil:
		p, err = m.svc.CrearProductoUnaVez(r.Context(), e.datos(), e.GrupoPrecioID, *e.ClaveSolicitud)
	case e.GrupoPrecioID != nil:
		p, err = m.svc.CrearProductoConGrupo(r.Context(), e.datos(), *e.GrupoPrecioID)
	default:
		p, err = m.svc.CrearProducto(r.Context(), e.datos())
	}
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaProducto(p))
}

func (m *manejador) modificarProducto(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e productoEntrada
	// grupo_precio_id no se acepta acá: la pertenencia al grupo va por /api/grupos-precio (da 400).
	if !leerCompleto(w, r, &e, camposProducto, "controla_stock", "contenido_milesimas", "unidad_contenido", "confirmar_grupo", "costo_neto_centavos", "costo_impuestos_ids", "costo_iva_pb", "costo_otros_impuestos_pb", "control_stock", "mandar_etiquetas") {
		return
	}
	if !controlStockValido(w, e.ControlStock) {
		return
	}
	p, err := m.svc.ModificarProducto(conEtiquetas(r, e.MandarEtiquetas), id, e.datos())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, m.salidaConOrigen(r, p))
}

func (m *manejador) bajaProducto(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.BajaProducto(r.Context(), id))
	}
}

func (m *manejador) reactivarProducto(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.ReactivarProducto(r.Context(), id))
	}
}

func (m *manejador) historial(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	hs, err := m.svc.Historial(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]historialSalida, 0, len(hs))
	for _, h := range hs {
		out = append(out, historialSalida{
			ID:                    h.ID,
			ProductoID:            h.ProductoID,
			UsuarioID:             h.UsuarioID,
			Campo:                 string(h.Campo),
			ValorAnteriorCentavos: plano(h.ValorAnteriorCentavos),
			ValorNuevoCentavos:    plano(h.ValorNuevoCentavos),
			Origen:                string(h.Origen),
			FechaHora:             fecha(h.FechaHora),
			CompraID:              h.CompraID,
			CompraNumero:          h.CompraNumero,
			Proveedor:             h.Proveedor,
			Usuario:               h.Usuario,
		})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) codigosProducto(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	cs, err := m.svc.CodigosProducto(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]codigoSalida, 0, len(cs))
	for _, c := range cs {
		out = append(out, salidaCodigo(c))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func controlStockValido(w http.ResponseWriter, v *string) bool {
	if v == nil || *v == dominio.StockSegunCategoria || *v == dominio.StockSiempre || *v == dominio.StockNoControlar {
		return true
	}
	invalido(w, "Elegí cómo se controla el stock.")
	return false
}
