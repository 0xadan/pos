// Comando server: punto de entrada del POS.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"sync/atomic"
	"syscall"
	"time"

	"pos/backend/internal/backups"
	backupshttp "pos/backend/internal/backups/adaptadores/http"
	backupssqlite "pos/backend/internal/backups/adaptadores/sqlite"
	backupsservicio "pos/backend/internal/backups/servicio"
	catalogofalso "pos/backend/internal/catalogo/adaptadores/falso"
	catalogofotos "pos/backend/internal/catalogo/adaptadores/fotos"
	catalogohttp "pos/backend/internal/catalogo/adaptadores/http"
	catalogoimp "pos/backend/internal/catalogo/adaptadores/impresora"
	catalogoofertas "pos/backend/internal/catalogo/adaptadores/ofertas"
	"pos/backend/internal/catalogo/adaptadores/openfoodfacts"
	"pos/backend/internal/catalogo/adaptadores/preciosclaros"
	catalogosqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/catalogo/adaptadores/supermercados"
	catalogousuarios "pos/backend/internal/catalogo/adaptadores/usuarios"
	catalogodom "pos/backend/internal/catalogo/dominio"
	catalogo "pos/backend/internal/catalogo/servicio"
	boletasdisco "pos/backend/internal/compras_ia/adaptadores/boletas"
	lectorcat "pos/backend/internal/compras_ia/adaptadores/catalogo"
	"pos/backend/internal/compras_ia/adaptadores/herramientas"
	iahttp "pos/backend/internal/compras_ia/adaptadores/http"
	ia "pos/backend/internal/compras_ia/servicio"
	contabilidaddisco "pos/backend/internal/contabilidad/adaptadores/disco"
	contabilidadhttp "pos/backend/internal/contabilidad/adaptadores/http"
	contimp "pos/backend/internal/contabilidad/adaptadores/impresora"
	contintegrados "pos/backend/internal/contabilidad/adaptadores/integrados"
	contabilidadsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	conttransf "pos/backend/internal/contabilidad/adaptadores/transferencias"
	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	contabilidad "pos/backend/internal/contabilidad/servicio"
	fiscalhttp "pos/backend/internal/fiscal/adaptadores/http"
	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	fiscalusuarios "pos/backend/internal/fiscal/adaptadores/usuarios"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/hardware"
	hwcobrocc "pos/backend/internal/hardware/adaptadores/cobrocc"
	hwcont "pos/backend/internal/hardware/adaptadores/contabilidad"
	hwfiscal "pos/backend/internal/hardware/adaptadores/fiscal"
	hardwarehttp "pos/backend/internal/hardware/adaptadores/http"
	hwofertas "pos/backend/internal/hardware/adaptadores/ofertas"
	hwpos "pos/backend/internal/hardware/adaptadores/pos"
	hwtiemporeal "pos/backend/internal/hardware/adaptadores/tiemporeal"
	hwservicio "pos/backend/internal/hardware/servicio"
	ofertasazar "pos/backend/internal/ofertas/adaptadores/azar"
	ofertascatalogo "pos/backend/internal/ofertas/adaptadores/catalogo"
	ofertashttp "pos/backend/internal/ofertas/adaptadores/http"
	ofertasimp "pos/backend/internal/ofertas/adaptadores/impresora"
	ofertaspagos "pos/backend/internal/ofertas/adaptadores/pagos"
	ofertassqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	ofertasusuarios "pos/backend/internal/ofertas/adaptadores/usuarios"
	ofertasventas "pos/backend/internal/ofertas/adaptadores/ventas"
	ofdom "pos/backend/internal/ofertas/dominio"
	ofertas "pos/backend/internal/ofertas/servicio"
	pagosfalso "pos/backend/internal/pagos/adaptadores/falso"
	pagoshttp "pos/backend/internal/pagos/adaptadores/http"
	pagosmanual "pos/backend/internal/pagos/adaptadores/manual"
	"pos/backend/internal/pagos/adaptadores/mercadopago"
	pagosofertas "pos/backend/internal/pagos/adaptadores/ofertas"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagos "pos/backend/internal/pagos/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	posfiscal "pos/backend/internal/pos/adaptadores/fiscal"
	poshttp "pos/backend/internal/pos/adaptadores/http"
	posimp "pos/backend/internal/pos/adaptadores/impresora"
	posofertas "pos/backend/internal/pos/adaptadores/ofertas"
	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	posdom "pos/backend/internal/pos/dominio"
	pos "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/atajos"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/configuracion"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/diagnostico"
	"pos/backend/internal/shared/diagnostico/adaptadores/linux"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/tiemporeal"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/internal/shared/web"
)

// version se fija al compilar con -ldflags "-X main.version=…".
var version = "dev"

// tiempoApagado es el tope del apagado ordenado.
const tiempoApagado = 10 * time.Second

// tickOutbox es cada cuánto el worker del outbox revisa la cola.
const tickOutbox = time.Second

// tickCobrosQR es cada cuánto se consultan los cobros con QR abiertos.
const tickCobrosQR = 2 * time.Second

// tickCobrosRecibidos es el pulso del poller de cobros recibidos (cada cuenta
// respeta su intervalo configurado entre 30 y 60 s).
const tickCobrosRecibidos = time.Second

// tickOfertas es cada cuánto se mira si empezó a regir una comisión con fecha (RN-31).
const tickOfertas = time.Minute

// msjAvisoSinPIN se registra al arrancar si el Dueño no tiene PIN.
const msjAvisoSinPIN = "Falta configurar el PIN del Dueño: corré pos-server dueno-pin"

// Subcomandos CLI y acciones RN-21 del ciclo de vida del sistema.
const (
	subcomandoDuenoPIN          = "dueno-pin"
	subcomandoRestaurarBackup   = "restaurar-backup"
	subcomandoVersion           = "version"
	subcomandoCrearBackup       = "crear-backup"
	subcomandoActualizarGuardia = "actualizar-guardia"
	subcomandoRevisarModoARCA   = "revisar-modo-arca"

	AccionRestaurarBackup      = "RESTAURAR_BACKUP"
	AccionBackupCreado         = "BACKUP_CREADO"
	AccionActualizacionSistema = "ACTUALIZACION_SISTEMA"
	AccionVolverAtras          = "VOLVER_ATRAS"
)

// txtUso es la ayuda de los subcomandos.
const txtUso = "Uso: pos-server [version | dueno-pin [restablecer] | crear-backup | restaurar-backup [--volver-atras] <archivo> | actualizar-guardia ... | revisar-modo-arca | llm-clave [borrar] | prueba-impresora [cajon] | diagnostico [imprimir] | firma-clave nueva | firmar-paquete <paquete> | verificar-paquete <paquete> <firma> | homologacion --dir D --cert C --clave K --cuit N --pv P ...]"

// relojSorteo y azarSorteo son el reloj y el azar del sorteo (RN-32); las pruebas los cambian por falsos. Una venta
// participa por su hora de confirmación, no por relojSorteo.
var (
	relojSorteo reloj.Reloj  = reloj.Sistema{}
	azarSorteo  ofertas.Azar = ofertasazar.Sistema{}
)

// alCerrarBase es solo para las pruebas: se llama justo antes de cerrar la base.
var alCerrarBase func()

func main() {
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	var err error
	switch {
	case len(os.Args) < 2:
		// El registro del servidor pasa a ser también el global: lo que los módulos escriben con slog.Warn y
		// parecidos sale con el filtro de secretos y en el formato configurado (auditoría 2026-12-26, B-028).
		err = run(ctx, os.Getenv, os.Stderr, nil, slog.SetDefault)
	case len(os.Args) == 2 && os.Args[1] == subcomandoVersion:
		_, err = fmt.Fprintln(os.Stdout, version)
	case len(os.Args) == 2 && os.Args[1] == subcomandoDuenoPIN:
		err = runDuenoPIN(ctx, os.Getenv, nuevoLectorTerminal(os.Stdin, os.Stderr), os.Stdout, os.Stderr)
	case len(os.Args) == 3 && os.Args[1] == subcomandoDuenoPIN && os.Args[2] == argRestablecer:
		err = runRestablecerPIN(ctx, os.Getenv, nuevoLectorTerminal(os.Stdin, os.Stderr), os.Stdout, os.Stderr)
	case len(os.Args) == 2 && os.Args[1] == subcomandoCrearBackup:
		err = runCrearBackup(ctx, os.Getenv, nuevoLectorTerminal(os.Stdin, os.Stderr), os.Stdout, os.Stderr)
	case len(os.Args) >= 2 && os.Args[1] == subcomandoRestaurarBackup:
		err = runRestaurarBackup(ctx, os.Getenv, nuevoLectorTerminal(os.Stdin, os.Stderr), os.Args[2:], os.Stdout, os.Stderr)
	case len(os.Args) >= 2 && os.Args[1] == subcomandoActualizarGuardia:
		err = runActualizarGuardia(ctx, os.Getenv, nuevoLectorTerminal(os.Stdin, os.Stderr), os.Args[2:], os.Stdout, os.Stderr)
	case len(os.Args) >= 2 && os.Args[1] == subcomandoFirmaClave:
		err = runFirmaClave(ctx, os.Getenv, nuevoLectorTerminal(os.Stdin, os.Stderr), os.Args[2:], os.Stdout, os.Stderr)
	case len(os.Args) >= 2 && os.Args[1] == subcomandoFirmarPaquete:
		err = runFirmarPaquete(ctx, os.Getenv, nuevoLectorTerminal(os.Stdin, os.Stderr), os.Args[2:], os.Stdout, os.Stderr)
	case len(os.Args) >= 2 && os.Args[1] == subcomandoVerificarPaquete:
		err = runVerificarPaquete(os.Args[2:], os.Stdout, os.Stderr)
	case len(os.Args) == 2 && os.Args[1] == subcomandoRevisarModoARCA:
		err = runRevisarModoARCA(ctx, os.Getenv, os.Stderr)
	case len(os.Args) >= 2 && os.Args[1] == subcomandoLLMClave:
		err = runLLMClave(ctx, os.Getenv, nuevoLectorTerminal(os.Stdin, os.Stderr), os.Args[2:], os.Stdout, os.Stderr)
	case len(os.Args) >= 2 && os.Args[1] == subcomandoPruebaImpresora:
		err = runPruebaImpresora(ctx, os.Getenv, nuevoLectorTerminal(os.Stdin, os.Stderr), os.Args[2:], os.Stdout, os.Stderr)
	case len(os.Args) >= 2 && os.Args[1] == subcomandoDiagnostico:
		if codigo := runDiagnostico(ctx, os.Getenv, os.Args[2:], linux.Nuevo(), cargaSintetica{}, reloj.Sistema{}, os.Stdout, os.Stderr); codigo != 0 {
			parar()
			os.Exit(codigo)
		}
	case len(os.Args) >= 2 && os.Args[1] == subcomandoHomologacion:
		// Único lugar que arma los clientes reales de homologación para el subcomando (ADR 0049).
		err = runHomologacion(ctx, os.Args[2:], os.Getenv, os.Stdout, os.Stderr,
			puertosARCA(arcaHomologacion))
	default:
		if extra, ok := subcomandoExtra(os.Args[1:]); ok { // solo con -tags e2e
			err = extra(ctx, os.Getenv, os.Stdout, os.Stderr)
			break
		}
		fmt.Fprintln(os.Stderr, txtUso)
		err = errors.New("argumentos desconocidos")
	}
	parar()
	if err != nil {
		os.Exit(1)
	}
}

