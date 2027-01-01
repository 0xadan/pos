package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// La oferta por categoría (RF-14, RN-31): participantes, «Sumarlo» y las salidas que el Dueño todavía no vio.

type categoriaSalida struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
}

type productoSalida struct {
	ProductoID           int64  `json:"producto_id"`
	Nombre               string `json:"nombre"`
	PorKilo              bool   `json:"por_kilo"`
	PrecioCentavos       int64  `json:"precio_centavos"`
	PrecioOfertaCentavos int64  `json:"precio_oferta_centavos"`
	CostoCentavos        *int64 `json:"costo_centavos"`
	MargenCentavos       *int64 `json:"margen_centavos"`
	MargenPB             *int64 `json:"margen_pb"`
	ConComisionCentavos  *int64 `json:"con_comision_centavos"`
}

type afueraSalida struct {
	productoSalida
	CostoEstimado bool    `json:"costo_estimado"`
	Situacion     string  `json:"situacion"`
	Motivo        *string `json:"motivo"`
	SalioEn       *string `json:"salio_en"`
	SubioCosto    bool    `json:"subio_costo"`
}

type comisionSalida struct {
	PB       int64   `json:"pb"`
	Medio    *string `json:"medio"`
	CuotasPB int64   `json:"cuotas_pb"`
}

type participantesSalida struct {
	Total          int              `json:"total"`
	Participan     int              `json:"participan"`
	UltimaSalidaID int64            `json:"ultima_salida_id"`
	Comision       comisionSalida   `json:"comision"`
	MenosDejan     []productoSalida `json:"menos_dejan"`
	MasDeja        *productoSalida  `json:"mas_deja"`
	Afuera         []afueraSalida   `json:"afuera"`
	ParaSumar      int              `json:"para_sumar"`
	PorMotivo      map[string]int   `json:"por_motivo"`
}

func centavos(v *dinero.Centavos) *int64 {
	if v == nil {
		return nil
	}
	n := int64(*v)
	return &n
}

func aProducto(e dominio.ProductoEvaluado) productoSalida {
	s := productoSalida{ProductoID: e.ProductoID, Nombre: e.Nombre, PorKilo: e.PorKilo, PrecioCentavos: int64(e.PrecioCentavos),
		PrecioOfertaCentavos: int64(e.PrecioOfertaCentavos), CostoCentavos: centavos(e.CostoCentavos),
		MargenCentavos: centavos(e.MargenCentavos), ConComisionCentavos: centavos(e.ConComisionCentavos)}
	if e.MargenPB != nil {
		v := int64(*e.MargenPB)
		s.MargenPB = &v
	}
	return s
}

func aParticipantes(p *servicio.Participantes) *participantesSalida {
	if p == nil {
		return nil
	}
	s := &participantesSalida{Total: p.Total, Participan: p.Participan, UltimaSalidaID: p.UltimaSalidaID,
		Comision:   comisionSalida{PB: int64(p.Comision.PB), Medio: texto(p.Comision.Medio), CuotasPB: int64(p.Comision.CuotasPB)},
		MenosDejan: make([]productoSalida, 0, len(p.MenosDejan)), Afuera: make([]afueraSalida, 0, len(p.Afuera)),
		ParaSumar: p.ParaSumar, PorMotivo: make(map[string]int, len(p.PorMotivo))}
	for m, n := range p.PorMotivo {
		s.PorMotivo[string(m)] = n
	}
	for _, e := range p.MenosDejan {
		s.MenosDejan = append(s.MenosDejan, aProducto(e))
	}
	if p.MasDeja != nil {
		x := aProducto(*p.MasDeja)
		s.MasDeja = &x
	}
	for _, a := range p.Afuera {
		x := afueraSalida{productoSalida: aProducto(a.ProductoEvaluado), CostoEstimado: a.CostoEstimado,
			Situacion: string(a.Situacion), Motivo: texto(string(a.Motivo)), SubioCosto: a.SubioCosto}
		if a.SalioEn != nil {
			f := db.Fecha(*a.SalioEn)
			x.SalioEn = &f
		}
		s.Afuera = append(s.Afuera, x)
	}
	return s
}

func (m *manejador) aceptarParticipante(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	producto, err := strconv.ParseInt(r.PathValue("producto_id"), 10, 64)
	if err != nil || producto <= 0 {
		m.fallo(w, r, dominio.DatosInvalidos("El identificador del producto no es válido."))
		return
	}
	p, err := m.svc.AceptarParticipante(r.Context(), id, producto)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"participantes": aParticipantes(&p)})
}

func (m *manejador) salidas(w http.ResponseWriter, r *http.Request) {
	salidas, err := m.svc.Salidas(r.Context())
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(salidas))
	for _, s := range salidas {
		out = append(out, map[string]any{"oferta_id": s.OfertaID, "titulo": s.Titulo, "por_costo": s.PorCosto, "productos": s.Productos})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"salidas": out})
}

func (m *manejador) salidasVistas(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	var e struct {
		HastaID int64 `json:"hasta_id"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.HastaID < 0 {
		m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	if err := m.svc.MarcarSalidasVistas(r.Context(), id, e.HastaID); err != nil {
		m.fallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
