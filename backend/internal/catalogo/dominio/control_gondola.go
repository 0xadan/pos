package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// ParaControlar es un producto que lleva cartel en la góndola, con la última vez que alguien lo miró (RF-96).
type ParaControlar struct {
	ProductoID int64
	Nombre     string
	Pesable    bool
	Precio     dinero.Centavos // por kilo en un pesable
	// ControladoEn es cero si nunca se miró.
	ControladoEn time.Time
}

// ErrControlSinPrecio: un control sin el precio que se comparó.
var ErrControlSinPrecio = &Error{CodigoDatosInvalidos, "Falta el precio que se comparó con el cartel."}
