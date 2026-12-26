package http

import (
	"encoding/json"
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/servidor"
)

// proveedorEntrada es el cuerpo de POST y PUT (todos los campos; los
// opcionales como null).
type proveedorEntrada struct {
	Nombre     string  `json:"nombre"`
	CUIT       *string `json:"cuit"`
	Telefono   *string `json:"telefono"`
	Contacto   *string `json:"contacto"`
	DiasVisita *string `json:"dias_visita"`
	Notas      *string `json:"notas"`
	// RF-92: los tres juntos o ninguno (opcionales en POST y PUT).
	CostoSinImpuestos *bool  `json:"costo_sin_impuestos"`
	IVAPB             *int64 `json:"iva_pb"`
	OtrosImpuestosPB  *int64 `json:"otros_impuestos_pb"`
	// RF-66: pedido mínimo en centavos. Ausente = conservar (en el alta, sin mínimo); null = borrarlo.
	PedidoMinimo pedidoMinimoEntrada `json:"pedido_minimo_centavos"`
	// Ausente = conservar; null o "" = borrarlo.
	Rubro textoOpcionalEntrada `json:"rubro"`
}

// pedidoMinimoEntrada distingue «no vino» de «vino null»: UnmarshalJSON solo corre si la clave viene.
type pedidoMinimoEntrada struct {
	Vino  bool
	Valor *int64
}

func (p *pedidoMinimoEntrada) UnmarshalJSON(b []byte) error {
	p.Vino = true
	return json.Unmarshal(b, &p.Valor)
}

// textoOpcionalEntrada distingue «no vino» de «vino null».
type textoOpcionalEntrada struct {
	Vino  bool
	Valor *string
}

func (t *textoOpcionalEntrada) UnmarshalJSON(b []byte) error {
	t.Vino = true
	return json.Unmarshal(b, &t.Valor)
}

var camposProveedor = map[string]bool{
	"nombre": false, "cuit": true, "telefono": true, "contacto": true, "dias_visita": true, "notas": true,
}

// camposImpuestos son los opcionales de POST y PUT de proveedor (RF-92).
var camposImpuestos = []string{"costo_sin_impuestos", "iva_pb", "otros_impuestos_pb", "pedido_minimo_centavos", "rubro"}

// datos arma los datos del proveedor; false con la respuesta ya escrita si
// vino solo una parte de la preferencia de impuestos.
func (e proveedorEntrada) datos(w http.ResponseWriter) (dominio.DatosProveedor, bool) {
	d := dominio.DatosProveedor{
		Nombre: e.Nombre, CUIT: e.CUIT, Telefono: e.Telefono, Contacto: e.Contacto,
		DiasVisita: e.DiasVisita, Notas: e.Notas,
	}
	if e.Rubro.Vino {
		d.TocaRubro, d.Rubro = true, e.Rubro.Valor
	}
	if e.PedidoMinimo.Vino {
		d.TocaPedidoMinimo = true
		if e.PedidoMinimo.Valor != nil {
			v := dinero.Centavos(*e.PedidoMinimo.Valor)
			d.PedidoMinimo = &v
		}
	}
	if e.CostoSinImpuestos != nil || e.IVAPB != nil || e.OtrosImpuestosPB != nil {
		if e.CostoSinImpuestos == nil || e.IVAPB == nil || e.OtrosImpuestosPB == nil {
			invalido(w, "Mandá los tres datos de impuestos juntos.")
			return d, false
		}
		d.Impuestos = &dominio.PreferenciaImpuestos{CostoSinImpuestos: *e.CostoSinImpuestos,
			IVAPB: dinero.PuntosBasicos(*e.IVAPB), OtrosPB: dinero.PuntosBasicos(*e.OtrosImpuestosPB)}
	}
	return d, true
}

