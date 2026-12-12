package dominio

import "time"

// Contingencia fiscal (T-PC3-08, RN-19, RN-10, 7.4). Funciones puras: el reloj entra como parámetro.

const (
	// AlertaPendienteCAE es el tiempo en PendienteCAE desde el cual salta la alerta (RN-19).
	AlertaPendienteCAE = 24 * time.Hour
	// DiasLimiteCbte es el máximo de días corridos entre la fecha del comprobante y su emisión en ARCA.
	DiasLimiteCbte = 5
	// EsperaLiberar es lo mínimo desde el último intento para liberar un número (ADR 0039).
	EsperaLiberar = 10 * time.Minute
)

// MasDe24h dice si pasaron 24 h o más desde que se creó (el reloj atrasado da false).
func MasDe24h(creado, ahora time.Time) bool { return ahora.Sub(creado) >= AlertaPendienteCAE }

func diaBA(t time.Time) time.Time {
	y, m, d := t.In(zonaBuenosAires()).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// CbteVencido dice si ARCA ya no acepta la fecha del comprobante: el día de Buenos Aires de ahora pasa de fecha + 5.
// Sin fecha (comprobante sin número) no está vencido.
func CbteVencido(fechaCbte, ahora time.Time) bool {
	if fechaCbte.IsZero() {
		return false
	}
	return diaBA(ahora).After(diaBA(fechaCbte).AddDate(0, 0, DiasLimiteCbte))
}

// Errores del destrabe: código fijo, sin texto de ARCA.
var (
	ErrNoTrabado       = &Error{"NO_TRABADO", "Ese comprobante no está trabado."}
	ErrConsultaFallida = &Error{"CONSULTA_FALLIDA", "No se pudo consultar a ARCA. Probá de nuevo en un rato."}
	ErrConsultaAmbigua = &Error{"CONSULTA_AMBIGUA", "ARCA no permite saber qué pasó con ese número. Esperá unos minutos y probá de nuevo."}
	ErrConflictoARCA   = &Error{"CONFLICTO_ARCA", "ARCA tiene ese número con otros datos. Hay que confirmar para liberarlo."}
)

// ResultadoDestrabe es lo que hay que hacer con el comprobante trabado.
type ResultadoDestrabe int

const (
	DestrabeLiberado   ResultadoDestrabe = iota + 1 // se libera el número y se descarta
	DestrabeReencolado                              // evento nuevo; se reenvía el mismo número
	DestrabeFacturado                               // ARCA ya lo tiene igual: se adopta su CAE
)

// ConsultaARCA es el resultado de FECompConsultar y FECompUltimoAutorizado en el PV propio.
type ConsultaARCA struct {
	Fallo  bool // la consulta no se pudo hacer
	Existe bool
	ARCA   ComprobanteARCA
	Ultimo int64
}

// EntradaDestrabe son los datos para decidir el destrabe.
type EntradaDestrabe struct {
	Comprobante        Comprobante
	PVActual           int
	Creado             time.Time
	UltimoIntento      time.Time
	Trabado            bool // serie trabada (derivado)
	ConfirmarConflicto bool // el Dueño confirmó con PIN liberar pese al conflicto
	Consulta           *ConsultaARCA
	Ahora              time.Time
}

// DecidirDestrabe aplica la tabla del ADR 0045 (sobre ADR 0039).
func DecidirDestrabe(e EntradaDestrabe) (ResultadoDestrabe, error) {
	c := e.Comprobante
	if c.Estado != PendienteCAE || !(e.Trabado || MasDe24h(e.Creado, e.Ahora) || CbteVencido(c.FechaCbte, e.Ahora)) {
		return 0, ErrNoTrabado
	}
	pvCambiado := c.PuntoVenta != e.PVActual
	if c.Numero == 0 { // filas 1 y 2: nada en ARCA
		if pvCambiado {
			return DestrabeLiberado, nil
		}
		return DestrabeReencolado, nil
	}
	if e.Consulta == nil || e.Consulta.Fallo {
		return 0, ErrConsultaFallida
	}
	q := e.Consulta
	esperó := e.Ahora.Sub(e.UltimoIntento) >= EsperaLiberar
	liberar := func() (ResultadoDestrabe, error) {
		if !esperó {
			return 0, ErrConsultaAmbigua
		}
		return DestrabeLiberado, nil
	}
	if q.Existe && q.ARCA.CAE == "" {
		return 0, ErrConsultaAmbigua
	}
	switch DecidirTrasConsulta(c, q.ARCA, q.Existe, q.Ultimo) {
	case Adoptar:
		return DestrabeFacturado, nil
	case Conflicto:
		if !e.ConfirmarConflicto {
			return 0, ErrConflictoARCA
		}
		return liberar()
	case Reenviar:
		if pvCambiado || CbteVencido(c.FechaCbte, e.Ahora) {
			return liberar()
		}
		return DestrabeReencolado, nil
	}
	return 0, ErrConsultaAmbigua
}