// puertosARCA arma los puertos de ARCA según el modo: único lugar que llama a wsaaDe y wsfeDe (el servidor y el
// subcomando homologacion, ADR 0049; homologacion.go no importa los clientes reales).
func puertosARCA(modo string) puertosHomologacion {
	u1, u2 := urlsARCA(modo)
	return puertosHomologacion{wsaa: wsaaDe(modo), wsfe: wsfeDe(modo), urlWSAA: u1, urlWSFE: u2}
}

// run arranca el servidor y bloquea hasta que ctx se cancela (apagado ordenado).
// listo, si no es nil, recibe la dirección real en la que quedó escuchando.
// No crea carpetas: eso es de la instalación.
//
// global recibe el registro del servidor apenas se arma. Solo main lo pasa (slog.SetDefault), para que sea también el
// registro global del proceso; las pruebas no, porque levantan varios servidores a la vez y se lo pisarían.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer, listo func(addr string), global ...func(*slog.Logger)) error {
	cfg, err := config.Cargar(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "configuración inválida: %v\n", err)
		return err
	}

	modoARCA, err := arcaDe(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "configuración inválida: %v\n", err)
		return err
	}

	logger, err := registro.Nuevo(stderr, cfg.LogFormato, cfg.LogNivel)
	if err != nil {
		fmt.Fprintf(stderr, "no se pudo armar el registro: %v\n", err)
		return err
	}

	motivo := archivoNoArranca(getenv)
	logger = slog.New(anotadorNoArranca{Handler: logger.Handler(), archivo: motivo})
	for _, poner := range global {
		poner(logger)
	}

	// El puerto primero: si ya hay otro pos-server, este no toca la base ni retoma su trabajo (ADR 0039 y 0083). Hasta
	// Serve, los pedidos esperan en la cola del sistema.
	ln, err := servidor.Escuchar(cfg.Direccion)
	if err != nil {
		logger.Error("no arranca: no se pudo escuchar", "direccion", cfg.Direccion, "error", err)
		return err
	}
	defer ln.Close()

	// «Recuperar una copia» de la pantalla: se instala acá, antes de abrir la base y de leer la configuración (que
	// también viene en la copia).
	if err := aplicarRestauracionPendiente(ctx, cfg, modoARCA, logger, time.Now()); err != nil {
		registrarNoArranca(logger, err)
		return err
	}
	if err := revisarDespuesDeRestaurar(cfg, logger); err != nil {
		registrarNoArranca(logger, err)
		return err
	}

	features, err := flags.Cargar(filepath.Join(cfg.DirConfig, "features.json"))
	if err != nil {
		logger.Error("no arranca: feature flags inválidos", "error", err)
		return err
	}
	// Las llaves se leen de acá en cada uso: lo que se guarda en Configuración rige al instante (propuesta 0149).
	vigentes := flags.NuevoVigente(features)
	redondeoVigente := func() dinero.Centavos { return dinero.Centavos(vigentes.Actual().RedondeoPrecioMultiploCentavos) }

	// Teclado de la caja (T-PC1-11): umbral del lector entre 1 y 500 ms (10.5);
	// config/atajos.json: sin archivo, el mapa por defecto; inválido, no
	// arranca nombrando la acción (RF-27).
	if err := atajos.ValidarUmbral(features.LectorUmbralMs); err != nil {
		logger.Error("no arranca: lector_umbral_ms inválido", "error", err)
		return err
	}
	mapaAtajos, err := cargarAtajos(filepath.Join(cfg.DirConfig, "atajos.json"), logger)
	if err != nil {
		return err
	}

	// config/ia.json: sin archivo, valores por defecto; inválido, no arranca.
	cfgIA, err := ia.CargarConfig(filepath.Join(cfg.DirConfig, "ia.json"))
	if err != nil {
		logger.Error("no arranca: configuración de la IA inválida", "error", err)
		return err
	}

	// Impresora y comercio (T-PC1-17): sin archivo, valores por defecto;
	// inválidos, no arranca.
	cfgImpresora, err := hwservicio.CargarConfigImpresora(filepath.Join(cfg.DirConfig, "impresora.json"))
	if err != nil {
		logger.Error("no arranca: impresora.json inválido", "error", err)
		return err
	}
	comercio, err := hwservicio.CargarComercio(filepath.Join(cfg.DirConfig, "comercio.json"))
	if err != nil {
		logger.Error("no arranca: comercio.json inválido", "error", err)
		return err
	}

	cfgCobrosRecibidos, err := pagos.CargarConfigCobrosRecibidos(filepath.Join(cfg.DirConfig, "cobros_recibidos.json"))
	if err != nil {
		logger.Error("no arranca: cobros_recibidos.json inválido", "error", err)
		return err
	}
	cfgSalud, err := cargarConfigSalud(filepath.Join(cfg.DirConfig, "salud.json"))
	cfgSalud = oPorDefecto(cfgSalud, err, "salud.json", contabilidaddominio.ConfigSaludPorDefecto(), logger)
	var cobrosVigentes atomic.Pointer[pagosdominio.ConfigCobrosRecibidos]
	cobrosVigentes.Store(&cfgCobrosRecibidos)

	cfgRentabilidad, err := cargarConfigRentabilidad(filepath.Join(cfg.DirConfig, "rentabilidad.json"))
	cfgRentabilidad = oPorDefecto(cfgRentabilidad, err, "rentabilidad.json", posdom.ConfigRentabilidadPorDefecto(), logger)
	cfgCombos, err := cargarConfigCombos(filepath.Join(cfg.DirConfig, "combos.json"))
	cfgCombos = oPorDefecto(cfgCombos, err, "combos.json", ofdom.ConfigCombosPorDefecto(), logger)
	cfgBalanza, err := cargarConfigBalanza(filepath.Join(cfg.DirConfig, "balanza.json"))
	if err != nil {
		logger.Error("no arranca: balanza.json inválido", "error", err)
		return err
	}
	if err := verificarRutaBalanza(cfgBalanza, cfg.DirSecretos, cfg.DirConfig); err != nil {
		logger.Error("no arranca: balanza.json apunta a una carpeta que no se puede usar", "error", err)
		return err
	}

	cfgImportador := catalogodom.ConfigImportadorPorDefecto()
	rutaImportador := filepath.Join(cfg.DirConfig, "importador_starpos.json")
	if _, err := os.Stat(rutaImportador); err == nil {
		cfgImportador, err = catalogo.CargarConfigImportador(rutaImportador)
		if err != nil {
			logger.Error("no arranca: configuración del importador StarPOS inválida", "error", err)
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		logger.Error("no arranca: no se pudo leer la configuración del importador StarPOS", "error", err)
		return err
	}

	// Carpetas, base (abierta y migrada), clave de datos y Dueño antes de
	// escuchar: si algo falla, no arranca.
	ini, err := inicializar(ctx, cfg, logger)
	if err != nil {
		registrarNoArranca(logger, err)
		return err
	}
	base := ini.base
	// Un apagón durante un backup o una restauración deja copias sin cifrar (RNF-04): se borran las abandonadas.
	limpiarTemporales := func() {
		if n, err := backups.LimpiarTemporales(cfg.DirDatos, cfg.DirBackups, time.Now()); err != nil {
			logger.Warn("no se pudieron borrar todos los temporales de backup", "error", err)
		} else if n > 0 {
			logger.Info("temporales de backup abandonados borrados", "cantidad", n)
		}
	}
	limpiarTemporales()
	// Los de un apagón reciente todavía no tienen la hora que los da por abandonados: otra pasada más tarde.
	repaso := time.AfterFunc(2*time.Hour, limpiarTemporales)
	defer repaso.Stop()
	// Sin PIN arranca igual; las acciones que lo piden se rechazan.
	if !ini.dueno.TienePIN {
		logger.Warn(msjAvisoSinPIN)
	}
	// Apagado: primero el servidor, después el worker y al final la base
	// (también si algo falla).
	baseCerrada := false
	cerrarBase := func() error {
		if baseCerrada {
			return nil
		}
		baseCerrada = true
		if alCerrarBase != nil {
			alCerrarBase()
		}
		if err := base.Cerrar(); err != nil {
			logger.Error("no se pudo cerrar la base de datos", "error", err)
			return err
		}
		return nil
	}
	defer cerrarBase()
	// Toda tarea de fondo se anota acá al arrancarla. Se paran en orden inverso: lo anotado último para primero. Este
	// defer corre antes que cerrarBase, también si el arranque falla a mitad de camino.
	tareas := &tareasDeFondo{log: logger}
	defer tareas.parar()

	// Entorno de ARCA: un modo incompatible con la base corta el arranque (T-PC6-16).
	if err := verificarEntornoARCA(ctx, base, modoARCA, logger); err != nil {
		registrarNoArranca(logger, err)
		return err
	}

	// Outbox: los servicios publican en esta cola; los manejadores se
	// registran más abajo, antes de RecuperarHuerfanos y del worker.
	cola := outbox.Nuevo(base, reloj.Sistema{}, logger)

	// Catálogo antes que la IA: el lector de la IA lee por su servicio.
	svcCatalogo := catalogo.NuevoConConfig(base, catalogosqlite.NuevoRepositorio(base), reloj.Sistema{}, ini.auditoria, cfgImportador)
	fuentesEAN, fotosEAN := fuentesEANDe(cfg.EAN)
	svcCatalogo.FijarFuentesEAN(fuentesEAN...)
	svcCatalogo.FijarFuentesFoto(fuentesFotoDe(cfg.EAN)...)
	if fotosEAN != nil {
		svcCatalogo.FijarDescargadorFotoEAN(fotosEAN)
	}
	svcCatalogo.FijarComercio(comercio.NombreFantasia) // T-PC6-02: encabezado del pedido al proveedor (RF-90)
	logger.Info("consulta EAN", "modo", cfg.EAN)
	// Fotos de productos (RF-56): carpeta propia (se crea al guardar la primera, 10.1), fuera del backup (ADR 0053).
	dirFotos := filepath.Join(cfg.DirDatos, "fotos")
	svcCatalogo.FijarArchivosFoto(catalogofotos.Nuevo(dirFotos))
	// Boletas que manda quien compra (RF-78, ADR 0152): también fuera del backup.
	svcCatalogo.FijarArchivosBoletas(catalogofotos.NuevoBoletas(filepath.Join(cfg.DirDatos, "boletas-encargadas")))
	// Aumento por % y costo + margen (RF-40, T-PC1-20).
	svcCatalogo.ConRedondeoVigente(redondeoVigente)
	// Alerta de costo (RF-72, T-PC5-09): suba que dispara la alerta; <= 0 la apaga.
	svcCatalogo.FijarAlertaCosto(dinero.PuntosBasicos(features.AlertaCostoPB))
	// Fotos de boletas (RF-41, ADR 0057): carpeta propia 0700 (se crea al guardar la primera), fuera del backup.
	discoBoletas := boletasdisco.ParaServicio(boletasdisco.Nuevo(cfg.DirDatos))
	// Archivos de listas de corredores (RF-17, T-PC6-01): <POS_DIR_DATOS>/listas/, 0700, fuera del backup.
	discoListas := boletasdisco.ParaServicio(boletasdisco.NuevoListas(cfg.DirDatos))
	svcCatalogo.ConBusquedaVigente(func() catalogo.ConfigBusqueda {
		b := vigentes.Actual().Busqueda
		return catalogo.ConfigBusqueda{Tolerante: b.Tolerante, DiasMasVendidos: b.DiasMasVendidos}
	})

	// Ofertas (T-PC5-01, RF-14, RN-25): el margen mínimo por defecto sale del flag oferta_margen_minimo_pb.
	svcOfertas := ofertas.Nuevo(base, ofertassqlite.NuevoRepositorio(base), ofertascatalogo.Nuevo(svcCatalogo),
		reloj.Sistema{}, ini.auditoria, ofertasusuarios.Nuevo(ini.usuarios), dinero.PuntosBasicos(features.OfertaMargenMinimoPB))
	svcCatalogo.ConOfertasVigentes(catalogoofertas.Nuevo(svcOfertas))  // T-NUE-80: la oferta en la ficha del producto
	svcCatalogo.ConAlCambiarPrecios(catalogoofertas.Nuevo(svcOfertas)) // RN-25: apaga la que queda bajo el costo
	svcOfertas.ConComercio(comercio.NombreFantasia)                    // T-PC5-03: encabezado del cartel A4 (RF-16)

	// IA (compras_ia): antes de escuchar, para no dejar el listener abierto si falla.
	modelosIA := ia.CargarModelos(filepath.Join(cfg.DirConfig, ia.ArchivoModelos), cfgIA, logger)
	svcIA, err := armarIA(ctx, ini, cfg.LLM, cfgIA, modelosIA, func() bool { return vigentes.Actual().IAModuleEnabled }, lectorcat.NuevoLector(svcCatalogo), lectorcat.NuevoFotos(svcCatalogo),
		lectorcat.NuevoBoleta(svcCatalogo), discoBoletas, lectorcat.NuevoLista(svcCatalogo), discoListas, logger)
	if err != nil {
		logger.Error("no arranca: no se pudo preparar la IA", "error", err)
		return err
	}
	svcIA.PurgarBoletas(ctx) // fotos leídas hace más de 24 horas y sin compra
	svcIA.PurgarListas(ctx)  // archivos de listas leídos hace más de 24 horas y sin guardar

	// Contabilidad (T-PC1-09, T-PC1-10, T-PC1-15): turno de caja, Más usados y
	// clientes / cuenta corriente (ADR 0011, 10.5). Con mas_usados inválido no
	// arranca (RNF-10).
	svcContabilidad, err := contabilidad.NuevoConFlags(base, contabilidadsqlite.NuevoRepositorio(base),
		contabilidadsqlite.NuevoVentas(), reloj.Sistema{}, ini.auditoria, features.MasUsados, features.FiadoEnabled)
	if err != nil {
		logger.Error("no arranca: configuración de mas_usados inválida", "error", err)
		return err
	}
	svcContabilidad.ConPIN(ini.usuarios)
	// Movimientos y cierres de caja (T-PC1-18): pulso e impresos por el outbox.
	svcContabilidad.ConOutbox(cola)
	// Búsqueda (RF-87, RNF-01, I1 de PC-6): «más vendidos» se calcula al abrir el turno y al
	// arrancar (antes de escuchar), no dentro de la primera búsqueda. Con plazo; si falla, solo log.
	svcContabilidad.ConAlAbrirTurno(func(ctx context.Context, turnoID int64) error {
		return precalentarBusqueda(ctx, svcCatalogo, turnoID, logger)
	})
	var turnoAlArrancar int64
	if t, err := svcContabilidad.TurnoAbierto(ctx); err != nil {
		logger.Error("no se pudo leer el turno abierto para precalentar la búsqueda", "error", err)
	} else if t != nil {
		turnoAlArrancar = t.ID
	}
	_ = precalentarBusqueda(ctx, svcCatalogo, turnoAlArrancar, logger)
	// Backup del Cierre Z (RN-07, RF-25, T-PC4-03): el backup local se crea después del commit del Z y se anota;
	// con Drive conectado entra en la cola de subida (worker propio, no el outbox).
	// La frase del Dueño se carga una vez (ADR 0063); sin frase deja rastro SIN_FRASE.
	cifradorDrive, err := cifrado.NuevoCifrador(ini.clave)
	if err != nil {
		logger.Error("no arranca: no se pudo preparar el cifrado de Drive", "error", err)
		return err
	}
	secretosDrive := backupssqlite.NuevoSecretos(cifradorDrive)
	drive := driveDe(cfg.Drive, cfg.DirDatos, base, secretosDrive)
	cajaPC, err := idCajaPC(ctx, base)
	if err != nil {
		logger.Error("no arranca: no se pudo leer la caja", "error", err)
		return err
	}
	svcBackups := backupsservicio.Nuevo(backupsservicio.Deps{
		Base: base, Reloj: reloj.Sistema{}, Auditoria: ini.auditoria, Autorizador: ini.usuarios,
		Repo: backupssqlite.NuevoRepositorio(), Secretos: secretosDrive, Auth: drive.auth, Archivos: drive.archivos,
		Frase: backupssqlite.NuevoFrase(cifradorDrive),
		CrearPaquete: func(ctx context.Context, cf *cifrado.ClaveFrase, turnoID int64) (string, error) {
			return backups.CrearConClave(ctx, configBackup(cfg), ini.clave, cf, turnoID)
		},
		AnotarPrueba: func(ahora time.Time) error { return backups.RegistrarRestauracionPrueba(cfg.DirDatos, ahora) },
		DirBackups:   cfg.DirBackups, DuenoID: ini.dueno.ID, DispositivoID: cajaPC, Logger: logger,
		SondeoAutomatico: true, InvalidarToken: drive.invalidar,
	})
	logger.Info("Drive", "modo", cfg.Drive)
	svcContabilidad.ConBackup(svcBackups.BackupCierreZ)

	// Pagos (T-PC1-23): CUITs de monotributo, cuentas de cobro Manual y terminal.
	cifradorPagos, err := cifrado.NuevoCifrador(ini.clave)
	if err != nil {
		logger.Error("no arranca: no se pudo preparar el cifrado de pagos", "error", err)
		return err
	}
	repoPagos := pagossqlite.NuevoRepositorio(base).ConCifrador(cifradorPagos)
	difusor := tiemporeal.NuevoDifusor()
	// Cambiar de persona, salir, dar de baja a alguien o vencer el Dueño corta el WebSocket de ese celular.
	ini.usuarios.AlCambiarCelular(difusor.CerrarDispositivo)
	limiteMP := pagos.NuevoControlLimiteMP()
	ventanaQR := configQR(features).Ventana
	svcPagos := pagos.Nuevo(base, repoPagos, pagosusuarios.Nuevo(ini.usuarios), reloj.Sistema{}, ini.auditoria).
		ConTerminal(terminalDe(cfg)).ConMercadoPago(cuentasMPDe(cfg.MP)).ConOrdenesMP(ordenesMPDe(cfg.MP)).ConPagosMP(pagosMPDe(cfg.MP)).
		ConPoint(pointDe(cfg.MP)).
		ConComisionInformada(pagosdominio.ConfigComisionInformada{Dias: cfgRentabilidad.ComisionAvisoDias,
			Pagos: cfgRentabilidad.ComisionAvisoPagos, DiferenciaPB: cfgRentabilidad.ComisionAvisoPB}).
		ConVentanaVinculo(pagosdominio.VentanaVinculo{Antes: ventanaQR.Antes, Despues: ventanaQR.Despues, TicketMax: ventanaQR.TicketMax}).
		ConAvisadorCobros(difusor).ConControlLimiteMP(limiteMP).
		ConConfigCobrosRecibidos(func() pagosdominio.ConfigCobrosRecibidos { return *cobrosVigentes.Load() }).
		// Facturación de cobros recibidos (T-PC3-11, ADR 0047): el evento va por el outbox; el tope de RN-09 se congela al publicar.
		ConFacturacionCobros(cola, func(context.Context, db.Ejecutor) (dinero.Centavos, error) {
			return dinero.Centavos(features.ArcaTopeConsumidorFinalCentavos), nil
		}, fiscaldominio.ExigeIdentificacion)
	logger.Info("Mercado Pago", "modo", cfg.MP)
	logger.Info("terminal tarjeta", "modo", cfg.Terminal)

	// Fiscal (T-PC3-01): datos fiscales, certificados y TA de WSAA según POS_ARCA.
	repoFiscal := fiscalsqlite.NuevoRepositorio(base, cifradorPagos)
	puertosFiscales := puertosARCA(modoARCA)
	taFiscal := fiscalservicio.NuevoProveedorTA(base, repoFiscal, puertosFiscales.wsaa, reloj.Sistema{}, modoARCA)
	// Lo primero que se anota es lo último que se para: un permiso de ARCA ya emitido se guarda antes de cerrar la base.
	tareas.anotar("permiso de ARCA", taFiscal.Esperar)
	svcFiscal := fiscalservicio.Nuevo(base, repoFiscal, fiscalusuarios.Nuevo(ini.usuarios), reloj.Sistema{}, ini.auditoria).ConTA(taFiscal)
	// Un único cliente WSFE para la emisión (T-PC3-03) y el refresco diario de condiciones IVA (T-PC3-05, dec. 8).
	clienteWSFE := fiscalservicio.NuevoClienteWSFE(base, repoFiscal, taFiscal, puertosFiscales.wsfe)
	condicionesIVA := fiscalservicio.NuevasCondiciones(base, clienteWSFE, reloj.Sistema{})
	tareas.anotar("refresco de condiciones IVA", condicionesIVA.Esperar) // puede pedir un permiso de ARCA
	tareas.anotar("búsqueda de fotos", svcCatalogo.CerrarBusquedaFotos)
	svcFiscal.ConCondiciones(condicionesIVA)
	urlWSAA, urlWSFE := urlsARCA(modoARCA)
	logger.Info("ARCA", "modo", modoARCA, "wsaa", urlWSAA, "wsfe", urlWSFE)

	// Caja / POS (T-PC1-10, T-PC1-15, T-PC1-16, T-PC1-23): ticket en curso, escaneo,
	// agrupación, alta rápida, cliente asignado al ticket y cobro en efectivo/digital/fiado.
	adaptCont := poscont.Nuevo(svcContabilidad)
	svcPOS := pos.NuevoCompleto(base, possqlite.NuevoRepositorio(base), adaptCont,
		poscat.Nuevo(svcCatalogo), adaptCont, adaptCont, posusuarios.Nuevo(ini.usuarios),
		cola, reloj.Sistema{}, ini.auditoria, features.AgruparEscaneos, features.FiadoEnabled,
		features.ImpresionModo, features.ImpresionDefault).ConPagos(pospagos.Nuevo(svcPagos)).
		ConCoordinadorCuentaMP(limiteMP)
	svcPagos.ConAlReconectarMP(func(cuentaID int64) {
		svcPOS.CuentaReconectada(cuentaID)
		svcContabilidad.CuentaReconectada(cuentaID)
	})
	// RN-31: la oferta por categoría mira la comisión más alta y vuelve a mirarse cuando cambia.
	svcOfertas.ConComisiones(ofertaspagos.Nuevo(svcPagos))
	svcPagos.ConAlCambiarComisiones(pagosofertas.Nuevo(svcOfertas))
	// RN-25 y RN-31: las que ya estaban bajo el costo se apagan, y los que no cumplen salen, antes de atender. Si falla se
	// arranca igual: al leerlas tampoco rigen. Va con la comisión ya cableada.
	if err := svcOfertas.RevisarTodas(ctx); err != nil {
		logger.Error("no se pudieron revisar las ofertas", "error", err)
	}
	svcPOS.ConOfertas(posofertas.Nuevo(svcOfertas))                                                     // T-PC5-01: ofertas en la línea de venta
	svcPOS.ConComisiones(pospagos.Nuevo(svcPagos), cfgRentabilidad)                                     // T-PC5-06: rentabilidad neta y mapa (RF-22, RN-26)
	svcOfertas.ConVentas(ofertasventas.Nuevo(svcPOS), cfgCombos)                                        // T-PC5-12: combos sugeridos y resultado de ofertas (RF-85)
	svcOfertas.ConPublicacion(ofertassqlite.NuevoRepositorio(base), ofertascatalogo.Nuevo(svcCatalogo)) // T-PC5-02: imagen de la oferta
	svcOfertas.ConDisenos(ofertassqlite.NuevoRepositorio(base))                                         // ADR 0089: diseños de la pieza
	svcOfertas.ConRedondeoPrecio(redondeoVigente)                                                       // RF-40: «Armar oferta con estos»
	// Sorteo con cupones (T-NUE-161, RF-100, RN-32): llaves vigentes; el premio sale como consumo interno.
	svcSorteos := ofertas.NuevoSorteos(ofertas.DepsSorteos{
		Base: base, Repo: ofertassqlite.RepositorioSorteos{}, Cat: ofertascatalogo.Nuevo(svcCatalogo), Reloj: relojSorteo,
		Aud: ini.auditoria, PIN: ofertasusuarios.Nuevo(ini.usuarios), Azar: azarSorteo, Cola: cola,
		Consumo: svcContabilidad, Ventas: ofertasventas.Nuevo(svcPOS),
		Config: func() ofertas.ConfigSorteos {
			f := vigentes.Actual()
			return ofertas.ConfigSorteos{Prendido: f.Sorteos, GratisPorDia: f.SorteoGratisPorDia}
		},
	})
	svcPOS.ConSorteos(posofertas.NuevoSorteos(svcSorteos), logger) // los números van en la transacción de la venta

	// Política de facturación (T-PC3-04, ADR 0040): una sola implementación (RN-01). Una clave desconocida corta el arranque.
	clavePolitica := features.PoliticaFacturacion
	if clavePolitica == "" {
		clavePolitica = fiscaldominio.ClavePoliticaDigitales
	}
	politicaFacturacion, err := fiscaldominio.NuevaPoliticaConReceptor(clavePolitica, features.ArcaCondicionIVAReceptorDefault)
	if err != nil {
		logger.Error("no arranca: politica_facturacion no es válida", "valor", clavePolitica)
		return fmt.Errorf("politica_facturacion %q no es válida: %w", clavePolitica, err)
	}
	// Reimpresión de una factura desde Alt+T (T-PC3-06): pertenencia y CAE del comprobante.
	svcPOS.ConComprobantes(posfiscal.Nuevo(svcFiscal))
	// Creación de los comprobantes PendienteCAE por pago (T-PC3-04): lee eventos del repartidor y de Alt+W; nunca llama a
	// ARCA. La misma instancia calcula los bloqueos de la Nota de Crédito (T-PC3-07, RF-38).
	// RN-23, ADR 0114: la factura automática de un cobro recibido la pide el Cierre Z; el worker la vuelve a controlar.
	manejadorFacturacion := fiscalservicio.NuevoManejadorFacturacion(base, politicaFacturacion, cola, reloj.Sistema{}).
		ConRevisorCobros(svcPagos)
	svcPagos.ConProyeccionTope(func(ctx context.Context, extra map[string]dinero.Centavos) ([]pagosdominio.AvisoTope, error) {
		ps, err := svcFiscal.ProyectarTope(ctx, extra)
		if err != nil {
			return nil, err
		}
		out := make([]pagosdominio.AvisoTope, 0, len(ps))
		for _, p := range ps {
			out = append(out, pagosdominio.AvisoTope{CUIT: p.CUIT, RazonSocial: p.RazonSocial,
				NivelAhora: string(p.NivelAhora), NivelDespues: string(p.NivelDespues)})
		}
		return out, nil
	})
	svcFiscal.ConFacturacionNC(manejadorFacturacion, cola).ConRevisorPagos(svcPagos)
	svcPOS.ConNotasCredito(posfiscal.Nuevo(svcFiscal))
	svcPOS.ConFacturacion(posfiscal.Nuevo(svcFiscal), clavePolitica).
		ConTopeReceptor(func() dinero.Centavos { return dinero.Centavos(features.ArcaTopeConsumidorFinalCentavos) },
			fiscaldominio.ExigeIdentificacion)

	// RN-23.3, RN-04: la transferencia de Alt+W se liga con su cobro recibido para no facturar dos veces la misma plata.
	svcContabilidad.ConVinculoCobros(func(ctx context.Context, tx db.Ejecutor, pagoID int64) error {
		_, err := svcPagos.VincularTransferenciaManual(ctx, tx, pagoID)
		return err
	})

	// «Hacer factura por este pago» en efectivo (ADR 0096): los mismos CUIT que ofrece la tecla C.
	svcContabilidad.ConCuitsFactura(func(ctx context.Context, q db.Ejecutor) ([]string, error) {
		cs, err := svcFiscal.CuitsParaFacturar(ctx, q)
		if err != nil {
			return nil, err
		}
		out := make([]string, 0, len(cs))
		for _, c := range cs {
			out = append(out, c.CUIT)
		}
		return out, nil
	})

	// Receptor del cobro de cuenta (Alt+W, T-PC3-12, RN-09, RN-11): tope de features, regla y validación de fiscal. La
	// caché de condiciones IVA se lee con la q de la transacción del cobro.
	svcContabilidad.ConReceptorCC(
		func() dinero.Centavos { return dinero.Centavos(features.ArcaTopeConsumidorFinalCentavos) },
		fiscaldominio.ExigeIdentificacion,
		func(ctx context.Context, q db.Ejecutor, r contabilidaddominio.ReceptorCC) error {
			conds, err := condicionesIVA.Listar(ctx, q)
			if err != nil {
				return err
			}
			ids := make([]int, 0, len(conds))
			for _, c := range conds {
				ids = append(ids, c.ID)
			}
			err = fiscaldominio.ValidarReceptor(fiscaldominio.Receptor{DocTipo: r.DocTipo, DocNro: r.DocNro,
				CondicionIVA: r.CondicionIVA}, ids)
			if forma, ok := errors.AsType[*fiscaldominio.ErrReceptor](err); ok {
				return contabilidaddominio.DatosInvalidos(forma.Mensaje)
			}
			return err
		})

	// Manejadores del outbox (T-PC1-17, ADR 0018): el repartidor de
	// VentaConfirmada y la impresora y el cajón. Se registran antes de
	// RecuperarHuerfanos; después, antes de escuchar, lo que quedó EN_PROCESO
	// vuelve a PENDIENTE (RNF-08) y arranca el worker.
	// Cobro con QR (T-PC2-03): flag y vencimiento rigen al instante.
	fiadoVigente := func() bool { return vigentes.Actual().FiadoEnabled }
	svcContabilidad.ConFlagsVigentes(func() flags.MasUsados { return vigentes.Actual().MasUsados }, fiadoVigente)
	svcPOS.ConFlagsVigentes(func() bool { return vigentes.Actual().AgruparEscaneos }, fiadoVigente)
	svcPOS.ConAvisoMonto(func() dinero.PuntosBasicos { return dinero.PuntosBasicos(vigentes.Actual().OfertaMontoAvisoPB) })
	// Plazo general del fiado (T-PC4-07, RF-86): rige al instante.
	svcContabilidad.ConPlazoFiado(func() int { return vigentes.Actual().FiadoPlazoDias })
	svcContabilidad.ConMasUsadosActivo(func() bool { return vigentes.Actual().MasUsadosActivo })
	// Lote y cupón en la tarjeta a mano (T-NUE-142, ADR 0132): rige al instante.
	svcContabilidad.ConControlarLotes(func() bool { return vigentes.Actual().ControlarLotes })
	svcPOS.ConControlarLotes(func() bool { return vigentes.Actual().ControlarLotes })
	// Aviso de retiro (T-NUE-130, RF-20): rige al instante.
	svcContabilidad.ConAvisoRetiro(func() dinero.Centavos { return dinero.Centavos(vigentes.Actual().EfectivoAvisoRetiroCentavos) })
	// T-PC6-04 (RF-19, RN-05): stock opcional; el interruptor global se lee en cada movimiento, sin reinicio.
	svcCatalogo.ConStockGlobal(func() bool { return vigentes.Actual().StockControlGlobal })
	svcContabilidad.ConStockGlobal(func() bool { return vigentes.Actual().StockControlGlobal })
	svcContabilidad.ConDescuentoMerma(func(ctx context.Context, tx db.Ejecutor, mermaID, productoID int64,
		tipo contabilidaddominio.TipoMerma, cantidad dinero.Milesimas) error {
		motivo := fmt.Sprintf("Merma %d", mermaID)
		if tipo == contabilidaddominio.TipoConsumoInterno {
			motivo = fmt.Sprintf("Consumo interno %d", mermaID)
		}
		return svcCatalogo.DescontarMermaTx(ctx, tx, mermaID, productoID, motivo, cantidad)
	})
	// T-AND2-05 (RN-29): una nota anotada sin conexión entra con su clave, en la misma transacción.
	svcCatalogo.ConNotasTurno(func(ctx context.Context, tx db.Ejecutor, texto string, cuando time.Time) error {
		_, err := svcContabilidad.CrearNotaTx(ctx, tx, texto, cuando)
		if e, ok := errors.AsType[*contabilidaddominio.Error](err); ok {
			return &catalogodom.Error{Codigo: e.Codigo, Mensaje: e.Mensaje}
		}
		return err
	})
	svcContabilidad.ConCancelarEspera(svcPOS.CancelarEsperaPorCierre) // T-NUE-20: el Cierre Z cancela los tickets en espera
	svcContabilidad.ConFacturasCobros(func(ctx context.Context, tx db.Ejecutor, vistos []int64) (contabilidaddominio.FacturasCobros, error) {
		f, err := svcPagos.PedirFacturasDelCierre(ctx, tx, vistos)
		return contabilidaddominio.FacturasCobros{Pedidas: f.Pedidas, Retenidas: f.Retenidas, MontoCentavos: f.Monto}, err
	})
	svcPOS.ConStock(poscat.Nuevo(svcCatalogo))
	svcPOS.ConVentasSinSistema(pospagos.Nuevo(svcPagos), reloj.Sistema{}.Ahora()) // T-AND2-04 (RN-28)
	// T-DIS-22 (RF-12, ADR 0080): cada fuente de códigos se prende o apaga en Configuración, sin reinicio.
	svcCatalogo.FijarFuenteEANPrendida(func(fuente string) bool { return fuenteEANPrendida(vigentes.Actual(), fuente) })
	svcCatalogo.FijarDiasPrecioDesactualizado(func() int { return vigentes.Actual().PrecioDesactualizadoDias }) // T-PC6-05 (RF-45)
	svcPOS.ConCobroQR(pospagos.Nuevo(svcPagos), func() pos.ConfigQR { return configQR(vigentes.Actual()) }, difusor)
	svcPOS.ConVisor(difusor, func() bool { return vigentes.Actual().VisorClienteEnabled })
	// «Esperar transferencia» del cobro de cuenta (T-NUE-45, ADR 0102): la misma llave y ventana que la caja.
	svcContabilidad.ConTransferencias(conttransf.Nuevo(svcPagos), limiteMP, func() contabilidad.ConfigTransferencia {
		c := configQR(vigentes.Actual())
		return contabilidad.ConfigTransferencia{Integrado: c.Integrado, Antes: c.Ventana.Antes, Despues: c.Ventana.Despues, TicketMax: c.Ventana.TicketMax}
	}).ConAvisadorEsperas(difusor)
	// Cobro de cuenta con el QR de la caja (T-NUE-124, ADR 0128): la misma llave y el mismo vencimiento que en una venta.
	svcContabilidad.ConCobrosIntegrados(contintegrados.Nuevo(svcPagos), limiteMP, func() contabilidad.ConfigIntegrado {
		c := configQR(vigentes.Actual())
		return contabilidad.ConfigIntegrado{QR: c.Integrado, Vencimiento: c.Vencimiento}
	}, difusor)
	impresora, rutaImpresora := impresoraDe(cfg)
	// Facturas impresas y marca de entrega (T-PC3-06, RF-55): un solo adaptador sobre fiscal y el outbox.
	fuenteFacturas := hwfiscal.Nuevo(base, svcFiscal).EnEntorno(modoARCA)
	modHardware, err := hardware.Nuevo(hwservicio.Dependencias{
		Impresora:  impresora,
		Fuente:     hwpos.NuevaFuente(svcPOS),
		FuenteCaja: hwcont.NuevaFuente(svcContabilidad),
		Facturas:   fuenteFacturas,
		Entrega:    fuenteFacturas,
		Cobros:     hwcobrocc.Nueva(svcContabilidad, fuenteFacturas),
		Sorteos:    hwofertas.Nueva(svcSorteos),
		Avisador:   hwtiemporeal.NuevoAvisador(difusor),
		Comercio:   comercio,
		Config:     cfgImpresora,
		Reloj:      reloj.Sistema{},
		Log:        logger,
	})
	if err != nil {
		logger.Error("no arranca: no se pudo preparar la impresora", "error", err)
		return err
	}
	// Etiquetas de góndola a pedido (T-PC1-20, RF-15): la misma impresora
	// (y su mutex) que el outbox, sin ventana corta.
	impEtiquetas, err := hwservicio.NuevaImpresoraEtiquetas(impresora, cfgImpresora)
	if err != nil {
		logger.Error("no arranca: no se pudo preparar la impresión de etiquetas", "error", err)
		return err
	}
	svcCatalogo.FijarImpresoraEtiquetas(catalogoimp.NuevasEtiquetas(impEtiquetas))
	// Informe de ventas impreso a pedido (T-DIS-04, RF-64): misma impresora y ancho que las etiquetas.
	svcPOS.FijarImpresoraInforme(posimp.NuevoInforme(impEtiquetas))
	svcContabilidad.FijarImpresoraDeudores(contimp.NuevaDeudores(impEtiquetas))
	svcContabilidad.ConImpresoraMermas(contimp.NuevasMermas(impEtiquetas))
	// Carteles de ofertas como imagen (T-PC6-18, RF-16, ADR 0068): cola propia, una copia por Enviar, misma impresora.
	svcOfertas.ConCarteles(ofertassqlite.NuevoRepositorio(base), ofertasimp.NuevoCarteles(impEtiquetas))
	svcOfertas.ConModelosCartel(ofertascatalogo.Nuevo(svcCatalogo)) // T-DIS-14: modelos de cartel del Dueño (ADR 0078)
	// Exportación de PLU a la balanza (T-PC4-01, 10.4): destino real y manejador del outbox.
	if err := conectarBalanza(ctx, svcCatalogo, cola, cfgBalanza, cfg.DirDatos); err != nil {
		logger.Error("no arranca: no se pudo pedir la exportación de PLU", "error", err)
		return err
	}
	svcPOS.FijarFormatoBalanza(formatoBalanzaDe(features.BalanzaEAN))
	cola.Registrar(pos.EventoVentaConfirmada, pos.NuevoRepartidor(cola, reloj.Sistema{}, logger), outbox.Politica{})
	modHardware.Registrar(cola)
	// Emisión fiscal (T-PC3-03): un único cliente WSFE; sin CUIT, PV ni certificado no hace nada.
	emisor := fiscalservicio.NuevoEmisor(base, repoFiscal, clienteWSFE, reloj.Sistema{}).ConCondiciones(condicionesIVA)
	fiscalservicio.NuevoManejadorEmision(emisor).Registrar(cola)
	// Contingencia fiscal (T-PC3-08): listado, reenviar, descartar y destrabar bajo el candado de la emisión.
	svcFiscal.ConContingencia(emisor, manejadorFacturacion, cola)
	manejadorFacturacion.Registrar(cola)
	logger.Info("impresora", "ruta", rutaImpresora, "columnas", cfgImpresora.Columnas, "cajon_pin", cfgImpresora.CajonPin)

	// Sesión por dispositivo y WebSocket (T-PC1-08). El usuario es el operador del
	// dispositivo (Dueño o Cajero, T-PC4-02); el dispositivo de la auditoría sale de la sesión.
	addr := ln.Addr().String()
	// Se relee: Configuración lo cambia sin reiniciar. Sin archivo o ilegible, sin nombre.
	nombreLocal := func() string {
		c, err := hwservicio.CargarComercio(filepath.Join(cfg.DirConfig, "comercio.json"))
		if err != nil {
			return ""
		}
		return c.NombreFantasia
	}
	svcContabilidad.ConNombreComercio(nombreLocal)     // RF-58: encabezado del resumen del día
	svcOfertas.ConDatosLocal(func() (string, string) { // RF-57: saludo y dirección del mensaje de WhatsApp
		c, err := hwservicio.CargarComercio(filepath.Join(cfg.DirConfig, "comercio.json"))
		if err != nil {
			return "", ""
		}
		return c.NombreFantasia, c.Direccion
	})
	svcSesion := sesion.NuevoServicio(base, reloj.Sistema{}, ini.usuarios, ini.auditoria).ConNombreLocal(nombreLocal)
	// Configuración editable (T-PC1-24): todo rige al instante.
	var teclasVigentes atomic.Pointer[atajos.Mapa]
	teclasVigentes.Store(&mapaAtajos)
	svcConfig, err := armarConfiguracion(base, cfg.DirConfig, ini, vigentes, &teclasVigentes, &cobrosVigentes, svcPOS, modHardware, impEtiquetas,
		svcCatalogo, cola, cfg.DirDatos, cfg.DirSecretos)
	if err != nil {
		logger.Error("no arranca: no se pudo preparar la configuración", "error", err)
		return err
	}
	// Avisos de salud y resumen diario (RF-75, RF-58, T-PC4-04): solo lectura, sin salir a la red.
	svcContabilidad.ConSalud(contabilidaddisco.Statfs{}, cfg.DirDatos, fuenteBackupsSalud{svc: svcBackups},
		fuenteFiscalSalud{svc: svcFiscal}, cfgSalud).ConPruebaRestauracion(pruebaRestauracionSalud{dirDatos: cfg.DirDatos})
	conectarPrimerUso(svcConfig, svcCatalogo, svcContabilidad)
	svcContabilidad.ConAvisosExtra(avisosCuentasMP(svcPagos), avisosTopeSinCargar(svcFiscal), avisosComision(svcPagos))
	// Asistente IA de consultas (T-PC5-10, RF-82, RN-24): funciones de lectura sobre los servicios ya armados.
	svcAsistente, err := armarAsistente(ini, cfg.LLM, cfgIA, vigentes, modelosIA,
		herramientas.Dependencias{Informes: svcPOS, Buscador: svcPOS, Catalogo: svcCatalogo, Compras: svcCatalogo,
			Ofertas: svcOfertas, Cobros: svcPagos, Turnos: svcContabilidad, Reloj: reloj.Sistema{},
			Etiquetas: svcCatalogo, OfertasBorrador: svcOfertas, Reposiciones: svcCatalogo, Boletas: svcIA, // T-PC6-09, RF-83
			Vencimientos: svcCatalogo, Agenda: svcCatalogo, Mermas: svcContabilidad, Deudores: svcContabilidad, // T-NUE-156
			Topes: svcFiscal, Cuentas: svcPagos},
		svcOfertas, svcIA, logger)
	if err != nil {
		logger.Error("no arranca: no se pudo preparar el asistente", "error", err)
		return err
	}
	svcOfertas.ConRedactor(svcAsistente) // T-NUE-34: título de los combos sugeridos
	// Confirmar una recuperación apaga el servidor de forma ordenada; systemd lo vuelve a levantar y ahí se instala.
	ctx, detener := context.WithCancel(ctx)
	defer detener()
	recuperador := nuevoRecuperador(cfg, ini, svcBackups, modoARCA, logger, detener)
	defer recuperador.descartar()
	sisDiag, rutasDiag := rutasDiagnostico(cfg)
	svcContabilidad.ConImpresora(impresoraSalud{sis: sisDiag, ruta: cfg.Impresora}) // T-NUE-22
	// En desarrollo y pruebas (impresora simulada) la hora no se controla.
	if cfg.Impresora != "falso" {
		svcContabilidad.ConReloj(func(ctx context.Context) (bool, bool) { return diagnostico.HoraConfirmada(ctx, sisDiag) })
	}
	// Celulares (T-AND1-01): la PC los administra; ellos entran por su propio listener (celulares.go).
	celulares := nuevaEntradaCelulares(cfg, logger)
	diagPantalla := &diagnosticoPantalla{celulares: celulares, sis: sisDiag, rutas: rutasDiag, modoARCA: modoARCA, backups: svcBackups,
		fiscal: svcFiscal, pagos: svcPagos, limiteMP: limiteMP, impresor: impEtiquetas, reloj: reloj.Sistema{}, log: logger}
	genericos := catalogo.NuevosGenericos(svcCatalogo, catalogousuarios.Nuevo(ini.usuarios))
	conteos := catalogo.NuevosConteos(svcCatalogo, catalogousuarios.Nuevo(ini.usuarios))
	codigos := sesion.NuevosCodigos(reloj.Sistema{})
	svcCelulares := sesion.NuevoCelulares(base, reloj.Sistema{}, codigos, ini.auditoria, difusor, ini.usuarios)
	// Las rutas que además registra la entrada de celulares (T-AND1-02): se atienden solo las de permisos.Celular.
	rutasCatalogo := catalogohttp.RutasConRegistro(svcCatalogo, logger)
	rutasContabilidad := contabilidadhttp.Rutas(svcContabilidad, logger)
	rutasPagos := pagoshttp.Rutas(svcPagos, logger)
	rutasPOS := poshttp.Rutas(svcPOS, logger, poshttp.ConRefacturable(svcFiscal))
	rutasOfertas := ofertashttp.Rutas(svcOfertas, logger)
	rutasCatalogoCelular := catalogohttp.RutasCelular(svcCatalogo, logger) // la caja no las registra
	rutasHardware := hardwarehttp.Rutas(modHardware.Panel(impresoraConectada(cfg), ini.usuarios, ini.auditoria), logger)
	mux := servidor.NuevoMux(version,
		sesion.Rutas(svcSesion, difusor, logger),
		sesion.RutasDispositivos(svcCelulares, codigos, ini.usuarios, celulares.acceso, difusor, logger),
		usuarios.Rutas(ini.usuarios, logger),
		auditoria.Rutas(ini.auditoria, logger),
		tiemporeal.Rutas(difusor, svcSesion, version, tiemporeal.Opciones{}, logger),
		web.Rutas(web.Interfaz(), addr),
		rutasCatalogo,
		iahttp.Rutas(svcIA, logger),
		iahttp.RutasAsistente(svcAsistente, logger), // T-PC5-10
		rutasContabilidad,
		rutasPagos,
		backupshttp.Rutas(svcBackups, logger),
		recuperador.Rutas(),
		diagPantalla.Rutas(),
		fiscalhttp.Rutas(svcFiscal, logger),
		fiscalhttp.RutasConciliacion(fiscalservicio.NuevoConciliador(base, repoFiscal, svcFiscal, reloj.Sistema{}), logger), // T-PC5-08
		rutasPOS,
		rutasOfertas,
		ofertashttp.RutasSorteos(svcSorteos, ini.usuarios, logger), // solo la caja: ninguna ruta del sorteo se abre al celular
		rutasHardware,
		atajos.Rutas(func() (atajos.Mapa, int) { return *teclasVigentes.Load(), vigentes.Actual().LectorUmbralMs }, logger),
		flags.Rutas(vigentes, logger),
		configuracion.Rutas(svcConfig, avisarConfiguracion(difusor, logger), logger),
		catalogohttp.RutasGenericos(genericos, logger),
		catalogohttp.RutasImpuestosCompra(svcCatalogo, catalogo.NuevaConfigImpuestosCompra(svcCatalogo, catalogousuarios.Nuevo(ini.usuarios)), logger))

	// Host y Origin se comparan contra la dirección real (ADR 0003) antes que
	// la sesión: un pedido ajeno da 403 aunque traiga cookie.
	h := servidor.ProtegerOrigen(addr, sesion.Exigir(svcSesion, poshttp.AvisarVisor(svcPOS, permisos.Aplicar(ini.usuarios, mux)), logger), logger)
	srv := servidor.Nuevo(h, logger)
	// Shutdown no cierra las conexiones secuestradas (WebSocket).
	srv.RegisterOnShutdown(difusor.Cerrar)
	// Solo avisa: una dependencia opcional olvidada apaga una función sin ningún error.
	for _, v := range []struct {
		nombre string
		faltan []string
	}{
		{"pos", svcPOS.SinConectar()}, {"pagos", svcPagos.SinConectar()},
		{"contabilidad", svcContabilidad.SinConectar()}, {"fiscal", svcFiscal.SinConectar()},
	} {
		if len(v.faltan) > 0 {
			logger.Warn("dependencias sin conectar", "servicio", v.nombre, "nombres", v.faltan)
		}
	}
	// Los workers, al final: de acá en adelante el arranque solo falla por la base (ADR 0083).
	if _, err := cola.RecuperarHuerfanos(ctx); err != nil {
		logger.Error("no arranca: no se pudo recuperar el outbox", "error", err)
		return err
	}
	// Un Z cuyo proceso murió antes de registrar su backup queda FALLIDO (avisa); no frena el arranque.
	if err := svcBackups.AnotarZSinBackup(ctx); err != nil {
		logger.Error("no se pudo anotar el Z sin backup", "error", err)
	}
	// Subidas a Drive: lo que quedó SUBIENDO vuelve a PENDIENTE antes de arrancar el worker.
	if err := svcBackups.RecuperarSubiendo(ctx); err != nil {
		logger.Error("no arranca: no se pudo recuperar la cola de subidas a Drive", "error", err)
		return err
	}
	ctxWorker, pararWorker := context.WithCancel(context.WithoutCancel(ctx))
	ticker := time.NewTicker(tickOutbox)
	finWorker := make(chan error, 1)
	go func() { finWorker <- cola.Correr(ctxWorker, ticker.C) }()
	tareas.anotar("worker del outbox", func() {
		pararWorker()
		ticker.Stop()
		if err := <-finWorker; err != nil {
			logger.Error("el worker del outbox terminó con error", "error", err)
		}
	})
	pararSubidorDrive := correrSubidorDrive(context.WithoutCancel(ctx), svcBackups)
	tareas.anotar("subidor de Drive", pararSubidorDrive)
	pararPollerCobros := seguirCobrosRecibidos(context.WithoutCancel(ctx), svcPagos, logger)
	tareas.anotar("cobros recibidos", pararPollerCobros)
	pararCobrosCC := seguirCobrosCC(context.WithoutCancel(ctx), svcContabilidad, logger)
	tareas.anotar("cobros de cuenta con QR", pararCobrosCC)
	pararEsperasCC := seguirTransferenciasCC(context.WithoutCancel(ctx), svcContabilidad, logger)
	tareas.anotar("transferencias de cobros de cuenta", pararEsperasCC)
	// El seguidor retoma los cobros abiertos (RNF-08).
	pararSeguidor := seguirCobrosQR(context.WithoutCancel(ctx), svcPOS, logger)
	tareas.anotar("seguidor de cobros con QR", pararSeguidor)
	// RN-31: una comisión con fecha empieza a regir sin que nadie guarde nada.
	pararOfertas := cadaTick(context.WithoutCancel(ctx), tickOfertas, svcOfertas.RevisarComisiones, "no se pudieron revisar las ofertas", logger)
	tareas.anotar("revisión de ofertas", pararOfertas)

	// Anotada última: al apagar es lo primero que se para, con la base y los workers todavía en pie.
	// Sin configurar no hay nada que parar.
	if cfg.OrigenRemoto != "" {
		tareas.anotar("acceso desde celulares", celulares.abrir(dependenciasCelulares{
			sesion: svcSesion, celulares: svcCelulares, usuarios: ini.usuarios, difusor: difusor,
			modulos: []servidor.Registrador{rutasCatalogo, rutasPOS, rutasPagos, rutasContabilidad, rutasOfertas, rutasHardware,
				iahttp.Rutas(svcIA, logger), iahttp.RutasAsistente(svcAsistente, logger),
				rutasCatalogoCelular, catalogohttp.RutasConteo(conteos, logger), ofertashttp.RutasCelular(svcOfertas, logger), poshttp.RutasCelular(svcPOS, logger),
				contabilidadhttp.RutasCelular(svcContabilidad, logger),
				pagoshttp.RutasCelular(svcPagos, func() bool { return vigentes.Actual().MPIntegracionEnabled }, logger)}}))
	}

	errServir := make(chan error, 1)
	go func() { errServir <- srv.Serve(ln) }()

	if motivo != "" {
		if err := os.Remove(motivo); err != nil && !errors.Is(err, fs.ErrNotExist) {
			logger.Warn("no se pudo borrar el motivo de un arranque anterior", "error", err)
		}
	}
	logger.Info("servidor escuchando", "direccion", addr, "version", version)
	if listo != nil {
		listo(addr)
	}

	select {
	case err := <-errServir:
		logger.Error("el servidor se detuvo", "error", err)
		return err
	case <-ctx.Done():
	}

	logger.Info("apagando")
	ctxApagado, cancelar := context.WithTimeout(context.WithoutCancel(ctx), tiempoApagado)
	defer cancelar()
	if err := srv.Shutdown(ctxApagado); err != nil {
		logger.Error("apagado incompleto", "error", err)
		return err
	}
	if err := <-errServir; err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("el servidor se detuvo", "error", err)
		return err
	}
	// Orden: servidor → seguidores y pollers → subidor Drive → worker → fotos → condiciones IVA → permiso de ARCA → base.
	tareas.parar()
	if err := cerrarBase(); err != nil {
		return err
	}
	logger.Info("apagado")
	return nil
}

