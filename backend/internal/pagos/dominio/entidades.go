package dominio

import (
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/cuit"
)

// MaxNombre es el largo máximo en runas para razón social y nombre de cuenta.
const MaxNombre = 100

// Medios digitales admitidos en una cuenta de cobro (RF-06, RF-07).
const (
	MedioTransferencia = "TRANSFERENCIA"
	MedioQR            = "QR"
	MedioTarjeta       = "TARJETA"
)

// TipoCuenta identifica el tipo de integración de una cuenta de cobro.
type TipoCuenta string

const (
	// TipoCuentaManual corresponde a medios operados manualmente en caja (RF-77, PC-1).
	TipoCuentaManual TipoCuenta = "MANUAL"
	// TipoCuentaMP es una cuenta conectada con Mercado Pago (RF-07).
	TipoCuentaMP TipoCuenta = "MP"
)

// DatosCuitMonotributo son los campos editables de un CUIT de monotributo.
type DatosCuitMonotributo struct {
	CUIT        string
	RazonSocial string
}

// CuitMonotributo representa un CUIT habilitado para asociar cuentas de cobro (RF-07).
type CuitMonotributo struct {
	DatosCuitMonotributo
	Activo    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ValidarCuitMonotributo normaliza y valida el CUIT (11 dígitos con dígito
// verificador) y la razón social (1..100 runas).
func ValidarCuitMonotributo(d DatosCuitMonotributo) (DatosCuitMonotributo, error) {
	cuitNorm, err := cuit.Normalizar(strings.TrimSpace(d.CUIT))
	if err != nil {
		return DatosCuitMonotributo{}, DatosInvalidos("Ingresá un CUIT válido de 11 dígitos.")
	}
	rs := strings.TrimSpace(d.RazonSocial)
	n := utf8.RuneCountInString(rs)
	if n == 0 || n > MaxNombre {
		return DatosCuitMonotributo{}, DatosInvalidos("Escribí una razón social de hasta 100 caracteres.")
	}
	return DatosCuitMonotributo{
		CUIT:        cuitNorm,
		RazonSocial: rs,
	}, nil
}

// DatosCuentaCobro son los campos editables de una cuenta de cobro.
type DatosCuentaCobro struct {
	CUIT                string
	Tipo                TipoCuenta
	Nombre              string
	Alias               *string
	CVU                 *string
	TerminalID          *string
	AdmiteTransferencia bool
	AdmiteQR            bool
	AdmiteTarjeta       bool // alguna de las dos: a mano o Point
	// Con AdmiteTarjeta, cuál de las dos NO admite (cero = las dos, como estaban las cuentas).
	SinTarjetaManual bool
	SinPoint         bool
	// TarjetaElegida: el pedido eligió las dos por separado (no se guarda).
	TarjetaElegida  bool
	MPUserID        *string
	MPStoreID       *string
	MPExternalPosID *string
}

// CuentaCobro representa una cuenta asociada a un CUIT para cobrar por medios
// digitales (RF-07).
type CuentaCobro struct {
	ID int64
	DatosCuentaCobro
	Activo       bool
	VerCobros    bool
	SonidoCobros bool
	// Facturación automática de cobros recibidos (RF-81, RN-23): apagada de fábrica.
	FacturarAutomatico bool
	FacturarDesde      *time.Time
	RubroID            *int64
	// Conexion es cómo quedó la conexión con Mercado Pago según las consultas que se hicieron.
	Conexion  ConexionMP
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Estados de ConexionMP; "" = todavía no se sabe.
const (
	ConexionMPOK        = "ok"
	ConexionMPRechazada = "rechazada"
)

// ConexionMP es lo último que Mercado Pago dijo del token de una cuenta (nunca el token).
type ConexionMP struct {
	Estado              string
	ProbadaEn, UltimaOK *time.Time
	// CUIT de la cuenta de Mercado Pago, de la última prueba de la conexión ("" = sin dato).
	CUIT string
}

// ValidarCuentaCobro normaliza textos y valida CUIT, tipo (MANUAL o
// MP), nombre (1..100 runas) y que admita al menos un medio de cobro digital.
// MP exige mp_user_id y la caja exige sucursal.
func ValidarCuentaCobro(d DatosCuentaCobro) (DatosCuentaCobro, error) {
	cuitNorm, err := cuit.Normalizar(strings.TrimSpace(d.CUIT))
	if err != nil {
		return DatosCuentaCobro{}, DatosInvalidos("Ingresá un CUIT válido de 11 dígitos.")
	}
	tipo := TipoCuenta(strings.TrimSpace(string(d.Tipo)))
	if tipo != TipoCuentaManual && tipo != TipoCuentaMP {
		return DatosCuentaCobro{}, DatosInvalidos("Ese tipo de cuenta todavía no está disponible.")
	}
	nombre := strings.TrimSpace(d.Nombre)
	n := utf8.RuneCountInString(nombre)
	if n == 0 || n > MaxNombre {
		return DatosCuentaCobro{}, DatosInvalidos("Escribí un nombre de cuenta de hasta 100 caracteres.")
	}
	if !d.AdmiteTransferencia && !d.AdmiteQR && (!d.AdmiteTarjeta || (d.SinTarjetaManual && d.SinPoint)) {
		return DatosCuentaCobro{}, DatosInvalidos("Elegí al menos un medio de cobro para la cuenta.")
	}

	alias, err := normalizarCampoOpcional(d.Alias, MaxNombre, "El alias no puede superar los 100 caracteres.")
	if err != nil {
		return DatosCuentaCobro{}, err
	}
	cvu, err := normalizarCampoOpcional(d.CVU, MaxNombre, "El CVU no puede superar los 100 caracteres.")
	if err != nil {
		return DatosCuentaCobro{}, err
	}
	termID, err := normalizarCampoOpcional(d.TerminalID, MaxNombre, "El identificador de terminal no puede superar los 100 caracteres.")
	if err != nil {
		return DatosCuentaCobro{}, err
	}

	var mp [3]*string
	for i, p := range []*string{d.MPUserID, d.MPStoreID, d.MPExternalPosID} {
		if mp[i], err = normalizarCampoOpcional(p, MaxNombre, "Los datos de Mercado Pago son demasiado largos."); err != nil {
			return DatosCuentaCobro{}, err
		}
	}
	if tipo == TipoCuentaMP && mp[0] == nil {
		return DatosCuentaCobro{}, DatosInvalidos("Conectá la cuenta de Mercado Pago.")
	}
	if mp[2] != nil && mp[1] == nil {
		return DatosCuentaCobro{}, DatosInvalidos("Elegí la sucursal de la caja.")
	}

	return DatosCuentaCobro{
		CUIT:                cuitNorm,
		Tipo:                tipo,
		Nombre:              nombre,
		Alias:               alias,
		CVU:                 cvu,
		TerminalID:          termID,
		AdmiteTransferencia: d.AdmiteTransferencia,
		AdmiteQR:            d.AdmiteQR,
		AdmiteTarjeta:       d.AdmiteTarjeta && !(d.SinTarjetaManual && d.SinPoint),
		SinTarjetaManual:    d.AdmiteTarjeta && d.SinTarjetaManual && !d.SinPoint,
		SinPoint:            d.AdmiteTarjeta && d.SinPoint && !d.SinTarjetaManual,
		TarjetaElegida:      d.TarjetaElegida,
		MPUserID:            mp[0],
		MPStoreID:           mp[1],
		MPExternalPosID:     mp[2],
	}, nil
}

func normalizarCampoOpcional(p *string, maxRunas int, msgExceso string) (*string, error) {
	if p == nil {
		return nil, nil
	}
	limpio := strings.TrimSpace(*p)
	if limpio == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(limpio) > maxRunas {
		return nil, DatosInvalidos(msgExceso)
	}
	return &limpio, nil
}

// AdmiteMedio informa si la cuenta está activa y habilitada para cobrar con el
// medio digital indicado (TRANSFERENCIA, QR o TARJETA).
func (c CuentaCobro) AdmiteMedio(medio string) bool {
	if !c.Activo {
		return false
	}
	switch medio {
	case MedioTransferencia:
		return c.AdmiteTransferencia
	case MedioQR:
		return c.AdmiteQR
	case MedioTarjeta:
		return c.AdmiteTarjeta
	default:
		return false
	}
}
