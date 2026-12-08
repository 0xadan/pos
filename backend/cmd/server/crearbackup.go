package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"pos/backend/internal/backups"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const (
	txtPedirFraseCrear   = "Frase del Dueño para cifrar el backup:"
	txtRepetirFraseCrear = "Repetí la frase del Dueño:"
)

// runCrearBackup pide el PIN del Dueño y la frase (dos veces sin eco), genera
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
		return err
	}

	frase, err := lector.LeerPIN(ctx, txtPedirFraseCrear)
	if err != nil {
		return err
	}
	if frase == "" {
		fmt.Fprintln(stderr, "La frase no puede estar vacía.")
		return backups.ErrFraseVacia
	}
	frase2, err := lector.LeerPIN(ctx, txtRepetirFraseCrear)
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare([]byte(frase), []byte(frase2)) != 1 {
		fmt.Fprintln(stderr, "Las dos frases no coinciden.")
		return errors.New("las dos frases no coinciden")
	}

	ruta, err := backups.Crear(ctx, backups.Config{
		DirDatos:    cfg.DirDatos,
		DirConfig:   cfg.DirConfig,
		DirSecretos: cfg.DirSecretos,
		DirBackups:  cfg.DirBackups,
	}, ini.clave, frase, 0)
	if err != nil {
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
		return err
	}

	cerrar = false
	if err := ini.base.Cerrar(); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Backup creado en %s\n", ruta)
	return nil
}