// cargarAtajos lee el mapa de teclas vigente: sin archivo usa el mapa por
// defecto y lo registra; una acción que falta (archivo de una versión
// anterior) se completa y se registra (ADR 0116); inválido, registra el error (con la acción) y el
// servidor no arranca (RF-27, hueco 5 de T-PC1-11).
func cargarAtajos(ruta string, logger *slog.Logger) (atajos.Mapa, error) {
	m, err := atajos.Cargar(ruta)
	switch {
	case err == nil:
		for _, a := range m.Completadas() {
			logger.Warn("atajos.json no tiene una acción; se completa", "accion", a.Accion, "tecla", a.Tecla)
		}
		return m, nil
	case errors.Is(err, fs.ErrNotExist):
		logger.Info("no hay atajos.json; se usa el mapa de atajos por defecto", "ruta", ruta)
		return atajos.PorDefecto(), nil
	default:
		logger.Error("no arranca: atajos.json inválido", "error", err)
		return atajos.Mapa{}, err
	}
}

// fuentesEANDe arma las fuentes de códigos de barras según POS_EAN (RF-12,
// ADR 0080), en el orden de la cadena, y el descargador de la foto sugerida:
// las reales (Open Food Facts y después Precios Claros), el falso o el falso
// apagado (sin conexión y sin fotos).
func fuentesEANDe(modo string) ([]catalogo.ConsultorEAN, catalogo.DescargadorFotoEAN) {
	switch modo {
	case config.EANFalso:
		return []catalogo.ConsultorEAN{catalogofalso.NuevoConsultorEAN(catalogofalso.ModoNormal)},
			catalogofalso.NuevoDescargadorFoto()
	case config.EANApagado:
		return []catalogo.ConsultorEAN{catalogofalso.NuevoConsultorEAN(catalogofalso.ModoApagado)}, nil
	default:
		return []catalogo.ConsultorEAN{
				openfoodfacts.Nuevo(openfoodfacts.Opciones{Version: version, Reloj: reloj.Sistema{}}),
				preciosclaros.Nuevo(preciosclaros.Opciones{Version: version, Reloj: reloj.Sistema{}}),
			},
			openfoodfacts.NuevoDescargador(openfoodfacts.Opciones{Version: version, Reloj: reloj.Sistema{},
				HostsImagenes: append(openfoodfacts.HostsImagenes(), supermercados.HostsImagenes()...)})
	}
}

