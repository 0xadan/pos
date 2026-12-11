package dominio

import (
	"context"

	"pos/backend/internal/shared/registro"
)

// UsuarioMP es el dueño de un token de Mercado Pago. CUIT puede venir vacío.
type UsuarioMP struct {
	ID   string
	CUIT string
}

// SucursalMP es una sucursal creada en Mercado Pago.
type SucursalMP struct {
	ID     string
	Nombre string
}

// CajaMP es una caja (punto de venta) de Mercado Pago.
type CajaMP struct {
	ExternalID string
	Nombre     string
	SucursalID string
	UsuarioID  string
	Modo       string
}

// TerminalMP es una terminal Point asociada a una cuenta de Mercado Pago.
type TerminalMP struct {
	ID         string
	SucursalID string
	Modo       string
}

// CuentasMP consulta la cuenta de Mercado Pago de un token (RF-07). Devuelve
// ErrMPTokenRechazado o ErrMPSinConexion, nunca el token ni la respuesta.
type CuentasMP interface {
	VerificarToken(ctx context.Context, token registro.Secreto) (UsuarioMP, error)
	ListarSucursales(ctx context.Context, token registro.Secreto, usuarioID string) ([]SucursalMP, error)
	ListarCajas(ctx context.Context, token registro.Secreto) ([]CajaMP, error)
	ListarTerminales(ctx context.Context, token registro.Secreto) ([]TerminalMP, error)
}

// AplicarUsuarioMP deja la cuenta conectada al usuario de Mercado Pago. Con
// cobros no se puede cambiar de usuario (RN-16); si cambia, se limpian la
// sucursal y la caja.
func AplicarUsuarioMP(d DatosCuentaCobro, usuarioID string, conCobros bool) (DatosCuentaCobro, error) {
	if d.MPUserID == nil || *d.MPUserID != usuarioID {
		if d.MPUserID != nil && conCobros {
			return DatosCuentaCobro{}, ErrCuentaMPConCobros
		}
		d.MPStoreID, d.MPExternalPosID = nil, nil
	}
	d.Tipo, d.MPUserID = TipoCuentaMP, &usuarioID
	return d, nil
}

// ValidarCambioCuit rechaza mover a otro CUIT una cuenta con cobros (RN-16).
func ValidarCambioCuit(actual, nuevo string, conCobros bool) error {
	if actual != nuevo && conCobros {
		return ErrCuentaConCobros
	}
	return nil
}
