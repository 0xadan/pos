package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/falso"
	"pos/backend/internal/compras_ia/adaptadores/gemini"
	"pos/backend/internal/compras_ia/adaptadores/herramientas"
	iaofertas "pos/backend/internal/compras_ia/adaptadores/ofertas"
	iasqlite "pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/dominio"
	ia "pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// subcomandoLLMClave carga o borra la clave de la IA por terminal.
const subcomandoLLMClave = "llm-clave"

// argBorrar es `pos-server llm-clave borrar`.
const argBorrar = "borrar"

// Textos de llm-clave (plan T-PC1-07, "CLI"). El pedido de la clave no dice
// «PIN» (lo usan las pruebas para distinguir las lecturas).
const (
	txtPedirClaveIA    = "Clave de la IA (no se muestra):"
	txtPedirPINIA      = "PIN del Dueño:"
	txtClaveIAGuardada = "Listo: la clave de la IA quedó guardada."
	txtClaveIABorrada  = "Listo: se borró la clave de la IA."
	txtClaveIAInvalida = "La clave no es válida."
	txtClaveIAFaltaPIN = "Falta configurar el PIN del Dueño: corré pos-server dueno-pin."
	txtClaveIASinTerm  = "Corré llm-clave desde una terminal: la clave y el PIN no se pueden pasar por un pipe."
	txtClaveIACancel   = "Se canceló: la clave de la IA no cambió."
	txtClaveIANoCambio = "No se pudo cambiar la clave de la IA."
	txtUsoLLMClave     = "Uso: pos-server llm-clave [borrar]"
)

// errArgumentos: llm-clave con argumentos desconocidos.
var errArgumentos = errors.New("argumentos desconocidos")

// armarIA arma el servicio de la IA con el adaptador del LLM elegido por
// POS_LLM. Lo comparten el servidor y llm-clave (que no lee el catálogo:
// catalogo puede ir nil).
func armarIA(ctx context.Context, ini *arranque, llm string, cfgIA ia.Config, modelos *ia.Modelos, habilitada func() bool, catalogo ia.LectorCatalogo, fotos ia.FotosCatalogo, boletas ia.CatalogoBoleta, archivoBoletas ia.ArchivoBoletas, listas ia.CatalogoLista, archivoListas ia.ArchivoListas, logger *slog.Logger) (*ia.Servicio, error) {
	cif, err := cifrado.NuevoCifrador(ini.clave)
	if err != nil {
		return nil, err
	}
	var puerto dominio.LLM
	var modelosIA dominio.ProveedorModelos
	switch llm {
	case config.LLMFalso:
		f := falso.Nuevo()
		puerto, modelosIA = f, f
	default:
		c := clienteGemini(cfgIA, logger)
		puerto, modelosIA = c, c
	}
	d := ia.Deps{
		Base:        ini.base,
		Reloj:       reloj.Sistema{},
		Auditoria:   ini.auditoria,
		Almacen:     iasqlite.NuevoAlmacenClave(cif),
		Catalogo:    catalogo,
		Fotos:       fotos,
		UsosFondo:   iasqlite.NuevoUsosFondo(ini.base),
		LLM:         puerto,
		Autorizador: ini.usuarios,
		Config:      cfgIA,
		Modelos:     modelos,
		ModelosIA:   modelosIA,
		IAVigente:   habilitada,
		DuenoID:     ini.dueno.ID,
		Logger:      logger,
	}
	// Boletas (T-PC5-09, RF-41): solo el servidor las cablea; llm-clave no lee boletas.
	if boletas != nil && archivoBoletas != nil {
		d.Boletas, d.ArchivoBoletas, d.Lecturas = boletas, archivoBoletas, iasqlite.NuevoLecturas(ini.base)
	}
	// Listas de corredores (T-PC6-01, RF-17): igual, solo el servidor.
	if listas != nil && archivoListas != nil {
		d.Listas, d.ArchivoListas, d.LecturasLista = listas, archivoListas, iasqlite.NuevoLecturasLista(ini.base)
	}
	return ia.Nuevo(d), nil
}

