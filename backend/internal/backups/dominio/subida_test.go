package dominio

import (
	"errors"
	"fmt"
	"regexp"
	"testing"
	"time"
)

// Prueba de la tanda A de T-PC4-03.
// RF-25 RN-07 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive"

// RF-25 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (riesgo sec. 15)
func TestClasificar_ErroresDrive(t *testing.T) {
	casos := []struct {
		nombre string
		err    error
		accion Accion
		codigo string
	}{
		{"sin red", ErrSinRed, AccionReintentarMasTarde, "sin_red"},
		{"429 o 403 rate limit", ErrLimite{RetryAfter: 90 * time.Second}, AccionReintentarMasTarde, "limite"},
		{"5xx", ErrServidor, AccionReintentarMasTarde, "servidor"},
		{"401", ErrNoAutorizado, AccionRefrescarToken, ""},
		{"invalid_grant", ErrReautorizar, AccionReautorizar, ""},
		{"storageQuotaExceeded", ErrDriveLleno, AccionFallar, "drive_lleno"},
		{"409", ErrYaExiste, AccionConfirmar, ""},
		{"404 de sesión", ErrNoExiste, AccionReiniciarSesion, ""},
		{"otro 4xx", ErrRechazado, AccionFallar, "rechazado"},
		{"envuelto con contexto", fmt.Errorf("subir turno 7: %w", ErrSinRed), AccionReintentarMasTarde, "sin_red"},
		{"límite envuelto", fmt.Errorf("trozo 2: %w", ErrLimite{RetryAfter: time.Minute}), AccionReintentarMasTarde, "limite"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := Clasificar(c.err)
			if got.Accion != c.accion || got.Codigo != c.codigo {
				t.Fatalf("Clasificar(%v) = %+v, quería {%s %q}", c.err, got, c.accion, c.codigo)
			}
		})
	}
	var lim ErrLimite
	if !errors.As(fmt.Errorf("x: %w", ErrLimite{RetryAfter: 5 * time.Second}), &lim) || lim.RetryAfter != 5*time.Second {
		t.Fatal("ErrLimite tiene que poder extraerse con errors.As y conservar RetryAfter")
	}
}

// RF-25 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (backoff y Retry-After)
func TestEsperaSubida(t *testing.T) {
	const s = time.Second
	const m = time.Minute
	casos := []struct {
		nombre     string
		intento    int
		retryAfter time.Duration
		azar       float64
		quiero     time.Duration
	}{
		{"1.º intento, azar medio", 1, 0, 0.5, 30 * s},
		{"2.º intento", 2, 0, 0.5, 60 * s},
		{"3.º intento", 3, 0, 0.5, 120 * s},
		{"6.º intento", 6, 0, 0.5, 960 * s},
		{"tope 30 min (7.º)", 7, 0, 0.5, 30 * m},
		{"tope 30 min (intento 40, sin desbordar)", 40, 0, 0.5, 30 * m},
		{"jitter mínimo -20 %", 1, 0, 0, 24 * s},
		{"jitter máximo +20 %", 1, 0, 1, 36 * s},
		{"jitter mínimo en el 3.º", 3, 0, 0, 96 * s},
		{"Retry-After mayor que el backoff", 1, 5 * m, 0.5, 5 * m},
		{"Retry-After menor que el backoff: manda el backoff", 3, 10 * s, 0.5, 120 * s},
		{"Retry-After con tope de 1 h", 1, 3 * time.Hour, 0.5, time.Hour},
		{"intento 0 se trata como el primero", 0, 0, 0.5, 30 * s},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := EsperaSubida(c.intento, c.retryAfter, c.azar); got != c.quiero {
				t.Fatalf("EsperaSubida(%d, %v, %v) = %v, quería %v", c.intento, c.retryAfter, c.azar, got, c.quiero)
			}
		})
	}
}

