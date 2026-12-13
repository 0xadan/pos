// RF-25 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (T-PC4-03 a, tanda C).
// El Drive falso es determinista (código FALS-OK12, autoriza al 2.º sondeo), guarda los
// archivos en <dirDatos>/drive-falso/ y tiene fallas inyectables. Carpeta temporal, sin red.
package falso_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/backups/adaptadores/falso"
	"pos/backend/internal/backups/dominio"
)

func nuevo(t *testing.T) (*falso.Drive, string) {
	t.Helper()
	dir := t.TempDir()
	return falso.NuevoDrive(dir), dir
}

// Autorización: código fijo, pendiente en el 1.er sondeo, tokens en el 2.º; un código nuevo
// invalida el anterior; refrescar con otro token es invalid_grant.
func TestFalso_Autorizacion_Determinista(t *testing.T) {
	d, _ := nuevo(t)
	ctx := t.Context()
	cli := dominio.ClienteOAuth{ClientID: "id", ClientSecret: "secreto"}

	c, err := d.PedirCodigo(ctx, cli.ClientID)
	if err != nil {
		t.Fatal(err)
	}
	if c.CodigoUsuario != "FALS-OK12" || c.URLVerificacion != falso.URLVerificacion || c.DeviceCode != falso.DeviceCodePrefijo+"1" ||
		c.ExpiraEn != 30*time.Minute || c.Intervalo <= 0 {
		t.Fatalf("PedirCodigo = %+v", c)
	}
	if d.UltimoDeviceCode() != string(c.DeviceCode) {
		t.Errorf("UltimoDeviceCode = %q; quiero %q", d.UltimoDeviceCode(), string(c.DeviceCode))
	}
	if _, err := d.Sondear(ctx, cli, string(c.DeviceCode)); !errors.Is(err, dominio.ErrAutorizacionPendiente) {
		t.Fatalf("1.er Sondear = %v; quiero ErrAutorizacionPendiente", err)
	}
	tk, err := d.Sondear(ctx, cli, string(c.DeviceCode))
	if err != nil || tk.RefreshToken != falso.RefreshToken || tk.AccessToken != falso.AccessToken || tk.ExpiraEn <= 0 {
		t.Fatalf("2.º Sondear = %+v, %v; quiero los tokens del falso", tk, err)
	}

	c2, _ := d.PedirCodigo(ctx, cli.ClientID)
	if c2.DeviceCode != falso.DeviceCodePrefijo+"2" {
		t.Errorf("2.º código = %q", string(c2.DeviceCode))
	}
	if _, err := d.Sondear(ctx, cli, string(c.DeviceCode)); !errors.Is(err, dominio.ErrRechazado) {
		t.Errorf("Sondear con el código viejo = %v; quiero ErrRechazado", err)
	}
	if _, err := d.Sondear(ctx, cli, string(c2.DeviceCode)); !errors.Is(err, dominio.ErrAutorizacionPendiente) {
		t.Errorf("1.er Sondear del código nuevo = %v; quiero pendiente (el conteo se reinicia)", err)
	}

	if a, err := d.Refrescar(ctx, cli, falso.RefreshToken); err != nil || a.AccessToken != falso.AccessToken {
		t.Errorf("Refrescar = %+v, %v", a, err)
	}
	if _, err := d.Refrescar(ctx, cli, "otro-refresh"); !errors.Is(err, dominio.ErrReautorizar) {
		t.Errorf("Refrescar con otro token = %v; quiero ErrReautorizar", err)
	}
	if err := d.Revocar(ctx, falso.RefreshToken); err != nil || len(d.Revocados()) != 1 || d.Revocados()[0] != falso.RefreshToken {
		t.Errorf("Revocar: %v, revocados %v", err, d.Revocados())
	}
}

