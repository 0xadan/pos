package http

import (
	"context"
	"net/http"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// Ventas hechas sin sistema (RF-95, RN-28).

// maxCuerpoLote alcanza para 200 ventas largas.
const maxCuerpoLote = 4 << 20

type renglonLote struct {
	Tipo            string `json:"tipo"`
	ProductoID      *int64 `json:"producto_id"`
	OfertaID        *int64 `json:"oferta_id"`
	AjustaA         *int   `json:"ajusta_a"` // posición del renglón, desde 0
	Descripcion     string `json:"descripcion"`
	Cantidad        int64  `json:"cantidad_milesimas"`
	UnidadesPorPack int64  `json:"unidades_por_pack"`
	PrecioUnitario  int64  `json:"precio_unitario_centavos"`
	Importe         int64  `json:"importe_centavos"`
	PorImporte      bool   `json:"por_importe"`
}

type ventaLote struct {
	Clave           string        `json:"clave"`
	Hora            string        `json:"hora"`
	UsuarioID       int64         `json:"usuario_id"`
	SinComprobar    bool          `json:"sin_comprobar"`
	Renglones       []renglonLote `json:"renglones"`
	Total           int64         `json:"total_centavos"`
	Medio           string        `json:"medio"`
	Recibido        *int64        `json:"recibido_centavos"`
	CuentaCobroID   *int64        `json:"cuenta_cobro_id"`
	Marca           *string       `json:"marca"`
	Cuotas          *int          `json:"cuotas"`
	Lote            *string       `json:"lote"`
	Cupon           *string       `json:"cupon"`
	ClienteID       *int64        `json:"cliente_id"`
	CobroRecibidoID *int64        `json:"cobro_recibido_id"`
}

type pedidoLote struct {
	Ventas   []ventaLote                `json:"ventas"`
	Anuladas servicio.AnuladasEnCelular `json:"anuladas"`
	PIN      registro.Secreto           `json:"pin"`
}

// aDominio no falla: una hora ilegible queda en cero y la venta se rechaza sola, sin frenar al resto.
func (v ventaLote) aDominio() dominio.VentaContingencia {
	hora, err := db.LeerFecha(v.Hora)
	if err != nil {
		hora = time.Time{}
	}
	out := dominio.VentaContingencia{Clave: v.Clave, Hora: hora, UsuarioID: v.UsuarioID, SinComprobar: v.SinComprobar,
		Total: dinero.Centavos(v.Total), Medio: dominio.MedioPago(v.Medio), Recibido: (*dinero.Centavos)(v.Recibido), CuentaCobroID: v.CuentaCobroID,
		Marca: v.Marca, Cuotas: v.Cuotas, Lote: v.Lote, Cupon: v.Cupon, ClienteID: v.ClienteID, CobroRecibidoID: v.CobroRecibidoID}
	for _, r := range v.Renglones {
		out.Renglones = append(out.Renglones, dominio.RenglonContingencia{Tipo: dominio.TipoItem(r.Tipo), ProductoID: r.ProductoID, OfertaID: r.OfertaID,
			AjustaA: r.AjustaA, Descripcion: r.Descripcion, Cantidad: dinero.Milesimas(r.Cantidad), UnidadesPorPack: r.UnidadesPorPack,
			PrecioUnitario: dinero.Centavos(r.PrecioUnitario), Importe: dinero.Centavos(r.Importe), PorImporte: r.PorImporte})
	}
	return out
}

func (m *manejador) leerLote(w http.ResponseWriter, r *http.Request) (pedidoLote, []dominio.VentaContingencia, bool) {
	var e pedidoLote
	if err := servidor.LeerJSONHasta(w, r, &e, maxCuerpoLote); err != nil || e.Anuladas.Cantidad < 0 || e.Anuladas.Total < 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de las ventas no son válidos."))
		return e, nil, false
	}
	ventas := make([]dominio.VentaContingencia, 0, len(e.Ventas))
	for _, v := range e.Ventas {
		ventas = append(ventas, v.aDominio())
	}
	return e, ventas, true
}

type precioDistintoSalida struct {
	Descripcion string `json:"descripcion"`
	Cobrado     int64  `json:"cobrado_centavos"`
	Actual      int64  `json:"actual_centavos"`
}

type cobroPosibleSalida struct {
	ID            int64  `json:"id"`
	MontoCentavos int64  `json:"monto_centavos"`
	Fecha         string `json:"fecha"`
	NombrePagador string `json:"nombre_pagador,omitempty"`
	Facturado     bool   `json:"facturado"`
}

type ventaRevisadaSalida struct {
	Clave        string                 `json:"clave"`
	Estado       string                 `json:"estado"`
	Motivo       string                 `json:"motivo,omitempty"`
	SuperaLimite bool                   `json:"supera_limite"`
	Exceso       int64                  `json:"exceso_centavos"` // del límite de fiado
	EsperaCobro  bool                   `json:"espera_cobro"`
	Precios      []precioDistintoSalida `json:"precios"`
	Cobros       []cobroPosibleSalida   `json:"cobros"`
}

