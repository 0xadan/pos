// RNF-01 RNF-02 RNF-04 RNF-05 RN-07 @PC-6 T-PC6-12: subcomando
// `pos-server diagnostico [imprimir]` (informe de puesta en marcha). Acá siempre
// con carpetas en t.TempDir(), Sistema falso, POS_IMPRESORA=falso y el servidor
// de la carga sintética detrás del transporte solo-loopback de TestMain (ADR
// 0049): nunca la impresora, la base ni las carpetas reales.
//
// Contrato que asumen estas pruebas (backend/cmd/server):
//
//	const subcomandoDiagnostico = "diagnostico"
//	const txtUsoDiagnostico = "Uso: pos-server diagnostico [imprimir]"
//	func runDiagnostico(ctx, getenv, args []string, sis diagnostico.Sistema, carga diagnostico.Carga, rel reloj.Reloj, stdout, stderr io.Writer) int
//	type cargaSintetica struct{}  // implementa diagnostico.Carga
package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/diagnostico"
	"pos/backend/internal/shared/diagnostico/adaptadores/falso"
	"pos/backend/internal/shared/reloj"
)

const (
	marcaClave = "MARCA-CLAVE-DATOS-7f3a9c1e"
	marcaToken = "APP_USR-MARCA-TOKEN-0000"
)

// carpetasReales arma las cuatro carpetas separadas y sembradas, con la config
// del repositorio copiada.
type carpetasReales struct {
	datos, config, secretos, backups string
}

func sembrar(t *testing.T) carpetasReales {
	t.Helper()
	base := t.TempDir()
	c := carpetasReales{
		datos:    filepath.Join(base, "datos"),
		config:   filepath.Join(base, "cfg"),
		secretos: filepath.Join(base, "sec"),
		backups:  filepath.Join(base, "bkp"),
	}
	for _, d := range []string{c.datos, c.config, c.secretos, c.backups} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	ents, err := os.ReadDir(filepath.Join("..", "..", "..", "config"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".json") {
			escribir(t, filepath.Join(c.config, e.Name()), string(leerArchivo(t, filepath.Join("..", "..", "..", "config", e.Name()))), 0o640)
		}
	}
	escribir(t, filepath.Join(c.datos, "pos.db"), "SQLite format 3\x00 base ficticia del local", 0o600)
	escribir(t, filepath.Join(c.secretos, "clave-datos"), marcaClave, 0o600)
	escribir(t, filepath.Join(c.backups, "pos-backup-x.posbkp"), "backup ficticio", 0o640)
	return c
}

func escribir(t *testing.T, ruta, contenido string, modo os.FileMode) {
	t.Helper()
	if err := os.WriteFile(ruta, []byte(contenido), modo); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ruta, modo); err != nil {
		t.Fatal(err)
	}
}

func (c carpetasReales) env() map[string]string {
	return map[string]string{
		"POS_DIR_DATOS":    c.datos,
		"POS_DIR_CONFIG":   c.config,
		"POS_DIR_SECRETOS": c.secretos,
		"POS_DIR_BACKUPS":  c.backups,
		"POS_IMPRESORA":    "falso",
		"POS_ARCA":         "falso",
		"POS_LOG_FORMATO":  "texto",
	}
}

