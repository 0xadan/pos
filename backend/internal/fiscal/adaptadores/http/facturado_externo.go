package http

import (
	"net/http"

	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type mesExternoSalida struct {
	Mes    string `json:"mes"`
	Monto  int64  `json:"monto_centavos"`
	Cuenta bool   `json:"cuenta"`
}

func (m *manejador) listarFacturadoExterno(w http.ResponseWriter, r *http.Request) {
	res, err := m.svc.FacturadoExterno(r.Context(), r.PathValue("cuit"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	meses := make([]mesExternoSalida, 0, len(res.Meses))
	for _, x := range res.Meses {
		meses = append(meses, mesExternoSalida{Mes: x.Mes, Monto: int64(x.Monto), Cuenta: x.Cuenta})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"cuit": res.CUIT, "ventana": map[string]string{"desde_mes": res.DesdeMes, "hasta_mes": res.HastaMes},
		"meses": meses, "total_en_ventana_centavos": int64(res.TotalEnVentana),
	})
}

func (m *manejador) guardarFacturadoExterno(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Monto int64            `json:"monto_centavos"`
		PIN   registro.Secreto `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	x, err := m.svc.GuardarFacturadoExterno(r.Context(), r.PathValue("cuit"), r.PathValue("mes"), dinero.Centavos(e.Monto), e.PIN)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, mesExternoSalida{Mes: x.Mes, Monto: int64(x.Monto), Cuenta: x.Cuenta})
}

func (m *manejador) borrarFacturadoExterno(w http.ResponseWriter, r *http.Request) {
	var e struct {
		PIN registro.Secreto `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	if err := m.svc.BorrarFacturadoExterno(r.Context(), r.PathValue("cuit"), r.PathValue("mes"), e.PIN); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// sinFacturadoExterno: «No facturé nada afuera», apaga el aviso de «Hoy».
func (m *manejador) sinFacturadoExterno(w http.ResponseWriter, r *http.Request) {
	var e struct {
		PIN registro.Secreto `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	if err := m.svc.MarcarSinFacturadoExterno(r.Context(), r.PathValue("cuit"), e.PIN); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"ok": true})
}
