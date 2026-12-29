// T-PC6-12 tanda A: informe, código de salida y ausencia de secretos.
// RNF-04 (secretos fuera del informe), RNF-05, RNF-15 (hora de Buenos Aires),
// sec. 13.
package diagnostico_test

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	d "pos/backend/internal/shared/diagnostico"
	"pos/backend/internal/shared/diagnostico/adaptadores/falso"
)

var ahora = time.Date(2026, 12, 16, 13, 32, 0, 0, time.UTC) // 10:32 en Buenos Aires

var etiquetas = []string{d.EtImpresora, d.EtUdev, d.EtGrupos, d.EtCUPS, d.EtPermisos, d.EtReloj,
	d.EtEspacio, d.EtEscritura, d.EtRAM, d.EtBusqueda, d.EtBackup, d.EtUPS, d.EtARCA, d.EtCelulares}

func golden(t *testing.T, archivo, got string) {
	t.Helper()
	quiero, err := os.ReadFile("testdata/" + archivo)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(quiero) {
		t.Errorf("%s distinto.\n--- got ---\n%s\n--- quiero ---\n%s", archivo, got, quiero)
	}
}

// sec. 13 "Informe": formato exacto, todo OK.
func TestInforme_Golden_TodoOK(t *testing.T) {
	i := d.Informe{Version: "1.2.3", Ahora: ahora, UsuarioActual: "pos", UsuarioServicio: "pos", Datos: "/srv/pos"}
	for _, e := range etiquetas {
		i.Resultados = append(i.Resultados, d.Resultado{Marca: d.OK, Etiqueta: e, Detalle: "todo bien."})
	}
	golden(t, "informe_ok.txt", i.Texto())
	if c := i.Codigo(); c != 0 {
		t.Errorf("código = %d, quiero 0", c)
	}
}

// Fallas y avisos, sin unidad pos.service; la falla pasa a código 1.
func TestInforme_Golden_ConFallas(t *testing.T) {
	i := d.Informe{Version: "1.2.3", Ahora: ahora, UsuarioActual: "arod", UsuarioServicio: "arod", SinUnidad: true, Datos: "/srv/pos",
		Resultados: []d.Resultado{
			{Marca: d.OK, Etiqueta: d.EtImpresora, Detalle: "/dev/impresora-prueba es un dispositivo y se puede escribir."},
			{Marca: d.Falla, Etiqueta: d.EtUdev, Detalle: "falta /etc/udev/rules.d/99-epson-pos.rules. Corré el instalador."},
			{Marca: d.Aviso, Etiqueta: d.EtBackup, Detalle: "pos-backup-x.posbkp del 12/12/2026 18:05, 3,2 MiB (hace 4 días)."},
			{Marca: d.Falla, Etiqueta: d.EtRAM, Detalle: "no se pudo medir."},
		}}
	golden(t, "informe_fallas.txt", i.Texto())
	if c := i.Codigo(); c != 1 {
		t.Errorf("código = %d, quiero 1", c)
	}
}

// Parada 1: un aviso no cuenta como falla.
func TestInforme_Codigo(t *testing.T) {
	casos := []struct {
		nombre string
		marcas []d.Marca
		quiero int
	}{
		{"todo ok", []d.Marca{d.OK, d.OK}, 0},
		{"solo avisos", []d.Marca{d.OK, d.Aviso, d.Aviso}, 0},
		{"una falla", []d.Marca{d.OK, d.Falla, d.Aviso}, 1},
		{"varias fallas", []d.Marca{d.Falla, d.Falla}, 1},
	}
	for _, c := range casos {
		i := d.Informe{}
		for _, m := range c.marcas {
			i.Resultados = append(i.Resultados, d.Resultado{Marca: m, Etiqueta: "x"})
		}
		if got := i.Codigo(); got != c.quiero {
			t.Errorf("%s: código %d, quiero %d", c.nombre, got, c.quiero)
		}
	}
}

// Fixture: todo en orden, con la unidad pos.service activa.
func entornoOK() (*falso.Sistema, *falso.CargaFija, d.Parametros) {
	s := falso.Nuevo()
	r := sembrarPermisos(s)
	r.Impresora = "/dev/impresora-prueba"
	s.Dispositivo("/dev/impresora-prueba")
	s.Archivo(udev, `SYMLINK+="epson-pos"`, 0, 0, 0o644)
	s.GruposDe["pos"] = []string{"pos", "lp", "dialout"}
	s.Comando("lpstat -v", "", d.ErrSinComando)
	s.Dir("/etc/modprobe.d", 0, 0, 0o755)
	s.Archivo("/proc/modules", "usblp 24576 0 - Live 0x0\n", 0, 0, 0o444)
	s.Comando(cmdReloj, "NTPSynchronized=yes\nTimezone=America/Argentina/Buenos_Aires\n", nil)
	s.Dir(backups, 1000, 1000, 0o750)
	s.ArchivoDe(backups+"/pos-backup-a.posbkp", 2048, ahora.Add(-3*time.Hour))
	sembrarUPS(s)
	s.Comando(cmdUnid, "LoadState=loaded\nUser=pos\nSupplementaryGroups=\nEnvironment=POS_ARCA=homologacion POS_MP_TOKEN=MARCA-MP-TOKEN\nMainPID=4242\n", nil)
	s.RSSDe[4242] = 60 << 20
	c := &falso.CargaFija{M: d.Medicion{RSSBytes: 80 << 20, PeorBusqueda: 20 * time.Millisecond, PeorSQLite: 2 * time.Millisecond, Productos: 4000, Items: 50}}
	return s, c, d.Parametros{Sis: s, Carga: c, Rutas: r, Version: "1.2.3", Ahora: ahora, Getenv: func(string) string { return "" }}
}