// fuentesFotoDe arma las fuentes que solo se usan para la foto (ADR 0135): los
// supermercados con las fuentes reales; ninguna con el falso o apagado.
func fuentesFotoDe(modo string) []catalogo.ConsultorEAN {
	if modo == config.EANFalso || modo == config.EANApagado {
		return nil
	}
	o := supermercados.Opciones{Version: version, Reloj: reloj.Sistema{}}
	return []catalogo.ConsultorEAN{supermercados.Nuevo(supermercados.Carrefour, o), supermercados.Nuevo(supermercados.Jumbo, o)}
}

// fuenteEANPrendida lee fuentes_codigos de las llaves vigentes: cada fuente
// real se prende o apaga en Configuración, al instante. El falso no tiene llave.
func fuenteEANPrendida(f flags.Features, fuente string) bool {
	switch fuente {
	case catalogodom.FuenteOpenFoodFacts:
		return f.FuentesCodigos.OpenFoodFacts
	case catalogodom.FuentePreciosClaros:
		return f.FuentesCodigos.PreciosClaros
	case catalogodom.FuenteCarrefour, catalogodom.FuenteJumbo:
		return f.FuentesCodigos.Supermercados
	default:
		return true
	}
}

// cuentasMPDe arma el puerto de cuentas de Mercado Pago según POS_MP (RF-07,
// T-PC2-02).
func cuentasMPDe(modo string) pagosdominio.CuentasMP {
	if modo == config.MPFalso {
		return pagosfalso.NuevaCuentasMP()
	}
	return mercadopago.Nuevo(mercadopago.URLProduccion, mercadopago.TiempoMaximo)
}

