package http

import (
	"net/http"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type corregirDeudaEntrada struct {
	AnteriorCentavos *int64           `json:"anterior_centavos"`
	NuevaCentavos    *int64           `json:"nueva_centavos"`
	Motivo           string           `json:"motivo"`
	ClaveSolicitud   string           `json:"clave_solicitud"`
	PIN              registro.Secreto `json:"pin"`
}

type respuestaCorreccionDeuda struct {
	Cliente               clienteSalida      `json:"cliente"`
	Movimiento            movimientoCCSalida `json:"movimiento"`
	SaldoAnteriorCentavos int64              `json:"saldo_anterior_centavos"`
	SaldoActualCentavos   int64              `json:"saldo_actual_centavos"`
}

// correccionDeudaSalida acompaña, en la cuenta del cliente, al AJUSTE que corrigió la deuda inicial.
type correccionDeudaSalida struct {
	AnteriorCentavos int64 `json:"anterior_centavos"`
	NuevaCentavos    int64 `json:"nueva_centavos"`
}

func salidaCorreccion(c *dominio.CambioDeudaInicial) *correccionDeudaSalida {
	if c == nil {
		return nil
	}
	return &correccionDeudaSalida{AnteriorCentavos: int64(c.AnteriorCentavos), NuevaCentavos: int64(c.NuevaCentavos)}
}

// corregirDeudaInicial es POST /api/clientes/{id}/deuda-inicial (RF-21, RN-21, ADR 0120): 201, o 200 si la clave se repite.
func (m *manejador) corregirDeudaInicial(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var e corregirDeudaEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.AnteriorCentavos == nil || e.NuevaCentavos == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de la corrección no son válidos."))
		return
	}
	res, err := m.svc.CorregirDeudaInicial(r.Context(), id, dominio.PedidoCorreccionDeuda{
		CambioDeudaInicial: dominio.CambioDeudaInicial{
			AnteriorCentavos: dinero.Centavos(*e.AnteriorCentavos), NuevaCentavos: dinero.Centavos(*e.NuevaCentavos)},
		Motivo: e.Motivo, ClaveSolicitud: e.ClaveSolicitud, PIN: e.PIN,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusCreated
	if res.Repetida {
		estado = http.StatusOK
	}
	servidor.ResponderJSON(w, estado, respuestaCorreccionDeuda{Cliente: salidaCliente(res.Cliente),
		Movimiento: salidaMovimientoCC(res.Movimiento), SaldoAnteriorCentavos: int64(res.SaldoAnteriorCentavos),
		SaldoActualCentavos: int64(res.SaldoActualCentavos)})
}
