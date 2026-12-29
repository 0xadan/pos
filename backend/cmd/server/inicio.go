package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"

	catalogo "pos/backend/internal/catalogo/servicio"
	contabilidad "pos/backend/internal/contabilidad/servicio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	hardware "pos/backend/internal/hardware/servicio"
	ofertas "pos/backend/internal/ofertas/servicio"
	pagos "pos/backend/internal/pagos/servicio"
	pos "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

// archivoBase es el nombre de la base dentro de POS_DIR_DATOS.
const archivoBase = "pos.db"

// Mensajes de arranque para el Dueño (cortos, sin jerga). El detalle técnico
// va aparte, en el campo "error" del registro.
const (
	msjFaltaDatos       = "Falta la carpeta de datos."
	msjDatosInseguros   = "La carpeta de datos tiene permisos inseguros."
	msjDatosInvalida    = "No se puede usar la carpeta de datos."
	msjFaltaSecretos    = "Falta la carpeta de secretos."
	msjSecretosInseguro = "La carpeta de secretos tiene permisos inseguros."
	msjSecretosInvalida = "No se puede usar la carpeta de secretos."
	msjBase             = "No se pudo abrir la base de datos."
	msjSinClave         = "Falta la clave de datos. Restaurá un backup con tu frase."
	msjClaveInsegura    = "La clave de datos tiene permisos inseguros."
	msjClaveInvalida    = "La clave de datos no es válida."
	msjClaveGenerar     = "No se pudo crear la clave de datos."
	msjDueno            = "No se pudo preparar el usuario Dueño."
)

// errInicio es un error de arranque con un mensaje para el Dueño y la causa
// técnica (que puede llevar rutas, nunca secretos).
type errInicio struct {
	mensaje string
	causa   error
}

func (e *errInicio) Error() string { return e.mensaje + ": " + e.causa.Error() }
func (e *errInicio) Unwrap() error { return e.causa }

// registrarNoArranca deja en el log por qué no arrancó.
func registrarNoArranca(logger *slog.Logger, err error) {
	if e, ok := errors.AsType[*errInicio](err); ok {
		logger.Error("no arranca", "motivo", e.mensaje, "error", e.causa)
		return
	}
	logger.Error("no arranca", "error", err)
}

// arranque es lo que deja listo inicializar.
type arranque struct {
	base      *db.Base
	clave     *cifrado.ClaveDatos
	auditoria *auditoria.Servicio
	usuarios  *usuarios.Servicio
	dueno     usuarios.Usuario
}

// inicializar deja lista la base, la clave de datos y el Dueño (plan
// T-PC1-04, "Primer arranque y arranque sin clave"). Lo comparten el servidor
// y dueno-pin. No crea carpetas: eso es de la instalación (ADR 0003).
//  1. La carpeta de datos es del proceso y nadie más escribe; la de secretos
//     es del proceso y nadie más la ve. Antes de crear nada.
//  2. Abre (y migra) la base, que verifica permisos y dueño de pos.db.
//  3. Carga la clave. Si falta: con un Dueño en la base no arranca (hay datos
//     cifrados con la clave perdida); sin Dueño, es el primer arranque y la genera.
//  4. Si no hay un Dueño activo, lo crea sin PIN (AsegurarDueno).
//
// Si devuelve error, la base ya está cerrada.
func inicializar(ctx context.Context, cfg config.Config, logger *slog.Logger) (*arranque, error) {
	if err := verificarCarpeta(cfg.DirDatos, 0o022, msjFaltaDatos, msjDatosInseguros, msjDatosInvalida); err != nil {
		return nil, err
	}
	if err := verificarCarpeta(cfg.DirSecretos, 0o077, msjFaltaSecretos, msjSecretosInseguro, msjSecretosInvalida); err != nil {
		return nil, err
	}

	base, err := db.Abrir(ctx, filepath.Join(cfg.DirDatos, archivoBase), migrations.Archivos)
	if err != nil {
		return nil, &errInicio{msjBase, err}
	}
	cerrar := func() {
		if errC := base.Cerrar(); errC != nil {
			logger.Error("no se pudo cerrar la base de datos", "error", errC)
		}
	}
	clave, err := asegurarClave(ctx, base, cfg.DirSecretos, logger)
	if err != nil {
		cerrar()
		return nil, err
	}

	// El catálogo de auditoría crece con cada tarea que suma acciones de RN-21.
	r := reloj.Sistema{}
	aud := auditoria.NuevoServicio(r, base, accionesAuditoria()...)
	svc := usuarios.NuevoServicio(base, r, usuarios.NuevoHasheador(clave, cifrado.ParametrosPIN), aud)
	dueno, creado, err := svc.AsegurarDueno(ctx)
	if err != nil {
		cerrar()
		return nil, &errInicio{msjDueno, err}
	}
	if creado {
		logger.Info("primer arranque: usuario Dueño creado", "usuario_id", dueno.ID)
	}
	return &arranque{base: base, clave: clave, auditoria: aud, usuarios: svc, dueno: dueno}, nil
}

