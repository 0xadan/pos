package http

import (
	"net/http"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type anularCobroEntrada struct {
	Motivo         string           `json:"motivo"`
	ClaveSolicitud string           `json:"clave_solicitud"`
	PIN            registro.Secreto `json:"pin"`
}

// anulacionSalida dice cuándo, quién y por qué se anuló un cobro de cuenta.
type anulacionSalida struct {
	ID             int64  `json:"id"`
	PagoID         int64  `json:"pago_id"`
	MovimientoID   int64  `json:"movimiento_id"` // el AJUSTE que devuelve la deuda
	TurnoID        int64  `json:"turno_id"`      // el turno donde se descontó
	MontoCentavos  int64  `json:"monto_centavos"`
	Motivo         string `json:"motivo"`
	UsuarioNombre  string `json:"usuario_nombre"`
	AutorizoNombre string `json:"autorizo_nombre"`
	FechaHora      string `json:"fecha_hora"`
	CobroFechaHora string `json:"cobro_fecha_hora"`
}

type respuestaAnulacion struct {
	Cliente               clienteSalida      `json:"cliente"`
	Movimiento            movimientoCCSalida `json:"movimiento"`
	Pago                  pagoSalida         `json:"pago"`
	Anulacion             *anulacionSalida   `json:"anulacion"`
	SaldoAnteriorCentavos int64              `json:"saldo_anterior_centavos"`
	SaldoActualCentavos   int64              `json:"saldo_actual_centavos"`
	OtroTurno             bool               `json:"otro_turno"`
}

func salidaAnulacion(a *dominio.AnulacionCobro) *anulacionSalida {
	if a == nil {
		return nil
	}
	return &anulacionSalida{ID: a.ID, PagoID: a.PagoID, MovimientoID: a.MovimientoID, TurnoID: a.TurnoID, MontoCentavos: int64(a.MontoCentavos),
		Motivo: a.Motivo, UsuarioNombre: a.UsuarioNombre, AutorizoNombre: a.AutorizoNombre,
		FechaHora: db.Fecha(a.CreatedAt), CobroFechaHora: db.Fecha(a.FechaCobro)}
}

// anularCobroCC es POST /api/clientes/{id}/pagos/{pago_id}/anular (RF-21, RN-21, ADR 0126): 201, o 200 si la clave se repite.
func (m *manejador) anularCobroCC(w http.ResponseWriter, r *http.Request) {
	cliente, pago, err := parsearPagoCC(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var e anularCobroEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de la anulación no son válidos."))
		return
	}
	res, err := m.svc.AnularCobroCC(r.Context(), cliente, pago, dominio.PedidoAnulacionCobro{Motivo: e.Motivo, ClaveSolicitud: e.ClaveSolicitud, PIN: e.PIN})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusCreated
	if res.Repetida {
		estado = http.StatusOK
	}
	servidor.ResponderJSON(w, estado, respuestaAnulacion{Cliente: salidaCliente(res.Cliente), Movimiento: salidaMovimientoCC(res.Movimiento),
		Pago: salidaPago(res.Pago), Anulacion: salidaAnulacion(&res.Anulacion), SaldoAnteriorCentavos: int64(res.SaldoAnteriorCentavos),
		SaldoActualCentavos: int64(res.SaldoActualCentavos), OtroTurno: res.OtroTurno})
}
