package http

import (
	"log/slog"
	"net/http"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/servidor"
)

// cuentaCelular es lo único que un celular sabe de una cuenta de cobro (T-AND1-02). Es una lista positiva: nunca CUIT,
// CVU, terminal, token ni comisión.
type cuentaCelular struct {
	ID                  int64   `json:"id"`
	Nombre              string  `json:"nombre"`
	Alias               *string `json:"alias"`
	AdmiteTransferencia bool    `json:"admite_transferencia"`
	AdmiteQR            bool    `json:"admite_qr"`
	BuscaTransferencia  bool    `json:"busca_transferencia"` // la caja la busca sola
	BuscaQR             bool    `json:"busca_qr"`
}

// RutasCelular son las rutas propias del celular: las registra solo su entrada. integrado dice si el cobro automático
// con Mercado Pago está prendido.
func RutasCelular(svc *servicio.Servicio, integrado func() bool, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/celular/copia/cuentas", m.copiaCuentas)
		mux.HandleFunc("GET /api/celular/cuentas-cobro", func(w http.ResponseWriter, r *http.Request) {
			cuentas, err := m.svc.ListarCuentas(r.Context(), false, "")
			if err != nil {
				m.responderFallo(w, r, err)
				return
			}
			auto := integrado()
			out := []cuentaCelular{}
			for _, c := range cuentas {
				if !c.AdmiteTransferencia && !c.AdmiteQR {
					continue
				}
				conectada := auto && c.Tipo == dominio.TipoCuentaMP && c.MPUserID != nil
				out = append(out, cuentaCelular{ID: c.ID, Nombre: c.Nombre, Alias: c.Alias,
					AdmiteTransferencia: c.AdmiteTransferencia, AdmiteQR: c.AdmiteQR,
					BuscaTransferencia: conectada && c.AdmiteTransferencia,
					BuscaQR:            conectada && c.AdmiteQR && c.MPExternalPosID != nil})
			}
			servidor.ResponderJSON(w, http.StatusOK, out)
		})
	}
}

// cuentaCopia es lo que el celular guarda de una cuenta (RF-24): nombre, medios y rubro. Lista positiva: nunca claves.
type cuentaCopia struct {
	ID            int64  `json:"id"`
	Nombre        string `json:"nombre"`
	RubroID       *int64 `json:"rubro_id"`
	Transferencia bool   `json:"transferencia"`
	QR            bool   `json:"qr"`
	Tarjeta       bool   `json:"tarjeta"`
}

func (m *manejador) copiaCuentas(w http.ResponseWriter, r *http.Request) {
	cuentas, err := m.svc.ListarCuentas(r.Context(), false, "")
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]cuentaCopia, 0, len(cuentas))
	for _, c := range cuentas {
		out = append(out, cuentaCopia{ID: c.ID, Nombre: c.Nombre, RubroID: c.RubroID,
			Transferencia: c.AdmiteTransferencia, QR: c.AdmiteQR, Tarjeta: c.AdmiteTarjeta})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuentas": out})
}
