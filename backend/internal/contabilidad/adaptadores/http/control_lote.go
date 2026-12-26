package http

import (
	"net/http"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Lotes de tarjeta de la terminal a mano (RN-22, ADR 0130). Las dos rutas son solo del Dueño.

type cierreLoteSalida struct {
	ConciliacionID     int64  `json:"conciliacion_id"`
	TurnoID            int64  `json:"turno_id"`
	Cierre             string `json:"cierre"`
	CantidadPagos      int    `json:"cantidad_pagos"`
	EsperadoCentavos   int64  `json:"esperado_centavos"`
	DeclaradoCentavos  *int64 `json:"declarado_centavos"`
	DiferenciaCentavos *int64 `json:"diferencia_centavos"`
}

type controlLoteSalida struct {
	EsperadoCentavos   int64  `json:"esperado_centavos"`
	DeclaradoCentavos  int64  `json:"declarado_centavos"`
	DiferenciaCentavos int64  `json:"diferencia_centavos"`
	Cerrado            bool   `json:"cerrado"`
	Nota               string `json:"nota"`
	Usuario            string `json:"usuario"`
	FechaHora          string `json:"fecha_hora"`
	Vigente            bool   `json:"vigente"` // false: después entró otro cierre del mismo lote o se anuló un cobro
}

type loteControlSalida struct {
	CuentaCobroID      int64  `json:"cuenta_cobro_id"`
	CuentaNombre       string `json:"cuenta_nombre"`
	Lote               string `json:"lote"`
	CantidadPagos      int    `json:"cantidad_pagos"`
	EsperadoCentavos   int64  `json:"esperado_centavos"`
	DeclaradoCentavos  *int64 `json:"declarado_centavos"`
	DiferenciaCentavos *int64 `json:"diferencia_centavos"`
	// Cero o negativo: neto de los turnos que anularon cobros de este lote y no lo conciliaron. Va sumado en esperado_centavos.
	AnuladoOtroTurnoCentavos int64              `json:"anulado_otro_turno_centavos"`
	PorControlar             bool               `json:"por_controlar"`
	Desde                    string             `json:"desde"`
	Cierres                  []cierreLoteSalida `json:"cierres"`
	Control                  *controlLoteSalida `json:"control"`
}

func centavosNulos(c *dinero.Centavos) *int64 {
	if c == nil {
		return nil
	}
	n := int64(*c)
	return &n
}

func salidaLote(l dominio.LoteTarjeta) loteControlSalida {
	out := loteControlSalida{CuentaCobroID: l.CuentaCobroID, CuentaNombre: l.CuentaNombre, Lote: l.Lote, CantidadPagos: l.CantidadPagos,
		EsperadoCentavos: int64(l.EsperadoCentavos), DeclaradoCentavos: centavosNulos(l.DeclaradoCentavos),
		DiferenciaCentavos: centavosNulos(l.DiferenciaCentavos), AnuladoOtroTurnoCentavos: int64(l.AnuladoOtroTurnoCentavos), PorControlar: l.PorControlar, Desde: db.Fecha(l.Desde),
		Cierres: make([]cierreLoteSalida, 0, len(l.Cierres))}
	for _, c := range l.Cierres {
		f := cierreLoteSalida{ConciliacionID: c.ConciliacionID, TurnoID: c.TurnoID, Cierre: db.Fecha(c.Cierre), CantidadPagos: c.CantidadPagos,
			EsperadoCentavos: int64(c.EsperadoCentavos), DeclaradoCentavos: centavosNulos(c.DeclaradoCentavos)}
		if c.DeclaradoCentavos != nil {
			d := dominio.Diferencia(*c.DeclaradoCentavos, c.EsperadoCentavos)
			f.DiferenciaCentavos = centavosNulos(&d)
		}
		out.Cierres = append(out.Cierres, f)
	}
	if k := l.Control; k != nil {
		out.Control = &controlLoteSalida{EsperadoCentavos: int64(k.EsperadoCentavos), DeclaradoCentavos: int64(k.DeclaradoCentavos),
			DiferenciaCentavos: int64(k.DiferenciaCentavos), Cerrado: k.Cerrado, Nota: k.Nota, Usuario: k.UsuarioNombre,
			FechaHora: db.Fecha(k.CreatedAt), Vigente: l.ControlVigente()}
	}
	return out
}

func salidaLotes(l []dominio.LoteTarjeta) []loteControlSalida {
	out := make([]loteControlSalida, 0, len(l))
	for _, x := range l {
		out = append(out, salidaLote(x))
	}
	return out
}

// lotesTarjeta: GET /api/lotes-tarjeta.
func (m *manejador) lotesTarjeta(w http.ResponseWriter, r *http.Request) {
	l, err := m.svc.LotesTarjeta(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, struct {
		HuboLotes    bool                `json:"hubo_lotes"`
		PorControlar []loteControlSalida `json:"por_controlar"`
		Controlados  []loteControlSalida `json:"controlados"`
	}{l.HuboLotes, salidaLotes(l.PorControlar), salidaLotes(l.Controlados)})
}

type controlarLoteEntrada struct {
	Conciliaciones      []int64 `json:"conciliaciones"`
	DeclaradoCentavos   *int64  `json:"declarado_centavos"`
	CerrarConDiferencia bool    `json:"cerrar_con_diferencia"`
	Nota                string  `json:"nota"`
}

// controlarLote: POST /api/lotes-tarjeta/controlar. 201, o 200 si es lo mismo que ya estaba anotado.
func (m *manejador) controlarLote(w http.ResponseWriter, r *http.Request) {
	var e controlarLoteEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.DeclaradoCentavos == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Escribí el total de ventas del lote."))
		return
	}
	res, err := m.svc.ControlarLote(r.Context(), dominio.PedidoControlLote{Conciliaciones: e.Conciliaciones,
		DeclaradoCentavos: dinero.Centavos(*e.DeclaradoCentavos), CerrarConDiferencia: e.CerrarConDiferencia, Nota: e.Nota})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusCreated
	if res.Repetido {
		estado = http.StatusOK
	}
	servidor.ResponderJSON(w, estado, struct {
		Lote loteControlSalida `json:"lote"`
	}{salidaLote(res.Lote)})
}
