package dominio

import (
	"context"
	"time"
	_ "time/tzdata" // la zona de Argentina va dentro del binario

	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// SolicitudCAE es el pedido de CAE para una factura.
type SolicitudCAE struct {
	PtoVta                 int
	CbteTipo               int
	Concepto               int
	DocTipo                int
	DocNro                 int64
	Nro                    int64
	Fecha                  time.Time
	ImpTotalCentavos       dinero.Centavos
	CondicionIVAReceptorId int
}

// Validar chequea el pedido antes de cualquier E/S.
func (s SolicitudCAE) Validar() error {
	if s.CbteTipo != cbteFacturaC {
		return ErrTipoNoSoportado
	}
	if s.Concepto != 1 || s.Nro <= 0 {
		return ErrSolicitudInvalida
	}
	switch s.DocTipo {
	case 99, 96, 80, 86:
	default:
		return ErrSolicitudInvalida
	}
	if s.CondicionIVAReceptorId == 0 {
		return ErrFaltaCondicionIVA
	}
	if s.CondicionIVAReceptorId < 0 || s.CondicionIVAReceptorId > 99 {
		return ErrSolicitudInvalida
	}
	if s.DocTipo == 99 && s.DocNro != 0 {
		return ErrSolicitudInvalida
	}
	if s.ImpTotalCentavos <= 0 {
		return ErrSolicitudInvalida
	}
	return nil
}

const (
	cbteFacturaC             = 11
	condicionConsumidorFinal = 5
)

// NuevaFacturaC arma una Factura C (tipo 11); condicion 0 = Consumidor Final (5).
func NuevaFacturaC(ptoVta int, nro int64, fecha time.Time, docTipo int, docNro int64, importe dinero.Centavos, condicion int) SolicitudCAE {
	if condicion == 0 {
		condicion = condicionConsumidorFinal
	}
	return SolicitudCAE{PtoVta: ptoVta, CbteTipo: cbteFacturaC, Concepto: 1, DocTipo: docTipo, DocNro: docNro,
		Nro: nro, Fecha: fecha, ImpTotalCentavos: importe, CondicionIVAReceptorId: condicion}
}

// FechaCbte devuelve la fecha yyyymmdd en Buenos Aires.
func FechaCbte(t time.Time) string {
	// Zona America/Argentina/Buenos_Aires; si no carga, UTC-3 fijo (sin horario de verano).
	loc, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		loc = time.FixedZone("ART", -3*60*60)
	}
	return t.In(loc).Format("20060102")
}

// AuthWSFE son las credenciales de una llamada a WSFE (el TA del CUIT emisor).
type AuthWSFE struct {
	Token, Sign registro.Secreto
	CUIT        string
}

// RespuestaCAE es un CAE aprobado. Fechas en yyyymmdd; los XML ya vienen sin Token ni Sign.
type RespuestaCAE struct {
	CAE           string
	VenceCAE      string
	Observaciones []Observacion
	RequestXML    string
	ResponseXML   string
}

// ComprobanteARCA es lo que ARCA tiene guardado de un comprobante (FECompConsultar).
type ComprobanteARCA struct {
	PtoVta           int
	CbteTipo         int
	Nro              int64
	Resultado        string
	CAE              string
	VenceCAE         string
	ImpTotalCentavos dinero.Centavos
	DocTipo          int
	DocNro           int64
	CbteFch          string
	Observaciones    []Observacion
}

// CondicionIVA es una condición frente al IVA del receptor.
type CondicionIVA struct {
	ID    int
	Desc  string
	Clase string
}

// WSFE es el puerto de la factura electrónica de ARCA.
type WSFE interface {
	UltimoAutorizado(ctx context.Context, auth AuthWSFE, ptoVta, cbteTipo int) (int64, error)
	SolicitarCAE(ctx context.Context, auth AuthWSFE, s SolicitudCAE) (RespuestaCAE, error)
	ConsultarComprobante(ctx context.Context, auth AuthWSFE, ptoVta, cbteTipo int, nro int64) (ComprobanteARCA, bool, error)
	CondicionesIVAReceptor(ctx context.Context, auth AuthWSFE, clase string) ([]CondicionIVA, error)
}
