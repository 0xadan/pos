package dominio

import (
	"strconv"

	"pos/backend/internal/shared/dinero"
)

// TextoCuotasDistintas arma el aviso de un cobro con Point pagado en otra cantidad de cuotas que la elegida (RF-53,
// CP-85): qué pasó y qué mirar. detalle queda vacío si no hubo recargo ni cuotas de más.
func TextoCuotasDistintas(numeroTicket int64, elegidas, pagadas int, recargo dinero.Centavos) (mensaje, detalle string) {
	eligio := "se eligió 1 cuota"
	if elegidas != 1 {
		eligio = "se eligieron " + strconv.Itoa(elegidas) + " cuotas"
	}
	mensaje = "Ticket " + miles(numeroTicket) + ": " + eligio + " y se pagó en " + strconv.Itoa(pagadas) + "."
	if recargo > 0 {
		detalle = "Se cobró un recargo de " + dinero.FormatearPantalla(recargo) + "."
	}
	if pagadas > elegidas {
		if detalle != "" {
			detalle += " "
		}
		detalle += "Revisá el costo en Mercado Pago."
	}
	return mensaje, detalle
}

// ErrCuotasNoAceptadas: Mercado Pago rechazó la orden con las cuotas elegidas y no cobró nada (CU-05). No afirma que
// la causa sean las cuotas: el mismo rechazo llega por otros datos de la orden.
func ErrCuotasNoAceptadas(cuotas int) error {
	return &Error{Codigo: "mp_orden_rechazada",
		Mensaje: "Mercado Pago rechazó el cobro en " + strconv.Itoa(cuotas) + " cuotas. Probá con otra cantidad u otro medio."}
}
