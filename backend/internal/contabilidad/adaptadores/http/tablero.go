package http

import (
	"net/http"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/servidor"
)

type medioTableroSalida struct {
	Medio        string `json:"medio"`
	HoyCentavos  int64  `json:"hoy_centavos"`
	AyerCentavos int64  `json:"ayer_centavos"`
}

type turnoTableroSalida struct {
	Operador        string `json:"operador"`
	Apertura        string `json:"apertura"`
	VendidoCentavos int64  `json:"vendido_centavos"`
}

type cierreTableroSalida struct {
	Cierre             string `json:"cierre"`
	DiferenciaCentavos int64  `json:"diferencia_centavos"`
}

type topeTableroSalida struct {
	CUIT         string `json:"cuit"`
	RazonSocial  string `json:"razon_social"`
	PorcentajePB *int   `json:"porcentaje_pb"` // null: sin tope cargado
	Nivel        string `json:"nivel"`
}

type tableroSalida struct {
	Hasta        string               `json:"hasta"`
	HoyCentavos  int64                `json:"hoy_centavos"`
	AyerCentavos int64                `json:"ayer_centavos"` // hasta esta misma hora
	Ventas       int                  `json:"ventas"`
	Medios       []medioTableroSalida `json:"medios"`
	Turno        *turnoTableroSalida  `json:"turno"`
	UltimoCierre *cierreTableroSalida `json:"ultimo_cierre"`
	Topes        []topeTableroSalida  `json:"topes"`
}

// tablero es GET /api/celular/tablero (RF-79): solo el Dueño (shared/permisos).
func (m *manejador) tablero(w http.ResponseWriter, r *http.Request) {
	t, err := m.svc.Tablero(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := tableroSalida{Hasta: db.Fecha(t.Hasta), HoyCentavos: int64(t.HoyCentavos), AyerCentavos: int64(t.AyerCentavos),
		Ventas: t.Ventas, Medios: make([]medioTableroSalida, 0, len(t.Medios)), Topes: make([]topeTableroSalida, 0, len(t.Topes))}
	for _, v := range t.Medios {
		out.Medios = append(out.Medios, medioTableroSalida{v.Medio, int64(v.HoyCentavos), int64(v.AyerCentavos)})
	}
	if t.Turno != nil {
		out.Turno = &turnoTableroSalida{t.Turno.Operador, db.Fecha(t.Turno.Apertura), int64(t.Turno.VendidoCentavos)}
	}
	if c := t.UltimoCierre; c != nil {
		out.UltimoCierre = &cierreTableroSalida{db.Fecha(c.Cierre), int64(c.DiferenciaCentavos)}
	}
	for _, c := range t.Topes {
		out.Topes = append(out.Topes, topeTableroSalida{c.CUIT, c.RazonSocial, c.PorcentajePB, c.Nivel})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}
