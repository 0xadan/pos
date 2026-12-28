package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"pos/backend/internal/backups"
	backupssqlite "pos/backend/internal/backups/adaptadores/sqlite"
	backupsdominio "pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
)

const txtUsoActualizarGuardia = "Uso: pos-server actualizar-guardia --estado <fifo> --orden <fifo> --nueva-version <ver>"

// runActualizarGuardia autoriza la actualización por terminal (PIN + frase),
// retiene la frase únicamente en RAM durante la ventana de validación y
// coordina respaldo y eventual rollback automático vía FIFOs sin secretos
// (RF-74, CP-33, RN-21, RNF-04).
// errFraseDistinta: la frase tipeada al actualizar no es la que está cargada (la de las copias de los Cierres Z).
var errFraseDistinta = errors.New("la frase no es la contraseña de las copias cargada")

func runActualizarGuardia(ctx context.Context, getenv func(string) string, lector LectorPIN, args []string, stdout, stderr io.Writer) error {
	estadoFIFO, ordenFIFO, nuevaVersion, err := parsearArgsGuardia(args, stderr)
	if err != nil {
		return err
	}

	cfg, err := config.Cargar(getenv)
	if err != nil {
		fmt.Fprintln(stderr, "Configuración inválida:", err)
		return err
	}
	// Con una recuperación cortada a mitad de camino no se toca nada: la resuelve el arranque del servicio.
	if m, err := leerMarca(cfg); err != nil {
		return err
	} else if m != nil && m.Estado == restauracionAplicando {
		fmt.Fprintln(stderr, "Quedó una recuperación de copia a mitad de camino. Arrancá el servicio y probá de nuevo.")
		return errors.New("hay una restauración cortada sin resolver")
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
	baseAbierta := true
	defer func() {
		if baseAbierta {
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
		Accion:        AccionActualizacionSistema,
		OperadorID:    ini.dueno.ID,
		DispositivoID: dispID,
		PIN:           pin,
	})
	if err != nil {
		return err
	}

	// Si ya hay una frase cargada (la de las copias de los Cierres Z), la tipeada tiene que ser esa: la copia previa se
	// cifra con lo tipeado, y con una letra de más no se abriría después con la frase de verdad. Se comprueba acá,
	// antes de parar la caja. Sin frase cargada, o si la guardada no se puede leer, se pide dos veces.
	cargada, err := fraseCargada(ctx, ini)
	switch {
	case errors.Is(err, errSinFrase):
		cargada = nil
	case errors.Is(err, backupsdominio.ErrFraseIlegible):
		cargada = nil
		fmt.Fprintln(stderr, "No se pudo comprobar la frase guardada. Escribila con cuidado: la copia previa queda cifrada con lo que escribas.")
	case err != nil:
		return err
	}
	var fraseBytes []byte
	defer func() { clear(fraseBytes) }()
	for intento := 1; ; intento++ {
		fraseSec, err := lector.LeerPIN(ctx, "Frase del Dueño (contraseña de las copias) para respaldar antes de actualizar:")
		if err != nil {
			return err
		}
		if fraseSec == "" {
			fmt.Fprintln(stderr, "La frase no puede estar vacía.")
			return backups.ErrFraseVacia
		}
		if cargada == nil {
			// No hay contra qué comparar: se pide dos veces (ADR 0027, enmienda del 2026-12-27).
			repetida, err := lector.LeerPIN(ctx, txtRepetirFraseCrear)
			if err != nil {
				return err
			}
			if repetida == fraseSec {
				fraseBytes = []byte(fraseSec)
				break
			}
			fmt.Fprintln(stderr, "Las dos frases no coinciden.")
			if intento == intentosFrase {
				fmt.Fprintln(stderr, "No se actualizó nada.")
				return backupsdominio.ErrFrasesDistintas
			}
			continue
		}
		ok, errC := cargada.Coincide(fraseSec)
		if errC != nil {
			return errC
		}
		if ok {
			fraseBytes = []byte(fraseSec)
			break
		}
		// Cada frase rechazada queda en la auditoría, como al poner un PIN nuevo con la frase (RN-21, ADR 0121). Si no
		// se puede anotar, no se sigue probando.
		if err := ini.usuarios.RegistrarFraseRechazadaEn(context.WithoutCancel(ctx), dispID, AccionActualizacionSistema); err != nil {
			return err
		}
		fmt.Fprintln(stderr, txtOtraFrase)
		if intento == intentosFrase {
			fmt.Fprintln(stderr, "No se actualizó nada.")
			return errFraseDistinta
		}
	}

	fEstado, err := abrirFIFO(estadoFIFO, os.O_WRONLY)
	if err != nil {
		return fmt.Errorf("abrir FIFO estado: %w", err)
	}
	defer fEstado.Close()

	fOrden, err := abrirFIFO(ordenFIFO, os.O_RDONLY)
	if err != nil {
		return fmt.Errorf("abrir FIFO orden: %w", err)
	}
	defer fOrden.Close()

	if err := escribirEstadoFIFO(fEstado, "AUTORIZADO"); err != nil {
		return err
	}

	ordenes := make(chan string, 1)
	errLectura := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(fOrden)
		for sc.Scan() {
			select {
			case ordenes <- strings.TrimSpace(sc.Text()):
			case <-ctx.Done():
				return
			}
		}
		if err := sc.Err(); err != nil {
			errLectura <- err
		} else {
			errLectura <- io.EOF
		}
	}()

	leerOrden := func() (string, error) {
		select {
		case o := <-ordenes:
			return o, nil
		case err := <-errLectura:
			return "", fmt.Errorf("leer FIFO orden: %w", err)
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}

	orden, err := leerOrden()
	if err != nil {
		return err
	}
	if orden != "RESPALDAR" {
		return fmt.Errorf("orden inesperada %q; se esperaba RESPALDAR", orden)
	}
	// Validado y con el servicio detenido: una recuperación pedida y sin aplicar no puede quedar detrás de la
	// actualización.
	if err := descartarRestauracionPendiente(cfg); err != nil {
		return err
	}

	if _, err := ini.auditoria.RegistrarSolo(ctx, auditoria.Entrada{
		UsuarioID:     ini.dueno.ID,
		AutorizadoPor: &aut.AutorizadoPor,
		DispositivoID: dispID,
		Accion:        AccionActualizacionSistema,
		Entidad:       "sistema",
		Detalle: map[string]any{
			"version_actual": version,
			"version_nueva":  nuevaVersion,
		},
	}); err != nil {
		return err
	}

	rutaBackup, err := backups.Crear(ctx, backups.Config{
		DirDatos:    cfg.DirDatos,
		DirConfig:   cfg.DirConfig,
		DirSecretos: cfg.DirSecretos,
		DirBackups:  cfg.DirBackups,
	}, ini.clave, registro.Secreto(fraseBytes), 0)
	if err != nil {
		return err
	}
	// Antes de cerrar la base se anota la copia; si no se puede, la actualización sigue: el archivo ya está.
	anotador := servicio.Anotador{Base: ini.base, Repo: backupssqlite.NuevoRepositorio(), Reloj: reloj.Sistema{}, Auditoria: ini.auditoria}
	if err := anotador.AnotarActualizacion(ctx, rutaBackup, servicio.Autoria{
		UsuarioID: ini.dueno.ID, AutorizadoPor: aut.AutorizadoPor, DispositivoID: dispID}); err != nil {
		logger.Warn("actualización: no se pudo anotar la copia previa", "err", err)
	}

	baseAbierta = false
	if err := ini.base.Cerrar(); err != nil {
		return err
	}

	if err := escribirEstadoFIFO(fEstado, "LISTO "+rutaBackup); err != nil {
		return err
	}

	orden, err = leerOrden()
	if err != nil {
		return err
	}
	switch orden {
	case "CONFIRMAR":
		clear(fraseBytes)
		fmt.Fprintln(stdout, "Actualización confirmada.")
		return nil
	case "REVERTIR":
		staging, err := os.MkdirTemp(cfg.DirDatos, ".restauracion-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(staging)

		if err := backups.Restaurar(ctx, rutaBackup, staging, registro.Secreto(fraseBytes)); err != nil {
			return err
		}
		clear(fraseBytes)

		inst, err := instalarBackupCompleto(staging, cfg)
		if err != nil {
			return err
		}
		defer func() { // si la base restaurada no abre, vuelve lo que había
			if err := inst.deshacer(); err != nil {
				fmt.Fprintln(stderr, "No se pudo reponer lo anterior:", err)
			}
		}()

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

		dispNueva, err := idCajaPC(ctx, iniNueva.base)
		if err != nil {
			return fmt.Errorf("buscar dispositivo de caja: %w", err)
		}
		if _, err := iniNueva.auditoria.RegistrarSolo(ctx, auditoria.Entrada{
			UsuarioID:     iniNueva.dueno.ID,
			AutorizadoPor: &aut.AutorizadoPor,
			DispositivoID: dispNueva,
			Accion:        AccionVolverAtras,
			Entidad:       "sistema",
			Detalle: map[string]any{
				"modo":          "automatico",
				"version_nueva": nuevaVersion,
			},
		}); err != nil {
			return err
		}

		cerrarNueva = false
		if err := iniNueva.base.Cerrar(); err != nil {
			return err
		}
		inst.confirmar()

		if err := escribirEstadoFIFO(fEstado, "REVERTIDO"); err != nil {
			return err
		}
		fmt.Fprintln(stdout, "Actualización revertida al backup previo.")
		return nil
	default:
		return fmt.Errorf("orden desconocida %q", orden)
	}
}

func parsearArgsGuardia(args []string, stderr io.Writer) (estadoFIFO, ordenFIFO, nuevaVersion string, err error) {
	fs := flag.NewFlagSet("actualizar-guardia", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&estadoFIFO, "estado", "", "FIFO de estado saliente")
	fs.StringVar(&ordenFIFO, "orden", "", "FIFO de órdenes entrantes")
	fs.StringVar(&nuevaVersion, "nueva-version", "", "versión destino")
	if err := fs.Parse(args); err != nil {
		return "", "", "", err
	}
	if estadoFIFO == "" || ordenFIFO == "" || nuevaVersion == "" || fs.NArg() != 0 {
		fmt.Fprintln(stderr, txtUsoActualizarGuardia)
		return "", "", "", errArgumentos
	}
	return estadoFIFO, ordenFIFO, nuevaVersion, nil
}

func abrirFIFO(ruta string, flags int) (*os.File, error) {
	info, err := os.Lstat(ruta)
	if err != nil {
		return nil, err
	}
	if info.Mode()&fs.ModeNamedPipe == 0 {
		return nil, fmt.Errorf("%s no es una FIFO", ruta)
	}
	return os.OpenFile(ruta, flags, 0)
}

func escribirEstadoFIFO(f *os.File, linea string) error {
	_, err := fmt.Fprintln(f, linea)
	return err
}
