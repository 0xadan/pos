package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"pos/backend/internal/backups"
	backupssqlite "pos/backend/internal/backups/adaptadores/sqlite"
	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

// txtFraseRestaurada avisa que rige la frase de la época del backup restaurado (ADR 0063).
const txtFraseRestaurada = "Desde ahora los backups usan la frase que estaba cargada en este backup. Si después la habías cambiado, volvé a cargarla."

// intentosFrase es cuántas veces se puede escribir la frase: no se ve al escribir y es fácil equivocarse.
const intentosFrase = 3

const txtNoSeRestauro = "No se pudo restaurar la copia."

const txtUsoRestaurarBackup = "Uso: pos-server restaurar-backup [--volver-atras] <archivo>"

// textoFallaRestaurar es lo que la terminal le dice al Dueño cuando no se pudo restaurar; "" si ya se avisó.
func textoFallaRestaurar(err error) string {
	inicio, esInicio := errors.AsType[*errInicio](err)
	switch {
	case errors.Is(err, errRestauracionSinConfirmar):
		return ""
	case errors.Is(err, backups.ErrFrase), errors.Is(err, backups.ErrFraseVacia):
		return "Esa frase no abre la copia."
	case errors.Is(err, backups.ErrPaquete), errors.Is(err, backups.ErrFormato):
		return "El archivo de la copia está dañado o incompleto. Volvé a copiarlo o probá con otra copia."
	case errors.Is(err, syscall.ENOSPC):
		return "No hay lugar en el disco. Liberá espacio y probá de nuevo."
	case usuarios.EsBloqueo(err):
		return usuarios.ErrPINBloqueado{}.Error()
	case errors.Is(err, usuarios.ErrPINIncorrecto):
		return usuarios.ErrPINIncorrecto.Error()
	case errors.Is(err, usuarios.ErrFormatoPIN), errors.Is(err, usuarios.ErrPINRequerido):
		return usuarios.ErrFormatoPIN.Error()
	case errors.Is(err, errSinTerminal):
		return "Corré la restauración desde una terminal: el PIN y la frase no se pueden pasar por un pipe."
	case errors.Is(err, io.EOF), errors.Is(err, context.Canceled):
		return "Se canceló: no se restauró nada."
	case esInicio:
		return inicio.mensaje
	}
	return txtNoSeRestauro
}

// descifrarBackup pide la frase y deja la copia descifrada en staging. Una frase que no abre se puede reintentar.
func descifrarBackup(ctx context.Context, lector LectorPIN, paquete, staging string, stderr io.Writer) error {
	for intento := 1; ; intento++ {
		frase, err := lector.LeerPIN(ctx, "Frase del Dueño (contraseña de las copias):")
		if err != nil {
			return err
		}
		err = backups.Restaurar(ctx, paquete, staging, frase)
		if intento == intentosFrase || !errors.Is(err, backups.ErrFrase) && !errors.Is(err, backups.ErrFraseVacia) {
			return err
		}
		fmt.Fprintln(stderr, textoFallaRestaurar(err)+" Probá de nuevo.")
	}
}

