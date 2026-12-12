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
	Asociado               *CbteAsoc // la factura que anula una Nota de Crédito (tipo 13); nil en la Factura C
}

// CbteAsoc es el comprobante asociado de una Nota de Crédito (CbtesAsoc de WSFEv1). CbteFch va en yyyymmdd.
type CbteAsoc struct {
	Tipo, PtoVta int
	Nro          int64
	Cuit         string
	CbteFch      string
}

// Validar chequea el pedido antes de cualquier E/S.
func (s SolicitudCAE) Validar() error {
	switch s.CbteTipo {
	case cbteFacturaC:
		if s.Asociado != nil {
			return ErrSolicitudInvalida
		}
	case cbteNotaCreditoC:
		if !s.asociadoValido() {
			return ErrSolicitudInvalida
		}
	default:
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

func (s SolicitudCAE) asociadoValido() bool {
	a := s.Asociado
	if a == nil || a.Tipo != cbteFacturaC || a.PtoVta != s.PtoVta || a.Nro <= 0 || len(a.Cuit) != 11 {
		return false
	}
	for _, r := range a.Cuit {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

const (
	cbteFacturaC             = 11
	cbteNotaCreditoC         = 13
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

// NuevaNotaCreditoC arma una Nota de Crédito C (tipo 13) contra la factura asociada; condicion 0 = Consumidor Final (5).
func NuevaNotaCreditoC(ptoVta int, nro int64, fecha time.Time, docTipo int, docNro int64, importe dinero.Centavos, condicion int, asociado CbteAsoc) SolicitudCAE {
	s := NuevaFacturaC(ptoVta, nro, fecha, docTipo, docNro, importe, condicion)
	s.CbteTipo = cbteNotaCreditoC
	s.Asociado = &asociado
	return s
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
	Asociados        []CbteAsoc // CbtesAsoc; vacío en la Factura C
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
