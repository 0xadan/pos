package http

import (
	"errors"
	"net/http"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/servidor"
)

type receptorSalida struct {
	DocTipo      int    `json:"doc_tipo"`
	DocNro       string `json:"doc_nro"`
	CondicionIVA int    `json:"condicion_iva"`
}

// receptorEntrada es el receptor que manda la caja en los POST de cobro (T-PC3-05).
type receptorEntrada struct {
	DocTipo      int    `json:"doc_tipo"`
	DocNro       string `json:"doc_nro"`
	CondicionIVA int    `json:"condicion_iva"`
}

func (r *receptorEntrada) aPedido() *servicio.ReceptorPedido {
	if r == nil {
		return nil
	}
	return &servicio.ReceptorPedido{DocTipo: r.DocTipo, DocNro: r.DocNro, CondicionIVA: r.CondicionIVA}
}

func salidaReceptor(r *servicio.ReceptorPedido) *receptorSalida {
	if r == nil {
		return nil
	}
	return &receptorSalida{DocTipo: r.DocTipo, DocNro: r.DocNro, CondicionIVA: r.CondicionIVA}
}

// aptitudCobro es GET /api/caja/ticket/aptitud-cobro (RF-54, RN-09, CP-28): tope, rubros del ticket, aptitud de cada
// cuenta, CUIT para la C, condiciones IVA y receptor precargado/fijado. No consulta a ARCA ni a Mercado Pago.
func (m *manejador) aptitudCobro(w http.ResponseWriter, r *http.Request) {
	a, err := m.svc.AptitudCobro(r.Context())
	if err != nil {
		if e, ok := errors.AsType[*dominio.Error](err); ok && e.Codigo == dominio.CodigoSinTicket {
			servidor.ResponderError(w, http.StatusConflict, e.Codigo, e.Mensaje)
			return
		}
		m.responderFallo(w, r, err)
		return
	}
	type cuenta struct {
		ID        int64   `json:"id"`
		CUIT      string  `json:"cuit"`
		Apta      bool    `json:"apta"`
		Faltantes []int64 `json:"faltantes"`
	}
	type cond struct {
		ID          int    `json:"id"`
		Descripcion string `json:"descripcion"`
	}
	cuentas := make([]cuenta, 0, len(a.Cuentas))
	for _, c := range a.Cuentas {
		cuentas = append(cuentas, cuenta{ID: c.ID, CUIT: c.CUIT, Apta: c.Apta, Faltantes: c.Faltantes})
	}
	cuits := make([]cuitFacturableSalida, 0, len(a.Cuits))
	for _, c := range a.Cuits {
		cuits = append(cuits, cuitFacturableSalida{CUIT: c.CUIT, RazonSocial: c.RazonSocial})
	}
	conds := make([]cond, 0, len(a.Condiciones))
	for _, c := range a.Condiciones {
		conds = append(conds, cond{ID: c.ID, Descripcion: c.Descripcion})
	}
	type nivel struct {
		CUIT         string `json:"cuit"`
		Nivel        string `json:"nivel"`
		PorcentajePB *int64 `json:"porcentaje_pb"`
	}
	topes := make([]nivel, 0, len(a.TopesMonotributo))
	for _, n := range a.TopesMonotributo {
		topes = append(topes, nivel{CUIT: n.CUIT, Nivel: n.Nivel, PorcentajePB: n.PorcentajePB})
	}
	var sugerido *string
	if a.CuitSugerido != "" {
		sugerido = &a.CuitSugerido
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"cuit_sugerido": sugerido, "topes_monotributo": topes,
		"tope_centavos": a.TopeCentavos, "rubros_ticket": a.RubrosTicket, "cuentas": cuentas, "cuits": cuits,
		"condiciones": conds, "receptor_precargado": salidaReceptor(a.ReceptorPrecargado), "receptor_fijado": salidaReceptor(a.ReceptorFijado),
		"point_a_mano": a.PointAMano,
	})
}
