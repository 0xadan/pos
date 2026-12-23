package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"pos/backend/internal/backups"
	backupssqlite "pos/backend/internal/backups/adaptadores/sqlite"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
)

// txtFraseRestaurada avisa que rige la frase de la época del backup restaurado (ADR 0063).
const txtFraseRestaurada = "Desde ahora los backups usan la frase que estaba cargada en este backup. Si después la habías cambiado, volvé a cargarla."

const txtUsoRestaurarBackup = "Uso: pos-server restaurar-backup [--volver-atras] <archivo>"

// runRestaurarBackup valida PIN (si ya existe instalación) y frase antes de
// reemplazar la base, configuración y secretos con el paquete de backup.
// Soporta recuperación en PC nueva (RNF-11) y --volver-atras sobre bases con
// migraciones más nuevas (RF-74, CP-33).
func runRestaurarBackup(ctx context.Context, getenv func(string) string, lector LectorPIN, args []string, stdout, stderr io.Writer) error {
	volverAtras, paquete, err := parsearArgsRestaurar(args)
	if err != nil {
		fmt.Fprintln(stderr, txtUsoRestaurarBackup)
		return err
	}

	cfg, err := config.Cargar(getenv)
	if err != nil {
		fmt.Fprintln(stderr, "Configuración inválida:", err)
		return err
	}
	logger, err := registro.Nuevo(stderr, cfg.LogFormato, cfg.LogNivel)
	if err != nil {
		return err
	}
	if err := verificarCarpeta(cfg.DirDatos, 0o022, msjFaltaDatos, msjDatosInseguros, msjDatosInvalida); err != nil {
		registrarNoArranca(logger, err)
		return err
	}
	if err := verificarCarpeta(cfg.DirSecretos, 0o077, msjFaltaSecretos, msjSecretosInseguro, msjSecretosInvalida); err != nil {
		registrarNoArranca(logger, err)
		return err
	}

	accion := AccionRestaurarBackup
	var detalle any
	if volverAtras {
		accion = AccionVolverAtras
		detalle = map[string]any{"modo": "manual"}
	}

	base, autorizadoPor, err := autorizarRestauracion(ctx, cfg, lector, accion)
	if err != nil {
		return err
	}
	cerrar := base != nil
	defer func() {
		if cerrar && base != nil {
			_ = base.Cerrar()
		}
	}()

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

	if base != nil {
		if err := confirmarPerdidas(ctx, base, staging, lector, stdout); err != nil {
			return err
		}
		cerrar = false
		if err := base.Cerrar(); err != nil {
			return err
		}
	}

	if err := instalarBackupCompleto(staging, cfg); err != nil {
		return err
	}

	iniNueva, err := inicializar(ctx, cfg, logger)
	if err != nil {
		registrarNoArranca(logger, err)
		return err
	}
	cerrarNueva := true
	defer func() {
		if cerrarNueva {
			_ = iniNueva.base.Cerrar()
		}
	}()

	dispID, err := idCajaPC(ctx, iniNueva.base)
	if err != nil {
		return fmt.Errorf("buscar dispositivo de caja: %w", err)
	}
	if _, err := iniNueva.auditoria.RegistrarSolo(ctx, auditoria.Entrada{
		UsuarioID:     iniNueva.dueno.ID,
		AutorizadoPor: autorizadoPor,
		DispositivoID: dispID,
		Accion:        accion,
		Entidad:       "backup",
		Detalle:       detalle,
	}); err != nil {
		return err
	}
	freno, err := frenarFacturacion(ctx, iniNueva, autorizadoPor, dispID)
	if err != nil {
		return err
	}
	fraseCargada := hayFraseCargada(ctx, iniNueva)
	cerrarNueva = false
	if err := iniNueva.base.Cerrar(); err != nil {
		return err
	}

	if volverAtras {
		fmt.Fprintln(stdout, "Vuelta atrás completada. Reiniciá el servidor.")
	} else {
		fmt.Fprintln(stdout, "Backup restaurado. Reiniciá el servidor.")
	}
	if fraseCargada {
		fmt.Fprintln(stdout, txtFraseRestaurada)
	}
	freno.avisar(stdout)
	return nil
}

// hayFraseCargada dice si la base restaurada trae una frase para los Cierres Z (ADR 0063): es la de la época del
// backup. Solo decide un aviso: si no se puede leer es false, y el próximo Z avisa.
func hayFraseCargada(ctx context.Context, ini *arranque) bool {
	cif, err := cifrado.NuevoCifrador(ini.clave)
	if err != nil {
		return false
	}
	_, _, hay, err := backupssqlite.NuevoFrase(cif).Leer(ctx, ini.base.Lector())
	return err == nil && hay
}

func parsearArgsRestaurar(args []string) (volverAtras bool, paquete string, err error) {
	for _, a := range args {
		switch {
		case a == "--volver-atras":
			if volverAtras {
				return false, "", errArgumentos
			}
			volverAtras = true
		case strings.HasPrefix(a, "-"):
			return false, "", errArgumentos
		case paquete != "":
			return false, "", errArgumentos
		default:
			paquete = a
		}
	}
	if paquete == "" {
		return false, "", errArgumentos
	}
	return volverAtras, paquete, nil
}

