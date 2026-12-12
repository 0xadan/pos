// Criterio PC-3, RN-10, CP-24, RN-16, RF-09, RF-10 @PC-3 (T-PC3-10, tanda C): subcomando `pos-server homologacion`.
// Sin red: puertos falsos (WSAA falso, WSFE falso) y certificados de prueba de `fiscal/certprueba`.
//
// Contrato fijado (sin stubs: no compila hasta que el dev cree estos símbolos), paquete main:
//
//	type puertosHomologacion struct {
//	    wsaa fiscaldominio.WSAA
//	    wsfe fiscaldominio.WSFE
//	    raizTemporalProhibida string  // "" = os.TempDir() (N1); las pruebas inyectan otra para poder usar t.TempDir()
//	    dormir func(ctx context.Context, d time.Duration) error // nil = espera real; las pruebas la dejan sin espera
//	}
//	func runHomologacion(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer,
//	    p puertosHomologacion) error
//
// Flags: --dir --cert --clave --cuit --pv [--cantidad N] [--nc N] [--semilla S] [--condicion-invalida] [--conservar].
// Informe OK en stdout: contiene "Resultado: OK" (y "Resultado: FALLA" si hay fallas). Con --conservar, stdout
// contiene "Borrá la carpeta <ruta>" con la ruta de la carpeta homologacion-* creada dentro de --dir.
// ErrTAYaEmitido: devuelve error cuyo texto contiene "ya entregó un permiso" y no reintenta (1 llamada a WSAA).
// Todo error de guarda ocurre antes de tocar disco (--dir queda idéntico) y de llamar a los puertos.
package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	fiscalfalso "pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/certprueba"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/reloj"
)

const cuitHomologacion = "20123456786"

type fxHom struct {
	dir, cert, clave string
	par              certprueba.Par
	wsaa             *fiscalfalso.WSAA
	wsfe             *fiscalfalso.WSFE
	raiz             string
}

func nuevoFxHom(t *testing.T) *fxHom {
	t.Helper()
	par, err := certprueba.Generar(cuitHomologacion, time.Now().AddDate(0, 0, 200))
	if err != nil {
		t.Fatal(err)
	}
	arch := t.TempDir()
	f := &fxHom{
		dir: filepath.Join(t.TempDir(), "hom"), cert: filepath.Join(arch, "c.pem"), clave: filepath.Join(arch, "k.pem"),
		par: par, wsaa: fiscalfalso.NuevoWSAA(reloj.Sistema{}), wsfe: fiscalfalso.NuevoWSFE(), raiz: t.TempDir(),
	}
	if err := os.Mkdir(f.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.cert, par.CertPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.clave, par.ClavePEM, 0o600); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fxHom) puertos() puertosHomologacion {
	return puertosHomologacion{wsaa: f.wsaa, wsfe: f.wsfe, raizTemporalProhibida: f.raiz,
		dormir: func(context.Context, time.Duration) error { return nil }}
}

func (f *fxHom) args(extra ...string) []string {
	return append([]string{"--dir", f.dir, "--cert", f.cert, "--clave", f.clave, "--cuit", cuitHomologacion, "--pv", "7",
		"--cantidad", "6", "--nc", "2", "--semilla", "1"}, extra...)
}

func getenvHom(m map[string]string) func(string) string {
	if _, ok := m["POS_ARCA"]; !ok {
		m["POS_ARCA"] = "homologacion"
	}
	return func(k string) string { return m[k] }
}

func (f *fxHom) correr(ctx context.Context, env map[string]string, args ...string) (string, string, error) {
	var out, errOut bytes.Buffer
	err := runHomologacion(ctx, args, getenvHom(env), &out, &errOut, f.puertos())
	return out.String(), errOut.String(), err
}

func entradas(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var n []string
	for _, e := range es {
		n = append(n, e.Name())
	}
	return n
}

