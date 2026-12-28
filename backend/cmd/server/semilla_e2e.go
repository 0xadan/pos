//go:build e2e

// Subcomando de prueba de punta a punta (plan T-PC1-08 a): fija el PIN del
// Dueño sin terminal para Playwright. Solo existe con -tags e2e (make
// test-e2e); make build no lo incluye. Se niega si la carpeta de datos o la
// de secretos no están dentro de la carpeta temporal del sistema, si caen
// bajo la carpeta de datos de producción, o si la de datos no se llama
// pos-e2e….
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/certprueba"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const subcomandoE2ESemilla = "e2e-semilla"

// errFueraDelTemporal: la carpeta no es una ruta absoluta, limpia, bajo
// os.TempDir() y fuera de la carpeta de datos de producción (o la de datos
// no se llama pos-e2e…).
var errFueraDelTemporal = errors.New("e2e-semilla solo trabaja dentro de la carpeta temporal")

// prefijoDatosE2E es el comienzo obligatorio del último segmento de
// POS_DIR_DATOS (frontend/e2e/servidor.sh usa <tmp>/pos-e2e-datos).
const prefijoDatosE2E = "pos-e2e"

// subcomandoExtra resuelve los subcomandos que solo existen con -tags e2e.
func subcomandoExtra(args []string) (func(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer) error, bool) {
	if len(args) == 1 && args[0] == subcomandoE2ESemilla {
		return runE2ESemilla, true
	}
	return nil, false
}