// RF-25 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (integridad de la cola)
func TestTransicionesSubida(t *testing.T) {
	estados := []EstadoSubida{SubidaPendiente, SubidaSubiendo, SubidaSubida, SubidaError}
	eventos := []EventoSubida{EventoIniciar, EventoTerminar, EventoReintentable, EventoFallar, EventoRecuperar, EventoReintentar}
	permitidas := map[string]EstadoSubida{
		string(SubidaPendiente) + "/" + string(EventoIniciar):     SubidaSubiendo,
		string(SubidaSubiendo) + "/" + string(EventoTerminar):     SubidaSubida,
		string(SubidaSubiendo) + "/" + string(EventoReintentable): SubidaPendiente,
		string(SubidaSubiendo) + "/" + string(EventoFallar):       SubidaError,
		string(SubidaSubiendo) + "/" + string(EventoRecuperar):    SubidaPendiente,
		string(SubidaError) + "/" + string(EventoReintentar):      SubidaPendiente,
	}
	for _, desde := range estados {
		for _, ev := range eventos {
			t.Run(string(desde)+"_"+string(ev), func(t *testing.T) {
				quiero, ok := permitidas[string(desde)+"/"+string(ev)]
				got, gotOK := Transicion(desde, ev)
				if gotOK != ok || (ok && got != quiero) {
					t.Fatalf("Transicion(%s, %s) = (%q, %v), quería (%q, %v)", desde, ev, got, gotOK, quiero, ok)
				}
			})
		}
	}
	// SUBIDO es final: ningún evento lo mueve.
	for _, ev := range eventos {
		if _, ok := Transicion(SubidaSubida, ev); ok {
			t.Errorf("SUBIDO es final y aceptó %s", ev)
		}
	}
	// ERROR solo sale por Reintentar.
	for _, ev := range eventos {
		if _, ok := Transicion(SubidaError, ev); ok != (ev == EventoReintentar) {
			t.Errorf("ERROR + %s: permitido=%v", ev, ok)
		}
	}
}

// RF-25 RN-07 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (hueco 6 y 13)
func TestNombreRemoto(t *testing.T) {
	utc := func(y int, mes time.Month, d, h, mi int) time.Time {
		return time.Date(y, mes, d, h, mi, 0, 0, time.UTC)
	}
	casos := []struct {
		nombre string
		turno  int64
		cuando time.Time
		quiero string
	}{
		{"mediodía", 7, utc(2026, 12, 12, 15, 0), "pos-backup-20261212-turno7.posbkp"},
		{"23:30 AR del 12 (02:30 UTC del 13) sigue siendo el 12", 7, utc(2026, 12, 13, 2, 30), "pos-backup-20261212-turno7.posbkp"},
		{"00:00 AR del 13 (03:00 UTC)", 7, utc(2026, 12, 13, 3, 0), "pos-backup-20261213-turno7.posbkp"},
		{"turno de varios dígitos", 1234, utc(2026, 1, 5, 12, 0), "pos-backup-20260105-turno1234.posbkp"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := NombreRemoto(c.turno, c.cuando); got != c.quiero {
				t.Fatalf("NombreRemoto = %q, quería %q", got, c.quiero)
			}
		})
	}
	// Sin CUIT ni nombres: solo prefijo, fecha, turno y extensión.
	n := NombreRemoto(7, utc(2026, 12, 12, 15, 0))
	if !regexp.MustCompile(`^pos-backup-[0-9]{8}-turno[0-9]+\.posbkp$`).MatchString(n) {
		t.Fatalf("el nombre trae caracteres de más: %q", n)
	}
}

// RF-25 RN-07 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (privacidad)
func TestErroresCortos_ListaCerrada(t *testing.T) {
	quiero := []string{"sin_red", "limite", "servidor", "drive_lleno", "archivo_faltante", "archivo_alterado", "rechazado"}
	got := ErroresCortos()
	if len(got) != len(quiero) {
		t.Fatalf("ErroresCortos = %v, quería %v", got, quiero)
	}
	for i := range quiero {
		if got[i] != quiero[i] {
			t.Fatalf("ErroresCortos[%d] = %q, quería %q", i, got[i], quiero[i])
		}
		if !ErrorCortoValido(quiero[i]) {
			t.Errorf("ErrorCortoValido(%q) = false", quiero[i])
		}
	}
	for _, malo := range []string{"", "Get https://www.googleapis.com/x: dial tcp", "token ya29.abc", "SIN_RED"} {
		if ErrorCortoValido(malo) {
			t.Errorf("ErrorCortoValido(%q) = true, no está en la lista", malo)
		}
	}
	// Todo código que produce Clasificar está en la lista (o es vacío).
	errs := []error{ErrSinRed, ErrLimite{}, ErrServidor, ErrNoAutorizado, ErrReautorizar, ErrDriveLleno, ErrYaExiste, ErrNoExiste, ErrRechazado}
	for _, e := range errs {
		if c := Clasificar(e).Codigo; c != "" && !ErrorCortoValido(c) {
			t.Errorf("Clasificar(%v).Codigo = %q fuera de la lista", e, c)
		}
	}
}
