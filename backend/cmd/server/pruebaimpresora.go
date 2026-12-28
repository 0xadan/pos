package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"path/filepath"
	"syscall"

	"pos/backend/internal/hardware/adaptadores/falso"
	"pos/backend/internal/hardware/adaptadores/usblp"
	hwdominio "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// subcomandoPruebaImpresora manda la página de prueba (o solo el pulso del
// cajón) para la prueba real en la PC del local (RNF-05, [Persona]).
const (
	subcomandoPruebaImpresora = "prueba-impresora"
	argCajon                  = "cajon"
	txtUsoPruebaImpresora     = "Uso: pos-server prueba-impresora [cajon]"
	archivoImpresoraFalsa     = "impresora-falsa.bin"
)

// Textos del cajón con PIN (RN-21, decisión del Dueño 2026-12-06). El
// rechazo no dice nada del PIN guardado.
const (
	txtPedirPINCajon   = "PIN del Dueño para abrir el cajón:"
	txtCajonFaltaPIN   = "Falta configurar el PIN del Dueño: corré pos-server dueno-pin."
	txtCajonSinTerm    = "Corré prueba-impresora cajon desde una terminal: el PIN no se puede pasar por un pipe."
	txtCajonCancelado  = "Se canceló: no se abrió el cajón."
	txtCajonNoAbierto  = "No se abrió el cajón."
	txtCajonSinAuditar = "El cajón se abrió pero no quedó registrado. Avisá al técnico."
	origenConsola      = "consola"
	entidadCajon       = "cajon"
	envioOK            = "ok"
	envioIncierto      = "incierto"
)

// detalleCajon es el detalle_json de CAJON_ABIERTO.
type detalleCajon struct {
	Origen string `json:"origen"`
	Envio  string `json:"envio"`
}

// impresoraDe arma el adaptador según POS_IMPRESORA: la falsa escribe en
// <POS_DIR_DATOS>/impresora-falsa.bin; si no, el dispositivo real.
func impresoraDe(cfg config.Config) (hwservicio.Impresora, string) {
	if cfg.Impresora == config.ImpresoraFalsa {
		ruta := filepath.Join(cfg.DirDatos, archivoImpresoraFalsa)
		return falso.NuevaImpresora(ruta), ruta
	}
	return usblp.Nueva(cfg.Impresora, usblp.LimitePorDefecto), cfg.Impresora
}

// impresoraConectada mira si la impresora está, sin escribirle; la falsa siempre está.
func impresoraConectada(cfg config.Config) func() bool {
	return func() bool { return cfg.Impresora == config.ImpresoraFalsa || usblp.Presente(cfg.Impresora) }
}

// runPruebaImpresora: sin argumentos, la página de prueba (encabezado,
// acentos, regla de N columnas y corte, sin pulso); con "cajon", solo el
// pulso, con el PIN del Dueño leído sin eco por lector y auditado como
// CAJON_ABIERTO (RN-21). La página de prueba no pide PIN ni abre la base.
func runPruebaImpresora(ctx context.Context, getenv func(string) string, lector LectorPIN, args []string, stdout, stderr io.Writer) error {
	cajon := false
	switch {
	case len(args) == 0:
	case len(args) == 1 && args[0] == argCajon:
		cajon = true
	default:
		fmt.Fprintln(stderr, txtUsoPruebaImpresora)
		return errors.New("argumentos desconocidos")
	}

	cfg, err := config.Cargar(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "Configuración inválida: %v\n", err)
		return err
	}
	if !cajon {
		ruta, columnas, err := enviarPaginaPrueba(ctx, cfg, stderr)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Página de prueba enviada a %s (%d columnas). Si la regla sale cortada, cambiá columnas en impresora.json.\n",
			ruta, columnas)
		return nil
	}

	cfgImp, err := hwservicio.CargarConfigImpresora(filepath.Join(cfg.DirConfig, "impresora.json"))
	if err != nil {
		fmt.Fprintf(stderr, "impresora.json inválido: %v\n", err)
		return err
	}
	datos, err := hwdominio.PulsoCajon(cfgImp.CajonPin)
	if err != nil {
		fmt.Fprintf(stderr, "No se pudo armar la prueba: %v\n", err)
		return err
	}
	imp, ruta := impresoraDe(cfg)

	aut, cerrar, err := autorizarCajon(ctx, cfg, lector, stderr)
	if err != nil {
		return err
	}
	defer cerrar()
	errEnvio := imp.Enviar(ctx, datos)
	if errEnvio == nil || errors.Is(errEnvio, hwservicio.ErrIncierto) {
		envio := envioOK
		if errEnvio != nil {
			envio = envioIncierto
		}
		if err := aut.auditar(ctx, envio); err != nil {
			aut.logger.Error("prueba-impresora: no se pudo auditar la apertura del cajón", "error", err)
			fmt.Fprintln(stderr, txtCajonSinAuditar)
			return errors.Join(errEnvio, err)
		}
	}
	if errEnvio != nil {
		fmt.Fprintln(stderr, mensajeFallaImpresora(ruta, errEnvio))
		return errEnvio
	}
	fmt.Fprintf(stdout, "Pulso del cajón enviado a %s (pin %d). Si no abrió, probá con cajon_pin %d en impresora.json.\n",
		ruta, cfgImp.CajonPin, otroPin(cfgImp.CajonPin))
	return nil
}

