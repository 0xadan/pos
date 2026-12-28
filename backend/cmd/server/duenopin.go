package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// Textos de dueno-pin (plan T-PC1-04, "Subcomando pos-server dueno-pin").
const (
	txtPedirPIN      = "PIN del Dueño (4 a 8 números):"
	txtRepetirPIN    = "Repetilo:"
	txtPINGuardado   = "Listo: el PIN quedó guardado."
	txtPINYaGuardado = "El PIN ya está configurado. Para cambiarlo, usá Configuración. Si lo olvidaste, usá restablecer-pin.sh."
	txtNoCoinciden   = "Los dos PIN no coinciden."
	txtSinTerminal   = "Corré dueno-pin desde una terminal: el PIN no se puede pasar por un pipe."
	txtCancelado     = "Se canceló: el PIN no quedó guardado."
	txtDemasiados    = "Demasiados intentos: el PIN no quedó guardado."
	txtNoSeGuardo    = "No se pudo guardar el PIN."
	intentosDuenoPIN = 3
)

// errDemasiadosIntentos: tres intentos fallidos (formato o diferencia).
var errDemasiadosIntentos = errors.New("demasiados intentos al cargar el PIN")

// runDuenoPIN es `pos-server dueno-pin`: prepara la base, la clave y el
// Dueño como el servidor (inicializar) y, si el Dueño no tiene PIN, lo pide
// dos veces sin eco (hasta 3 intentos) y lo guarda con su auditoría. Puede
// correr con el servidor levantado (busy_timeout).
func runDuenoPIN(ctx context.Context, getenv func(string) string, lector LectorPIN, stdout, stderr io.Writer) error {
	ini, logger, cerrar, err := abrirParaPIN(ctx, getenv, stderr)
	if err != nil {
		return err
	}
	defer cerrar()

	if ini.dueno.TienePIN {
		fmt.Fprintln(stderr, txtPINYaGuardado)
		return usuarios.ErrPINYaConfigurado
	}
	caja, err := idCajaPC(ctx, ini.base)
	if err != nil {
		logger.Error("dueno-pin: no se encontró el dispositivo", "error", err)
		fmt.Fprintln(stderr, txtNoSeGuardo)
		return err
	}

	for range intentosDuenoPIN {
		pin, err := pedirPINDosVeces(ctx, lector, stderr)
		if err != nil {
			return errLectura(stderr, err)
		}
		if pin == "" { // formato inválido o no coinciden: otro intento
			continue
		}
		err = ini.usuarios.FijarPINDueno(ctx, pin, caja)
		switch {
		case err == nil:
			fmt.Fprintln(stdout, txtPINGuardado)
			return nil
		case errors.Is(err, usuarios.ErrPINYaConfigurado):
			fmt.Fprintln(stderr, txtPINYaGuardado)
			return err
		default:
			logger.Error("dueno-pin: no se pudo guardar el PIN", "error", err)
			fmt.Fprintln(stderr, txtNoSeGuardo)
			return err
		}
	}
	fmt.Fprintln(stderr, txtDemasiados)
	return errDemasiadosIntentos
}

// abrirParaPIN deja lista la base como el servidor (inicializar) para los comandos del PIN del Dueño. Un error ya
// está avisado en stderr; si no hay, el llamador tiene que llamar a cerrar.
func abrirParaPIN(ctx context.Context, getenv func(string) string, stderr io.Writer) (ini *arranque, logger *slog.Logger, cerrar func(), err error) {
	cfg, err := config.Cargar(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "configuración inválida: %v\n", err)
		return nil, nil, nil, err
	}
	logger, err = registro.Nuevo(stderr, cfg.LogFormato, cfg.LogNivel)
	if err != nil {
		fmt.Fprintf(stderr, "no se pudo armar el registro: %v\n", err)
		return nil, nil, nil, err
	}
	ini, err = inicializar(ctx, cfg, logger)
	if err != nil {
		registrarNoArranca(logger, err)
		if e, ok := errors.AsType[*errInicio](err); ok {
			fmt.Fprintln(stderr, e.mensaje)
		}
		return nil, nil, nil, err
	}
	return ini, logger, func() {
		if err := ini.base.Cerrar(); err != nil {
			logger.Error("no se pudo cerrar la base de datos", "error", err)
		}
	}, nil
}

// pedirPINDosVeces pide el PIN y, si tiene formato válido, que lo repita. Si
// el formato es inválido o no coinciden, avisa y devuelve "" sin error.
func pedirPINDosVeces(ctx context.Context, lector LectorPIN, stderr io.Writer) (registro.Secreto, error) {
	pin, err := lector.LeerPIN(ctx, txtPedirPIN)
	if err != nil {
		return "", err
	}
	if err := usuarios.ValidarFormatoPIN(pin); err != nil {
		fmt.Fprintln(stderr, err.Error())
		return "", nil
	}
	otra, err := lector.LeerPIN(ctx, txtRepetirPIN)
	if err != nil {
		return "", err
	}
	if subtle.ConstantTimeCompare([]byte(pin), []byte(otra)) != 1 {
		fmt.Fprintln(stderr, txtNoCoinciden)
		return "", nil
	}
	return pin, nil
}

// errLectura avisa por qué no se leyó el PIN y devuelve el error envuelto.
func errLectura(stderr io.Writer, err error) error {
	if errors.Is(err, errSinTerminal) {
		fmt.Fprintln(stderr, txtSinTerminal)
	} else {
		fmt.Fprintln(stderr, txtCancelado)
	}
	return fmt.Errorf("dueno-pin: %w", err)
}

// idCajaPC devuelve el id del dispositivo «Caja PC» (sembrado por la
// migración 0001).
func idCajaPC(ctx context.Context, base *db.Base) (int64, error) {
	d, err := cajaPC(ctx, base)
	return d.ID, err
}

// cajaPC devuelve el dispositivo «Caja PC»: los comandos de terminal corren
// en la PC y lo ponen en el contexto (sesion.ConDispositivo). Mismo criterio
// que el emparejar (sesion.CajaPC: tipo CAJA, activa, sin baja).
func cajaPC(ctx context.Context, base *db.Base) (sesion.Dispositivo, error) {
	return sesion.CajaPC(ctx, base.Lector())
}