// Archivos: IDs, carpeta, subida resumable por trozos, 409 y files.get.
func TestFalso_Archivos_SubidaPorTrozos(t *testing.T) {
	d, dir := nuevo(t)
	otro, _ := nuevo(t)
	ctx := t.Context()

	id, err := d.GenerarID(ctx)
	id2, _ := d.GenerarID(ctx)
	idOtro, _ := otro.GenerarID(ctx)
	if err != nil || id == "" || id == id2 || id != idOtro {
		t.Fatalf("GenerarID = %q, %q (otra instancia %q), %v; quiero IDs no vacíos, distintos y deterministas", id, id2, idOtro, err)
	}
	carpeta, _ := d.GenerarID(ctx)
	if err := d.CrearCarpeta(ctx, carpeta, falso.NombreCarpeta); err != nil {
		t.Fatal(err)
	}
	if err := d.CrearCarpeta(ctx, carpeta, falso.NombreCarpeta); !errors.Is(err, dominio.ErrYaExiste) {
		t.Errorf("CrearCarpeta repetida = %v; quiero ErrYaExiste", err)
	}
	if d.Carpetas()[carpeta] != falso.NombreCarpeta {
		t.Errorf("Carpetas = %v", d.Carpetas())
	}

	contenido := []byte("0123456789")
	s := sha256.Sum256(contenido)
	meta := dominio.MetaSubida{ID: id, Nombre: "pos-backup-20261212-turno7.posbkp", CarpetaID: carpeta, Total: 10,
		AppProperties: map[string]string{"turno": "7", "sha256": hex.EncodeToString(s[:])}}
	sesion, err := d.IniciarSubida(ctx, meta)
	if err != nil || !strings.HasPrefix(sesion, falso.URLSesion) {
		t.Fatalf("IniciarSubida = %q, %v; quiero una sesión que empieza con falso.URLSesion", sesion, err)
	}
	llamadas := 0
	d.GanchoSubirTrozo(func() { llamadas++ })
	p, err := d.SubirTrozo(ctx, sesion, 0, contenido[:6], 10)
	if err != nil || p.Recibido != 6 || p.Archivo != nil {
		t.Fatalf("1.er trozo = %+v, %v; quiero Recibido 6 sin archivo", p, err)
	}
	if p, err := d.ConsultarSubida(ctx, sesion, 10); err != nil || p.Recibido != 6 || p.Archivo != nil {
		t.Errorf("ConsultarSubida = %+v, %v; quiero Recibido 6", p, err)
	}
	if _, err := d.SubirTrozo(ctx, sesion, 3, contenido[3:6], 10); !errors.Is(err, dominio.ErrRechazado) {
		t.Errorf("trozo fuera de lugar = %v; quiero ErrRechazado", err)
	}
	p, err = d.SubirTrozo(ctx, sesion, 6, contenido[6:], 10)
	if err != nil || p.Archivo == nil || p.Archivo.Tamano != 10 || p.Archivo.SHA256 != hex.EncodeToString(s[:]) || p.Archivo.ID != id {
		t.Fatalf("trozo final = %+v, %v; quiero el archivo completo con tamaño y sha256", p, err)
	}
	if llamadas != 3 {
		t.Errorf("gancho llamado %d veces; quiero 3 (una por SubirTrozo)", llamadas)
	}

	a, b, ok := d.Archivo(id)
	if !ok || string(b) != string(contenido) || a.Nombre != meta.Nombre || a.AppProperties["turno"] != "7" || len(a.Padres) != 1 || a.Padres[0] != carpeta {
		t.Errorf("Archivo = %+v %q %v", a, b, ok)
	}
	if got, err := d.Obtener(ctx, id); err != nil || got.SHA256 != hex.EncodeToString(s[:]) || got.Tamano != 10 {
		t.Errorf("Obtener = %+v, %v", got, err)
	}
	if _, err := d.Obtener(ctx, "no-existe"); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("Obtener de un ID inexistente = %v; quiero ErrNoExiste", err)
	}
	if _, err := d.IniciarSubida(ctx, meta); !errors.Is(err, dominio.ErrYaExiste) {
		t.Errorf("IniciarSubida de un ID existente = %v; quiero ErrYaExiste (409)", err)
	}
	if d.CantidadArchivos() != 1 {
		t.Errorf("CantidadArchivos = %d; quiero 1 (la carpeta no cuenta)", d.CantidadArchivos())
	}
	if ents, err := os.ReadDir(filepath.Join(dir, "drive-falso")); err != nil || len(ents) == 0 {
		t.Errorf("no hay archivos en <dirDatos>/drive-falso/: %v", err)
	}

	// PrecargarArchivo simula una subida anterior que sí terminó.
	d.PrecargarArchivo(dominio.ArchivoDrive{ID: "previo", Nombre: "x"}, []byte("abc"))
	if _, err := d.IniciarSubida(ctx, dominio.MetaSubida{ID: "previo", Total: 3}); !errors.Is(err, dominio.ErrYaExiste) {
		t.Errorf("IniciarSubida sobre un archivo precargado = %v; quiero ErrYaExiste", err)
	}
	if got, err := d.Obtener(ctx, "previo"); err != nil || got.Tamano != 3 {
		t.Errorf("Obtener(previo) = %+v, %v", got, err)
	}
}

