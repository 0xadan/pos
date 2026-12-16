package dominio

// Tipos del registro de llamadas al WSFE con cortes de red (RN-10, CP-24). Los llena el decorador
// `adaptadores/cortes` y los lee la verificación de homologación del servicio.

import "pos/backend/internal/shared/dinero"

// Corte es la falla que el decorador aplica a una llamada.
type Corte int

const (
	SinCorte          Corte = iota
	PerderRespuesta         // el interno procesa y la respuesta se pierde: resultado incierto
	CortarAntes             // no llega al interno: sin conexión
	Colgar                  // el interno procesa y la llamada no vuelve hasta el plazo del llamador
	RechazarSinEnviar       // rechazo firme sin llegar al interno
	TARechazado             // ARCA no acepta el acceso guardado; no llega al interno
)

// Op es la operación del puerto que se decora.
type Op string

const (
	OpUltimoAutorizado     Op = "UltimoAutorizado"
	OpSolicitarCAE         Op = "SolicitarCAE"
	OpConsultarComprobante Op = "ConsultarComprobante"
)

// Llamada es una operación registrada.
type Llamada struct {
	Op             Op
	CUIT           string
	PV, Tipo       int
	Nro            int64
	Monto          dinero.Centavos
	CondicionIVA   int
	Corte          Corte
	LlegoAlInterno bool
	CAE            string // lo que devolvió el interno, aunque el corte lo haya descartado
	Existe         bool   // solo OpConsultarComprobante
	Err            error  // lo que recibió el llamador
	Codigos        []int  // códigos de observación que devolvió el interno (aprobado u observado/rechazado)
}
