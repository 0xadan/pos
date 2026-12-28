package http

import (
	"net/http"
	"slices"
	"strconv"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/servidor"
)

type avisoSalida struct {
	Codigo string         `json:"codigo"`
	Nivel  string         `json:"nivel"`
	Texto  string         `json:"texto"`
	Datos  map[string]any `json:"datos"`
}

func salidaAvisos(l []dominio.Aviso) []avisoSalida {
	out := make([]avisoSalida, 0, len(l))
	for _, a := range l {
		d := a.Datos
		if d == nil {
			d = map[string]any{}
		}
		out = append(out, avisoSalida{Codigo: a.Codigo, Nivel: a.Nivel, Texto: a.Texto, Datos: d})
	}
	return out
}

// avisosSalud: GET /api/salud/avisos (RF-75). Solo lectura; sin PIN. Al Cajero no le llegan la comisión distinta de la
// cargada ni los lotes sin controlar, que son solo para el Dueño (ADR 0127, ADR 0130).
func (m *manejador) avisosSalud(w http.ResponseWriter, r *http.Request) {
	av, err := m.svc.AvisosPantalla(r.Context())
	if err != nil {
		m.logger.Error("contabilidad: avisos de salud", "error", err)
		servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron revisar los avisos. Probá de nuevo.")
		return
	}
	if op, ok := operador.De(r.Context()); ok && op.Rol == operador.RolCajero {
		av = slices.DeleteFunc(av, func(a dominio.Aviso) bool {
			return a.Codigo == dominio.CodigoComisionDistinta || a.Codigo == dominio.CodigoLotesSinControlar
		})
	}
	servidor.ResponderJSON(w, http.StatusOK, struct {
		Avisos []avisoSalida `json:"avisos"`
	}{salidaAvisos(av)})
}

type ventaMedioSalida struct {
	Medio         string `json:"medio"`
	MontoCentavos int64  `json:"monto_centavos"`
}

type topeSalida struct {
	CUIT         string `json:"cuit"`
	RazonSocial  string `json:"razon_social"`
	PorcentajePB *int   `json:"porcentaje_pb"`
}

type resumenDiarioSalida struct {
	TurnoID            int64              `json:"turno_id"`
	Cierre             string             `json:"cierre"`
	VentasPorMedio     []ventaMedioSalida `json:"ventas_por_medio"`
	DiferenciaCentavos int64              `json:"diferencia_centavos"`
	Topes              []topeSalida       `json:"topes"`
	Backup             struct {
		Estado string `json:"estado"`
		Texto  string `json:"texto"`
	} `json:"backup"`
	Texto       string `json:"texto"`
	URLWhatsApp string `json:"url_whatsapp"`
}

// resumenDiario: GET /api/caja/cierres/{id}/resumen-diario (RF-58). Solo lectura; sin PIN.
func (m *manejador) resumenDiario(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		servidor.ResponderError(w, http.StatusBadRequest, "id_invalido", "Ese cierre no es válido.")
		return
	}
	res, err := m.svc.ResumenDiario(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := resumenDiarioSalida{
		TurnoID: res.TurnoID, Cierre: db.Fecha(res.Cierre), DiferenciaCentavos: int64(res.DiferenciaCentavos),
		VentasPorMedio: make([]ventaMedioSalida, 0, len(res.VentasPorMedio)), Topes: make([]topeSalida, 0, len(res.Topes)),
		Texto: res.Texto, URLWhatsApp: res.URLWhatsApp,
	}
	for _, v := range res.VentasPorMedio {
		out.VentasPorMedio = append(out.VentasPorMedio, ventaMedioSalida{Medio: v.Medio, MontoCentavos: int64(v.MontoCentavos)})
	}
	for _, t := range res.Topes {
		out.Topes = append(out.Topes, topeSalida{CUIT: t.CUIT, RazonSocial: t.RazonSocial, PorcentajePB: t.PorcentajePB})
	}
	out.Backup.Estado, out.Backup.Texto = res.Backup.Estado, res.Backup.Texto
	servidor.ResponderJSON(w, http.StatusOK, out)
}