// enviarPaginaPrueba arma y manda la página de prueba (sin pulso, sin PIN, sin
// base). Los motivos de falla van a stderr; devuelve la ruta de la impresora y
// las columnas usadas. Lo reutiliza el diagnóstico (T-PC6-12).
func enviarPaginaPrueba(ctx context.Context, cfg config.Config, stderr io.Writer) (string, int, error) {
	cfgImp, err := hwservicio.CargarConfigImpresora(filepath.Join(cfg.DirConfig, "impresora.json"))
	if err != nil {
		fmt.Fprintf(stderr, "impresora.json inválido: %v\n", err)
		return "", 0, err
	}
	comercio, err := hwservicio.CargarComercio(filepath.Join(cfg.DirConfig, "comercio.json"))
	if err != nil {
		fmt.Fprintf(stderr, "comercio.json inválido: %v\n", err)
		return "", 0, err
	}
	datos, err := hwdominio.PaginaPrueba(comercio, cfgImp.Columnas)
	if err != nil {
		fmt.Fprintf(stderr, "No se pudo armar la prueba: %v\n", err)
		return "", 0, err
	}
	imp, ruta := impresoraDe(cfg)
	if err := imp.Enviar(ctx, datos); err != nil {
		fmt.Fprintln(stderr, mensajeFallaImpresora(ruta, err))
		return ruta, 0, err
	}
	return ruta, cfgImp.Columnas, nil
}

// autorizacionCajon es un PIN del Dueño aceptado para abrir el cajón.
type autorizacionCajon struct {
	ini           *arranque
	dispositivoID int64
	autorizadoPor int64
	logger        *slog.Logger
}

// auditar registra CAJON_ABIERTO (origen consola) en su propia transacción.
func (a autorizacionCajon) auditar(ctx context.Context, envio string) error {
	por := a.autorizadoPor
	_, err := a.ini.auditoria.RegistrarSolo(ctx, auditoria.Entrada{
		UsuarioID:     a.ini.dueno.ID,
		AutorizadoPor: &por,
		DispositivoID: a.dispositivoID,
		Accion:        hwservicio.AccionCajonAbierto,
		Entidad:       entidadCajon,
		Detalle:       detalleCajon{Origen: origenConsola, Envio: envio},
	})
	return err
}

