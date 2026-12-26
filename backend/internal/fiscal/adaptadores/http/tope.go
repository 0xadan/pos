package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// Tope anual del monotributo (T-PC3-09, RF-11, RF-70, RN-02, RN-21).

type topeSalida struct {
	ID            int64  `json:"id"`
	Categoria     string `json:"categoria"`
	Tope          int64  `json:"tope_anual_centavos"`
	VigenciaDesde string `json:"vigencia_desde"`
}

func salidaTope(t dominio.TopeMonotributo) topeSalida {
	return topeSalida{ID: t.ID, Categoria: t.Categoria, Tope: int64(t.TopeAnualCentavos), VigenciaDesde: t.VigenciaDesde}
}

func (m *manejador) listarTopes(w http.ResponseWriter, r *http.Request) {
	l, err := m.svc.ListarTopes(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]topeSalida, 0, len(l))
	for _, t := range l {
		out = append(out, salidaTope(t))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type topeAltaEntrada struct {
	Categoria     string           `json:"categoria"`
	Tope          int64            `json:"tope_anual_centavos"`
	VigenciaDesde string           `json:"vigencia_desde"`
	PIN           registro.Secreto `json:"pin"`
}

func (m *manejador) altaTope(w http.ResponseWriter, r *http.Request) {
	var e topeAltaEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	t, err := m.svc.AltaTope(r.Context(), dominio.TopeMonotributo{Categoria: e.Categoria, TopeAnualCentavos: dinero.Centavos(e.Tope), VigenciaDesde: e.VigenciaDesde}, e.PIN)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaTope(t))
}

type topeEdicionEntrada struct {
	Tope          int64            `json:"tope_anual_centavos"`
	VigenciaDesde string           `json:"vigencia_desde"`
	PIN           registro.Secreto `json:"pin"`
}

func (m *manejador) editarTope(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.cuerpoInvalido(w)
		return
	}
	var e topeEdicionEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	t, err := m.svc.EditarTope(r.Context(), id, dinero.Centavos(e.Tope), e.VigenciaDesde, e.PIN)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaTope(t))
}

type proyeccionSalida struct {
	Tipo  string `json:"tipo"`
	Meses *int64 `json:"meses,omitempty"`
}

type cuitTopeSalida struct {
	CUIT              string           `json:"cuit"`
	RazonSocial       string           `json:"razon_social"`
	Categoria         string           `json:"categoria"`
	Tope              *int64           `json:"tope_anual_centavos"`
	Facturado         int64            `json:"facturado_centavos"`
	FacturadoSistema  int64            `json:"facturado_sistema_centavos"`
	FacturadoAfuera   int64            `json:"facturado_afuera_centavos"`
	EnTramite         int64            `json:"en_tramite_centavos"`
	CategoriaInvalida bool             `json:"categoria_invalida"`
	PorcentajePB      *int64           `json:"porcentaje_pb"`
	Nivel             string           `json:"nivel"`
	Margen            *int64           `json:"margen_centavos"`
	Proyeccion        proyeccionSalida `json:"proyeccion"`
}

func (m *manejador) resumenTope(w http.ResponseWriter, r *http.Request) {
	res, err := m.svc.ResumenTopes(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	cuits := make([]cuitTopeSalida, 0, len(res.Cuits))
	for _, c := range res.Cuits {
		s := cuitTopeSalida{
			CUIT: c.CUIT, RazonSocial: c.RazonSocial, Categoria: c.Categoria, Facturado: int64(c.Facturado), EnTramite: int64(c.EnTramite),
			FacturadoSistema: int64(c.FacturadoSistema), FacturadoAfuera: int64(c.FacturadoAfuera),
			CategoriaInvalida: c.CategoriaInvalida, Nivel: string(c.Estado.Nivel), Proyeccion: proyeccionSalida{Tipo: string(c.Estado.Proyeccion.Tipo)},
		}
		if c.TopeAnualCentavos != nil {
			t, pb, mg := int64(*c.TopeAnualCentavos), int64(c.Estado.PorcentajePB), int64(c.Estado.MargenCentavos)
			s.Tope, s.PorcentajePB, s.Margen = &t, &pb, &mg
		}
		if c.Estado.Proyeccion.Tipo == dominio.ProyeccionMeses {
			ms := c.Estado.Proyeccion.Meses
			s.Proyeccion.Meses = &ms
		}
		cuits = append(cuits, s)
	}
	var sugerido *string
	if res.CuitSugerido != "" {
		sugerido = &res.CuitSugerido
	}
	var rec any
	if res.Recordatorio != nil {
		rec = map[string]string{"vence": res.Recordatorio.Vence}
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"aclaracion": res.Aclaracion, "ventana": map[string]string{"desde": res.Desde, "hasta": res.Hasta},
		"cuits": cuits, "cuit_sugerido": sugerido, "recordatorio": rec,
	})
}