// runRestaurarBackup valida PIN (si ya existe instalación) y frase antes de
// reemplazar la base, configuración y secretos con el paquete de backup.
// Soporta recuperación en PC nueva (RNF-11) y --volver-atras sobre bases con
// migraciones más nuevas (RF-74, CP-33).
func runRestaurarBackup(ctx context.Context, getenv func(string) string, lector LectorPIN, args []string, stdout, stderr io.Writer) (err error) {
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
	// Lo pasa restaurar.sh con el modo del servicio. Vacío (comando a mano) = no se sabe cuál es: lo controla el arranque.
	modoARCA := getenv("POS_ARCA")
	if modoARCA != "" {
		if modoARCA, err = arcaDe(getenv); err != nil {
			fmt.Fprintln(stderr, "Configuración inválida:", err)
			return err
		}
	}
	logger, err := registro.Nuevo(stderr, cfg.LogFormato, cfg.LogNivel)
	if err != nil {
		return err
	}
	// El puerto primero, como al arrancar, y tomado hasta el final: con el servidor prendido la caja seguiría cobrando
	// en la base vieja, ya borrada. Tampoco puede arrancar uno a mitad de camino.
	ln, err := servidor.Escuchar(cfg.Direccion)
	if errors.Is(err, syscall.EADDRINUSE) {
		script := "scripts/restaurar.sh"
		if volverAtras {
			script = "scripts/volver-atras.sh"
		}
		fmt.Fprintln(stderr, "Primero apagá el sistema: está prendido y no se tocó nada. Con "+script+" se apaga y se vuelve a prender solo.")
		return err
	}
	if err != nil {
		logger.Error("no se pudo escuchar", "direccion", cfg.Direccion, "error", err)
		return err
	}
	defer ln.Close()
	if err := verificarCarpeta(cfg.DirDatos, 0o022, msjFaltaDatos, msjDatosInseguros, msjDatosInvalida); err != nil {
		registrarNoArranca(logger, err)
		return err
	}
	// De acá en más, toda falla se dice en la terminal: sin eso no se sabe si fue el PIN, la frase o el archivo.
	defer func() {
		if err == nil {
			return
		}
		texto := textoFallaRestaurar(err)
		if texto == txtNoSeRestauro { // sin causa conocida: el detalle queda para quien ayude
			logger.Error("restaurar backup", "error", err)
		}
		if texto != "" {
			fmt.Fprintln(stderr, texto)
		}
	}()
	// Una restauración cortada a mitad de camino, de la pantalla o de este comando, se deshace antes de mirar la base: el
	// PIN que se pide es el de siempre.
	if err := deshacerRestauracionCortada(cfg); err != nil {
		return err
	}
	repuesto, err := reponerRestauracionSinMarca(cfg)
	if err != nil {
		return err
	}
	if repuesto {
		fmt.Fprintln(stdout, "Una restauración anterior se había cortado. Volvió a su lugar lo que había antes de esa.")
	}
	// Una PC nueva sin base, cortada entre mover los secretos viejos y poner los nuevos, deja solo secretos.rollback.
	if _, err := os.Stat(cfg.DirSecretos + ".rollback"); err == nil {
		if err := os.Mkdir(cfg.DirSecretos, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
	}
	if err := verificarCarpeta(cfg.DirSecretos, 0o077, msjFaltaSecretos, msjSecretosInseguro, msjSecretosInvalida); err != nil {
		registrarNoArranca(logger, err)
		return err
	}

	accion := AccionRestaurarBackup
	var detalle map[string]any
	if volverAtras {
		accion = AccionVolverAtras
		detalle = map[string]any{"modo": "manual"}
	}

	base, autorizadoPor, err := autorizarRestauracion(ctx, cfg, lector, accion)
	danada := db.EstaDanada(err)
	if danada {
		err = confirmarBaseDanada(ctx, lector, stdout)
	}
	if err != nil {
		return err
	}
	cerrar := base != nil
	defer func() {
		if cerrar && base != nil {
			_ = base.Cerrar()
		}
	}()

	staging, err := os.MkdirTemp(cfg.DirDatos, ".restauracion-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := descifrarBackup(ctx, lector, paquete, staging, stderr); err != nil {
		return err
	}
	if modoARCA != "" {
		if err := revisarModoARCA(ctx, staging, modoARCA, logger); err != nil {
			return err
		}
	}

	if base != nil {
		err := confirmarPerdidas(ctx, base, staging, lector, stdout)
		if db.EstaDanada(err) { // el daño aparece recién al leerla (el backup ya pasó su control)
			danada = true
			err = confirmarBaseDanada(ctx, lector, stdout)
		}
		if err != nil {
			return err
		}
		cerrar = false
		if err := base.Cerrar(); err != nil && !danada {
			return err
		}
	}

	if danada { // por qué no hay autorizado_por
		detalle = map[string]any{"base_danada": true}
		if volverAtras {
			detalle["modo"] = "manual"
		}
	}

	// Ya validado: lo pedido desde la pantalla y sin aplicar no puede aplicarse después de esta.
	if err := descartarRestauracionPendiente(cfg); err != nil {
		return err
	}
	// Si no se llega a confirmar, vuelve lo que había; si algo no se pudo reponer, la marca queda para la próxima vez.
	defer func() {
		if err != nil {
			err = errors.Join(err, deshacerRestauracionCortada(cfg))
		}
	}()
	apartados, err := empezarInstalacion(cfg, &marcaRestauracion{Staging: filepath.Base(staging)}, time.Now())
	if len(apartados) > 0 {
		fmt.Fprintln(stdout, "Una restauración anterior se había cortado. Lo que había antes de esa quedó guardado en:")
		for _, a := range apartados {
			fmt.Fprintln(stdout, "  "+a)
		}
	}
	if err != nil {
		return err
	}
	res, err := instalarRestauracion(ctx, cfg, logger, pedidoRestauracion{
		staging: staging, accion: accion, autorizadoPor: autorizadoPor, detalle: detalle, danada: danada,
		antesDeConfirmar: func(restaurado) error { return quitarMarcaInstalacion(cfg) },
	})
	if err != nil {
		return err
	}
	if res.danadaEn != "" {
		fmt.Fprintln(stdout, "La base dañada quedó guardada en "+res.danadaEn+".")
	}

	if volverAtras {
		fmt.Fprintln(stdout, "Vuelta atrás completada. Reiniciá el servidor.")
	} else {
		fmt.Fprintln(stdout, "Backup restaurado. Reiniciá el servidor.")
	}
	if res.fraseCargada {
		fmt.Fprintln(stdout, txtFraseRestaurada)
	}
	res.freno.avisar(stdout)
	return nil
}

// revisarModoARCA corta si el arranque rechazaría la copia descifrada por ser de otro modo de ARCA (ADR 0066).
func revisarModoARCA(ctx context.Context, staging, modo string, logger *slog.Logger) error {
	base, err := db.Abrir(ctx, filepath.Join(staging, "datos", archivoBase), migrations.Archivos)
	if err != nil {
		err = &errInicio{msjBase, err}
		registrarNoArranca(logger, err)
		return err
	}
	_, err = fiscalsqlite.VerificarEntornoARCA(ctx, base, modo, time.Now().UTC())
	if errCierre := base.Cerrar(); err == nil {
		err = errCierre
	}
	if errors.Is(err, fiscaldominio.ErrEntornoARCA) {
		return &errInicio{textoCopiaOtroModoARCA(err, modo), err}
	}
	return err
}

// textoCopiaOtroModoARCA dice por qué no se puede restaurar y cómo se cambia el modo. A una PC en producción nunca le
// propone pasar a pruebas.
func textoCopiaOtroModoARCA(err error, modo string) string {
	distinto, ok := errors.AsType[*fiscaldominio.ErrEntornoDistinto](err)
	if modo == arcaProduccion || !ok {
		return "Esa copia es de prueba de ARCA y esta PC está en producción: no se puede restaurar acá. No se tocó nada. Probá con otra copia."
	}
	nombre := "de ARCA en modo " + distinto.Guardado
	if distinto.Guardado == arcaProduccion {
		nombre = "de producción de ARCA (facturas de verdad)"
	}
	return "Esa copia es " + nombre + " y esta PC está en modo " + modo + ". No se tocó nada.\n" +
		"Cambiá el modo desde la carpeta del paquete con que instalaste y después restaurá la copia de nuevo:\n" +
		"  sudo POS_ARCA=" + distinto.Guardado + " scripts/instalar.sh"
}

// pedidoRestauracion es un backup ya descifrado en staging y confirmado, listo para instalar. El servidor tiene que
// estar detenido (o sin haber abierto la base).
type pedidoRestauracion struct {
	staging       string
	accion        string
	autorizadoPor *int64
	detalle       map[string]any
	danada        bool // la base actual no se puede leer: se guarda aparte
	// antesDeConfirmar corre con la base nueva ya auditada y lo anterior todavía guardado; si falla, vuelve lo anterior.
	antesDeConfirmar func(restaurado) error
}

type restaurado struct {
	freno        frenoFiscal
	fraseCargada bool
	danadaEn     string
}

// instalarRestauracion pone el backup en su lugar y lo audita. La usan `restaurar-backup` y «Recuperar una copia» de la
// pantalla: pausa la facturación automática, instala, abre y audita; ante cualquier falla queda la base que estaba.
func instalarRestauracion(ctx context.Context, cfg config.Config, logger *slog.Logger, p pedidoRestauracion) (out restaurado, err error) {
	freno, err := frenarFacturacion(ctx, filepath.Join(p.staging, "datos", archivoBase))
	if err != nil {
		return out, err
	}
	out.freno = freno

	// Lo anterior se guarda hasta que la base restaurada abrió y quedó auditada; si algo falla antes, vuelve a su lugar.
	inst, err := instalarBackupCompleto(p.staging, cfg)
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, inst.deshacer()) }()

	iniNueva, err := inicializar(ctx, cfg, logger)
	if err != nil {
		registrarNoArranca(logger, err)
		return out, err
	}
	cerrarNueva := true
	defer func() {
		if cerrarNueva {
			_ = iniNueva.base.Cerrar()
		}
	}()

	dispID, err := idCajaPC(ctx, iniNueva.base)
	if err != nil {
		return out, fmt.Errorf("buscar dispositivo de caja: %w", err)
	}
	// La copia puede traer celulares que después se dieron de baja: ninguno sigue vinculado. La base ya está migrada.
	if err := iniNueva.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		n, err := sesion.DesvincularCelulares(ctx, tx, reloj.Sistema{}.Ahora())
		if err != nil {
			return err
		}
		detalle := maps.Clone(p.detalle)
		if n > 0 {
			if detalle == nil {
				detalle = map[string]any{}
			}
			detalle["celulares_desvinculados"] = n
		}
		_, err = iniNueva.auditoria.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     iniNueva.dueno.ID,
			AutorizadoPor: p.autorizadoPor,
			DispositivoID: dispID,
			Accion:        p.accion,
			Entidad:       "backup",
			Detalle:       detalleOpcional(detalle),
		})
		return err
	}); err != nil {
		return out, err
	}
	if err := freno.auditar(ctx, iniNueva, p.autorizadoPor, dispID); err != nil {
		return out, err
	}
	out.fraseCargada = hayFraseCargada(ctx, iniNueva)
	cerrarNueva = false
	if err := iniNueva.base.Cerrar(); err != nil {
		return out, err
	}
	if p.antesDeConfirmar != nil {
		if err := p.antesDeConfirmar(out); err != nil {
			return out, err
		}
	}
	if p.danada {
		out.danadaEn = inst.apartarBase(time.Now())
	}
	inst.confirmar()
	// RF-25: restaurar bien es la prueba mensual. Si no se puede anotar, la restauración vale igual.
	if err := backups.RegistrarRestauracionPrueba(cfg.DirDatos, time.Now()); err != nil {
		logger.Warn("no se pudo anotar la restauración de prueba", "error", err)
	}
	return out, nil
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
// base=nil y autorizadoPor=nil para pedir solo la frase del paquete. Si la PC
// nueva ya arrancó una vez, el Dueño existe sin PIN: tampoco se pide, pero la
// base vuelve para comparar lo que se pierde.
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
	if !dueno.TienePIN {
		cerrar = false
		return base, nil, nil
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

// detalleOpcional evita un mapa nil dentro de la interfaz: sin detalle, la auditoría guarda NULL.
func detalleOpcional(d map[string]any) any {
	if d == nil {
		return nil
	}
	return d
}

// instalacion es un backup ya puesto en su lugar con lo anterior todavía guardado en «.rollback»: se cierra con confirmar
// (borra lo anterior) o con deshacer (lo repone).
type instalacion struct {
	puestos  []string
	viejos   []respaldo
	rutaDB   string
	resuelta bool
}

type respaldo struct{ destino, rollback string }

// deshacer saca lo nuevo y repone lo anterior. Después de confirmar no hace nada. La base nueva tiene que estar cerrada.
// Devuelve lo que no pudo reponer: en ese caso no hay que arrancar (podría crear una base vacía).
func (i *instalacion) deshacer() error {
	if i.resuelta {
		return nil
	}
	i.resuelta = true
	var errs []error
	quitar := func(ruta string) {
		if err := os.RemoveAll(ruta); err != nil {
			errs = append(errs, err)
		}
	}
	for _, p := range slices.Backward(i.puestos) {
		quitar(p)
	}
	if len(i.puestos) > 0 { // los -wal y -shm que dejó la base nueva no son de la anterior
		quitar(i.rutaDB + "-wal")
		quitar(i.rutaDB + "-shm")
	}
	for _, v := range slices.Backward(i.viejos) {
		if err := os.Rename(v.rollback, v.destino); err != nil {
			errs = append(errs, fmt.Errorf("reponer lo anterior: %w", err))
		}
	}
	return errors.Join(errs...)
}

// confirmar borra lo anterior.
func (i *instalacion) confirmar() {
	i.resuelta = true
	for _, v := range i.viejos {
		pasoRestauracion()
		_ = os.RemoveAll(v.rollback)
	}
}

// apartarBase guarda la base anterior (con su -wal, si tiene) en vez de borrarla y devuelve dónde quedó.
func (i *instalacion) apartarBase(ahora time.Time) string {
	apartada := i.rutaDB + ".danada-" + ahora.Format("20060102-150405")
	quedo := ""
	for _, v := range i.viejos {
		sufijo, esBase := strings.CutPrefix(v.destino, i.rutaDB)
		if !esBase {
			continue
		}
		if err := os.Rename(v.rollback, apartada+sufijo); err == nil && sufijo == "" {
			quedo = apartada
		}
	}
	return quedo
}

// pasoRestauracion corre antes de cada cambio en el disco. No hace nada: lo usan las pruebas para cortar ahí.
var pasoRestauracion = func() {}

func instalarBackupCompleto(staging string, cfg config.Config) (_ *instalacion, err error) {
	rutaDB := filepath.Join(cfg.DirDatos, archivoBase)
	if err := os.MkdirAll(filepath.Join(staging, "config"), 0o700); err != nil {
		return nil, err
	}
	nuevos := []struct{ origen, destino string }{
		{filepath.Join(staging, "datos", archivoBase), rutaDB},
		{filepath.Join(staging, "config"), cfg.DirConfig},
		{filepath.Join(staging, "secretos"), cfg.DirSecretos},
	}
	inst := &instalacion{rutaDB: rutaDB}
	ahora := time.Now()
	listo := false
	defer func() {
		if !listo {
			err = errors.Join(err, inst.deshacer())
		}
	}()
	for _, destino := range destinosRestauracion(cfg) {
		rollback := destino + ".rollback"
		// Un .rollback de antes es de una restauración cortada (un apagón): puede ser la única copia buena. No se borra.
		// Con la marca puesta ya lo apartó empezarInstalacion; acá queda para la vuelta atrás de una actualización.
		if err := os.Rename(rollback, rutaApartado(cfg, destino, ahora)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if _, err := os.Lstat(destino); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, err
		}
		pasoRestauracion()
		if err := os.Rename(destino, rollback); err != nil {
			return nil, err
		}
		inst.viejos = append(inst.viejos, respaldo{destino, rollback})
	}
	for _, n := range nuevos {
		if err := os.MkdirAll(filepath.Dir(n.destino), 0o700); err != nil {
			return nil, err
		}
		pasoRestauracion()
		if err := os.Rename(n.origen, n.destino); err != nil {
			return nil, err
		}
		inst.puestos = append(inst.puestos, n.destino)
	}
	vistos := map[string]bool{}
	for _, dir := range []string{cfg.DirDatos, filepath.Dir(cfg.DirConfig), filepath.Dir(cfg.DirSecretos)} {
		if vistos[dir] {
			continue
		}
		vistos[dir] = true
		if err := sincronizarDir(dir); err != nil {
			return nil, err
		}
	}
	listo = true
	return inst, nil
}

func sincronizarDir(ruta string) error {
	d, err := os.Open(ruta)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}
