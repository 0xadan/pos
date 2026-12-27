package main

import (
	"context"
	"log/slog"
	"time"

	backupsfalso "pos/backend/internal/backups/adaptadores/falso"
	backupsgoogle "pos/backend/internal/backups/adaptadores/google"
	backupssqlite "pos/backend/internal/backups/adaptadores/sqlite"
	backupsdominio "pos/backend/internal/backups/dominio"
	backupsservicio "pos/backend/internal/backups/servicio"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
)

// tickSubidorDrive es cada cuánto el subidor revisa la cola de subidas a Drive
// (además de despertarse tras el Z, al conectar y al reintentar).
const tickSubidorDrive = time.Minute

// puertosDrive son los dos puertos de Drive y cómo descartar el token cacheado.
type puertosDrive struct {
	auth      backupsdominio.AutorizacionDrive
	archivos  backupsdominio.ArchivosDrive
	invalidar func()
}

// driveDe arma los puertos de Drive según POS_DRIVE (RF-25, T-PC4-03): el real
// contra oauth2.googleapis.com y www.googleapis.com, o el falso (archivos en
// <dirDatos>/drive-falso/). El real usa http.DefaultTransport: las pruebas de
// cmd/server lo reemplazan por uno solo-loopback (ADR 0049).
func driveDe(modo, dirDatos string, base *db.Base, secretos *backupssqlite.Secretos) puertosDrive {
	if modo == config.DriveFalso {
		f := backupsfalso.NuevoDrive(dirDatos)
		return puertosDrive{auth: f, archivos: f, invalidar: func() {}}
	}
	auth := backupsgoogle.NuevaAutorizacion(backupsgoogle.Config{Version: version})
	fuente := backupsgoogle.NuevaFuenteToken(auth, func(ctx context.Context) (backupsdominio.ClienteOAuth, string, error) {
		cli, ok, err := secretos.Cliente(ctx, base.Lector())
		if err != nil {
			return backupsdominio.ClienteOAuth{}, "", err
		}
		refresh, hay, err := secretos.RefreshToken(ctx, base.Lector())
		if err != nil {
			return backupsdominio.ClienteOAuth{}, "", err
		}
		if !ok || !hay {
			return backupsdominio.ClienteOAuth{}, "", backupsdominio.ErrReautorizar
		}
		return cli, string(refresh), nil
	}, reloj.Sistema{})
	return puertosDrive{auth: auth, archivos: backupsgoogle.NuevoArchivos(backupsgoogle.Config{Version: version}, fuente), invalidar: fuente.Invalidar}
}

// correrSubidorDrive lanza el worker de subidas a Drive y devuelve la función
// que lo para y espera a que termine, junto con el sondeo de la conexión (se puede llamar más de una vez).
func correrSubidorDrive(ctx context.Context, svc *backupsservicio.Servicio) func() {
	ctx, cancelar := context.WithCancel(ctx)
	fin := make(chan struct{})
	go func() {
		defer close(fin)
		seguirSiempre(ctx, slog.Default(), "subidor de Drive", pausaTrasPanico, func() { svc.Correr(ctx, tickSubidorDrive) })
	}()
	return func() { cancelar(); <-fin; svc.Detener() }
}