// clienteGemini arma el cliente de Gemini con la configuración de ia.json.
func clienteGemini(cfgIA ia.Config, logger *slog.Logger) *gemini.Cliente {
	return gemini.Nuevo(gemini.Config{
		Endpoint:        cfgIA.Endpoint,
		Modelo:          cfgIA.Modelo,
		ModeloImagen:    cfgIA.ModeloImagen,
		APIRevision:     cfgIA.APIRevision,
		MaxOutputTokens: cfgIA.MaxOutputTokens,

		ListaMaxOutputTokens: cfgIA.ListaMaxOutputTokens,
	}, &http.Client{Timeout: ia.PlazoLeerLista}, logger) // cada llamada pone su plazo; este es el más largo
}

// armarAsistente arma el asistente de consultas (RF-82, RN-24) con las funciones
// de lectura y de borrador sobre los servicios ya armados. POS_LLM=falso usa el modelo falso
// (sin red); con otro valor, Gemini por el endpoint Interactions de ia.json.
func armarAsistente(ini *arranque, llm string, cfgIA ia.Config, vigentes *flags.Vigente, modelos *ia.Modelos, dep herramientas.Dependencias, textoOfertas iaofertas.Ofertas, boletas *ia.Servicio, logger *slog.Logger) (*ia.Asistente, error) {
	cif, err := cifrado.NuevoCifrador(ini.clave)
	if err != nil {
		return nil, err
	}
	catalogo, err := dominio.NuevoCatalogoAsistente(herramientas.Todas(dep)...)
	if err != nil {
		return nil, err
	}
	var conv dominio.Conversador
	switch llm {
	case config.LLMFalso:
		f := falso.NuevoConversador()
		f.Hoy = func() time.Time { return time.Now().In(reloj.ZonaAR()) } // el día del local, también de noche
		conv = f
	default:
		conv = clienteGemini(cfgIA, logger)
	}
	return ia.NuevoAsistente(ia.DepsAsistente{
		Base:         ini.base,
		Reloj:        reloj.Sistema{},
		Repo:         iasqlite.NuevoRepoAsistente(),
		Almacen:      iasqlite.NuevoAlmacenClave(cif),
		Conversador:  conv,
		Catalogo:     catalogo,
		Verificador:  ini.usuarios,
		Boletas:      boletas,                       // RF-83: foto adjunta
		TextoOfertas: iaofertas.Nuevo(textoOfertas), // ADR 0089
		Vigentes: func() (asistente, ia bool) {
			f := vigentes.Actual()
			return f.AsistenteEnabled, f.IAModuleEnabled
		},
		Config:  cfgIA,
		Modelos: modelos,
		DuenoID: ini.dueno.ID,
		Logger:  logger,
	}), nil
}

