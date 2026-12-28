package main

// API de «Recuperar una copia» (RF-74, ADR 0087), en dos pasos: preparar descifra y revisa la copia y dice qué se
// pierde; confirmar la deja anotada y apaga el servidor para que se instale al volver a arrancar. Las verificaciones
// son las de `pos-server restaurar-backup`.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/backups"
	backupsservicio "pos/backend/internal/backups/servicio"
	catalogo "pos/backend/internal/catalogo/servicio"
	ia "pos/backend/internal/compras_ia/servicio"
	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	hwservicio "pos/backend/internal/hardware/servicio"
	pagos "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/atajos"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const (
	// plazoConfirmar es cuánto vale una copia preparada; plazoAplicar, cuánto la marca hasta el arranque siguiente.
	plazoConfirmar = 10 * time.Minute
	plazoAplicar   = 15 * time.Minute
)

type preparada struct {
	id       string
	backupID int64
	staging  string // ruta completa
	perdidas perdidas
	vence    time.Time
	timer    *time.Timer
}

type recuperador struct {
	cfg      config.Config
	ini      *arranque
	backups  *backupsservicio.Servicio
	modoARCA string
	logger   *slog.Logger
	detener  func() // apaga el servidor en orden; systemd lo vuelve a levantar

	mu         sync.Mutex
	lista      *preparada
	confirmada bool
}

func nuevoRecuperador(cfg config.Config, ini *arranque, svc *backupsservicio.Servicio, modoARCA string, logger *slog.Logger,
	detener func()) *recuperador {
	return &recuperador{cfg: cfg, ini: ini, backups: svc, modoARCA: modoARCA, logger: logger, detener: detener}
}

// Rutas registra los tres endpoints; el Cajero no los usa (shared/permisos).
func (r *recuperador) Rutas() servidor.Registrador {
	return func(mux *http.ServeMux) {
		mux.HandleFunc("POST /api/backups/{id}/restaurar/preparar", r.preparar)
		mux.HandleFunc("POST /api/backups/restaurar/confirmar", r.confirmar)
		mux.HandleFunc("GET /api/backups/restauracion", r.resultado)
	}
}

// descartar borra la copia preparada y no confirmada (queda descifrada en disco).
func (r *recuperador) descartar() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.soltar()
}

// soltar va con r.mu tomado.
func (r *recuperador) soltar() {
	if r.lista == nil {
		return
	}
	r.lista.timer.Stop()
	if err := os.RemoveAll(r.lista.staging); err != nil {
		r.logger.Error("no se pudo borrar la copia preparada", "error", err)
	}
	r.lista = nil
}

// autorizar pide el PIN del Dueño, salvo que ya esté verificado en esta pantalla (la contraseña de las copias se pide igual).
func (r *recuperador) autorizar(w http.ResponseWriter, req *http.Request, pin registro.Secreto) (int64, bool) {
	if strings.TrimSpace(string(pin)) == "" && !r.ini.usuarios.Exento(req.Context()) {
		servidor.ResponderError(w, http.StatusConflict, "pin_requerido", "Ingresá el PIN del Dueño.")
		return 0, false
	}
	disp, ok := sesion.DispositivoDe(req.Context())
	if !ok {
		r.fallo(w, errors.New("sin dispositivo en la sesión"))
		return 0, false
	}
	aut, err := r.ini.usuarios.RequierePIN(req.Context(), usuarios.Solicitud{
		Accion: AccionRestaurarBackup, OperadorID: operador.ID(req.Context(), r.ini.dueno.ID),
		DispositivoID: disp.ID, PIN: pin,
	})
	if err != nil {
		if !r.ini.usuarios.ResponderErrorPIN(w, err) {
			r.fallo(w, err)
		}
		return 0, false
	}
	return aut.AutorizadoPor, true
}

func (r *recuperador) fallo(w http.ResponseWriter, err error) {
	r.logger.Error("recuperar una copia", "error", err)
	servidor.ResponderError(w, http.StatusInternalServerError, "error_interno",
		"No se pudo recuperar la copia. Quedó todo como estaba.")
}

type perdidasJSON struct {
	Ventas            int `json:"ventas"`
	Facturas          int `json:"facturas"`
	MovimientosCuenta int `json:"movimientos_cuenta"`
}

