// Package falso es el Drive falso determinista (POS_DRIVE=falso, pruebas y e2e).
//
// Determinista: código FALS-OK12, autoriza al 2.º sondeo de cada código, IDs
// id-falso-N. Los archivos completos también se escriben en
// <dirDatos>/drive-falso/. Las fallas se inyectan por operación.
package falso

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/registro"
)

const (
	CodigoUsuario   = "FALS-OK12"
	URLVerificacion = "https://www.google.com/device"
	// DeviceCodePrefijo + n (n = 1, 2, ... por cada PedirCodigo).
	DeviceCodePrefijo = "device-falso-"
	RefreshToken      = "refresh-falso-secreto"
	AccessToken       = "access-falso-secreto"
	URLSesion         = "https://www.googleapis.com/upload/drive/v3/files?upload_id=sesion-falsa-secreta"
	NombreCarpeta     = "POS Backups"
)

// Op identifica una operacion de los puertos para inyectar fallas y contar llamadas.
type Op string

const (
	OpPedirCodigo     Op = "PedirCodigo"
	OpSondear         Op = "Sondear"
	OpRefrescar       Op = "Refrescar"
	OpRevocar         Op = "Revocar"
	OpGenerarID       Op = "GenerarID"
	OpCrearCarpeta    Op = "CrearCarpeta"
	OpObtener         Op = "Obtener"
	OpIniciarSubida   Op = "IniciarSubida"
	OpSubirTrozo      Op = "SubirTrozo"
	OpConsultarSubida Op = "ConsultarSubida"
	// OpTodas: en Llamadas suma todas las operaciones.
	OpTodas Op = "*"
)

// Drive implementa dominio.AutorizacionDrive y dominio.ArchivosDrive.
type Drive struct {
	dir string

	mu        sync.Mutex
	sinRed    bool
	siempre   map[Op]error
	proxima   map[Op][]error
	llamadas  map[Op]int
	total     int
	gancho    func()
	codigos   int
	actual    string
	sondeos   map[string]int
	revocados []string
	ids       int
	carpetas  map[string]string
	archivos  map[string]*archivo
	sesiones  map[string]*sesion
	sesionesN int
	// perderProxima: PerderSesion sin sesiones abiertas pierde la proxima que se abra.
	perderProxima bool
	// sinSHA256: Drive no devuelve sha256Checksum (solo el de appProperties que puso el POS).
	sinSHA256 bool
}

type archivo struct {
	meta      dominio.ArchivoDrive
	contenido []byte
}

type sesion struct {
	meta    dominio.MetaSubida
	buf     []byte
	perdida bool
}

// NuevoDrive guarda los archivos en <dirDatos>/drive-falso/.
func NuevoDrive(dirDatos string) *Drive {
	return &Drive{
		dir: filepath.Join(dirDatos, "drive-falso"), siempre: map[Op]error{}, proxima: map[Op][]error{},
		llamadas: map[Op]int{}, sondeos: map[string]int{}, carpetas: map[string]string{},
		archivos: map[string]*archivo{}, sesiones: map[string]*sesion{},
	}
}

// Inyeccion de fallas.

// SinRed hace que toda operacion falle con ErrSinRed.
func (d *Drive) SinRed(v bool) { d.mu.Lock(); d.sinRed = v; d.mu.Unlock() }

// SinSHA256 hace que Drive no devuelva sha256Checksum en los archivos que guarda desde ahora.
func (d *Drive) SinSHA256(v bool) { d.mu.Lock(); d.sinSHA256 = v; d.mu.Unlock() }

// FallarProxima hace que la proxima llamada a op (una sola vez) devuelva err.
func (d *Drive) FallarProxima(op Op, err error) {
	d.mu.Lock()
	d.proxima[op] = append(d.proxima[op], err)
	d.mu.Unlock()
}

// FallarSiempre hace que toda llamada a op devuelva err hasta Reparar.
func (d *Drive) FallarSiempre(op Op, err error) { d.mu.Lock(); d.siempre[op] = err; d.mu.Unlock() }

// Reparar quita SinRed y todas las fallas.
func (d *Drive) Reparar() {
	d.mu.Lock()
	d.sinRed = false
	d.siempre = map[Op]error{}
	d.proxima = map[Op][]error{}
	d.mu.Unlock()
}