// runLLMClave es `pos-server llm-clave [borrar]`: con el PIN del Dueño ya
// configurado, pide la clave (salvo borrar) y el PIN sin eco, y la guarda
// cifrada o la borra, con auditoría de origen "terminal". args es lo que va
// después de llm-clave.
func runLLMClave(ctx context.Context, getenv func(string) string, lector LectorPIN, args []string, stdout, stderr io.Writer) error {
	borrar := false
	switch {
	case len(args) == 0:
	case len(args) == 1 && args[0] == argBorrar:
		borrar = true
	default:
		fmt.Fprintln(stderr, txtUsoLLMClave)
		return errArgumentos
	}

	cfg, err := config.Cargar(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "configuración inválida: %v\n", err)
		return err
	}
	logger, err := registro.Nuevo(stderr, cfg.LogFormato, cfg.LogNivel)
	if err != nil {
		fmt.Fprintf(stderr, "no se pudo armar el registro: %v\n", err)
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
	defer func() {
		if err := ini.base.Cerrar(); err != nil {
			logger.Error("no se pudo cerrar la base de datos", "error", err)
		}
	}()

	if !ini.dueno.TienePIN {
		fmt.Fprintln(stderr, txtClaveIAFaltaPIN)
		return usuarios.ErrPINSinConfigurar
	}
	// La configuración de la IA no hace falta para la clave: valores por defecto.
	svc, err := armarIA(ctx, ini, cfg.LLM, ia.ConfigPorDefecto(), nil, nil, nil, nil, nil, nil, nil, nil, logger)
	if err != nil {
		logger.Error("IA por terminal: no se pudo preparar el servicio", "error", err)
		fmt.Fprintln(stderr, txtClaveIANoCambio)
		return err
	}
	// La terminal es la PC: el cambio se audita en «Caja PC» (T-PC1-08).
	caja, err := cajaPC(ctx, ini.base)
	if err != nil {
		logger.Error("IA por terminal: no se encontró el dispositivo", "error", err)
		fmt.Fprintln(stderr, txtClaveIANoCambio)
		return err
	}
	ctx = sesion.ConDispositivo(ctx, caja)

	if borrar {
		pin, err := lector.LeerPIN(ctx, txtPedirPINIA)
		if err != nil {
			return errLecturaIA(stderr, err)
		}
		if err := svc.BorrarClave(ctx, pin, ia.OrigenTerminal); err != nil {
			return errClaveIA(logger, stderr, err)
		}
		fmt.Fprintln(stdout, txtClaveIABorrada)
		return nil
	}

	clave, err := lector.LeerPIN(ctx, txtPedirClaveIA)
	if err != nil {
		return errLecturaIA(stderr, err)
	}
	// Antes de pedir el PIN: una clave mal pegada no cuenta como PIN rechazado.
	if err := dominio.ValidarClave(clave); err != nil {
		fmt.Fprintln(stderr, txtClaveIAInvalida)
		return err
	}
	pin, err := lector.LeerPIN(ctx, txtPedirPINIA)
	if err != nil {
		return errLecturaIA(stderr, err)
	}
	if err := svc.GuardarClave(ctx, pin, clave, ia.OrigenTerminal); err != nil {
		return errClaveIA(logger, stderr, err)
	}
	fmt.Fprintln(stdout, txtClaveIAGuardada)
	return nil
}

// errLecturaIA avisa por qué no se leyó la clave o el PIN.
func errLecturaIA(stderr io.Writer, err error) error {
	if errors.Is(err, errSinTerminal) {
		fmt.Fprintln(stderr, txtClaveIASinTerm)
	} else {
		fmt.Fprintln(stderr, txtClaveIACancel)
	}
	return fmt.Errorf("llm-clave: %w", err)
}

// errClaveIA traduce un error de GuardarClave o BorrarClave (nunca llevan la clave).
func errClaveIA(logger *slog.Logger, stderr io.Writer, err error) error {
	switch {
	case errors.Is(err, dominio.ErrClaveInvalida):
		fmt.Fprintln(stderr, txtClaveIAInvalida)
	case errors.Is(err, usuarios.ErrFormatoPIN), errors.Is(err, usuarios.ErrPINRequerido):
		fmt.Fprintln(stderr, usuarios.ErrFormatoPIN.Error())
	case errors.Is(err, usuarios.ErrPINIncorrecto):
		fmt.Fprintln(stderr, usuarios.ErrPINIncorrecto.Error())
	case errors.Is(err, usuarios.ErrSinDueno), errors.Is(err, usuarios.ErrPINSinConfigurar):
		fmt.Fprintln(stderr, txtClaveIAFaltaPIN)
	default:
		logger.Error("IA por terminal: no se pudo guardar el cambio", "error", err)
		fmt.Fprintln(stderr, txtClaveIANoCambio)
	}
	return err
}