func (r *recuperador) preparar(w http.ResponseWriter, req *http.Request) {
	id, err := strconv.ParseInt(req.PathValue("id"), 10, 64)
	var in struct {
		PIN   registro.Secreto `json:"pin"`
		Frase registro.Secreto `json:"frase"`
	}
	if errJSON := servidor.LeerJSON(w, req, &in); errJSON != nil || err != nil || id <= 0 {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", "Los datos no son válidos.")
		return
	}
	if _, ok := r.autorizar(w, req, in.PIN); !ok {
		return
	}
	if in.Frase == "" {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", "Escribí la contraseña de las copias.")
		return
	}
	if !r.mu.TryLock() {
		servidor.ResponderError(w, http.StatusConflict, "restauracion_en_curso", "Ya se está recuperando una copia. Esperá un momento.")
		return
	}
	defer r.mu.Unlock()
	if r.confirmada {
		servidor.ResponderError(w, http.StatusConflict, "restauracion_en_curso", "Ya se confirmó una recuperación. El sistema se está reiniciando.")
		return
	}
	ctx := req.Context()
	if motivo, err := impedimentoRestaurar(ctx, r.ini.base.Lector()); err != nil {
		r.fallo(w, err)
		return
	} else if motivo != "" {
		servidor.ResponderError(w, http.StatusConflict, "no_ahora", motivo)
		return
	}
	copia, ruta, err := r.backups.CopiaLocal(ctx, id)
	switch {
	case errors.Is(err, backupsservicio.ErrCopiaInexistente):
		servidor.ResponderError(w, http.StatusNotFound, "no_existe", "Esa copia ya no está en la PC.")
		return
	case errors.Is(err, backupsservicio.ErrCopiaAlterada):
		servidor.ResponderError(w, http.StatusConflict, "copia_danada", "El archivo de esa copia está dañado. Elegí otra.")
		return
	case err != nil:
		r.fallo(w, err)
		return
	}
	r.soltar()
	staging, err := os.MkdirTemp(r.cfg.DirDatos, prefijoStaging+"*")
	if err != nil {
		r.fallo(w, err)
		return
	}
	queda := false
	defer func() {
		if !queda {
			_ = os.RemoveAll(staging)
		}
	}()
	switch err := backups.Restaurar(ctx, ruta, staging, in.Frase); {
	case errors.Is(err, backups.ErrFrase):
		servidor.ResponderError(w, http.StatusForbidden, "frase_incorrecta", "Esa contraseña no abre la copia.")
		return
	case errors.Is(err, backups.ErrPaquete), errors.Is(err, backups.ErrFormato):
		servidor.ResponderError(w, http.StatusConflict, "copia_danada", "El archivo de esa copia está dañado. Elegí otra.")
		return
	case err != nil:
		r.fallo(w, err)
		return
	}
	p, err := perdidasContra(ctx, r.ini.base.Lector(), staging)
	if err != nil {
		r.fallo(w, err)
		return
	}
	if motivo := r.revisarCopia(ctx, staging); motivo != "" {
		servidor.ResponderError(w, http.StatusConflict, "copia_incompatible", motivo)
		return
	}

	var azar [16]byte
	if _, err := rand.Read(azar[:]); err != nil {
		r.fallo(w, err)
		return
	}
	lista := &preparada{id: hex.EncodeToString(azar[:]), backupID: id, staging: staging, perdidas: p,
		vence: time.Now().Add(plazoConfirmar)}
	lista.timer = time.AfterFunc(plazoConfirmar, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.lista == lista {
			r.soltar()
		}
	})
	r.lista, queda = lista, true

	// Lo que se pierde y las fotos ya los dice la pantalla (lienzo H-Recuperar-copia): acá solo va lo que no está ahí.
	avisos := []string{}
	if p.Facturas > 0 {
		avisos = append(avisos, "Esas facturas existen o pueden existir en ARCA, pero el POS no las va a conocer. Anotalas antes de seguir: si las volvés a facturar, salen dos veces.")
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"restauracion_id": lista.id,
		"copia_de":        copia.CreadoEn.UTC().Format(time.RFC3339),
		"perdidas":        perdidasJSON{p.Ventas, p.Facturas, p.Cuenta},
		"avisos":          avisos,
		"vence_en":        lista.vence.UTC().Format(time.RFC3339),
	})
}

// revisarCopia prueba, sobre la copia descifrada, lo que haría fallar el arranque después: que este programa la pueda
// abrir, que sea del mismo entorno de ARCA y que su configuración se pueda leer. "" si está todo bien.
func (r *recuperador) revisarCopia(ctx context.Context, staging string) string {
	base, err := db.Abrir(ctx, filepath.Join(staging, "datos", archivoBase), migrations.Archivos)
	if err != nil {
		r.logger.Warn("la copia no se puede abrir con esta versión", "error", err)
		return "Esa copia es de una versión más nueva del programa o está dañada. No se puede recuperar acá."
	}
	_, err = fiscalsqlite.VerificarEntornoARCA(ctx, base, r.modoARCA, time.Now().UTC())
	if err = errors.Join(err, base.Cerrar()); err != nil {
		r.logger.Warn("la copia es de otro entorno de ARCA", "error", err)
		return "Esa copia es de otro modo de ARCA (pruebas o producción). No se puede recuperar acá."
	}
	if err := validarConfigRestaurable(filepath.Join(staging, "config"), r.cfg, r.logger); err != nil {
		r.logger.Warn("la configuración de la copia no se puede leer", "error", err)
		return "La configuración guardada en esa copia no sirve con esta versión del programa."
	}
	return ""
}