// autorizarCajon abre la base, pide el PIN del Dueño sin eco y lo verifica
// (RequierePIN audita los rechazos). Con error, la base ya está cerrada y el
// motivo quedó en stderr; si no, cerrar la cierra.
func autorizarCajon(ctx context.Context, cfg config.Config, lector LectorPIN, stderr io.Writer) (autorizacionCajon, func(), error) {
	logger, err := registro.Nuevo(stderr, cfg.LogFormato, cfg.LogNivel)
	if err != nil {
		fmt.Fprintf(stderr, "No se pudo armar el registro: %v\n", err)
		return autorizacionCajon{}, nil, err
	}
	ini, err := inicializar(ctx, cfg, logger)
	if err != nil {
		registrarNoArranca(logger, err)
		if e, ok := errors.AsType[*errInicio](err); ok {
			fmt.Fprintln(stderr, e.mensaje)
		}
		return autorizacionCajon{}, nil, err
	}
	cerrar := func() {
		if err := ini.base.Cerrar(); err != nil {
			logger.Error("no se pudo cerrar la base de datos", "error", err)
		}
	}
	fallar := func(err error) (autorizacionCajon, func(), error) {
		cerrar()
		return autorizacionCajon{}, nil, fmt.Errorf("prueba-impresora cajon: %w", err)
	}

	if !ini.dueno.TienePIN {
		fmt.Fprintln(stderr, txtCajonFaltaPIN)
		return fallar(usuarios.ErrPINSinConfigurar)
	}
	// La consola es la PC: se audita en «Caja PC», con origen "consola".
	caja, err := cajaPC(ctx, ini.base)
	if err != nil {
		logger.Error("prueba-impresora: no se encontró el dispositivo", "error", err)
		fmt.Fprintln(stderr, txtCajonNoAbierto)
		return fallar(err)
	}
	pin, err := lector.LeerPIN(ctx, txtPedirPINCajon)
	if err != nil {
		if errors.Is(err, errSinTerminal) {
			fmt.Fprintln(stderr, txtCajonSinTerm)
		} else {
			fmt.Fprintln(stderr, txtCajonCancelado)
		}
		return fallar(err)
	}
	aut, err := ini.usuarios.RequierePIN(ctx, usuarios.Solicitud{
		Accion:        hwservicio.AccionCajonAbierto,
		OperadorID:    ini.dueno.ID,
		DispositivoID: caja.ID,
		PIN:           pin,
	})
	if err != nil {
		switch {
		case errors.Is(err, usuarios.ErrFormatoPIN), errors.Is(err, usuarios.ErrPINRequerido):
			fmt.Fprintln(stderr, usuarios.ErrFormatoPIN.Error(), txtCajonNoAbierto)
		case errors.Is(err, usuarios.ErrPINIncorrecto):
			fmt.Fprintln(stderr, usuarios.ErrPINIncorrecto.Error(), txtCajonNoAbierto)
		case errors.Is(err, usuarios.ErrSinDueno), errors.Is(err, usuarios.ErrPINSinConfigurar):
			fmt.Fprintln(stderr, txtCajonFaltaPIN)
		default:
			logger.Error("prueba-impresora: no se pudo verificar el PIN", "error", err)
			fmt.Fprintln(stderr, txtCajonNoAbierto)
		}
		return fallar(err)
	}
	return autorizacionCajon{ini: ini, dispositivoID: caja.ID, autorizadoPor: aut.AutorizadoPor, logger: logger}, cerrar, nil
}

func otroPin(pin int) int {
	if pin == 2 {
		return 5
	}
	return 2
}

// mensajeFallaImpresora explica la falla sin jerga.
func mensajeFallaImpresora(ruta string, err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENXIO), errors.Is(err, syscall.ENODEV):
		return fmt.Sprintf("No se encontró la impresora %s. Revisá que esté prendida y conectada por USB.", ruta)
	case errors.Is(err, fs.ErrPermission):
		return fmt.Sprintf("No hay permiso para usar la impresora %s. Revisá la regla udev y el grupo del usuario.", ruta)
	case errors.Is(err, syscall.EBUSY):
		return fmt.Sprintf("La impresora %s está ocupada. Cerrá los otros programas que la usen y probá de nuevo.", ruta)
	case errors.Is(err, hwservicio.ErrIncierto):
		return fmt.Sprintf("La impresora %s recibió solo una parte. Revisá el papel y probá de nuevo.", ruta)
	case errors.Is(err, hwservicio.ErrNoEnviado):
		return fmt.Sprintf("La impresora %s no respondió. Revisá el papel y la tapa y probá de nuevo (%v).", ruta, err)
	default:
		return fmt.Sprintf("No se pudo usar la impresora %s: %v", ruta, err)
	}
}
