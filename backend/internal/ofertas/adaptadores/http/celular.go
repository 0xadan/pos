package http

import (
	"log/slog"
	"net/http"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// RutasCelular son los borradores de oferta del celular (RF-99): las registra solo su entrada. Salida propia: sin
// ganancias, ventas ni precio mínimo (RN-30).
func RutasCelular(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/celular/copia/ofertas", m.copiaOfertas)
		mux.HandleFunc("GET /api/celular/ofertas", m.borradores)
		mux.HandleFunc("GET /api/celular/ofertas/{id}", m.borrador)
		mux.HandleFunc("POST /api/celular/ofertas/simular", m.simularBorrador)
		mux.HandleFunc("POST /api/celular/ofertas", m.crearBorrador)
		mux.HandleFunc("PUT /api/celular/ofertas/{id}", m.modificarBorrador)
		mux.HandleFunc("POST /api/celular/ofertas/{id}/descartar", m.descartarBorrador)
	}
}

type borradorEntrada struct {
	Titulo         string `json:"titulo"`
	Tipo           string `json:"tipo"`
	ProductoID     int64  `json:"producto_id"`
	PrecioCentavos int64  `json:"precio_centavos"`
	CantidadMinima int64  `json:"cantidad_minima"`
	VigenciaDesde  string `json:"vigencia_desde"`
	VigenciaHasta  string `json:"vigencia_hasta"`
	DiasSemana     []int  `json:"dias_semana"`
}

type altaBorradorEntrada struct {
	borradorEntrada
	Clave string `json:"clave_solicitud"`
}

type simulacionEntrada struct {
	borradorEntrada
	OfertaID int64 `json:"oferta_id"`
}

type ofertaCelularSalida struct {
	ID                   int64          `json:"id"`
	Titulo               string         `json:"titulo"`
	Tipo                 string         `json:"tipo"`
	ProductoID           *int64         `json:"producto_id"`
	ProductoNombre       string         `json:"producto_nombre"`
	Pesable              bool           `json:"pesable"`
	PrecioCentavos       int64          `json:"precio_centavos"`
	CantidadMinima       *int64         `json:"cantidad_minima"`
	VigenciaDesde        string         `json:"vigencia_desde"`
	VigenciaHasta        string         `json:"vigencia_hasta"`
	DiasSemana           []int          `json:"dias_semana"`
	ArmadaPor            *string        `json:"armada_por"`
	Editable             bool           `json:"editable"`
	PrecioNormalCentavos int64          `json:"precio_normal_centavos"`
	CostoTotalCentavos   int64          `json:"costo_total_centavos"`
	CostoEstimado        bool           `json:"costo_estimado"`
	BajoMinimo           bool           `json:"bajo_minimo"`
	SePisaCon            []pisadaSalida `json:"se_pisa_con"`
	UpdatedAt            string         `json:"updated_at"`
}

func aOfertaCelular(o servicio.OfertaCelular) map[string]any {
	s := ofertaCelularSalida{
		ID: o.ID, Titulo: o.Titulo, Tipo: string(o.Tipo), PrecioCentavos: int64(o.PrecioCentavos),
		CantidadMinima: nulable(o.CantidadMinima), VigenciaDesde: db.Fecha(o.VigenciaDesde), VigenciaHasta: db.Fecha(o.VigenciaHasta),
		DiasSemana: dominio.ListaDias(o.DiasSemana), ArmadaPor: texto(o.ArmadaPor), Editable: o.Editable,
		PrecioNormalCentavos: int64(o.Evaluacion.PrecioNormalCentavos), CostoTotalCentavos: int64(o.Evaluacion.CostoTotalCentavos),
		CostoEstimado: o.Evaluacion.CostoEstimado, BajoMinimo: !o.Evaluacion.CumplePiso, SePisaCon: aPisadas(o.SePisaCon),
		UpdatedAt: db.Fecha(o.UpdatedAt),
	}
	if len(o.Items) == 1 {
		it := o.Items[0]
		s.ProductoID, s.ProductoNombre, s.Pesable = &it.ProductoID, it.Nombre, it.TipoProducto == dominio.TipoProductoPesable
	}
	return map[string]any{"oferta": s}
}

