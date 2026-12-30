package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// BusquedaParecidas dice qué cobros por transferencia ya anotados pueden ser la misma plata que uno nuevo (RN-03, RN-12).
type BusquedaParecidas struct {
	CuentaCobroID int64
	Monto         dinero.Centavos
	Desde         time.Time
	// SinIDExterno deja solo los anotados a mano sin unir: al confirmar una transferencia, los que tienen otro ID son otra plata.
	SinIDExterno bool
}

// TransferenciaParecida es un cobro por transferencia ya anotado, por el mismo monto y en la misma cuenta. Sin ningún
// dato de quien pagó.
type TransferenciaParecida struct {
	// Clave la identifica en el pedido que dice «es otra»: pago-<id> o intento-<id>.
	Clave        string
	NumeroTicket *int64 // nil: un cobro de cuenta
	CreadoEn     time.Time
	AMano        bool
}
