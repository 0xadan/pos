package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	backupssqlite "pos/backend/internal/backups/adaptadores/sqlite"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/usuarios"
)

// argRestablecer es `pos-server dueno-pin restablecer`.
const argRestablecer = "restablecer"

// Textos de dueno-pin restablecer (propuesta 0126).
const (
	txtPedirFrasePIN    = "Contraseña de las copias (no se muestra):"
	txtOtraFrase        = "Esa no es la contraseña de las copias."
	txtSinFrasePIN      = "No hay una contraseña de las copias cargada: el PIN no se puede restablecer."
	txtFraseIlegiblePIN = "La contraseña de las copias guardada no se puede leer: el PIN no se puede restablecer."
	txtTodaviaSinPIN    = "Todavía no hay un PIN: usá dueno-pin para crearlo."
	txtPINRestablecido  = "Listo: el PIN nuevo ya funciona. Anotalo fuera de la PC."
	txtPINNoCambio      = "Demasiados intentos: el PIN no cambió."
	txtPINCancelado     = "Se canceló: el PIN no cambió."
	txtPINSinTerminal   = "Corré restablecer-pin.sh desde una terminal: la contraseña de las copias y el PIN no se pueden pasar por un pipe."
)

// errSinFrase: sin una frase cargada no hay contra qué comprobar quién pide el PIN nuevo.
var errSinFrase = errors.New("no hay una frase cargada")

// runRestablecerPIN es `pos-server dueno-pin restablecer` (RF-26, ADR 0121): si el Dueño olvidó el PIN, pide la
// frase de las copias (3 intentos, cada uno equivocado se audita) y pone uno nuevo. Sin una frase cargada que se
// pueda leer no pide ni cambia nada. Puede correr con el servidor levantado.
func runRestablecerPIN(ctx context.Context, getenv func(string) string, lector LectorPIN, stdout, stderr io.Writer) error {
	// En una PC sin datos, inicializar crearía una base vacía antes de recuperar la copia.
	if cfg, err := config.Cargar(getenv); err == nil {
		if _, err := os.Lstat(filepath.Join(cfg.DirDatos, archivoBase)); errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintln(stderr, txtTodaviaSinPIN)
			return usuarios.ErrPINSinConfigurar
		}
	}
	ini, logger, cerrar, err := abrirParaPIN(ctx, getenv, stderr)
	if err != nil {
		return err
	}
	defer cerrar()

	if !ini.dueno.TienePIN {
		fmt.Fprintln(stderr, txtTodaviaSinPIN)
		return usuarios.ErrPINSinConfigurar
	}
	cf, err := fraseCargada(ctx, ini)
	switch {
	case errors.Is(err, errSinFrase):
		fmt.Fprintln(stderr, txtSinFrasePIN)
		return err
	case errors.Is(err, dominio.ErrFraseIlegible):
		fmt.Fprintln(stderr, txtFraseIlegiblePIN)
		return err
	case err != nil:
		return errRestablecer(logger, stderr, err)
	}
	caja, err := idCajaPC(ctx, ini.base)
	if err != nil {
		return errRestablecer(logger, stderr, err)
	}

	if err := comprobarFrase(ctx, ini, cf, lector, caja, logger, stderr); err != nil {
		return err
	}
	for range intentosDuenoPIN {
		pin, err := pedirPINDosVeces(ctx, lector, stderr)
		if err != nil {
			return errLecturaRestablecer(stderr, err)
		}
		if pin == "" { // formato inválido o no coinciden: otro intento
			continue
		}
		err = ini.usuarios.RestablecerPINDueno(ctx, pin, caja)
		switch {
		case err == nil:
			fmt.Fprintln(stdout, txtPINRestablecido)
			return nil
		case errors.Is(err, usuarios.ErrPINRepetido): // el de un cajero: otro intento
			fmt.Fprintln(stderr, err.Error())
		case errors.Is(err, usuarios.ErrPINCambiado):
			fmt.Fprintln(stderr, err.Error())
			return err
		default:
			return errRestablecer(logger, stderr, err)
		}
	}
	fmt.Fprintln(stderr, txtPINNoCambio)
	return errDemasiadosIntentos
}

// fraseCargada devuelve la clave guardada de la frase; errSinFrase o dominio.ErrFraseIlegible si no sirve.
func fraseCargada(ctx context.Context, ini *arranque) (*cifrado.ClaveFrase, error) {
	cif, err := cifrado.NuevoCifrador(ini.clave)
	if err != nil {
		return nil, err
	}
	cf, _, hay, err := backupssqlite.NuevoFrase(cif).Leer(ctx, ini.base.Lector())
	if err == nil && !hay {
		return nil, errSinFrase
	}
	return cf, err
}

// comprobarFrase pide la frase hasta 3 veces. Si una equivocada no se puede auditar, corta. Cancelar (Ctrl+C)
// mientras se comprueba no saltea la auditoría.
func comprobarFrase(ctx context.Context, ini *arranque, cf *cifrado.ClaveFrase, lector LectorPIN, caja int64, logger *slog.Logger, stderr io.Writer) error {
	for range intentosFrase {
		frase, err := lector.LeerPIN(ctx, txtPedirFrasePIN)
		if err != nil {
			return errLecturaRestablecer(stderr, err)
		}
		ok, err := cf.Coincide(frase)
		if err != nil {
			return errRestablecer(logger, stderr, err)
		}
		if ok {
			return nil
		}
		if err := ini.usuarios.RegistrarFraseRechazada(context.WithoutCancel(ctx), caja); err != nil {
			return errRestablecer(logger, stderr, err)
		}
		if err := ctx.Err(); err != nil { // el mismo aviso que con la frase buena
			return errLecturaRestablecer(stderr, err)
		}
		fmt.Fprintln(stderr, txtOtraFrase)
	}
	fmt.Fprintln(stderr, txtPINNoCambio)
	return errDemasiadosIntentos
}

// errRestablecer registra una falla inesperada y avisa que el PIN no se guardó.
func errRestablecer(logger *slog.Logger, stderr io.Writer, err error) error {
	logger.Error("dueno-pin restablecer: no se pudo", "error", err)
	fmt.Fprintln(stderr, txtNoSeGuardo)
	return err
}

// errLecturaRestablecer avisa por qué no se leyó la frase o el PIN.
func errLecturaRestablecer(stderr io.Writer, err error) error {
	if errors.Is(err, errSinTerminal) {
		fmt.Fprintln(stderr, txtPINSinTerminal)
	} else {
		fmt.Fprintln(stderr, txtPINCancelado)
	}
	return fmt.Errorf("dueno-pin restablecer: %w", err)
}