// accionesAuditoria reúne todas las acciones admitidas en LOG_AUDITORIA (RN-21).
func accionesAuditoria() []string {
	acciones := append(usuarios.Acciones(), catalogo.Acciones()...)
	acciones = append(acciones, contabilidad.Acciones()...)
	acciones = append(acciones, pos.Acciones()...)
	acciones = append(acciones, hardware.Acciones()...)
	acciones = append(acciones, pagos.Acciones()...)
	acciones = append(acciones, fiscalservicio.Acciones()...)
	acciones = append(acciones, ofertas.Acciones()...)
	acciones = append(acciones, sesion.Acciones()...)
	acciones = append(acciones,
		auditoria.AccionConfiguracionCambiada,
		AccionRestaurarBackup,
		AccionBackupCreado,
		auditoria.AccionBackupSubido,
		AccionActualizacionSistema,
		AccionVolverAtras,
	)
	return acciones
}

// verificarCarpeta traduce el resultado de cifrado.VerificarCarpetaPrivada a
// un mensaje para el Dueño.
func verificarCarpeta(ruta string, sinBits fs.FileMode, falta, insegura, invalida string) error {
	err := cifrado.VerificarCarpetaPrivada(ruta, sinBits)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, fs.ErrNotExist):
		return &errInicio{falta, err}
	case errors.Is(err, cifrado.ErrPermisos):
		return &errInicio{insegura, err}
	default:
		return &errInicio{invalida, err}
	}
}

// asegurarClave carga la clave de datos o, en el primer arranque, la genera.
func asegurarClave(ctx context.Context, base *db.Base, dirSecretos string, logger *slog.Logger) (*cifrado.ClaveDatos, error) {
	clave, err := cifrado.CargarClave(dirSecretos)
	if err == nil {
		return clave, nil
	}
	if !errors.Is(err, cifrado.ErrClaveInexistente) {
		return nil, errClave(err)
	}

	hay, errD := huboDueno(ctx, base)
	if errD != nil {
		return nil, &errInicio{msjBase, errD}
	}
	if hay {
		return nil, &errInicio{msjSinClave, err}
	}

	clave, err = cifrado.GenerarClave(dirSecretos)
	if errors.Is(err, fs.ErrExist) { // otro proceso la generó recién
		clave, err = cifrado.CargarClave(dirSecretos)
		if err != nil {
			return nil, errClave(err)
		}
		return clave, nil
	}
	if err != nil {
		return nil, &errInicio{msjClaveGenerar, err}
	}
	logger.Info("primer arranque: clave de datos generada", "carpeta", dirSecretos)
	return clave, nil
}

// errClave traduce un error de cifrado.CargarClave.
func errClave(err error) error {
	if errors.Is(err, cifrado.ErrPermisos) {
		return &errInicio{msjClaveInsegura, err}
	}
	return &errInicio{msjClaveInvalida, err}
}

// huboDueno indica si la base tuvo alguna vez un usuario DUENO, aun dado de
// baja (por eso no se llama hayDueno): una base así ya fue inicializada y
// puede tener datos cifrados con la clave.
//
// Contrato (revisión T-PC1-04 a): cuenta TODAS las filas DUENO, también las
// que tienen deleted_at. No reemplazar por una consulta que filtre deleted_at
// (ni por usuarios.HayDueno si filtra): eso permitiría generar una clave nueva
// sobre datos cifrados con la perdida. Lo cubre a32 ("Dueño dado de baja").
func huboDueno(ctx context.Context, base *db.Base) (bool, error) {
	var hay bool
	if err := base.Lector().QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM usuario WHERE rol = 'DUENO')").Scan(&hay); err != nil {
		return false, fmt.Errorf("buscar el usuario Dueño: %w", err)
	}
	return hay, nil
}
