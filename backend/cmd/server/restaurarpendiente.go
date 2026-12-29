package main

// Recuperar una copia desde la pantalla (RF-74, ADR 0087): la pantalla deja la copia descifrada y validada en disco, y
// la base se reemplaza recién en el arranque siguiente, antes de abrirla. La frase no se guarda: acá solo queda la
// marca de qué carpeta instalar y qué se aceptó perder.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	fiscalservicio "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
)

const (
	archivoRestauracionPendiente = "restauracion-pendiente.json"
	archivoRestauracionResultado = "restauracion-resultado.json"
	prefijoStaging               = ".restauracion-"

	restauracionPendiente = "pendiente"
	restauracionAplicando = "aplicando"

	resultadoRestaurada = "restaurada"
	resultadoFallida    = "fallida"
)

// marcaRestauracion es lo que queda en disco entre confirmar y aplicar.
type marcaRestauracion struct {
	Estado        string    `json:"estado"`
	Staging       string    `json:"staging"` // nombre de la carpeta dentro de la de datos, nunca una ruta
	BackupID      int64     `json:"backup_id"`
	AutorizadoPor int64     `json:"autorizado_por"`
	Perdidas      perdidas  `json:"perdidas"`
	VenceEn       time.Time `json:"vence_en"`
	// Existian son los destinos que había antes de instalar: con eso se vuelve atrás si se corta a mitad de camino.
	Existian []string `json:"existian,omitempty"`
	// Apartar: al volver atrás, lo que se saca se guarda en vez de borrarse (no es seguro que sea de la copia).
	Apartar bool `json:"apartar,omitempty"`
}

// resultadoRestauracion es cómo terminó la última, para mostrarlo en la pantalla.
type resultadoRestauracion struct {
	Estado string    `json:"estado"`
	Motivo string    `json:"motivo,omitempty"`
	En     time.Time `json:"en"`
	Avisos []string  `json:"avisos"`
}

// escribirJSON reemplaza ruta entera o no la toca, con permisos 0600.
func escribirJSON(ruta string, v any) error {
	datos, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(ruta), ".tmp-*") // nace 0600
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(datos)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), ruta); err != nil {
		return err
	}
	return sincronizarDir(filepath.Dir(ruta))
}

func leerMarca(cfg config.Config) (*marcaRestauracion, error) {
	datos, err := os.ReadFile(filepath.Join(cfg.DirDatos, archivoRestauracionPendiente))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var m marcaRestauracion
	if err := json.Unmarshal(datos, &m); err != nil {
		return nil, apartarMarcaIlegible(cfg, err)
	}
	return &m, nil
}

// apartarMarcaIlegible saca del medio una marca que no se entiende, si no quedó nada a mitad de camino. Con algún
// «.rollback» no se sabe en qué quedó la instalación: es un error y no se arranca.
func apartarMarcaIlegible(cfg config.Config, causa error) error {
	for _, destino := range destinosRestauracion(cfg) {
		if _, err := os.Lstat(destino + ".rollback"); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s no se entiende y quedó una restauración a medias (%s.rollback): %w",
				archivoRestauracionPendiente, destino, causa)
		}
	}
	ruta := filepath.Join(cfg.DirDatos, archivoRestauracionPendiente)
	slog.Warn("marca de restauración ilegible: se aparta", "error", causa)
	return os.Rename(ruta, ruta+".ilegible-"+time.Now().Format("20060102-150405"))
}

// rutaStaging devuelve la carpeta de la marca, siempre dentro de la de datos; "" si el nombre no es de una.
func (m marcaRestauracion) rutaStaging(cfg config.Config) string {
	if !strings.HasPrefix(m.Staging, prefijoStaging) || filepath.Base(m.Staging) != m.Staging {
		return ""
	}
	return filepath.Join(cfg.DirDatos, m.Staging)
}

func destinosRestauracion(cfg config.Config) []string {
	rutaDB := filepath.Join(cfg.DirDatos, archivoBase)
	return []string{rutaDB, cfg.DirConfig, cfg.DirSecretos, rutaDB + "-wal", rutaDB + "-shm"}
}