// Fallas inyectables: sin red, una vez, siempre, reparar, sesión perdida, conteo de llamadas.
func TestFalso_FallasInyectables(t *testing.T) {
	d, _ := nuevo(t)
	ctx := t.Context()

	d.SinRed(true)
	for nombre, f := range map[string]func() error{
		"PedirCodigo": func() error { _, e := d.PedirCodigo(ctx, "x"); return e },
		"GenerarID":   func() error { _, e := d.GenerarID(ctx); return e },
		"Obtener":     func() error { _, e := d.Obtener(ctx, "x"); return e },
		"Revocar":     func() error { return d.Revocar(ctx, "x") },
	} {
		if err := f(); !errors.Is(err, dominio.ErrSinRed) {
			t.Errorf("%s sin red = %v; quiero ErrSinRed", nombre, err)
		}
	}
	if d.Llamadas(falso.OpGenerarID) != 1 || d.Llamadas(falso.OpTodas) != 4 {
		t.Errorf("llamadas = %d / %d; las fallidas también se cuentan", d.Llamadas(falso.OpGenerarID), d.Llamadas(falso.OpTodas))
	}
	d.SinRed(false)
	if _, err := d.GenerarID(ctx); err != nil {
		t.Errorf("GenerarID con red = %v", err)
	}

	d.FallarProxima(falso.OpGenerarID, dominio.ErrLimite{RetryAfter: 120 * time.Second})
	var lim dominio.ErrLimite
	if _, err := d.GenerarID(ctx); !errors.As(err, &lim) || lim.RetryAfter != 120*time.Second {
		t.Errorf("falla de una vez = %v; quiero ErrLimite 120 s", err)
	}
	if _, err := d.GenerarID(ctx); err != nil {
		t.Errorf("la falla de una vez se repitió: %v", err)
	}

	d.FallarSiempre(falso.OpGenerarID, dominio.ErrServidor)
	for i := 0; i < 3; i++ {
		if _, err := d.GenerarID(ctx); !errors.Is(err, dominio.ErrServidor) {
			t.Fatalf("FallarSiempre #%d = %v", i+1, err)
		}
	}
	if _, err := d.Obtener(ctx, "x"); errors.Is(err, dominio.ErrServidor) {
		t.Error("la falla de GenerarID alcanzó a Obtener")
	}
	d.Reparar()
	if _, err := d.GenerarID(ctx); err != nil {
		t.Errorf("tras Reparar = %v", err)
	}

	d.ReiniciarLlamadas()
	if d.Llamadas(falso.OpTodas) != 0 {
		t.Error("ReiniciarLlamadas no puso en cero")
	}

	// 401 y Drive lleno pasan tal cual.
	d.FallarProxima(falso.OpIniciarSubida, dominio.ErrDriveLleno)
	if _, err := d.IniciarSubida(ctx, dominio.MetaSubida{ID: "z", Total: 1}); !errors.Is(err, dominio.ErrDriveLleno) {
		t.Errorf("IniciarSubida = %v; quiero ErrDriveLleno", err)
	}

	// Sesión perdida: 404 una vez; con otra IniciarSubida se recomienza.
	meta := dominio.MetaSubida{ID: "w", Nombre: "w", Total: 3}
	ses, _ := d.IniciarSubida(ctx, meta)
	d.PerderSesion()
	if _, err := d.SubirTrozo(ctx, ses, 0, []byte("abc"), 3); !errors.Is(err, dominio.ErrNoExiste) {
		t.Fatalf("SubirTrozo con sesión perdida = %v; quiero ErrNoExiste", err)
	}
	if _, err := d.ConsultarSubida(ctx, ses, 3); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("ConsultarSubida de la sesión perdida = %v; quiero ErrNoExiste", err)
	}
	ses2, err := d.IniciarSubida(ctx, meta)
	if err != nil {
		t.Fatalf("IniciarSubida tras la pérdida = %v", err)
	}
	if p, err := d.SubirTrozo(ctx, ses2, 0, []byte("abc"), 3); err != nil || p.Archivo == nil {
		t.Errorf("SubirTrozo en la sesión nueva = %+v, %v", p, err)
	}
}