// PerderSesion invalida las sesiones de subida abiertas (404 al seguir usandolas).
// Si no hay ninguna abierta, se pierde la proxima que se abra.
func (d *Drive) PerderSesion() {
	d.mu.Lock()
	if len(d.sesiones) == 0 {
		d.perderProxima = true
	}
	for _, s := range d.sesiones {
		s.perdida = true
	}
	d.mu.Unlock()
}

// GanchoSubirTrozo llama a f en cada SubirTrozo, antes de procesarlo y sin el candado.
func (d *Drive) GanchoSubirTrozo(f func()) { d.mu.Lock(); d.gancho = f; d.mu.Unlock() }

// PrecargarArchivo simula un archivo que ya esta en Drive (subida anterior que termino).
func (d *Drive) PrecargarArchivo(a dominio.ArchivoDrive, contenido []byte) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.guardar(a, contenido)
}

// Inspeccion.

// Llamadas cuenta las llamadas a op (las fallidas tambien); OpTodas suma todas.
func (d *Drive) Llamadas(op Op) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	if op == OpTodas {
		return d.total
	}
	return d.llamadas[op]
}

func (d *Drive) ReiniciarLlamadas() {
	d.mu.Lock()
	d.llamadas = map[Op]int{}
	d.total = 0
	d.mu.Unlock()
}

func (d *Drive) Archivo(id string) (dominio.ArchivoDrive, []byte, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	a, ok := d.archivos[id]
	if !ok {
		return dominio.ArchivoDrive{}, nil, false
	}
	return copiaMeta(a.meta), append([]byte(nil), a.contenido...), true
}

func (d *Drive) CantidadArchivos() int { d.mu.Lock(); defer d.mu.Unlock(); return len(d.archivos) }

func (d *Drive) Carpetas() map[string]string {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make(map[string]string, len(d.carpetas))
	for k, v := range d.carpetas {
		out[k] = v
	}
	return out
}

func (d *Drive) Revocados() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]string(nil), d.revocados...)
}

func (d *Drive) UltimoDeviceCode() string { d.mu.Lock(); defer d.mu.Unlock(); return d.actual }

// entrar cuenta la llamada y devuelve la falla inyectada, si hay. Con el candado tomado.
func (d *Drive) entrar(op Op) error {
	d.llamadas[op]++
	d.total++
	if d.sinRed {
		return dominio.ErrSinRed
	}
	if err, ok := d.siempre[op]; ok {
		return err
	}
	if q := d.proxima[op]; len(q) > 0 {
		d.proxima[op] = q[1:]
		return q[0]
	}
	return nil
}

func copiaMeta(a dominio.ArchivoDrive) dominio.ArchivoDrive {
	a.Padres = append([]string(nil), a.Padres...)
	m := make(map[string]string, len(a.AppProperties))
	for k, v := range a.AppProperties {
		m[k] = v
	}
	a.AppProperties = m
	return a
}

// guardar deja el archivo completo en memoria y en disco. Con el candado tomado.
func (d *Drive) guardar(a dominio.ArchivoDrive, contenido []byte) dominio.ArchivoDrive {
	h := sha256.Sum256(contenido)
	a.Tamano = int64(len(contenido))
	a.SHA256 = hex.EncodeToString(h[:])
	if d.sinSHA256 {
		a.SHA256 = ""
	}
	d.archivos[a.ID] = &archivo{meta: copiaMeta(a), contenido: append([]byte(nil), contenido...)}
	if os.MkdirAll(d.dir, 0o700) == nil {
		_ = os.WriteFile(filepath.Join(d.dir, a.ID+".posbkp"), contenido, 0o600)
	}
	return copiaMeta(a)
}

func (d *Drive) PedirCodigo(_ context.Context, _ string) (dominio.CodigoDispositivo, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.entrar(OpPedirCodigo); err != nil {
		return dominio.CodigoDispositivo{}, err
	}
	d.codigos++
	d.actual = fmt.Sprintf("%s%d", DeviceCodePrefijo, d.codigos)
	d.sondeos[d.actual] = 0
	return dominio.CodigoDispositivo{DeviceCode: registro.Secreto(d.actual), CodigoUsuario: CodigoUsuario, URLVerificacion: URLVerificacion,
		ExpiraEn: 30 * time.Minute, Intervalo: time.Second}, nil
}