func (r *recuperador) confirmar(w http.ResponseWriter, req *http.Request) {
	var in struct {
		PIN          registro.Secreto `json:"pin"`
		ID           string           `json:"restauracion_id"`
		Confirmacion string           `json:"confirmacion"`
	}
	if err := servidor.LeerJSON(w, req, &in); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", "Los datos no son válidos.")
		return
	}
	autID, ok := r.autorizar(w, req, in.PIN)
	if !ok {
		return
	}
	if !strings.EqualFold(strings.TrimSpace(in.Confirmacion), palabraRestaurar) {
		servidor.ResponderError(w, http.StatusBadRequest, "falta_confirmar", "Para seguir, escribí "+palabraRestaurar+".")
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	l := r.lista
	if l == nil || l.id != in.ID || time.Now().After(l.vence) {
		servidor.ResponderError(w, http.StatusConflict, "preparacion_vencida", "Pasó demasiado tiempo. Empezá de nuevo.")
		return
	}
	ctx := req.Context()
	if motivo, err := impedimentoRestaurar(ctx, r.ini.base.Lector()); err != nil {
		r.fallo(w, err)
		return
	} else if motivo != "" {
		servidor.ResponderError(w, http.StatusConflict, "no_ahora", motivo)
		return
	}
	ahora, err := perdidasContra(ctx, r.ini.base.Lector(), l.staging)
	if err != nil {
		r.fallo(w, err)
		return
	}
	if ahora.masQue(l.perdidas) {
		r.soltar()
		servidor.ResponderError(w, http.StatusConflict, "preparacion_vencida", "Se cargaron cosas nuevas. Empezá de nuevo para ver qué se pierde.")
		return
	}
	// El resultado de una recuperación anterior no puede pasar por el de esta.
	if err := os.Remove(filepath.Join(r.cfg.DirDatos, archivoRestauracionResultado)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		r.fallo(w, err)
		return
	}
	m := marcaRestauracion{Estado: restauracionPendiente, Staging: filepath.Base(l.staging), BackupID: l.backupID,
		AutorizadoPor: autID, Perdidas: l.perdidas, VenceEn: time.Now().UTC().Add(plazoAplicar)}
	if err := escribirJSON(filepath.Join(r.cfg.DirDatos, archivoRestauracionPendiente), m); err != nil {
		r.fallo(w, err)
		return
	}
	l.timer.Stop()
	r.lista, r.confirmada = nil, true // la carpeta queda para el arranque
	servidor.ResponderJSON(w, http.StatusAccepted, map[string]any{"estado": "reiniciando"})
	r.logger.Info("recuperación de copia confirmada; se reinicia", "backup_id", l.backupID)
	r.detener()
}

func (r *recuperador) resultado(w http.ResponseWriter, _ *http.Request) {
	var out *resultadoRestauracion
	datos, err := os.ReadFile(filepath.Join(r.cfg.DirDatos, archivoRestauracionResultado))
	if err == nil {
		out = &resultadoRestauracion{}
		err = json.Unmarshal(datos, out)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		r.fallo(w, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"resultado": out})
}

// validarConfigRestaurable lee la configuración de la copia como la lee el arranque: un archivo que lo frena dejaría la
// PC sin POS después de recuperar.
func validarConfigRestaurable(dir string, cfg config.Config, logger *slog.Logger) error {
	ruta := func(n string) string { return filepath.Join(dir, n) }
	features, err := flags.Cargar(ruta("features.json"))
	if err != nil {
		return err
	}
	balanza, errBalanza := cargarConfigBalanza(ruta("balanza.json"))
	_, errAtajos := cargarAtajos(ruta("atajos.json"), logger)
	_, errIA := ia.CargarConfig(ruta("ia.json"))
	_, errImpresora := hwservicio.CargarConfigImpresora(ruta("impresora.json"))
	_, errComercio := hwservicio.CargarComercio(ruta("comercio.json"))
	_, errCobros := pagos.CargarConfigCobrosRecibidos(ruta("cobros_recibidos.json"))
	_, errImportador := catalogo.CargarConfigImportador(ruta("importador_starpos.json"))
	if errors.Is(errImportador, os.ErrNotExist) {
		errImportador = nil
	}
	return errors.Join(atajos.ValidarUmbral(features.LectorUmbralMs), errAtajos, errIA, errImpresora, errComercio, errCobros,
		errImportador, errBalanza, verificarRutaBalanza(balanza, cfg.DirSecretos, cfg.DirConfig))
}
