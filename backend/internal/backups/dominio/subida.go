package dominio

import (
	"errors"
	"fmt"
	"pos/backend/internal/shared/reloj"
	"time"
)

// Reglas puras de la cola de subida a Drive (RF-25, RN-07): sin infraestructura.

type EstadoSubida string

const (
	SubidaPendiente EstadoSubida = "PENDIENTE"
	SubidaSubiendo  EstadoSubida = "SUBIENDO"
	SubidaSubida    EstadoSubida = "SUBIDO"
	SubidaError     EstadoSubida = "ERROR"
)

type EventoSubida string

const (
	EventoIniciar      EventoSubida = "INICIAR"      // PENDIENTE -> SUBIENDO
	EventoTerminar     EventoSubida = "TERMINAR"     // SUBIENDO -> SUBIDO
	EventoReintentable EventoSubida = "REINTENTABLE" // SUBIENDO -> PENDIENTE (con espera)
	EventoFallar       EventoSubida = "FALLAR"       // SUBIENDO -> ERROR
	EventoRecuperar    EventoSubida = "RECUPERAR"    // SUBIENDO -> PENDIENTE al arrancar
	EventoReintentar   EventoSubida = "REINTENTAR"   // ERROR -> PENDIENTE (botón)
)

type Accion string

const (
	AccionReintentarMasTarde Accion = "REINTENTAR_MAS_TARDE"
	AccionRefrescarToken     Accion = "REFRESCAR_TOKEN"
	AccionReautorizar        Accion = "REAUTORIZAR"
	AccionConfirmar          Accion = "CONFIRMAR"
	AccionReiniciarSesion    Accion = "REINICIAR_SESION"
	AccionFallar             Accion = "FALLAR"
)

// Resultado de clasificar un error de Drive: qué hacer y el código corto de ultimo_error ("" si no aplica).
type Resultado struct {
	Accion Accion
	Codigo string
}

// Clasificar decide qué hacer ante un error de Drive. Acepta errores envueltos.
// Un error no tipado se trata como rechazo (no se reintenta a ciegas).
func Clasificar(err error) Resultado {
	var lim ErrLimite
	switch {
	case errors.Is(err, ErrSinRed):
		return Resultado{AccionReintentarMasTarde, "sin_red"}
	case errors.As(err, &lim):
		return Resultado{AccionReintentarMasTarde, "limite"}
	case errors.Is(err, ErrServidor):
		return Resultado{AccionReintentarMasTarde, "servidor"}
	case errors.Is(err, ErrNoAutorizado):
		return Resultado{AccionRefrescarToken, ""}
	case errors.Is(err, ErrReautorizar):
		return Resultado{AccionReautorizar, ""}
	case errors.Is(err, ErrDriveLleno):
		return Resultado{AccionFallar, "drive_lleno"}
	case errors.Is(err, ErrYaExiste):
		return Resultado{AccionConfirmar, ""}
	case errors.Is(err, ErrNoExiste):
		return Resultado{AccionReiniciarSesion, ""}
	default:
		return Resultado{AccionFallar, "rechazado"}
	}
}

var erroresCortos = []string{"sin_red", "limite", "servidor", "drive_lleno", "archivo_faltante", "archivo_alterado", "rechazado"}

// ErroresCortos devuelve la lista cerrada de valores de ultimo_error.
func ErroresCortos() []string { return append([]string(nil), erroresCortos...) }

func ErrorCortoValido(codigo string) bool {
	for _, c := range erroresCortos {
		if c == codigo {
			return true
		}
	}
	return false
}

const (
	esperaBase     = 30 * time.Second
	esperaTope     = 30 * time.Minute
	retryAfterTope = time.Hour
)

// EsperaSubidaMaxima es lo más lejos que puede quedar un reintento. Uno más lejano se programó con la hora de la PC
// adelantada (RNF-15): le toca ya.
const EsperaSubidaMaxima = retryAfterTope

// EsperaSubida: 30 s × 2^(intento-1), tope 30 min, jitter ±20 % con azar en [0,1], Retry-After (tope 1 h).
func EsperaSubida(intento int, retryAfter time.Duration, azar float64) time.Duration { // guardarrailes:permitir fracción de azar para el jitter del backoff, no es un importe
	if intento < 1 {
		intento = 1
	}
	espera := esperaTope
	if intento <= 7 { // 30 s × 2^6 = 32 min: desde el 7.º ya topa
		if e := esperaBase << (intento - 1); e < esperaTope {
			espera = e
		}
	}
	if azar < 0 {
		azar = 0
	} else if azar > 1 {
		azar = 1
	}
	permil := 800 + int64(azar*400+0.5)
	espera = espera * time.Duration(permil) / 1000
	if retryAfter > retryAfterTope {
		retryAfter = retryAfterTope
	}
	if retryAfter > espera {
		return retryAfter
	}
	return espera
}

var transiciones = map[EstadoSubida]map[EventoSubida]EstadoSubida{
	SubidaPendiente: {EventoIniciar: SubidaSubiendo},
	SubidaSubiendo: {
		EventoTerminar:     SubidaSubida,
		EventoReintentable: SubidaPendiente,
		EventoFallar:       SubidaError,
		EventoRecuperar:    SubidaPendiente,
	},
	SubidaError: {EventoReintentar: SubidaPendiente},
}

// Transicion devuelve el estado siguiente, o false si el evento no se permite desde ese estado.
func Transicion(desde EstadoSubida, ev EventoSubida) (EstadoSubida, bool) {
	sig, ok := transiciones[desde][ev]
	return sig, ok
}

// Argentina no tiene horario de verano: UTC-3 fijo evita depender de tzdata.
var zonaBuenosAires = reloj.ZonaAR()

// NombreRemoto: pos-backup-AAAAMMDD-turno<N>.posbkp con la fecha local de Buenos Aires.
func NombreRemoto(turnoID int64, cuando time.Time) string {
	return fmt.Sprintf("pos-backup-%s-turno%d.posbkp", cuando.In(zonaBuenosAires).Format("20060102"), turnoID)
}

// NombreRemotoManual es el nombre de una copia a mano: no tiene turno, la distingue su id.
func NombreRemotoManual(backupID int64, cuando time.Time) string {
	return fmt.Sprintf("pos-backup-%s-manual%d.posbkp", cuando.In(zonaBuenosAires).Format("20060102"), backupID)
}
