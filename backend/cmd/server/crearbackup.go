package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"pos/backend/internal/backups"
	backupssqlite "pos/backend/internal/backups/adaptadores/sqlite"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
)

const (
	txtPedirFraseCrear   = "Frase del Dueño (contraseña de las copias) para cifrar el backup:"
	txtRepetirFraseCrear = "Repetí la frase del Dueño:"
)

// configBackup son las carpetas que entran en un backup y la de destino.
func configBackup(cfg config.Config) backups.Config {
	return backups.Config{DirDatos: cfg.DirDatos, DirConfig: cfg.DirConfig, DirSecretos: cfg.DirSecretos, DirBackups: cfg.DirBackups}
}

// runCrearBackup pide el PIN del Dueño y, si todavía no está cargada, la frase (dos veces sin eco), que queda
// cargada para los Cierres Z (ADR 0063; es lo que hace el primer arranque). Genera
// un paquete POS-BKP1 cifrado en POS_DIR_BACKUPS y audita BACKUP_CREADO (RF-74, RN-21).
func runCrearBackup(ctx context.Context, getenv func(string) string, lector LectorPIN, stdout, stderr io.Writer) error {
	cfg, err := config.Cargar(getenv)
	if err != nil {
		fmt.Fprintln(stderr, "Configuración inválida:", err)
		return err
	}
	logger, err := registro.Nuevo(stderr, cfg.LogFormato, cfg.LogNivel)
	if err != nil {
		return err
	}
	ini, err := inicializar(ctx, cfg, logger)
	if err != nil {
		registrarNoArranca(logger, err)
		if e, ok := errors.AsType[*errInicio](err); ok {
			fmt.Fprintln(stderr, e.mensaje)
		}
		return err
	}
	cerrar := true
	defer func() {
		if cerrar {
			_ = ini.base.Cerrar()
		}
	}()

	dispID, err := idCajaPC(ctx, ini.base)
	if err != nil {
		return fmt.Errorf("buscar dispositivo de caja: %w", err)
	}
	pin, err := lector.LeerPIN(ctx, "PIN del Dueño:")
	if err != nil {
		return err
	}
	aut, err := ini.usuarios.RequierePIN(ctx, usuarios.Solicitud{
		Accion:        AccionBackupCreado,
		OperadorID:    ini.dueno.ID,
		DispositivoID: dispID,
		PIN:           pin,
	})
	if err != nil {
		// Sin esto terminaba callado y parecía que la copia estaba hecha.
		logger.Warn("crear-backup: no pasó el PIN", "error", err)
		fmt.Fprintln(stderr, textoFallaPINCopia(err), "No se hizo la copia.")
		return err
	}

	cf, err := claveFraseParaBackup(ctx, ini, lector, servicio.Autoria{
		UsuarioID: ini.dueno.ID, AutorizadoPor: aut.AutorizadoPor, DispositivoID: dispID}, stdout, stderr)
	if err != nil {
		logger.Error("crear-backup: no se pudo usar la frase", "error", err)
		fmt.Fprintln(stderr, "No se hizo la copia.")
		return err
	}
	ruta, err := backups.CrearConClave(ctx, configBackup(cfg), ini.clave, cf, 0)
	if err != nil {
		logger.Error("crear-backup: no se pudo crear la copia", "error", err)
		fmt.Fprintln(stderr, "No se hizo la copia. Revisá el lugar en el disco y la carpeta de copias.")
		return err
	}

	if _, err := ini.auditoria.RegistrarSolo(ctx, auditoria.Entrada{
		UsuarioID:     ini.dueno.ID,
		AutorizadoPor: &aut.AutorizadoPor,
		DispositivoID: dispID,
		Accion:        AccionBackupCreado,
		Entidad:       "backup",
		Detalle:       map[string]any{"origen": origenConsola, "archivo": filepath.Base(ruta)},
	}); err != nil {
		logger.Error("crear-backup: no se pudo anotar la copia", "error", err)
		fmt.Fprintf(stderr, "La copia quedó en %s, pero no se pudo anotar en el registro.\n", ruta)
		return err
	}

	cerrar = false
	if err := ini.base.Cerrar(); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Backup creado en %s\n", ruta)
	return nil
}

// textoFallaPINCopia dice por qué no pasó el PIN; un error de otra clase va al registro y acá se dice sin detalle.
func textoFallaPINCopia(err error) string {
	switch {
	case usuarios.EsBloqueo(err):
		return usuarios.ErrPINBloqueado{}.Error()
	case errors.Is(err, usuarios.ErrPINIncorrecto):
		return usuarios.ErrPINIncorrecto.Error()
	case errors.Is(err, usuarios.ErrFormatoPIN), errors.Is(err, usuarios.ErrPINRequerido):
		return usuarios.ErrFormatoPIN.Error()
	}
	return "No se pudo revisar el PIN."
}

// claveFraseParaBackup devuelve la clave de la frase cargada. Si no hay (o la guardada no se puede leer), pide
// la frase dos veces y la deja cargada, con su auditoría. Se guarda antes de copiar la base: así el backup ya la
// lleva. Una falla de la base corta sin reemplazar nada.
func claveFraseParaBackup(ctx context.Context, ini *arranque, lector LectorPIN, au servicio.Autoria, stdout, stderr io.Writer) (*cifrado.ClaveFrase, error) {
	cif, err := cifrado.NuevoCifrador(ini.clave)
	if err != nil {
		return nil, err
	}
	alm := backupssqlite.NuevoFrase(cif)
	cf, _, hay, err := alm.Leer(ctx, ini.base.Lector())
	switch {
	case errors.Is(err, dominio.ErrFraseIlegible):
		fmt.Fprintln(stderr, "La frase cargada no se puede leer. Escribila de nuevo.")
	case err != nil:
		return nil, err
	case hay:
		return cf, nil
	}
	frase, err := lector.LeerPIN(ctx, txtPedirFraseCrear)
	if err != nil {
		return nil, err
	}
	if frase == "" {
		fmt.Fprintln(stderr, "La frase no puede estar vacía.")
		return nil, dominio.ErrFraseVacia
	}
	frase2, err := lector.LeerPIN(ctx, txtRepetirFraseCrear)
	if err != nil {
		return nil, err
	}
	if err := dominio.ValidarFrase(frase, frase2); err != nil {
		if errors.Is(err, dominio.ErrFrasesDistintas) {
			fmt.Fprintln(stderr, "Las dos frases no coinciden.")
		} else {
			fmt.Fprintln(stderr, "La frase no puede empezar ni terminar con espacios, llevar tabulaciones, ni pasar los 200 caracteres.")
		}
		return nil, err
	}
	if err := servicio.GuardarFrase(ctx, ini.base, reloj.Sistema{}, ini.auditoria, alm, frase, au); err != nil {
		return nil, err
	}
	fmt.Fprintln(stdout, "Frase cargada: los Cierres Z hacen su backup sin pedirla.")
	cf, _, _, err = alm.Leer(ctx, ini.base.Lector())
	return cf, err
}