type proveedorSalida struct {
	ID         int64   `json:"id"`
	Nombre     string  `json:"nombre"`
	CUIT       *string `json:"cuit"`
	Telefono   *string `json:"telefono"`
	Contacto   *string `json:"contacto"`
	DiasVisita *string `json:"dias_visita"`
	Notas      *string `json:"notas"`
	Activo     bool    `json:"activo"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
	DeletedAt  *string `json:"deleted_at"`
	// PedidoMinimoCentavos es lo mínimo que acepta por pedido (RF-66); null = sin mínimo.
	PedidoMinimoCentavos *int64  `json:"pedido_minimo_centavos"`
	Rubro                *string `json:"rubro"`

	// Ausentes para el Cajero, que no ve costos ni impuestos (RF-32).
	CostoSinImpuestos *bool  `json:"costo_sin_impuestos,omitempty"`
	IVAPB             *int64 `json:"iva_pb,omitempty"`
	OtrosImpuestosPB  *int64 `json:"otros_impuestos_pb,omitempty"`
}

func salidaProveedor(p dominio.Proveedor) proveedorSalida {
	pref := dominio.PreferenciaPorDefecto()
	if p.Impuestos != nil {
		pref = *p.Impuestos
	}
	iva, otros := int64(pref.IVAPB), int64(pref.OtrosPB)
	return proveedorSalida{
		CostoSinImpuestos: &pref.CostoSinImpuestos, IVAPB: &iva, OtrosImpuestosPB: &otros,
		ID: p.ID, Nombre: p.Nombre, CUIT: p.CUIT, Telefono: p.Telefono, Contacto: p.Contacto,
		DiasVisita: p.DiasVisita, Notas: p.Notas, Activo: p.Activo,
		PedidoMinimoCentavos: entero(p.PedidoMinimo), Rubro: p.Rubro,
		CreatedAt: fecha(p.CreatedAt), UpdatedAt: fecha(p.UpdatedAt), DeletedAt: fechaNula(p.DeletedAt),
	}
}

func (m *manejador) listarProveedores(w http.ResponseWriter, r *http.Request) {
	bajas, ok := booleano(w, r, "incluir_bajas")
	if !ok {
		return
	}
	ps, err := m.svc.Proveedores(r.Context(), bajas)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]proveedorSalida, 0, len(ps))
	op, hay := operador.De(r.Context())
	cajero := hay && op.Rol == operador.RolCajero
	for _, p := range ps {
		s := salidaProveedor(p)
		if cajero {
			s.CostoSinImpuestos, s.IVAPB, s.OtrosImpuestosPB, s.PedidoMinimoCentavos = nil, nil, nil, nil
		}
		out = append(out, s)
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) verProveedor(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	p, err := m.svc.Proveedor(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaProveedor(p))
}

func (m *manejador) crearProveedor(w http.ResponseWriter, r *http.Request) {
	var e proveedorEntrada
	if !leerCompleto(w, r, &e, camposProveedor, camposImpuestos...) {
		return
	}
	d, ok := e.datos(w)
	if !ok {
		return
	}
	p, err := m.svc.CrearProveedor(r.Context(), d)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaProveedor(p))
}

func (m *manejador) modificarProveedor(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e proveedorEntrada
	if !leerCompleto(w, r, &e, camposProveedor, camposImpuestos...) {
		return
	}
	d, ok := e.datos(w)
	if !ok {
		return
	}
	p, err := m.svc.ModificarProveedor(r.Context(), id, d)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaProveedor(p))
}

func (m *manejador) bajaProveedor(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.BajaProveedor(r.Context(), id))
	}
}

func (m *manejador) reactivarProveedor(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.ReactivarProveedor(r.Context(), id))
	}
}

type pedidoMinimoCuerpo struct {
	PedidoMinimo *int64 `json:"pedido_minimo_centavos"`
}

var camposPedidoMinimo = map[string]bool{"pedido_minimo_centavos": true}

// guardarPedidoMinimo es PUT /api/proveedores/{id}/pedido-minimo: 204; null lo borra (RF-66).
func (m *manejador) guardarPedidoMinimo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e pedidoMinimoCuerpo
	if !leerCompleto(w, r, &e, camposPedidoMinimo) {
		return
	}
	var minimo *dinero.Centavos
	if e.PedidoMinimo != nil {
		v := dinero.Centavos(*e.PedidoMinimo)
		minimo = &v
	}
	_, err := m.svc.GuardarPedidoMinimoProveedor(r.Context(), id, minimo)
	m.sinCuerpo(w, r, err)
}

type productoDeProveedorSalida struct {
	ID             int64  `json:"id"`
	Nombre         string `json:"nombre"`
	CadaDias       *int   `json:"cada_dias"`
	UltimaCompra   string `json:"ultima_compra"`
	CostoCentavos  int64  `json:"costo_centavos"`
	StockMilesimas *int64 `json:"stock_milesimas"`
	PorTerminar    bool   `json:"por_terminar"`
}

// productosDelProveedor es GET /api/proveedores/{id}/productos: lo que se le compra, de las compras (RF-66).
func (m *manejador) productosDelProveedor(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	ps, err := m.svc.ProductosDeProveedor(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]productoDeProveedorSalida, 0, len(ps))
	for _, p := range ps {
		out = append(out, productoDeProveedorSalida{ID: p.ID, Nombre: p.Nombre, CadaDias: p.CadaDias,
			UltimaCompra: p.UltimaCompra, CostoCentavos: int64(p.Costo), StockMilesimas: entero(p.Stock), PorTerminar: p.PorTerminar})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"productos": out})
}
