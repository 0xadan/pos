package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// Errores de precio y alta desde el celular (T-AND1-02, RF-23). Ninguno nombra el costo: los lee el Cajero.
var (
	ErrPedidoRepetido = &Error{"clave_repetida", "Ese pedido ya se usó con otros datos. Probá de nuevo."}
	ErrPrecioMuyBajo  = &Error{"precio_muy_bajo",
		"Ese precio es muy bajo para este producto. No se cambió. Consultalo con el Dueño."}
	ErrSinPrecioFijo = &Error{"sin_precio_fijo", "Este producto no lleva precio fijo."}
)

// CodigoPrecioCambio: el precio que se veía en el celular ya no es el actual.
const CodigoPrecioCambio = "precio_cambio"

// PrecioCambio lleva lo que hay que mostrar cuando otro cambió el precio.
type PrecioCambio struct {
	Actual     dinero.Centavos
	Usuario    string // "" si no se sabe quién fue
	CambiadoEn time.Time
}

// Mensaje es el texto para el celular.
func (e *PrecioCambio) Mensaje() string {
	quien := e.Usuario + " lo cambió"
	if e.Usuario == "" {
		quien = "El precio cambió"
	}
	return quien + " recién a " + dinero.FormatearPantalla(e.Actual) + "."
}

func (e *PrecioCambio) Error() string { return CodigoPrecioCambio + ": " + e.Mensaje() }