func (d *Drive) Sondear(_ context.Context, _ dominio.ClienteOAuth, deviceCode string) (dominio.TokensDrive, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.entrar(OpSondear); err != nil {
		return dominio.TokensDrive{}, err
	}
	if deviceCode != d.actual {
		return dominio.TokensDrive{}, dominio.ErrRechazado
	}
	d.sondeos[deviceCode]++
	if d.sondeos[deviceCode] < 2 {
		return dominio.TokensDrive{}, dominio.ErrAutorizacionPendiente
	}
	return dominio.TokensDrive{AccessToken: AccessToken, RefreshToken: RefreshToken, ExpiraEn: time.Hour}, nil
}

func (d *Drive) Refrescar(_ context.Context, _ dominio.ClienteOAuth, refresh string) (dominio.AccesoDrive, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.entrar(OpRefrescar); err != nil {
		return dominio.AccesoDrive{}, err
	}
	if refresh != RefreshToken {
		return dominio.AccesoDrive{}, dominio.ErrReautorizar
	}
	return dominio.AccesoDrive{AccessToken: AccessToken, ExpiraEn: time.Hour}, nil
}

func (d *Drive) Revocar(_ context.Context, token string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.entrar(OpRevocar); err != nil {
		return err
	}
	d.revocados = append(d.revocados, token)
	return nil
}

func (d *Drive) GenerarID(context.Context) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.entrar(OpGenerarID); err != nil {
		return "", err
	}
	d.ids++
	return fmt.Sprintf("id-falso-%d", d.ids), nil
}

func (d *Drive) CrearCarpeta(_ context.Context, id, nombre string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.entrar(OpCrearCarpeta); err != nil {
		return err
	}
	if _, ok := d.carpetas[id]; ok {
		return dominio.ErrYaExiste
	}
	d.carpetas[id] = nombre
	return nil
}

func (d *Drive) Obtener(_ context.Context, id string) (dominio.ArchivoDrive, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.entrar(OpObtener); err != nil {
		return dominio.ArchivoDrive{}, err
	}
	a, ok := d.archivos[id]
	if !ok {
		return dominio.ArchivoDrive{}, dominio.ErrNoExiste
	}
	return copiaMeta(a.meta), nil
}

func (d *Drive) IniciarSubida(_ context.Context, m dominio.MetaSubida) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.entrar(OpIniciarSubida); err != nil {
		return "", err
	}
	if _, ok := d.archivos[m.ID]; ok {
		return "", dominio.ErrYaExiste
	}
	d.sesionesN++
	url := fmt.Sprintf("%s-%d", URLSesion, d.sesionesN)
	d.sesiones[url] = &sesion{meta: m, perdida: d.perderProxima}
	d.perderProxima = false
	return url, nil
}

func (d *Drive) SubirTrozo(_ context.Context, ses string, desde int64, datos []byte, total int64) (dominio.ProgresoSubida, error) {
	d.mu.Lock()
	err := d.entrar(OpSubirTrozo)
	gancho := d.gancho
	d.mu.Unlock()
	if gancho != nil {
		gancho()
	}
	if err != nil {
		return dominio.ProgresoSubida{}, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	s, ok := d.sesiones[ses]
	if !ok || s.perdida {
		return dominio.ProgresoSubida{}, dominio.ErrNoExiste
	}
	if desde != int64(len(s.buf)) || total != s.meta.Total || len(datos) == 0 || desde+int64(len(datos)) > total {
		return dominio.ProgresoSubida{}, dominio.ErrRechazado
	}
	s.buf = append(s.buf, datos...)
	if int64(len(s.buf)) < total {
		return dominio.ProgresoSubida{Recibido: int64(len(s.buf))}, nil
	}
	a := d.guardar(dominio.ArchivoDrive{ID: s.meta.ID, Nombre: s.meta.Nombre, Padres: []string{s.meta.CarpetaID},
		AppProperties: s.meta.AppProperties}, s.buf)
	delete(d.sesiones, ses)
	return dominio.ProgresoSubida{Recibido: a.Tamano, Archivo: &a}, nil
}

func (d *Drive) ConsultarSubida(_ context.Context, ses string, _ int64) (dominio.ProgresoSubida, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.entrar(OpConsultarSubida); err != nil {
		return dominio.ProgresoSubida{}, err
	}
	s, ok := d.sesiones[ses]
	if !ok || s.perdida {
		return dominio.ProgresoSubida{}, dominio.ErrNoExiste
	}
	return dominio.ProgresoSubida{Recibido: int64(len(s.buf))}, nil
}

var (
	_ dominio.AutorizacionDrive = (*Drive)(nil)
	_ dominio.ArchivosDrive     = (*Drive)(nil)
)