func ordenesMPDe(modo string) pagosdominio.OrdenesMP {
	if modo == config.MPFalso {
		return pagosfalso.NuevasOrdenesMP(reloj.Sistema{})
	}
	return mercadopago.Nuevo(mercadopago.URLProduccion, mercadopago.TiempoMaximo)
}

// pagosMPDe arma el puerto de búsqueda de pagos (transferencias automáticas,
// T-PC2-05) según POS_MP: el real contra api.mercadopago.com o el falso.
func pagosMPDe(modo string) pagosdominio.PagosMP {
	if modo == config.MPFalso {
		return pagosfalso.NuevosPagosMP(reloj.Sistema{})
	}
	return mercadopago.Nuevo(mercadopago.URLProduccion, mercadopago.TiempoMaximo)
}

// pointDe arma la terminal Mercado Pago Point según POS_MP (RF-53, T-PC2-06).
func pointDe(modo string) pagosdominio.TerminalTarjeta {
	if modo == config.MPFalso {
		return pagosfalso.NuevaTerminalPoint(reloj.Sistema{})
	}
	return mercadopago.Nuevo(mercadopago.URLProduccion, mercadopago.TiempoMaximo)
}

// configQR traduce los flags; un vencimiento ilegible vale 10 minutos.
func configQR(f flags.Features) pos.ConfigQR {
	d, err := flags.Duracion(f.MPQRVencimiento)
	if err != nil || d < flags.VencimientoQRMinimo {
		d = 10 * time.Minute
	}
	// Sin la clave (ambas en 0) o fuera de 0–60 min: 3 min antes y 5 después (RN-03).
	v := pos.VentanaDe(3, 5)
	if t := f.TransferenciaVentana; t.AntesMin != 0 || t.DespuesMin != 0 {
		v = pos.VentanaDe(t.AntesMin, t.DespuesMin)
	}
	if h := f.TransferenciaVentana.TicketMaxHoras; h >= 1 && h <= 24 {
		v.TicketMax = time.Duration(h) * time.Hour
	}
	return pos.ConfigQR{
		Integrado:   f.MPIntegracionEnabled,
		Point:       slices.Contains(f.Terminales, "mp_point"),
		Vencimiento: d,
		Ventana:     v,
	}
}