// volverDeRestauracionCortada repone lo que había: lo apartado en «.rollback» vuelve a su lugar y lo que la
// restauración puso donde no había nada se saca. Se puede repetir.
func volverDeRestauracionCortada(cfg config.Config, m marcaRestauracion) error {
	sacar, ahora := os.RemoveAll, time.Now()
	if m.Apartar {
		sacar = func(destino string) error {
			if err := os.Rename(destino, rutaApartado(cfg, destino, ahora)); !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return nil
		}
	}
	for _, destino := range destinosRestauracion(cfg) {
		rollback := destino + ".rollback"
		_, err := os.Lstat(rollback)
		switch {
		case err == nil:
			if err := sacar(destino); err != nil {
				return err
			}
			if err := os.Rename(rollback, destino); err != nil {
				return err
			}
		case !errors.Is(err, fs.ErrNotExist):
			return err
		case !slices.Contains(m.Existian, destino): // no estaba antes: es de la copia
			if err := sacar(destino); err != nil {
				return err
			}
		}
	}
	return sincronizarDir(cfg.DirDatos)
}

// borrarMarca saca la marca y la copia descifrada.
func borrarMarca(cfg config.Config, m marcaRestauracion) error {
	if err := os.Remove(filepath.Join(cfg.DirDatos, archivoRestauracionPendiente)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := sincronizarDir(cfg.DirDatos); err != nil {
		return err
	}
	if s := m.rutaStaging(cfg); s != "" {
		return os.RemoveAll(s)
	}
	return nil
}

// deshacerRestauracionCortada deja todo como estaba si una instalación quedó a mitad de camino.
func deshacerRestauracionCortada(cfg config.Config) error {
	m, err := leerMarca(cfg)
	if err != nil || m == nil || m.Estado != restauracionAplicando {
		return err
	}
	if err := volverDeRestauracionCortada(cfg, *m); err != nil {
		return fmt.Errorf("volver de una restauración cortada: %w", err)
	}
	return borrarMarca(cfg, *m)
}

// empezarInstalacion deja en disco la marca «aplicando» con lo que hay antes de tocar nada: desde ahí, arrancar o repetir
// el comando vuelve solo a lo que había. Un «.rollback» de antes es de otra restauración cortada: puede ser la única copia
// buena, se aparta sin borrar (lo devuelve). Así, con la marca puesta, todo «.rollback» es de esta.
func empezarInstalacion(cfg config.Config, m *marcaRestauracion, ahora time.Time) (apartados []string, err error) {
	for _, destino := range destinosRestauracion(cfg) {
		apartado := rutaApartado(cfg, destino, ahora)
		if err := os.Rename(destino+".rollback", apartado); err == nil {
			apartados = append(apartados, apartado)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return apartados, fmt.Errorf("apartar lo de una restauración anterior: %w", err)
		}
		if _, err := os.Lstat(destino); err == nil {
			m.Existian = append(m.Existian, destino)
		}
	}
	m.Estado = restauracionAplicando
	pasoRestauracion()
	return apartados, escribirJSON(filepath.Join(cfg.DirDatos, archivoRestauracionPendiente), m)
}

// rutaApartado es dónde se guarda un «.rollback» ajeno. El -wal queda con el nombre de su base: así SQLite lo encuentra.
func rutaApartado(cfg config.Config, destino string, ahora time.Time) string {
	marca, rutaDB := ".anterior-"+ahora.Format("20060102-150405"), filepath.Join(cfg.DirDatos, archivoBase)
	if sufijo, ok := strings.CutPrefix(destino, rutaDB); ok {
		return rutaDB + marca + sufijo
	}
	return destino + marca
}

// quitarMarcaInstalacion da por buena la instalación. Va antes de borrar lo anterior: con la marca puesta y lo anterior
// borrado, un corte «volvería» a algo que ya no está.
func quitarMarcaInstalacion(cfg config.Config) error {
	pasoRestauracion()
	if err := os.Remove(filepath.Join(cfg.DirDatos, archivoRestauracionPendiente)); err != nil {
		return err
	}
	return sincronizarDir(cfg.DirDatos)
}

// reponerRestauracionSinMarca vuelve a lo que había si `restaurar-backup` de una versión sin marca se cortó a mitad de
// camino. Se reconoce porque quedó la base apartada y falta la base, la configuración o la clave, con su «.rollback» al
// lado. Con todo en su lugar no toca nada. Deja primero la marca, para que un corte acá tampoco quede a medias.
func reponerRestauracionSinMarca(cfg config.Config) (bool, error) {
	hay := func(ruta string) bool {
		_, err := os.Lstat(ruta)
		return !errors.Is(err, fs.ErrNotExist)
	}
	rutaDB := filepath.Join(cfg.DirDatos, archivoBase)
	if !hay(rutaDB + ".rollback") {
		return false, nil
	}
	_, errClave := cifrado.CargarClave(cfg.DirSecretos)
	faltaBase := !hay(rutaDB)
	falta := map[string]bool{
		rutaDB:          faltaBase,
		cfg.DirConfig:   !hay(cfg.DirConfig),
		cfg.DirSecretos: errors.Is(errClave, cifrado.ErrClaveInexistente),
	}
	if !faltaBase && (!falta[cfg.DirConfig] || !hay(cfg.DirConfig+".rollback")) &&
		(!falta[cfg.DirSecretos] || !hay(cfg.DirSecretos+".rollback")) {
		return false, nil
	}
	// Con la base puesta no hay forma de saber si es la de la copia o la de siempre: se guarda aparte.
	m := marcaRestauracion{Estado: restauracionAplicando, Apartar: !faltaBase}
	ahora := time.Now()
	for _, destino := range destinosRestauracion(cfg) {
		esWAL := destino != rutaDB && strings.HasPrefix(destino, rutaDB)
		if !faltaBase {
			// La base puesta es la de la copia: todo «.rollback» es de esa restauración, y un -wal sin el suyo es de la copia.
			if !esWAL || hay(destino+".rollback") {
				m.Existian = append(m.Existian, destino)
			}
			continue
		}
		// Sin base puesta no se llegó a poner nada nuevo: lo que está en su lugar es lo de siempre, y su «.rollback», de
		// otra vez.
		m.Existian = append(m.Existian, destino)
		if hay(destino) && !falta[destino] {
			if err := os.Rename(destino+".rollback", rutaApartado(cfg, destino, ahora)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return false, err
			}
		}
	}
	if err := escribirJSON(filepath.Join(cfg.DirDatos, archivoRestauracionPendiente), m); err != nil {
		return false, err
	}
	return true, deshacerRestauracionCortada(cfg)
}

// revisarDespuesDeRestaurar corre en el arranque, después de la marca: borra las copias descifradas que hayan quedado y
// frena si la base quedó apartada sin reponer, porque arrancar crearía una vacía.
func revisarDespuesDeRestaurar(cfg config.Config, logger *slog.Logger) error {
	quedaron, err := filepath.Glob(filepath.Join(cfg.DirDatos, prefijoStaging+"*"))
	if err != nil {
		return err
	}
	for _, ruta := range quedaron {
		if err := os.RemoveAll(ruta); err != nil {
			logger.Error("no se pudo borrar una copia descifrada", "error", err)
		}
	}
	rutaDB := filepath.Join(cfg.DirDatos, archivoBase)
	if _, err := os.Lstat(rutaDB); !errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if _, err := os.Lstat(rutaDB + ".rollback"); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return &errInicio{"La base quedó apartada por una restauración que no terminó (pos.db.rollback). Volvé a ponerla antes de arrancar.",
		errors.New("falta pos.db y existe pos.db.rollback")}
}

// descartarRestauracionPendiente anula lo que haya pedido la pantalla (y deshace lo que se hubiera cortado). La usan
// los comandos que cambian la base: una marca vieja no puede aplicarse después.
func descartarRestauracionPendiente(cfg config.Config) error {
	m, err := leerMarca(cfg)
	if err != nil || m == nil {
		return err
	}
	if m.Estado == restauracionAplicando {
		if err := volverDeRestauracionCortada(cfg, *m); err != nil {
			return fmt.Errorf("volver de una restauración cortada: %w", err)
		}
	}
	return borrarMarca(cfg, *m)
}

// impedimentoRestaurar dice por qué no se puede reemplazar la base en este momento; "" si se puede.
func impedimentoRestaurar(ctx context.Context, q lectorSQL) (string, error) {
	for _, c := range []struct {
		consulta, motivo string
	}{
		{"SELECT EXISTS (SELECT 1 FROM caja_turno WHERE estado = 'ABIERTO')",
			"Primero cerrá la caja (Cierre Z)."},
		{`SELECT EXISTS (SELECT 1 FROM intento_cobro WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout'))
			OR EXISTS (SELECT 1 FROM intento_cobro_cc WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout'))`,
			"Hay un cobro sin terminar. Resolvelo y probá de nuevo."},
		{`SELECT EXISTS (SELECT 1 FROM comprobante_fiscal WHERE estado = 'PendienteCAE' AND numero IS NOT NULL)
			OR EXISTS (SELECT 1 FROM outbox WHERE estado = 'EN_PROCESO' AND evento = '` + fiscalservicio.EventoComprobanteEmisionPedida + `')`,
			"Hay una factura a medio mandar a ARCA. Resolvela en Facturas pendientes y probá de nuevo."},
	} {
		var hay bool
		if err := q.QueryRowContext(ctx, c.consulta).Scan(&hay); err != nil {
			return "", err
		}
		if hay {
			return c.motivo, nil
		}
	}
	return "", nil
}

// aplicarRestauracionPendiente instala la copia confirmada desde la pantalla. Corre al arrancar, con el puerto ya
// tomado y la base sin abrir. Si algo no cierra, queda la base que estaba y se anota por qué; solo devuelve error si
// no se pudo volver atrás, y entonces no se arranca.
func aplicarRestauracionPendiente(ctx context.Context, cfg config.Config, modoARCA string, logger *slog.Logger, ahora time.Time) error {
	m, err := leerMarca(cfg)
	if err != nil || m == nil {
		return err
	}
	anotar := func(estado, motivo string, avisos []string) error {
		r := resultadoRestauracion{Estado: estado, Motivo: motivo, En: ahora.UTC(), Avisos: avisos}
		if r.Avisos == nil {
			r.Avisos = []string{}
		}
		return escribirJSON(filepath.Join(cfg.DirDatos, archivoRestauracionResultado), r)
	}
	// descartar deja la base que está. Primero borra (libera lugar) y después anota. Solo es un error si queda en disco
	// una marca que dice «aplicando»: con el servidor andando, el arranque siguiente no puede «volver» desde ella.
	descartar := func(motivo string) error {
		logger.Warn("no se restauró la copia", "motivo", motivo)
		if err := borrarMarca(cfg, *m); err != nil {
			if quedo, errM := leerMarca(cfg); errM != nil || (quedo != nil && quedo.Estado == restauracionAplicando) {
				return errors.Join(err, errM)
			}
			logger.Error("no se pudo borrar lo del pedido descartado", "error", err)
		}
		if err := anotar(resultadoFallida, motivo, nil); err != nil {
			logger.Error("no se pudo anotar el resultado de la restauración", "error", err)
		}
		return nil
	}
	if m.Estado == restauracionAplicando {
		if err := volverDeRestauracionCortada(cfg, *m); err != nil {
			return fmt.Errorf("volver de una restauración cortada: %w", err)
		}
		return descartar("Se cortó la recuperación a mitad de camino. Quedó todo como estaba.")
	}

	staging := m.rutaStaging(cfg)
	if staging == "" || m.Estado != restauracionPendiente {
		return descartar("El pedido de recuperación no se entiende. Quedó todo como estaba.")
	}
	if ahora.After(m.VenceEn) {
		return descartar("Pasó demasiado tiempo desde que la confirmaste. Quedó todo como estaba.")
	}
	motivo, err := revisarAntesDeInstalar(ctx, cfg, staging, m.Perdidas)
	if err != nil {
		logger.Error("no se pudo revisar la copia antes de instalarla", "error", err)
		motivo = "No se pudo revisar la copia. Quedó todo como estaba."
	}
	if motivo != "" {
		return descartar(motivo)
	}

	const noPreparada = "No se pudo preparar la recuperación. Quedó todo como estaba."
	apartados, err := empezarInstalacion(cfg, m, ahora)
	if err != nil {
		logger.Error("no se pudo preparar la restauración", "error", err)
		return descartar(noPreparada)
	}
	var avisos []string
	for _, a := range apartados {
		avisos = append(avisos, "Lo de una restauración anterior que se había cortado quedó en "+a+".")
	}

	_, err = instalarRestauracion(ctx, cfg, logger, pedidoRestauracion{
		staging: staging, accion: AccionRestaurarBackup, autorizadoPor: &m.AutorizadoPor,
		detalle: map[string]any{"modo": "pantalla", "backup_id": m.BackupID},
		// El resultado, con el aviso de la facturación pausada, queda en disco antes de sacar la marca, y la marca antes
		// de borrar lo anterior: un corte no pierde el aviso ni «vuelve» a algo que ya no está.
		antesDeConfirmar: func(res restaurado) error {
			if res.fraseCargada {
				avisos = append(avisos, txtFraseRestaurada)
			}
			var b strings.Builder
			res.freno.avisar(&b)
			if s := strings.TrimSpace(b.String()); s != "" {
				avisos = append(avisos, strings.Split(s, "\n")...)
			}
			if err := anotar(resultadoRestaurada, "", avisos); err != nil {
				return fmt.Errorf("anotar el resultado: %w", err)
			}
			return quitarMarcaInstalacion(cfg)
		},
	})
	if err != nil {
		logger.Error("falló la restauración pedida desde la pantalla", "error", err)
		// Se repite la vuelta atrás por si algo no se pudo reponer; si sigue sin poder, no se arranca.
		if errV := volverDeRestauracionCortada(cfg, *m); errV != nil {
			return fmt.Errorf("volver de una restauración fallida: %w", errors.Join(err, errV))
		}
		return descartar("No se pudo instalar la copia. Quedó todo como estaba.")
	}
	logger.Info("copia restaurada desde la pantalla", "backup_id", m.BackupID)
	if err := borrarMarca(cfg, *m); err != nil {
		logger.Error("no se pudo borrar la copia descifrada", "error", err)
	}
	return nil
}

// revisarAntesDeInstalar vuelve a mirar, con la base actual, que se pueda reemplazar y que no se pierda más de lo que
// se aceptó.
func revisarAntesDeInstalar(ctx context.Context, cfg config.Config, staging string, aceptadas perdidas) (motivo string, err error) {
	actual, err := db.AbrirExistenteSinMigrar(ctx, filepath.Join(cfg.DirDatos, archivoBase))
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, actual.Cerrar()) }()
	if motivo, err := impedimentoRestaurar(ctx, actual.Lector()); err != nil || motivo != "" {
		return motivo, err
	}
	p, err := perdidasContra(ctx, actual.Lector(), staging)
	if err != nil {
		return "", err
	}
	if p.masQue(aceptadas) {
		return "Se cargaron cosas nuevas después de confirmar. Pedí la recuperación de nuevo.", nil
	}
	return "", nil
}

// perdidasContra cuenta lo que la base actual tiene y la copia descifrada en staging no.
func perdidasContra(ctx context.Context, actual lectorSQL, staging string) (perdidas, error) {
	copia, err := db.AbrirExistenteSinMigrar(ctx, filepath.Join(staging, "datos", archivoBase))
	if err != nil {
		return perdidas{}, fmt.Errorf("abrir la base de la copia: %w", err)
	}
	p, err := posterioresAlBackup(ctx, actual, copia.Lector())
	return p, errors.Join(err, copia.Cerrar())
}

func (p perdidas) masQue(o perdidas) bool {
	return p.Ventas > o.Ventas || p.Facturas > o.Facturas || p.Cuenta > o.Cuenta
}