// RF-09 N1 N2 "guardas antes de tocar disco o red"
func TestHomologacion_Guardas(t *testing.T) {
	type caso struct {
		nombre string
		// prepara devuelve entorno y argumentos; puede modificar el fixture.
		prepara   func(t *testing.T, f *fxHom) (map[string]string, []string)
		nilWSAA   bool
		nilWSFE   bool
		vaciaRaiz bool
	}
	base := func(extra map[string]string) func(*testing.T, *fxHom) (map[string]string, []string) {
		return func(t *testing.T, f *fxHom) (map[string]string, []string) {
			env := map[string]string{"POS_DIR_DATOS": filepath.Join(t.TempDir(), "datos")}
			for k, v := range extra {
				env[k] = v
			}
			return env, f.args()
		}
	}
	sinFlag := func(flag string) func(*testing.T, *fxHom) (map[string]string, []string) {
		return func(t *testing.T, f *fxHom) (map[string]string, []string) {
			a := f.args()
			for i := 0; i < len(a); i++ {
				if a[i] == flag {
					a = append(a[:i:i], a[i+2:]...)
					break
				}
			}
			return map[string]string{"POS_DIR_DATOS": filepath.Join(t.TempDir(), "datos")}, a
		}
	}
	dirIgual := func(var_ string, subir bool) func(*testing.T, *fxHom) (map[string]string, []string) {
		return func(t *testing.T, f *fxHom) (map[string]string, []string) {
			env := map[string]string{}
			if var_ == "" { // contenedor de los datos
				env["POS_DIR_DATOS"] = filepath.Join(f.dir, "datos")
				if err := os.Mkdir(env["POS_DIR_DATOS"], 0o700); err != nil {
					t.Fatal(err)
				}
				return env, f.args()
			}
			env[var_] = f.dir
			if subir {
				env["POS_DIR_DATOS"] = f.dir
			} else if var_ != "POS_DIR_DATOS" {
				env["POS_DIR_DATOS"] = filepath.Join(t.TempDir(), "datos")
			}
			return env, f.args()
		}
	}
	casos := []caso{
		{nombre: "POS_ARCA vacío", prepara: base(map[string]string{"POS_ARCA": ""})},
		{nombre: "POS_ARCA produccion", prepara: base(map[string]string{"POS_ARCA": "produccion"})},
		{nombre: "POS_ARCA falso", prepara: base(map[string]string{"POS_ARCA": "falso"})},
		{nombre: "POS_ARCA otro", prepara: base(map[string]string{"POS_ARCA": "afip"})},
		{nombre: "wsaa nil", prepara: base(nil), nilWSAA: true},
		{nombre: "wsfe nil", prepara: base(nil), nilWSFE: true},
		{nombre: "falta --dir", prepara: sinFlag("--dir")},
		{nombre: "falta --cert", prepara: sinFlag("--cert")},
		{nombre: "falta --clave", prepara: sinFlag("--clave")},
		{nombre: "falta --cuit", prepara: sinFlag("--cuit")},
		{nombre: "falta --pv", prepara: sinFlag("--pv")},
		{nombre: "--dir es la carpeta de datos", prepara: dirIgual("POS_DIR_DATOS", false)},
		{nombre: "--dir es la carpeta de secretos", prepara: dirIgual("POS_DIR_SECRETOS", false)},
		{nombre: "--dir es la carpeta de config (N2)", prepara: dirIgual("POS_DIR_CONFIG", false)},
		{nombre: "--dir es la carpeta de backups (N2)", prepara: dirIgual("POS_DIR_BACKUPS", false)},
		{nombre: "--dir contiene los datos", prepara: dirIgual("", false)},
		{nombre: "--dir es <datos>/secretos derivado (N2)", prepara: func(t *testing.T, f *fxHom) (map[string]string, []string) {
			datos := t.TempDir()
			f.dir = filepath.Join(datos, "secretos")
			if err := os.Mkdir(f.dir, 0o700); err != nil {
				t.Fatal(err)
			}
			return map[string]string{"POS_DIR_DATOS": datos, "POS_DIR_SECRETOS": ""}, f.args()
		}},
		{nombre: "--dir ya tiene pos.db", prepara: func(t *testing.T, f *fxHom) (map[string]string, []string) {
			if err := os.WriteFile(filepath.Join(f.dir, "pos.db"), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
			return map[string]string{"POS_DIR_DATOS": filepath.Join(t.TempDir(), "datos")}, f.args()
		}},
		{nombre: "--dir bajo la raíz temporal prohibida", prepara: func(t *testing.T, f *fxHom) (map[string]string, []string) {
			f.raiz = filepath.Dir(f.dir)
			return map[string]string{"POS_DIR_DATOS": filepath.Join(t.TempDir(), "datos")}, f.args()
		}},
		{nombre: "N1: raíz vacía = os.TempDir() y --dir bajo os.TempDir()", vaciaRaiz: true, prepara: func(t *testing.T, f *fxHom) (map[string]string, []string) {
			if !strings.HasPrefix(f.dir, os.TempDir()) {
				t.Skipf("t.TempDir() no está bajo os.TempDir(): %s", os.TempDir())
			}
			return map[string]string{"POS_DIR_DATOS": filepath.Join(t.TempDir(), "datos")}, f.args()
		}},
		{nombre: "--dir no es 0700", prepara: func(t *testing.T, f *fxHom) (map[string]string, []string) {
			if err := os.Chmod(f.dir, 0o755); err != nil {
				t.Fatal(err)
			}
			return map[string]string{"POS_DIR_DATOS": filepath.Join(t.TempDir(), "datos")}, f.args()
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			f := nuevoFxHom(t)
			env, args := c.prepara(t, f)
			p := f.puertos()
			if c.nilWSAA {
				p.wsaa = nil
			}
			if c.nilWSFE {
				p.wsfe = nil
			}
			if c.vaciaRaiz {
				p.raizTemporalProhibida = ""
			}
			antes := entradas(t, f.dir)
			var out, errOut bytes.Buffer
			err := runHomologacion(t.Context(), args, getenvHom(env), &out, &errOut, p)
			if err == nil {
				t.Fatalf("quiero error de guarda; salió bien:\n%s", out.String())
			}
			if despues := entradas(t, f.dir); strings.Join(antes, ",") != strings.Join(despues, ",") {
				t.Errorf("la guarda tocó el disco: antes %v, después %v", antes, despues)
			}
			if f.wsaa.Llamadas() != 0 || f.wsfe.Llamadas() != 0 {
				t.Errorf("la guarda llamó a los puertos: wsaa=%d wsfe=%d", f.wsaa.Llamadas(), f.wsfe.Llamadas())
			}
		})
	}
}

// Criterio PC-3, RN-10, CP-24 @PC-3 "corrida contra puertos falsos"
func TestHomologacion_PuntaAPunta(t *testing.T) {
	f := nuevoFxHom(t)
	datos := t.TempDir()
	if err := os.WriteFile(filepath.Join(datos, "pos.db"), []byte("base del local"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(datos, "marca"), []byte("intacto"), 0o600); err != nil {
		t.Fatal(err)
	}
	antes := leerCarpeta(t, datos)

	out, errOut, err := f.correr(t.Context(), map[string]string{"POS_DIR_DATOS": datos}, f.args()...)
	if err != nil {
		t.Fatalf("runHomologacion: %v\nstdout:\n%s\nstderr:\n%s", err, out, errOut)
	}
	if !strings.Contains(out, "Resultado: OK") {
		t.Errorf("el informe no dice «Resultado: OK»:\n%s", out)
	}
	if f.wsaa.Llamadas() == 0 || f.wsfe.Llamadas() == 0 {
		t.Errorf("no se usaron los puertos: wsaa=%d wsfe=%d", f.wsaa.Llamadas(), f.wsfe.Llamadas())
	}
	if got := leerCarpeta(t, datos); got != antes {
		t.Errorf("la carpeta de datos cambió:\nantes:   %q\ndespués: %q", antes, got)
	}
	if n := entradas(t, f.dir); len(n) != 0 {
		t.Errorf("la carpeta propia no se borró al final: %v", n)
	}
}

func leerCarpeta(t *testing.T, dir string) string {
	t.Helper()
	var sb strings.Builder
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		sb.WriteString(p + "=" + string(b) + ";")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return sb.String()
}

// RF-09 "--conservar deja la base sin credencial ni TA"
func TestHomologacion_ConservarSinCredencial(t *testing.T) {
	f := nuevoFxHom(t)
	out, errOut, err := f.correr(t.Context(), map[string]string{"POS_DIR_DATOS": t.TempDir()}, f.args("--conservar")...)
	if err != nil {
		t.Fatalf("runHomologacion: %v\n%s\n%s", err, out, errOut)
	}
	carpetas := entradas(t, f.dir)
	if len(carpetas) != 1 || !strings.HasPrefix(carpetas[0], "homologacion-") {
		t.Fatalf("quiero una sola carpeta homologacion-*, hay %v", carpetas)
	}
	ruta := filepath.Join(f.dir, carpetas[0])
	if !strings.Contains(out, "Borrá la carpeta "+ruta) {
		t.Errorf("falta el aviso «Borrá la carpeta %s»:\n%s", ruta, out)
	}
	dbs, _ := filepath.Glob(filepath.Join(ruta, "*.db"))
	if len(dbs) != 1 {
		t.Fatalf("quiero una base en %s, hay %v", ruta, dbs)
	}
	raw, err := sql.Open("sqlite", "file:"+dbs[0]+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	var filas, conCred int
	if err := raw.QueryRow(`SELECT COUNT(*), COALESCE(SUM(ta_cifrado IS NOT NULL OR cert_cifrado IS NOT NULL
		OR clave_privada_cifrada IS NOT NULL OR cert_vence IS NOT NULL), 0) FROM cuit_monotributo`).Scan(&filas, &conCred); err != nil {
		t.Fatal(err)
	}
	if filas == 0 || conCred != 0 {
		t.Errorf("cuit_monotributo: %d filas, %d con credencial o TA; quiero >0 y 0", filas, conCred)
	}
	var n int
	if err := raw.QueryRow(`SELECT COUNT(*) FROM secreto WHERE proposito LIKE 'fiscal.%'`).Scan(&n); err == nil && n != 0 {
		t.Errorf("quedaron %d secretos fiscales en la base conservada", n)
	}
}

// RF-09 "ctx cancelado borra la carpeta"
func TestHomologacion_CanceladoLimpia(t *testing.T) {
	f := nuevoFxHom(t)
	ctx, cancelar := context.WithCancel(t.Context())
	defer cancelar()
	f.wsaa.AlLlamar = func(_ fiscaldominio.Credencial) { cancelar() }
	_, _, err := f.correr(ctx, map[string]string{"POS_DIR_DATOS": t.TempDir()}, f.args()...)
	if err == nil {
		t.Error("cancelado a mitad de corrida: quiero error")
	}
	if n := entradas(t, f.dir); len(n) != 0 {
		t.Errorf("la cancelación dejó %v en --dir", n)
	}
}

// RF-09 ADR 0037 "alreadyAuthenticated corta con mensaje claro"
func TestHomologacion_TAYaEmitidoCorta(t *testing.T) {
	f := nuevoFxHom(t)
	f.wsaa.YaEmitido = true
	_, _, err := f.correr(t.Context(), map[string]string{"POS_DIR_DATOS": t.TempDir()}, f.args()...)
	if err == nil || !strings.Contains(err.Error(), "ya entregó un permiso") {
		t.Fatalf("error = %v; quiero el mensaje «ya entregó un permiso»", err)
	}
	if n := f.wsaa.Llamadas(); n != 1 {
		t.Errorf("WSAA llamado %d veces; quiero 1 (sin reintentar)", n)
	}
	if n := entradas(t, f.dir); len(n) != 0 {
		t.Errorf("quedó %v en --dir", n)
	}
}

// RNF-04 "stdout/stderr sin secretos"
func TestHomologacion_SalidaSinSecretos(t *testing.T) {
	f := nuevoFxHom(t)
	p := f.puertos()
	p.wsfe = wsfeRechazaCondicion{WSFE: f.wsfe, fal: f.wsfe}
	var o, e bytes.Buffer
	err := runHomologacion(t.Context(), f.args("--condicion-invalida"), getenvHom(map[string]string{"POS_DIR_DATOS": t.TempDir()}), &o, &e, p)
	out, errOut := o.String(), e.String()
	if err != nil {
		t.Fatalf("runHomologacion: %v\n%s\n%s", err, out, errOut)
	}
	todo := out + errOut
	bajo := strings.ToLower(todo)
	prohibidos := []string{"falso-token", "falso-sign", "private key", "begin ", "token=", "sign=", "<token>", "<sign>"}
	for _, linea := range strings.Split(string(f.par.ClavePEM), "\n") {
		if len(linea) > 20 && !strings.HasPrefix(linea, "-----") {
			prohibidos = append(prohibidos, strings.ToLower(linea))
		}
	}
	for _, p := range prohibidos {
		if strings.Contains(bajo, p) {
			t.Errorf("la salida contiene %q", p)
		}
	}
}

// wsfeConFuera emite por fuera un número tras la primera autorización: la corrida da una falla de serie.
type wsfeConFuera struct {
	fiscaldominio.WSFE
	fal   *fiscalfalso.WSFE
	hecho bool
}

func (w *wsfeConFuera) SolicitarCAE(ctx context.Context, auth fiscaldominio.AuthWSFE, s fiscaldominio.SolicitudCAE) (fiscaldominio.RespuestaCAE, error) {
	r, err := w.WSFE.SolicitarCAE(ctx, auth, s)
	if err == nil && !w.hecho {
		w.hecho = true
		ult, _ := w.WSFE.UltimoAutorizado(ctx, auth, s.PtoVta, s.CbteTipo)
		w.fal.EmitirPorFuera(auth.CUIT, fiscaldominio.NuevaFacturaC(s.PtoVta, ult+1, time.Now(), 99, 0, 5000, 5))
	}
	return r, err
}

// wsfeRechazaCondicion rechaza con 10245 toda solicitud con una condición IVA que no sea la 5 (como hace ARCA).
type wsfeRechazaCondicion struct {
	fiscaldominio.WSFE
	fal *fiscalfalso.WSFE
}

func (w wsfeRechazaCondicion) SolicitarCAE(ctx context.Context, auth fiscaldominio.AuthWSFE, s fiscaldominio.SolicitudCAE) (fiscaldominio.RespuestaCAE, error) {
	if s.CondicionIVAReceptorId != 5 {
		w.fal.Rechazar(10245)
		defer w.fal.Rechazar(0)
	}
	return w.WSFE.SolicitarCAE(ctx, auth, s)
}

// T-PC3-10 F4: el paso 10245 siembra por segunda vez sobre la misma base y termina bien con los falsos.
func TestHomologacion_CondicionInvalidaConFalsos(t *testing.T) {
	f := nuevoFxHom(t)
	p := f.puertos()
	p.wsfe = wsfeRechazaCondicion{WSFE: f.wsfe, fal: f.wsfe}
	var o, e bytes.Buffer
	err := runHomologacion(t.Context(), f.args("--condicion-invalida"), getenvHom(map[string]string{"POS_DIR_DATOS": t.TempDir()}), &o, &e, p)
	out, errOut := o.String(), e.String()
	if err != nil {
		t.Fatalf("runHomologacion: %v\n%s\n%s", err, out, errOut)
	}
	if !strings.Contains(out, "rechazó la condición IVA") || !strings.Contains(out, "Resultado: OK") {
		t.Errorf("falta «rechazó la condición IVA» y «Resultado: OK»:\n%s", out)
	}
}

// T-PC3-10 F4: --conservar con una corrida con fallas deja la carpeta y lo dice.
func TestHomologacion_ConservarConFallas(t *testing.T) {
	f := nuevoFxHom(t)
	p := f.puertos()
	p.wsfe = &wsfeConFuera{WSFE: f.wsfe, fal: f.wsfe}
	var out, errOut bytes.Buffer
	err := runHomologacion(t.Context(), f.args("--conservar"), getenvHom(map[string]string{"POS_DIR_DATOS": t.TempDir()}), &out, &errOut, p)
	if err == nil {
		t.Fatalf("quiero error por las fallas:\n%s", out.String())
	}
	carpetas := entradas(t, f.dir)
	if len(carpetas) != 1 {
		t.Fatalf("quiero la carpeta conservada, hay %v\n%s", carpetas, out.String())
	}
	if !strings.Contains(out.String(), "Borrá la carpeta "+filepath.Join(f.dir, carpetas[0])) {
		t.Errorf("falta el aviso de la carpeta conservada:\n%s", out.String())
	}
}

// T-PC3-10 F4: sin --conservar, una corrida con fallas no deja nada.
func TestHomologacion_FallasSinConservarLimpia(t *testing.T) {
	f := nuevoFxHom(t)
	p := f.puertos()
	p.wsfe = &wsfeConFuera{WSFE: f.wsfe, fal: f.wsfe}
	var out, errOut bytes.Buffer
	err := runHomologacion(t.Context(), f.args(), getenvHom(map[string]string{"POS_DIR_DATOS": t.TempDir()}), &out, &errOut, p)
	if err == nil {
		t.Fatalf("quiero error por las fallas:\n%s", out.String())
	}
	if n := entradas(t, f.dir); len(n) != 0 {
		t.Errorf("quedó %v en --dir", n)
	}
}

// RNF-04 T-PC3-10 F4: la clave privada con permisos de más se rechaza antes de llamar a ARCA.
func TestHomologacion_ClaveConPermisosDeMas(t *testing.T) {
	f := nuevoFxHom(t)
	if err := os.Chmod(f.clave, 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := f.correr(t.Context(), map[string]string{"POS_DIR_DATOS": t.TempDir()}, f.args()...)
	if err == nil || !strings.Contains(err.Error(), "chmod 600") {
		t.Fatalf("error = %v; quiero el rechazo con «chmod 600»", err)
	}
	if f.wsaa.Llamadas() != 0 || len(entradas(t, f.dir)) != 0 {
		t.Error("tocó red o disco antes de rechazar la clave")
	}
}

// T-PC3-10 F4: --dir con una base ajena (*.db, *.db-wal) se rechaza.
func TestHomologacion_DirConBaseAjena(t *testing.T) {
	for _, n := range []string{"caja.db", "caja.db-wal"} {
		t.Run(n, func(t *testing.T) {
			f := nuevoFxHom(t)
			if err := os.WriteFile(filepath.Join(f.dir, n), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
			_, _, err := f.correr(t.Context(), map[string]string{"POS_DIR_DATOS": t.TempDir()}, f.args()...)
			if err == nil || f.wsaa.Llamadas() != 0 {
				t.Fatalf("quiero rechazo sin llamar a WSAA; err=%v", err)
			}
		})
	}
}

// RNF-04 T-PC3-10 F4: un error de WSAA con token o sign adentro no sale por stdout ni stderr.
func TestHomologacion_ErrorDeWSAAConTokenNoSale(t *testing.T) {
	f := nuevoFxHom(t)
	f.wsaa.Err = errors.New("falló: token=ABCSECRETOTOKEN sign=XYZSECRETOSIGN <token>TOKENXML</token> <sign>SIGNXML</sign>")
	out, errOut, err := f.correr(t.Context(), map[string]string{"POS_DIR_DATOS": t.TempDir()}, f.args()...)
	if err == nil {
		t.Fatal("quiero error")
	}
	todo := out + errOut + err.Error()
	for _, p := range []string{"ABCSECRETOTOKEN", "XYZSECRETOSIGN", "TOKENXML", "SIGNXML"} {
		if strings.Contains(todo, p) {
			t.Errorf("sale %q", p)
		}
	}
}

// T-PC3-10 F4: el arranque muestra las URL de WSAA y WSFEv1 en uso.
func TestHomologacion_MuestraLasURL(t *testing.T) {
	f := nuevoFxHom(t)
	p := f.puertos()
	p.urlWSAA, p.urlWSFE = "https://wsaa.prueba.invalid/LoginCms", "https://wsfe.prueba.invalid/service"
	var out, errOut bytes.Buffer
	if err := runHomologacion(t.Context(), f.args(), getenvHom(map[string]string{"POS_DIR_DATOS": t.TempDir()}), &out, &errOut, p); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), p.urlWSAA) || !strings.Contains(out.String(), p.urlWSFE) {
		t.Errorf("faltan las URL:\n%s", out.String())
	}
}