// autorizarRestauracion abre la base existente sin migrar (si existe) para
// verificar el PIN del Dueño. En PC nueva (sin pos.db previa, RNF-11) devuelve
// base=nil y autorizadoPor=nil para pedir solo la frase del paquete.
func autorizarRestauracion(ctx context.Context, cfg config.Config, lector LectorPIN, accion string) (*db.Base, *int64, error) {
	rutaDB := filepath.Join(cfg.DirDatos, archivoBase)
	_, err := os.Lstat(rutaDB)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}

	base, err := db.AbrirExistenteSinMigrar(ctx, rutaDB)
	if err != nil {
		return nil, nil, &errInicio{msjBase, err}
	}
	cerrar := true
	defer func() {
		if cerrar {
			_ = base.Cerrar()
		}
	}()

	clave, err := cifrado.CargarClave(cfg.DirSecretos)
	if err != nil {
		if errors.Is(err, cifrado.ErrClaveInexistente) {
			hay, errD := huboDueno(ctx, base)
			if errD != nil {
				return nil, nil, &errInicio{msjBase, errD}
			}
			if hay {
				return nil, nil, &errInicio{msjSinClave, err}
			}
			cerrar = false
			return base, nil, nil
		}
		return nil, nil, errClave(err)
	}

	r := reloj.Sistema{}
	aud := auditoria.NuevoServicio(r, base, accionesAuditoria()...)
	svcUsuarios := usuarios.NuevoServicio(base, r, usuarios.NuevoHasheador(clave, cifrado.ParametrosPIN), aud)
	dueno, err := svcUsuarios.Dueno(ctx)
	if errors.Is(err, usuarios.ErrSinDueno) {
		cerrar = false
		return base, nil, nil
	}
	if err != nil {
		return nil, nil, &errInicio{msjDueno, err}
	}
	dispID, err := idCajaPC(ctx, base)
	if err != nil {
		return nil, nil, fmt.Errorf("buscar dispositivo de caja: %w", err)
	}
	pin, err := lector.LeerPIN(ctx, "PIN del Dueño:")
	if err != nil {
		return nil, nil, err
	}
	aut, err := svcUsuarios.RequierePIN(ctx, usuarios.Solicitud{
		Accion: accion, OperadorID: dueno.ID, DispositivoID: dispID, PIN: pin,
	})
	if err != nil {
		return nil, nil, err
	}
	cerrar = false
	autID := aut.AutorizadoPor
	return base, &autID, nil
}

func instalarBackupCompleto(staging string, cfg config.Config) error {
	rutaDB := filepath.Join(cfg.DirDatos, archivoBase)
	if _, err := os.Stat(filepath.Join(staging, "config")); errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(filepath.Join(staging, "config"), 0o700); err != nil {
			return err
		}
	}
	nuevos := []struct{ origen, destino, rollback string }{
		{filepath.Join(staging, "datos", archivoBase), rutaDB, rutaDB + ".rollback"},
		{filepath.Join(staging, "config"), cfg.DirConfig, cfg.DirConfig + ".rollback"},
		{filepath.Join(staging, "secretos"), cfg.DirSecretos, cfg.DirSecretos + ".rollback"},
	}
	auxiliares := []struct{ destino, rollback string }{
		{rutaDB + "-wal", rutaDB + "-wal.rollback"},
		{rutaDB + "-shm", rutaDB + "-shm.rollback"},
	}

	type respaldo struct {
		destino, rollback string
		esArchivo         bool
	}
	var viejos []respaldo
	restaurarViejos := func() {
		for i := len(viejos) - 1; i >= 0; i-- {
			_ = os.Rename(viejos[i].rollback, viejos[i].destino)
		}
	}
	moverARollback := func(destino, rollback string, esArchivo bool) error {
		_ = os.RemoveAll(rollback)
		if _, err := os.Lstat(destino); err == nil {
			if err := os.Rename(destino, rollback); err != nil {
				restaurarViejos()
				return err
			}
			viejos = append(viejos, respaldo{destino, rollback, esArchivo})
		} else if !errors.Is(err, fs.ErrNotExist) {
			restaurarViejos()
			return err
		}
		return nil
	}

	for i, n := range nuevos {
		if err := moverARollback(n.destino, n.rollback, i == 0); err != nil {
			return err
		}
	}
	for _, a := range auxiliares {
		if err := moverARollback(a.destino, a.rollback, true); err != nil {
			return err
		}
	}

	var puestos []string
	deshacerPuestos := func() {
		for i := len(puestos) - 1; i >= 0; i-- {
			_ = os.RemoveAll(puestos[i])
		}
		restaurarViejos()
	}
	for _, n := range nuevos {
		if _, err := os.Stat(n.origen); err != nil {
			deshacerPuestos()
			return err
		}
		if err := os.MkdirAll(filepath.Dir(n.destino), 0o700); err != nil {
			deshacerPuestos()
			return err
		}
		if err := os.Rename(n.origen, n.destino); err != nil {
			deshacerPuestos()
			return err
		}
		puestos = append(puestos, n.destino)
	}
	vistos := map[string]bool{}
	for _, dir := range []string{cfg.DirDatos, filepath.Dir(cfg.DirConfig), filepath.Dir(cfg.DirSecretos)} {
		if vistos[dir] {
			continue
		}
		vistos[dir] = true
		if err := sincronizarDir(dir); err != nil {
			deshacerPuestos()
			return err
		}
	}
	for _, v := range viejos {
		if v.esArchivo {
			_ = os.Remove(v.rollback)
		} else {
			_ = os.RemoveAll(v.rollback)
		}
	}
	return nil
}

func sincronizarDir(ruta string) error {
	d, err := os.Open(ruta)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}
