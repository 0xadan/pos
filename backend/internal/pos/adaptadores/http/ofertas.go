package http

import (
	"net/http"
	"strconv"
	"strings"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/servidor"
)

type complementoAvisoSalida struct {
	ProductoID        int64  `json:"producto_id"`
	Nombre            string `json:"nombre"`
	Tipo              string `json:"tipo"`
	PLU               *int64 `json:"plu"`
	CantidadMilesimas int64  `json:"cantidad_milesimas"`
}

type avisoSalida struct {
	OfertaID          int64                   `json:"oferta_id"`
	Titulo            string                  `json:"titulo"`
	Texto             string                  `json:"texto"`
	Motivo            string                  `json:"motivo,omitempty"`
	DescuentoCentavos int64                   `json:"descuento_centavos"`
	YaMostrado        bool                    `json:"ya_mostrado"`
	FaltaUna          bool                    `json:"falta_una"` // por cantidad: sumar una más del complemento la completa
	Tipo              string                  `json:"tipo"`      // CRUZADA, FALTA_UNA o MONTO
	FaltaCentavos     int64                   `json:"falta_centavos,omitempty"`
	Complemento       *complementoAvisoSalida `json:"complemento"` // null en el de monto
}

// avisoOferta responde la oferta que corresponde proponer en el ticket en curso, o null (RF-84). ?omitir=1,2 saltea las
// que el cajero ya cerró.
func (m *manejador) avisoOferta(w http.ResponseWriter, r *http.Request) {
	var omitir []int64
	if t := r.URL.Query().Get("omitir"); t != "" {
		for _, x := range strings.Split(t, ",") {
			id, err := strconv.ParseInt(x, 10, 64)
			if err != nil || id <= 0 {
				m.responderFallo(w, r, dominio.DatosInvalidos("Esa oferta no es válida."))
				return
			}
			omitir = append(omitir, id)
		}
	}
	a, err := m.svc.AvisoCruzada(r.Context(), omitir...)
	if err != nil {
		if r.Context().Err() != nil {
			return // la caja cortó el pedido porque cambió el ticket: no hay a quién contestar
		}
		m.responderFallo(w, r, err)
		return
	}
	var salida *avisoSalida
	if a != nil {
		salida = &avisoSalida{OfertaID: a.OfertaID, Titulo: a.Titulo, Texto: a.Texto, Motivo: a.Motivo, DescuentoCentavos: int64(a.DescuentoCentavos),
			YaMostrado: a.YaMostrado, FaltaUna: a.FaltaUna, Tipo: a.Tipo, FaltaCentavos: int64(a.FaltaCentavos)}
		if a.Tipo != servicio.TipoAvisoMonto {
			salida.Complemento = &complementoAvisoSalida{ProductoID: a.Complemento.ProductoID, Nombre: a.Complemento.Nombre,
				Tipo: a.Complemento.Tipo, PLU: a.Complemento.PLU, CantidadMilesimas: int64(a.Complemento.CantidadMilesimas)}
		}
	}
	servidor.ResponderJSON(w, http.StatusOK, struct {
		Aviso *avisoSalida `json:"aviso"`
	}{salida})
}

// marcarAviso registra «mostrado» o «aceptado» de la venta cruzada (idempotente).
func (m *manejador) marcarAviso(aceptado bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var e struct {
			OfertaID *int64 `json:"oferta_id"`
		}
		if err := servidor.LeerJSON(w, r, &e); err != nil || e.OfertaID == nil || *e.OfertaID <= 0 {
			m.responderFallo(w, r, dominio.DatosInvalidos("Falta la oferta."))
			return
		}
		a, err := m.svc.MarcarAvisoCruzada(r.Context(), *e.OfertaID, aceptado)
		if err != nil {
			m.responderFallo(w, r, err)
			return
		}
		servidor.ResponderJSON(w, http.StatusOK, struct {
			AvisoID int64 `json:"aviso_id"`
		}{a.ID})
	}
}