// Orquestación: 14 chequeos en orden fijo, una sola llamada a systemctl show, carga una vez.
func TestDiagnosticar_OrdenYUnidad(t *testing.T) {
	s, c, p := entornoOK()
	i := d.Diagnosticar(ctx, p)
	if len(i.Resultados) != 14 {
		t.Fatalf("resultados = %d, quiero 14", len(i.Resultados))
	}
	for n, e := range etiquetas {
		if i.Resultados[n].Etiqueta != e || i.Resultados[n].Marca != d.OK {
			t.Errorf("#%d = %+v, quiero %s OK", n+1, i.Resultados[n], e)
		}
	}
	if i.UsuarioServicio != "pos" || i.SinUnidad || i.UsuarioActual != "pos" || i.Datos != datos {
		t.Errorf("cabecera = %+v", i)
	}
	if i.Codigo() != 0 || !strings.Contains(i.Texto(), "Resultado: 14 OK, 0 fallas, 0 avisos.") {
		t.Errorf("código %d, texto:\n%s", i.Codigo(), i.Texto())
	}
	n := 0
	for _, e := range s.Ejecutados {
		if strings.HasPrefix(e, "systemctl show") {
			n++
		}
		if strings.Contains(e, "modprobe") {
			t.Errorf("ejecutó %q", e)
		}
	}
	if n != 1 {
		t.Errorf("systemctl show llamado %d veces, quiero 1", n)
	}
	if c.Llamadas != 1 || c.Trabajo != datos || c.Config != cfg {
		t.Errorf("carga: llamadas=%d trabajo=%q config=%q", c.Llamadas, c.Trabajo, c.Config)
	}
}

// Sin unidad: usuario del servicio = actual, POS_ARCA del proceso, y el informe lo dice.
func TestDiagnosticar_SinUnidad(t *testing.T) {
	s, _, p := entornoOK()
	s.Comando(cmdUnid, "LoadState=not-found\nUser=\nSupplementaryGroups=\nEnvironment=\nMainPID=0\n", nil)
	p.Getenv = func(k string) string {
		if k == "POS_ARCA" {
			return "produccion"
		}
		return ""
	}
	i := d.Diagnosticar(ctx, p)
	if !i.SinUnidad || i.UsuarioServicio != "pos" {
		t.Errorf("cabecera = %+v", i)
	}
	if !strings.Contains(i.Texto(), "sin unidad pos.service") {
		t.Errorf("el texto no avisa que no hay unidad:\n%s", i.Texto())
	}
	if len(i.Resultados) != 14 {
		t.Fatalf("resultados = %d, quiero 14", len(i.Resultados))
	}
	if r := i.Resultados[12]; r.Marca != d.OK || !strings.Contains(r.Detalle, "produccion") {
		t.Errorf("ARCA = %+v", r)
	}
	// Sin systemctl también cuenta como sin unidad.
	s2, _, p2 := entornoOK()
	s2.Comando(cmdUnid, "", d.ErrSinComando)
	if i2 := d.Diagnosticar(ctx, p2); !i2.SinUnidad {
		t.Errorf("sin systemctl debería ser SinUnidad: %+v", i2)
	}
}

// RNF-04: ninguna marca sembrada sale por stdout (el informe es lo único que se imprime).
func TestInforme_SinSecretos(t *testing.T) {
	marcas := []string{"MARCA-CLAVE-DATOS", "MARCA-MP-TOKEN", "MARCA-UPS", "MARCA-LPSTAT"}
	s, c, p := entornoOK()
	s.Archivo(clave, marcas[0], 1000, 1000, 0o600)
	s.Archivo(upsmon, "MONITOR ups@localhost 1 upsmon MARCA-UPS primary\nSHUTDOWNCMD \"/sbin/shutdown -h +0\"\n", 0, 0, 0o640)
	s.Comando("lpstat -v", "device for Otra: ipp://u:MARCA-LPSTAT@servidor/p\n", nil)
	c.Err = errors.New("la carga falló") // también la rama de error
	i := d.Diagnosticar(ctx, p)
	txt := i.Texto()
	for _, m := range marcas {
		if strings.Contains(txt, m) {
			t.Errorf("el informe contiene %s:\n%s", m, txt)
		}
	}
	if !strings.Contains(txt, "Resultado:") {
		t.Errorf("el informe no se armó:\n%q", txt)
	}
}