// foto describe nombre, modo y contenido de todo lo que hay bajo las carpetas.
func foto(t *testing.T, dirs ...string) map[string]string {
	t.Helper()
	m := map[string]string{}
	for _, d := range dirs {
		err := filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := e.Info()
			if err != nil {
				return err
			}
			cont := ""
			if !e.IsDir() {
				b, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				cont = string(b)
			}
			m[p] = info.Mode().String() + "|" + cont
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return m
}

func sinRestos(t *testing.T, datos string) {
	t.Helper()
	rest, _ := filepath.Glob(filepath.Join(datos, ".diagnostico-*"))
	if len(rest) != 0 {
		t.Errorf("quedaron restos temporales: %v", rest)
	}
}

func relojDiagnostico() reloj.Reloj {
	return reloj.NuevoFalso(time.Date(2026, 12, 16, 13, 32, 0, 0, time.UTC))
}

// TestDiagnostico_CargaReal: RNF-01 RNF-02 «4.000 productos y un ticket de 50 ítems».
// La carga no hereda POS_* del proceso y no deja restos (Parada 1).
func TestDiagnostico_CargaReal(t *testing.T) {
	c := sembrar(t)
	// Variables «de producción» heredables: carpetas centinela y adaptadores reales
	// (el transporte solo-loopback los cortaría igual).
	otras := sembrar(t)
	t.Setenv("POS_DIR_SECRETOS", otras.secretos)
	t.Setenv("POS_DIR_BACKUPS", otras.backups)
	t.Setenv("POS_DIR_CONFIG", otras.config)
	t.Setenv("POS_MP", "mercadopago")
	t.Setenv("POS_EAN", "openfoodfacts")
	t.Setenv("POS_DRIVE", "google")
	centinela := foto(t, otras.secretos, otras.backups, otras.config)
	antes := foto(t, c.datos, c.secretos, c.backups)

	// Un resto de una corrida cortada se borra al empezar.
	resto := filepath.Join(c.datos, ".diagnostico-viejo")
	if err := os.MkdirAll(filepath.Join(resto, "datos"), 0o700); err != nil {
		t.Fatal(err)
	}
	pasado := time.Now().Add(-time.Hour) // más de 10 min: no es de otra corrida en curso
	if err := os.Chtimes(resto, pasado, pasado); err != nil {
		t.Fatal(err)
	}

	inicio := time.Now()
	m, err := cargaSintetica{}.Medir(t.Context(), c.datos, c.config)
	t.Logf("carga real: %v", time.Since(inicio))
	if err != nil {
		t.Fatalf("Medir: %v", err)
	}
	if m.Productos != 4000 {
		t.Errorf("Productos = %d; quiero 4000", m.Productos)
	}
	if m.Items != 50 {
		t.Errorf("Items = %d; quiero 50", m.Items)
	}
	if m.RSSBytes == 0 || m.PeorBusqueda <= 0 || m.PeorSQLite <= 0 {
		t.Errorf("Medicion con ceros: %+v", m)
	}
	sinRestos(t, c.datos)
	if got := foto(t, c.datos, c.secretos, c.backups); !igualFoto(got, antes) {
		t.Errorf("la carga tocó las carpetas reales:\nantes %v\ndespués %v", antes, got)
	}
	if got := foto(t, otras.secretos, otras.backups, otras.config); !igualFoto(got, centinela) {
		t.Error("la carga usó las rutas POS_DIR_* heredadas del proceso")
	}
}

func igualFoto(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// TestDiagnostico_SoloLee: RNF-04 «no cambia nada del sistema». Con la carga real
// y un Sistema falso, las cuatro carpetas quedan idénticas.
func TestDiagnostico_SoloLee(t *testing.T) {
	c := sembrar(t)
	env := c.env()
	env["POS_MP_TOKEN"] = marcaToken
	antes := foto(t, c.datos, c.config, c.secretos, c.backups)

	var out, errOut bytes.Buffer
	cod := runDiagnostico(t.Context(), entorno(env), nil, falso.Nuevo(), cargaSintetica{}, relojDiagnostico(), &out, &errOut)
	if cod != 0 && cod != 1 {
		t.Fatalf("código = %d; quiero 0 o 1\nstderr: %s", cod, errOut.String())
	}
	if !strings.Contains(out.String(), "Diagnóstico del POS") || !strings.Contains(out.String(), "Resultado:") {
		t.Errorf("stdout sin cabecera o resumen:\n%s", out.String())
	}
	if got := foto(t, c.datos, c.config, c.secretos, c.backups); !igualFoto(got, antes) {
		t.Errorf("el diagnóstico cambió las carpetas reales:\nantes %v\ndespués %v", antes, got)
	}
	sinRestos(t, c.datos)
	if _, err := os.Stat(filepath.Join(c.datos, archivoImpresoraFalsa)); !os.IsNotExist(err) {
		t.Errorf("sin «imprimir» no se abre la impresora (err=%v)", err)
	}
	for _, s := range []string{marcaClave, marcaToken} {
		if strings.Contains(out.String()+errOut.String(), s) {
			t.Errorf("el informe contiene %q", s)
		}
	}
}

// TestDiagnostico_Imprimir: RNF-05 la página de prueba existente, sin pulso.
func TestDiagnostico_Imprimir(t *testing.T) {
	c := sembrar(t)
	escribir(t, filepath.Join(c.config, "comercio.json"),
		`{"nombre_fantasia":"Almacén La Esquina","direccion":"Av. Siempre Viva 742","telefono":"11 4444-5555"}`, 0o640)
	_ = os.Remove(filepath.Join(c.config, "impresora.json"))
	var out, errOut bytes.Buffer
	cod := runDiagnostico(t.Context(), entorno(c.env()), []string{"imprimir"}, falso.Nuevo(), &falso.CargaFija{M: diagnostico.Medicion{
		RSSBytes: 1 << 20, PeorBusqueda: time.Millisecond, PeorSQLite: time.Millisecond, Productos: 4000, Items: 50}},
		relojDiagnostico(), &out, &errOut)
	if cod != 0 && cod != 1 {
		t.Fatalf("código = %d\nstderr: %s", cod, errOut.String())
	}
	got := leerArchivo(t, filepath.Join(c.datos, archivoImpresoraFalsa))
	quiero := leerArchivo(t, filepath.Join("..", "..", "..", "testdata", "escpos", "pagina-prueba.bin"))
	if !bytes.Equal(got, quiero) {
		t.Errorf("se mandó %q; quiero testdata/escpos/pagina-prueba.bin", got)
	}
	if bytes.Contains(got, []byte("\x1bp")) {
		t.Error("mandó el pulso del cajón (ESC p)")
	}
	if !strings.Contains(out.String(), "✅ OK     Página de prueba") {
		t.Errorf("falta el renglón «Página de prueba» ✅:\n%s", out.String())
	}
}

// TestDiagnostico_Imprimir_Falla: sin carpeta de config legible la página falla
// y el código es 1 (❌ en el renglón 14).
func TestDiagnostico_Imprimir_Falla(t *testing.T) {
	c := sembrar(t)
	env := c.env()
	env["POS_IMPRESORA"] = filepath.Join(c.datos, "no-existe", "impresora")
	var out, errOut bytes.Buffer
	cod := runDiagnostico(t.Context(), entorno(env), []string{"imprimir"}, falso.Nuevo(), &falso.CargaFija{}, relojDiagnostico(), &out, &errOut)
	if cod != 1 {
		t.Errorf("código = %d; quiero 1", cod)
	}
	if !strings.Contains(out.String(), "❌ FALLA  Página de prueba") {
		t.Errorf("falta el renglón «Página de prueba» ❌:\n%s", out.String())
	}
}

// TestDiagnostico_Uso: código 2 ante uso inválido o configuración inválida.
func TestDiagnostico_Uso(t *testing.T) {
	if !strings.Contains(txtUso, "diagnostico") {
		t.Errorf("txtUso no menciona diagnostico: %q", txtUso)
	}
	if subcomandoDiagnostico != "diagnostico" {
		t.Fatalf("subcomando = %q", subcomandoDiagnostico)
	}
	c := sembrar(t)
	malo := c.env()
	malo["POS_DIR_DATOS"] = "relativa/no-vale"
	logMalo := c.env()
	logMalo["POS_LOG_FORMATO"] = "xml"
	casos := []struct {
		nombre string
		env    map[string]string
		args   []string
		uso    bool
	}{
		{"argumento desconocido", c.env(), []string{"foo"}, true},
		{"imprimir con sobrante", c.env(), []string{"imprimir", "x"}, true},
		{"dos argumentos válidos", c.env(), []string{"imprimir", "imprimir"}, true},
		{"ruta relativa", malo, nil, false},
		{"formato de log inválido", logMalo, nil, false},
	}
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			var out, errOut bytes.Buffer
			cod := runDiagnostico(t.Context(), entorno(k.env), k.args, falso.Nuevo(), &falso.CargaFija{}, relojDiagnostico(), &out, &errOut)
			if cod != 2 {
				t.Errorf("código = %d; quiero 2", cod)
			}
			if k.uso && !strings.Contains(errOut.String(), txtUsoDiagnostico) {
				t.Errorf("stderr sin el uso: %q", errOut.String())
			}
			if !k.uso && strings.TrimSpace(errOut.String()) == "" {
				t.Error("stderr vacío ante configuración inválida")
			}
			if out.Len() != 0 {
				t.Errorf("stdout no vacío: %q", out.String())
			}
		})
	}
}

