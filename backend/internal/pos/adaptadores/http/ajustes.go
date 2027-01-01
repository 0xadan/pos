package http

import (
	"net/http"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type agregarAjusteEntrada struct {
	Tipo        *string           `json:"tipo"`
	Alcance     *string           `json:"alcance"`
	ItemID      *int64            `json:"item_id"`
	Modo        *string           `json:"modo"`
	Valor       *int64            `json:"valor"`
	Descripcion *string           `json:"descripcion"`
	PIN         *registro.Secreto `json:"pin"`
}

// leerPedidoAjuste valida el cuerpo de un ajuste (también el de la previa).
func (m *manejador) leerPedidoAjuste(w http.ResponseWriter, r *http.Request) (servicio.AgregarAjustePedido, bool) {
	var e agregarAjusteEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Tipo == nil || e.Alcance == nil || e.Modo == nil || e.Valor == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del ajuste no son válidos."))
		return servicio.AgregarAjustePedido{}, false
	}
	var itemID *int64
	switch *e.Alcance {
	case "TOTAL":
		if e.ItemID != nil {
			m.responderFallo(w, r, dominio.DatosInvalidos("Un ajuste al total no lleva ítem."))
			return servicio.AgregarAjustePedido{}, false
		}
	case "ITEM":
		if e.ItemID == nil || *e.ItemID <= 0 {
			m.responderFallo(w, r, dominio.DatosInvalidos("Elegí un ítem válido para ajustar."))
			return servicio.AgregarAjustePedido{}, false
		}
		id := *e.ItemID
		itemID = &id
	default:
		m.responderFallo(w, r, dominio.DatosInvalidos("El alcance tiene que ser total o ítem."))
		return servicio.AgregarAjustePedido{}, false
	}

	var desc string
	if e.Descripcion != nil {
		desc = *e.Descripcion
	}
	var pin registro.Secreto
	if e.PIN != nil {
		pin = *e.PIN
	}
	return servicio.AgregarAjustePedido{
		Tipo:        dominio.TipoAjuste(*e.Tipo),
		Modo:        dominio.ModoAjuste(*e.Modo),
		ItemID:      itemID,
		Valor:       *e.Valor,
		Descripcion: desc,
		PIN:         pin,
	}, true
}

func (m *manejador) agregarAjuste(w http.ResponseWriter, r *http.Request) {
	p, ok := m.leerPedidoAjuste(w, r)
	if !ok {
		return
	}
	v, err := m.svc.AgregarAjuste(r.Context(), p)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}

// previaAjuste calcula el ajuste sin aplicarlo (T-DIS-04): mismo cuerpo que
// agregarAjuste; el PIN y la descripción se ignoran.
func (m *manejador) previaAjuste(w http.ResponseWriter, r *http.Request) {
	p, ok := m.leerPedidoAjuste(w, r)
	if !ok {
		return
	}
	pr, err := m.svc.PreviaAjuste(r.Context(), p)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	salida := map[string]any{
		"total_actual_centavos": int64(pr.TotalActualCentavos),
		"ajuste_centavos":       int64(pr.AjusteCentavos),
		"total_nuevo_centavos":  int64(pr.TotalNuevoCentavos),
		"oferta_bajo_margen":    pr.OfertaBajoMargen,
	}
	if pr.HayMonto {
		var vale *string // null si no compiten
		if pr.Vale != "" {
			vale = &pr.Vale
		}
		salida["vale"], salida["descuento_monto_centavos"] = vale, int64(pr.DescuentoMontoCentavos)
	}
	servidor.ResponderJSON(w, http.StatusOK, salida)
}

type agregarSenaEnvaseEntrada struct {
	Tipo              *string `json:"tipo"`
	MontoCentavos     *int64  `json:"monto_centavos"`
	Cantidad          *int64  `json:"cantidad"`
	CantidadMilesimas *int64  `json:"cantidad_milesimas"`
	Descripcion       *string `json:"descripcion"`
}

func (m *manejador) agregarSenaOEnvase(w http.ResponseWriter, r *http.Request) {
	var e agregarSenaEnvaseEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Tipo == nil || e.MontoCentavos == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Faltan datos de la seña o envase."))
		return
	}

	var cantMilesimas dinero.Milesimas
	if e.CantidadMilesimas != nil {
		cantMilesimas = dinero.Milesimas(*e.CantidadMilesimas)
	} else if e.Cantidad != nil {
		if err := dominio.ValidarMultiplicador(*e.Cantidad); err != nil {
			m.responderFallo(w, r, err)
			return
		}
		cantMilesimas = dinero.Milesimas(*e.Cantidad * 1000)
	}

	var desc string
	if e.Descripcion != nil {
		desc = *e.Descripcion
	}

	v, err := m.svc.AgregarSenaOEnvase(r.Context(), dominio.PedidoSenaEnvase{
		Tipo:              dominio.TipoItem(*e.Tipo),
		MontoCentavos:     dinero.Centavos(*e.MontoCentavos),
		CantidadMilesimas: cantMilesimas,
		Descripcion:       desc,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}

type abrirCajonEntrada struct {
	PIN *registro.Secreto `json:"pin"`
}

type respuestaAbrirCajon struct {
	Abierto bool `json:"abierto"`
}

func (m *manejador) abrirCajon(w http.ResponseWriter, r *http.Request) {
	var e abrirCajonEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos para abrir el cajón no son válidos."))
		return
	}
	var pin registro.Secreto
	if e.PIN != nil {
		pin = *e.PIN
	}
	if err := m.svc.AbrirCajonSinVenta(r.Context(), pin); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusAccepted, respuestaAbrirCajon{Abierto: true})
}