// revisarSinSistema mira el lote y no escribe nada.
func (m *manejador) revisarSinSistema(w http.ResponseWriter, r *http.Request) {
	_, ventas, ok := m.leerLote(w, r)
	if !ok {
		return
	}
	lista, pidePIN, err := m.svc.RevisarVentasSinSistema(r.Context(), ventas)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]ventaRevisadaSalida, 0, len(lista))
	for _, v := range lista {
		s := ventaRevisadaSalida{Clave: v.Clave, Estado: string(v.Estado), Motivo: v.Motivo, SuperaLimite: v.SuperaLimite, Exceso: int64(v.Exceso), EsperaCobro: v.EsperaCobro,
			Precios: make([]precioDistintoSalida, 0, len(v.Precios)), Cobros: make([]cobroPosibleSalida, 0, len(v.Cobros))}
		for _, p := range v.Precios {
			s.Precios = append(s.Precios, precioDistintoSalida{Descripcion: p.Descripcion, Cobrado: int64(p.Cobrado), Actual: int64(p.Actual)})
		}
		for _, c := range v.Cobros {
			s.Cobros = append(s.Cobros, cobroPosibleSalida{ID: c.ID, MontoCentavos: int64(c.Monto), Fecha: db.Fecha(c.Fecha),
				NombrePagador: c.NombrePagador, Facturado: c.Facturado})
		}
		out = append(out, s)
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"pide_pin": pidePIN, "ventas": out})
}

type ventaPasadaSalida struct {
	Clave        string `json:"clave"`
	Estado       string `json:"estado"`
	Motivo       string `json:"motivo,omitempty"`
	VentaID      int64  `json:"venta_id,omitempty"`
	NumeroTicket int64  `json:"numero_ticket,omitempty"`
	Unida        bool   `json:"unida"`
	Esperando    bool   `json:"esperando"`
}

// pasarSinSistema no se corta si el celular pierde la conexión: repetirlo devuelve lo mismo.
func (m *manejador) pasarSinSistema(w http.ResponseWriter, r *http.Request) {
	e, ventas, ok := m.leerLote(w, r)
	if !ok {
		return
	}
	lista, err := m.svc.PasarVentasSinSistema(context.WithoutCancel(r.Context()), ventas, e.Anuladas, e.PIN)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]ventaPasadaSalida, 0, len(lista))
	for _, v := range lista {
		out = append(out, ventaPasadaSalida{Clave: v.Clave, Estado: string(v.Estado), Motivo: v.Motivo, VentaID: v.VentaID,
			NumeroTicket: v.NumeroTicket, Unida: v.Unida, Esperando: v.Esperando})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"ventas": out})
}

// pendientesSinSistema recibe lo que el celular todavía tiene guardado.
func (m *manejador) pendientesSinSistema(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Celular string `json:"celular"`
		Ventas  []struct {
			Clave         string `json:"clave"`
			Hora          string `json:"hora"`
			TotalCentavos int64  `json:"total_centavos"`
			CuentaCobroID *int64 `json:"cuenta_cobro_id"`
		} `json:"ventas"`
	}
	if err := servidor.LeerJSONHasta(w, r, &e, maxCuerpoLote); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de las ventas guardadas no son válidos."))
		return
	}
	ventas := make([]servicio.VentaPendiente, 0, len(e.Ventas))
	for _, v := range e.Ventas {
		hora, err := db.LeerFecha(v.Hora)
		if err != nil {
			m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de las ventas guardadas no son válidos."))
			return
		}
		ventas = append(ventas, servicio.VentaPendiente{Clave: v.Clave, Hora: hora, Total: dinero.Centavos(v.TotalCentavos), CuentaCobroID: v.CuentaCobroID})
	}
	if err := m.svc.AvisarVentasEnCelular(r.Context(), e.Celular, ventas); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type celularConVentasSalida struct {
	Nombre        string `json:"nombre"`
	Cantidad      int    `json:"cantidad"`
	TotalCentavos int64  `json:"total_centavos"`
	Desde         string `json:"desde"`
	AvisadoEn     string `json:"avisado_en"`
}

// ventasEnCelulares es el aviso del Cierre Z (RN-28.9). Solo la PC.
func (m *manejador) ventasEnCelulares(w http.ResponseWriter, r *http.Request) {
	a, err := m.svc.VentasEnCelulares(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	con := make([]celularConVentasSalida, 0, len(a.ConVentas))
	for _, c := range a.ConVentas {
		con = append(con, celularConVentasSalida{Nombre: c.Nombre, Cantidad: c.Cantidad, TotalCentavos: int64(c.Total),
			Desde: db.Fecha(c.Desde), AvisadoEn: db.Fecha(c.AvisadoEn)})
	}
	sin := a.SinConectar
	if sin == nil {
		sin = []string{}
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"con_ventas": con, "sin_conectar": sin})
}