// TestDiagnostico_Codigos: 0 sin ❌ aunque haya ⚠; 1 con alguna falla.
func TestDiagnostico_FallaDeCarga(t *testing.T) {
	c := sembrar(t)
	var out, errOut bytes.Buffer
	carga := &falso.CargaFija{Err: os.ErrInvalid}
	cod := runDiagnostico(t.Context(), entorno(c.env()), nil, falso.Nuevo(), carga, relojDiagnostico(), &out, &errOut)
	if cod != 1 {
		t.Errorf("código = %d; quiero 1 (la carga falló: RAM y búsqueda ❌)", cod)
	}
	if carga.Llamadas != 1 {
		t.Errorf("la carga corrió %d veces; quiero 1", carga.Llamadas)
	}
	if carga.Trabajo != c.datos || carga.Config != c.config {
		t.Errorf("Medir(%q, %q); quiero (%q, %q)", carga.Trabajo, carga.Config, c.datos, c.config)
	}
}

// T-PC6-12: los restos .diagnostico-* se borran solo si son carpetas viejas.
func TestDiagnostico_LimpiaSoloRestosViejos(t *testing.T) {
	dir := t.TempDir()
	ajeno := t.TempDir()
	viejo := filepath.Join(dir, prefijoTrabajoDiagnostico+"viejo")
	nuevo := filepath.Join(dir, prefijoTrabajoDiagnostico+"nuevo")
	archivo := filepath.Join(dir, prefijoTrabajoDiagnostico+"archivo")
	enlace := filepath.Join(dir, prefijoTrabajoDiagnostico+"enlace")
	for _, d := range []string{viejo, nuevo} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(archivo, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(ajeno, enlace); err != nil {
		t.Fatal(err)
	}
	pasado := time.Now().Add(-time.Hour)
	if err := os.Chtimes(viejo, pasado, pasado); err != nil {
		t.Fatal(err)
	}
	limpiarRestosDiagnostico(dir, time.Now())
	if _, err := os.Lstat(viejo); !os.IsNotExist(err) {
		t.Error("el resto viejo tenía que borrarse")
	}
	for _, p := range []string{nuevo, archivo, enlace, ajeno} {
		if _, err := os.Lstat(p); err != nil {
			t.Errorf("no tenía que tocar %s: %v", p, err)
		}
	}
}

// T-PC6-12: el chequeo de POS_ARCA y arcaDe aceptan y rechazan lo mismo.
func TestDiagnostico_ModoARCAIgualQueArcaDe(t *testing.T) {
	for _, v := range []string{"homologacion", "produccion", "falso", "", "otro", "Produccion", " falso"} {
		getenv := func(k string) string {
			if k == "POS_ARCA" {
				return v
			}
			return ""
		}
		_, err := arcaDe(getenv)
		r := diagnostico.ChequearModoARCA(diagnostico.Unidad{}, getenv)
		if (err == nil) != (r.Marca != diagnostico.Falla) {
			t.Errorf("POS_ARCA=%q: arcaDe err=%v, chequeo marca=%d", v, err, r.Marca)
		}
	}
}