// seguirCobrosQR corre el poller por cuenta del cobro con QR: una vuelta cada
// tickCobrosQR (ADR 0031) y devuelve la función que lo para y espera a que
// termine. Arranca igual con la integración apagada, para retomar lo abierto.
func seguirCobrosQR(ctx context.Context, svc *pos.Servicio, logger *slog.Logger) func() {
	ctx, cancelar := context.WithCancel(ctx)
	fin := make(chan struct{})
	go func() {
		defer close(fin)
		t := time.NewTicker(tickCobrosQR)
		defer t.Stop()
		seguirSiempre(ctx, logger, "seguidor de cobros con QR", pausaTrasPanico, func() {
			svc.CorrerPollerQR(ctx, t.C, func(err error) {
				logger.Error("cobro con QR: no se pudo seguir", "error", err)
			})
		})
	}()
	return func() { cancelar(); <-fin }
}

// seguirTransferenciasCC busca las transferencias que se esperan en cobros de cuenta, al ritmo de la caja.
func seguirTransferenciasCC(ctx context.Context, svc *contabilidad.Servicio, logger *slog.Logger) func() {
	return cadaTickMP(ctx, svc.VueltaTransferencias, "transferencia de cuenta: no se pudo seguir", logger)
}

// seguirCobrosCC sigue los cobros de cuenta con QR abiertos, al ritmo de la caja. Retoma los de antes de un reinicio.
func seguirCobrosCC(ctx context.Context, svc *contabilidad.Servicio, logger *slog.Logger) func() {
	return cadaTickMP(ctx, svc.VueltaCobrosIntegrados, "cobro de cuenta con QR: no se pudo seguir", logger)
}