// pedidoBorrador convierte el cuerpo ya leído; responde 400 y devuelve false si no sirve.
func (m *manejador) pedidoBorrador(w http.ResponseWriter, r *http.Request, e borradorEntrada) (servicio.PedidoOferta, bool) {
	desde, ok1 := fecha(e.VigenciaDesde)
	hasta, ok2 := fecha(e.VigenciaHasta)
	if !ok1 || !ok2 {
		m.fallo(w, r, dominio.DatosInvalidos("La vigencia tiene que tener fecha de inicio y de fin."))
		return servicio.PedidoOferta{}, false
	}
	dias, err := dominio.MascaraDias(e.DiasSemana)
	if err != nil {
		m.fallo(w, r, err)
		return servicio.PedidoOferta{}, false
	}
	return servicio.PedidoOferta{Titulo: e.Titulo, Tipo: dominio.TipoOferta(e.Tipo), PrecioCentavos: dinero.Centavos(e.PrecioCentavos),
		CantidadMinima: e.CantidadMinima, VigenciaDesde: desde, VigenciaHasta: hasta, DiasSemana: dias,
		Items: []servicio.ItemPedido{{ProductoID: e.ProductoID, CantidadMilesimas: 1000, Rol: dominio.RolItem}}}, true
}

func (m *manejador) leerBorrador(w http.ResponseWriter, r *http.Request, e any) bool {
	if err := servidor.LeerJSON(w, r, e); err != nil {
		m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return false
	}
	return true
}

func (m *manejador) borradores(w http.ResponseWriter, r *http.Request) {
	l, err := m.svc.BorradoresCelular(r.Context())
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	out := make([]any, 0, len(l))
	for _, o := range l {
		out = append(out, aOfertaCelular(o)["oferta"])
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"ofertas": out})
}

func (m *manejador) borrador(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	o, err := m.svc.BorradorCelular(r.Context(), id)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, aOfertaCelular(o))
}

func (m *manejador) responderBorrador(w http.ResponseWriter, r *http.Request, estado int, o servicio.Oferta) {
	v, err := m.svc.VistaCelular(r.Context(), o)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, estado, aOfertaCelular(v))
}

func (m *manejador) simularBorrador(w http.ResponseWriter, r *http.Request) {
	var e simulacionEntrada
	if !m.leerBorrador(w, r, &e) {
		return
	}
	p, ok := m.pedidoBorrador(w, r, e.borradorEntrada)
	if !ok {
		return
	}
	p.OfertaID = e.OfertaID
	ev, pisa, err := m.svc.SimularBorradorCelular(r.Context(), p)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"precio_normal_centavos": int64(ev.PrecioNormalCentavos), "precio_oferta_centavos": int64(ev.PrecioOfertaCentavos),
		"costo_total_centavos": int64(ev.CostoTotalCentavos), "costo_estimado": ev.CostoEstimado,
		"bajo_minimo": !ev.CumplePiso, "se_pisa_con": aPisadas(pisa),
	})
}

// crearBorrador da 201 al crear y 200 si la clave ya se había usado.
func (m *manejador) crearBorrador(w http.ResponseWriter, r *http.Request) {
	var e altaBorradorEntrada
	if !m.leerBorrador(w, r, &e) {
		return
	}
	p, ok := m.pedidoBorrador(w, r, e.borradorEntrada)
	if !ok {
		return
	}
	o, repetida, err := m.svc.CrearBorradorCelular(r.Context(), p, e.Clave)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	estado := http.StatusCreated
	if repetida {
		estado = http.StatusOK
	}
	m.responderBorrador(w, r, estado, o)
}

func (m *manejador) modificarBorrador(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	var e borradorEntrada
	if !m.leerBorrador(w, r, &e) {
		return
	}
	p, ok := m.pedidoBorrador(w, r, e)
	if !ok {
		return
	}
	o, err := m.svc.ModificarBorradorCelular(r.Context(), id, p)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	m.responderBorrador(w, r, http.StatusOK, o)
}

func (m *manejador) descartarBorrador(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	if err := m.svc.DescartarBorradorCelular(r.Context(), id); err != nil {
		m.fallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