// runE2ESemilla inicializa como dueno-pin (base, clave, Dueño) y fija el PIN
// tomado de POS_E2E_PIN (no va por argumento: se vería en ps).
func runE2ESemilla(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer) error {
	if err := datosE2E(getenv("POS_DIR_DATOS"), config.DirDatosProduccion); err != nil {
		fmt.Fprintln(stderr, "e2e-semilla: POS_DIR_DATOS tiene que ser una carpeta pos-e2e… dentro de la carpeta temporal.")
		return err
	}
	pin := registro.Secreto(getenv("POS_E2E_PIN"))
	if err := usuarios.ValidarFormatoPIN(pin); err != nil {
		fmt.Fprintln(stderr, "e2e-semilla: POS_E2E_PIN inválido.")
		return err
	}
	cfg, err := config.Cargar(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "configuración inválida: %v\n", err)
		return err
	}
	if err := bajoTemporal(cfg.DirSecretos, config.DirDatosProduccion); err != nil {
		fmt.Fprintln(stderr, "e2e-semilla: la carpeta de secretos tiene que estar dentro de la carpeta temporal.")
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
		return err
	}
	defer func() {
		if err := ini.base.Cerrar(); err != nil {
			logger.Error("no se pudo cerrar la base de datos", "error", err)
		}
	}()
	caja, err := idCajaPC(ctx, ini.base)
	if err != nil {
		return err
	}
	if err := ini.usuarios.FijarPINDueno(ctx, pin, caja); err != nil {
		fmt.Fprintln(stderr, txtNoSeGuardo)
		return err
	}
	if err := sembrarFiscalE2E(ctx, ini, getenv("POS_DIR_DATOS"), time.Now()); err != nil {
		fmt.Fprintln(stderr, "e2e-semilla: no se pudo sembrar el CUIT con certificado.")
		return err
	}
	// Las specs entran directo a la caja, sin la guía de primeros pasos.
	if err := ini.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO ajuste_sistema (clave, valor, updated_at)
			VALUES ('primer_uso_terminado', 1, ?)`, db.Fecha(time.Now()))
		return err
	}); err != nil {
		fmt.Fprintln(stderr, "e2e-semilla: no se pudo dar por terminada la guía.")
		return err
	}
	fmt.Fprintln(stdout, txtPINGuardado)
	return nil
}

// CUITs de la semilla fiscal (T-PC3-01): el primero ya tiene un certificado
// que vence en 29 días (muestra la alerta); el segundo no tiene certificado y
// su par de prueba queda en <POS_DIR_DATOS>/e2e/ para subirlo desde la pantalla.
const (
	CuitSemillaConCertificado = "20300000011"
	CuitSemillaParaCargar     = "27300000024"
	archivoCertE2E            = "certificado.crt"
	archivoClaveE2E           = "clave.key"
)

// sembrarFiscalE2E inserta los dos CUITs, cifra el certificado del primero y
// escribe el par del segundo. Los certificados son de prueba (autofirmados).
func sembrarFiscalE2E(ctx context.Context, ini *arranque, dirDatos string, ahora time.Time) error {
	cif, err := cifrado.NuevoCifrador(ini.clave)
	if err != nil {
		return err
	}
	repo := fiscalsqlite.NuevoRepositorio(ini.base, cif)
	vigente, err := certprueba.Generar(CuitSemillaConCertificado, ahora.AddDate(0, 0, 29))
	if err != nil {
		return err
	}
	paraCargar, err := certprueba.Generar(CuitSemillaParaCargar, ahora.AddDate(1, 0, 0))
	if err != nil {
		return err
	}
	f := db.Fecha(ahora)
	err = ini.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		for cuit, razon := range map[string]string{
			CuitSemillaConCertificado: "Almacén con certificado por vencer",
			CuitSemillaParaCargar:     "Verdulería sin certificado",
		} {
			if _, err := tx.ExecContext(ctx, `INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at)
				VALUES (?, ?, ?, ?)`, cuit, razon, f, f); err != nil {
				return err
			}
		}
		return repo.GuardarCertificado(ctx, tx, CuitSemillaConCertificado, vigente.CertPEM, registro.Secreto(vigente.ClavePEM), vigente.NotAfter, ahora)
	})
	if err != nil {
		return err
	}
	dir := filepath.Join(dirDatos, "e2e")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, archivoCertE2E), paraCargar.CertPEM, 0o600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, archivoClaveE2E), paraCargar.ClavePEM, 0o600)
}

// datosE2E es bajoTemporal más el nombre: el último segmento de la ruta (y
// el de la ruta con los enlaces resueltos) empieza con pos-e2e.
func datosE2E(ruta, dirProduccion string) error {
	if err := bajoTemporal(ruta, dirProduccion); err != nil {
		return err
	}
	real, err := filepath.EvalSymlinks(ruta)
	if err != nil {
		return fmt.Errorf("%w: %w", errFueraDelTemporal, err)
	}
	if !strings.HasPrefix(filepath.Base(ruta), prefijoDatosE2E) || !strings.HasPrefix(filepath.Base(real), prefijoDatosE2E) {
		return errFueraDelTemporal
	}
	return nil
}

// bajoTemporal exige una ruta absoluta, sin "..", que exista y que, con los
// enlaces resueltos, quede dentro de os.TempDir() (y no sea él mismo) y
// fuera de dirProduccion (TMPDIR se puede apuntar adonde sea).
func bajoTemporal(ruta, dirProduccion string) error {
	if ruta == "" || !filepath.IsAbs(ruta) {
		return errFueraDelTemporal
	}
	for _, p := range strings.Split(filepath.ToSlash(ruta), "/") {
		if p == ".." {
			return errFueraDelTemporal
		}
	}
	real, err := filepath.EvalSymlinks(ruta)
	if err != nil {
		return fmt.Errorf("%w: %w", errFueraDelTemporal, err)
	}
	tmp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return fmt.Errorf("%w: %w", errFueraDelTemporal, err)
	}
	if !dentroDe(real, tmp) {
		return errFueraDelTemporal
	}
	prod := filepath.Clean(dirProduccion)
	if r, err := filepath.EvalSymlinks(prod); err == nil {
		prod = r
	}
	if real == prod || dentroDe(real, prod) || filepath.Clean(ruta) == filepath.Clean(dirProduccion) ||
		dentroDe(filepath.Clean(ruta), filepath.Clean(dirProduccion)) {
		return errFueraDelTemporal
	}
	return nil
}

// dentroDe dice si ruta está estrictamente debajo de dir (ambas limpias).
func dentroDe(ruta, dir string) bool {
	if dir == string(filepath.Separator) {
		return ruta != dir && strings.HasPrefix(ruta, dir)
	}
	return strings.HasPrefix(ruta, dir+string(filepath.Separator))
}