func cadaTickMP(ctx context.Context, vuelta func(context.Context) error, fallo string, logger *slog.Logger) func() {
	return cadaTick(ctx, tickCobrosQR, vuelta, fallo, logger)
}

// cadaTick corre vuelta cada tanto, sobreviviendo a un panic, y devuelve la función que la para y espera a que termine.
func cadaTick(ctx context.Context, cada time.Duration, vuelta func(context.Context) error, fallo string, logger *slog.Logger) func() {
	ctx, cancelar := context.WithCancel(ctx)
	fin := make(chan struct{})
	go func() {
		defer close(fin)
		t := time.NewTicker(cada)
		defer t.Stop()
		seguirSiempre(ctx, logger, fallo, pausaTrasPanico, func() {
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					if err := vuelta(ctx); err != nil && ctx.Err() == nil {
						logger.Error(fallo, "error", err)
					}
				}
			}
		})
	}()
	return func() { cancelar(); <-fin }
}

func seguirCobrosRecibidos(ctx context.Context, svc *pagos.Servicio, logger *slog.Logger) func() {
	ctx, cancelar := context.WithCancel(ctx)
	fin := make(chan struct{})
	go func() {
		defer close(fin)
		t := time.NewTicker(tickCobrosRecibidos)
		defer t.Stop()
		seguirSiempre(ctx, logger, "cobros recibidos", pausaTrasPanico, func() {
			svc.CorrerPollerCobros(ctx, t.C, func(err error) {
				logger.Error("cobros recibidos: no se pudo seguir", "error", err)
			})
		})
	}()
	return func() { cancelar(); <-fin }
}

// terminalDe arma la terminal de tarjeta según POS_TERMINAL (RF-53, T-PC1-23).
func terminalDe(cfg config.Config) pagosdominio.TerminalTarjeta {
	switch cfg.Terminal {
	case config.TerminalFalsa:
		return pagosfalso.NuevaTerminal()
	default:
		return pagosmanual.NuevaTerminal()
	}
}

// plazoPrecalentado acota el precalentado de la búsqueda al arrancar y al abrir el turno (I1 de PC-6).
const plazoPrecalentado = 3 * time.Second

// precalentarBusqueda calcula «más vendidos» del turno y deja leída la búsqueda tolerante. Un error
// (o el plazo vencido) solo va al log: la primera búsqueda lo calcula como antes.
func precalentarBusqueda(ctx context.Context, svc *catalogo.Servicio, turnoID int64, logger *slog.Logger) error {
	ctx, cancelar := context.WithTimeout(ctx, plazoPrecalentado)
	defer cancelar()
	if err := svc.PrecalentarBusqueda(ctx, turnoID); err != nil {
		logger.Warn("no se pudo precalentar la búsqueda", "turno", turnoID, "error", err)
		return err
	}
	return nil
}
