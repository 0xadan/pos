package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"pos/backend/internal/backups"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// runRestaurarBackup valida PIN y frase antes de reemplazar una instalación.
func runRestaurarBackup(ctx context.Context, getenv func(string) string, lector LectorPIN, paquete string, stdout, stderr io.Writer) error {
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
		return err
	}
	cerrar := true
	defer func() {
		if cerrar {
			_ = ini.base.Cerrar()
		}
	}()

	var dispositivoID int64
	if err := ini.base.Lector().QueryRowContext(ctx,
		"SELECT id FROM dispositivo WHERE nombre = 'Caja PC' LIMIT 1").Scan(&dispositivoID); err != nil {
		return fmt.Errorf("buscar dispositivo de caja: %w", err)
	}
	pin, err := lector.LeerPIN(ctx, "PIN del Dueño:")
	if err != nil {
		return err
	}
	if _, err := ini.usuarios.RequierePIN(ctx, usuarios.Solicitud{
		Accion: AccionRestaurarBackup, OperadorID: ini.dueno.ID,
		DispositivoID: dispositivoID, PIN: pin,
	}); err != nil {
		return err
	}
	frase, err := lector.LeerPIN(ctx, "Frase del Dueño:")
	if err != nil {
		return err
	}
	staging, err := os.MkdirTemp(cfg.DirDatos, ".restauracion-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := backups.Restaurar(ctx, paquete, staging, frase); err != nil {
		return err
	}

	if err := ini.base.Cerrar(); err != nil {
		cerrar = false
		return err
	}
	cerrar = false

	if err := instalarBackupCompleto(staging, cfg); err != nil {
		return err
	}

	iniNueva, err := inicializar(ctx, cfg, logger)
	if err != nil {
		return err
	}
	defer iniNueva.base.Cerrar()
	_, err = iniNueva.auditoria.RegistrarSolo(ctx, auditoria.Entrada{
		UsuarioID: iniNueva.dueno.ID, DispositivoID: dispositivoID,
		Accion: AccionRestaurarBackup, Entidad: "backup", Detalle: nil,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, "Backup restaurado. Reiniciá el servidor.")
	return nil
}

func instalarBackupCompleto(staging string, cfg config.Config) error {
	nuevos := []struct{ origen, destino, rollback string }{
		{filepath.Join(staging, "datos", "pos.db"), filepath.Join(cfg.DirDatos, "pos.db"), filepath.Join(cfg.DirDatos, "pos.db.rollback")},
		{filepath.Join(staging, "config"), cfg.DirConfig, cfg.DirConfig + ".rollback"},
		{filepath.Join(staging, "secretos"), cfg.DirSecretos, cfg.DirSecretos + ".rollback"},
	}
	type instalado struct{ destino, rollback string }
	var viejos []instalado
	for _, n := range nuevos {
		_ = os.RemoveAll(n.rollback)
		if _, err := os.Lstat(n.destino); err == nil {
			if err := os.Rename(n.destino, n.rollback); err != nil {
				for i := len(viejos) - 1; i >= 0; i-- {
					_ = os.Rename(viejos[i].rollback, viejos[i].destino)
				}
				return err
			}
			viejos = append(viejos, instalado{n.destino, n.rollback})
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	var puestos []instalado
	for _, n := range nuevos {
		if _, err := os.Stat(n.origen); err != nil {
			for i := len(puestos) - 1; i >= 0; i-- {
				_ = os.RemoveAll(puestos[i].destino)
			}
			for i := len(viejos) - 1; i >= 0; i-- {
				_ = os.Rename(viejos[i].rollback, viejos[i].destino)
			}
			return err
		}
		if err := os.MkdirAll(filepath.Dir(n.destino), 0o700); err != nil {
			return err
		}
		if err := os.Rename(n.origen, n.destino); err != nil {
			for i := len(puestos) - 1; i >= 0; i-- {
				_ = os.RemoveAll(puestos[i].destino)
			}
			for i := len(viejos) - 1; i >= 0; i-- {
				_ = os.Rename(viejos[i].rollback, viejos[i].destino)
			}
			return err
		}
		puestos = append(puestos, instalado{n.destino, n.rollback})
	}
	for _, v := range viejos {
		if v.destino == filepath.Join(cfg.DirDatos, "pos.db") {
			_ = os.Remove(v.rollback)
		} else {
			_ = os.RemoveAll(v.rollback)
		}
	}
	return nil
}
