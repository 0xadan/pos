// Pruebas de integración CLI de backup, restauración en PC nueva,
// actualización con guardia por FIFOs y rollback automático/manual (T-PC1-26):
// RF-74, CP-33, RNF-11, RN-21, RNF-04.
//
// Contratos que asumen estas pruebas en backend/cmd/server:
//
//	const (
//		subcomandoVersion           = "version"
//		subcomandoCrearBackup       = "crear-backup"
//		subcomandoActualizarGuardia = "actualizar-guardia"
//		AccionBackupCreado          = "BACKUP_CREADO"
//		AccionActualizacionSistema  = "ACTUALIZACION_SISTEMA"
//		AccionVolverAtras           = "VOLVER_ATRAS"
//	)
//	func runCrearBackup(ctx context.Context, getenv func(string) string, lector LectorPIN, stdout, stderr io.Writer) error
//	func runRestaurarBackup(ctx context.Context, getenv func(string) string, lector LectorPIN, args []string, stdout, stderr io.Writer) error
//	func runActualizarGuardia(ctx context.Context, getenv func(string) string, lector LectorPIN, args []string, stdout, stderr io.Writer) error
package main

import (
	"bufio"
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
	"time"

	"pos/backend/internal/backups"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const frasePruebaAct = "frase secreta el molino 2026"

func crearDirBackups(t *testing.T, dir string) string {
	t.Helper()
	b := filepath.Join(dir, "backups")
	if err := os.MkdirAll(b, 0o700); err != nil {
		t.Fatal(err)
	}
	return b
}

func archivosBackup(t *testing.T, dirBackups string) []string {
	t.Helper()
	entradas, err := os.ReadDir(dirBackups)
	if err != nil {
		t.Fatal(err)
	}
	var res []string
	for _, e := range entradas {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".posbkp") {
			res = append(res, filepath.Join(dirBackups, e.Name()))
		}
	}
	return res
}

func sembrarVentaEnN(t *testing.T, env map[string]string, dir string) int64 {
	t.Helper()
	p := arrancarCaja(t, env, dir)
	p.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), http.StatusCreated)
	sembrarNormalPorAPI(t, p.c, "Aceite N", 113_000, "7799001000011", 1, nil)
	p.post("/api/caja/ticket/escanear", map[string]any{
		"codigo": "7799001000011", "origen": "lector", "multiplicador": 1,
	}, http.StatusOK)
	raw := p.post("/api/caja/ticket/cobrar", map[string]any{
		"pagos": []map[string]any{
			{"medio": "EFECTIVO", "monto_centavos": 113_000, "efectivo_recibido_centavos": 113_000},
		},
	}, http.StatusOK)
	var resp struct {
		Venta struct {
			ID int64 `json:"id"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil || resp.Venta.ID <= 0 {
		t.Fatalf("venta sembrada inválida: %s (%v)", raw, err)
	}
	apagar(t, p.e)
	return resp.Venta.ID
}

func verificarSinSecretosEnSalida(t *testing.T, donde, texto string, secretos ...string) {
	t.Helper()
	for _, s := range secretos {
		if exponeSecreto(texto, s) {
			t.Errorf("%s expuso un secreto (%q)", donde, s)
		}
	}
}

// exponeSecreto busca el secreto fuera de las rutas temporales. Los nombres de las carpetas temporales son al azar
// y pueden traer los dígitos del PIN de prueba («…/pos-test.a7391b/…»): eso no es una fuga y hacía fallar la prueba
// de vez en cuando (cierre de PC-6). Costo aceptado: un secreto escrito como nombre de archivo dentro de la carpeta
// temporal no se ve; fuera de ella, o pegado a la ruta con cualquier separador, sí.
func exponeSecreto(texto, secreto string) bool {
	if secreto == "" {
		return false
	}
	return strings.Contains(sinRutasTemporales(sinRuidoDeRegistro(texto)), secreto)
}

var (
	reHoraRegistro   = regexp.MustCompile(`"time":"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z"`)
	rePuertoRegistro = regexp.MustCompile(`"direccion":"127\.0\.0\.1:\d{1,5}"`)
)

// sinRuidoDeRegistro saca del registro JSON del servidor lo que cambia en cada corrida y es solo dígitos: la hora de
// cada línea (con nanosegundos) y el puerto al azar de «servidor escuchando». Cada tanto traían los dígitos del PIN de
// prueba («…:55.417391Z», «127.0.0.1:37391») y la prueba fallaba sin que hubiera fuga (RN-21, verificación tras
// T-DIS-21). Solo se saca el valor con su forma exacta: un secreto en cualquier otro campo, o pegado a estos, se ve.
func sinRuidoDeRegistro(texto string) string {
	texto = reHoraRegistro.ReplaceAllString(texto, `"time":"<hora>"`)
	return rePuertoRegistro.ReplaceAllString(texto, `"direccion":"127.0.0.1:<puerto>"`)
}

// sinRutasTemporales cambia por «<tmp>» cada ruta que cuelga de una raíz temporal absoluta: la raíz, seguida de un
// «/» o del fin de la ruta, y sus segmentos (solo letras, dígitos, «.», «_», «-» y «+», que es lo que usan mktemp y
// t.TempDir). Cualquier otro carácter corta la ruta, así que «ruta,pin=7391» deja el PIN a la vista.
func sinRutasTemporales(texto string) string {
	for _, raiz := range []string{os.TempDir(), os.Getenv("GOTMPDIR")} {
		raiz = strings.TrimRight(raiz, "/")
		if raiz == "" || !filepath.IsAbs(raiz) {
			continue
		}
		// El carácter que corta la ruta (grupo 1) se conserva: puede ser parte de una fuga.
		re := regexp.MustCompile(regexp.QuoteMeta(raiz) + `(?:/[A-Za-z0-9._+\-]*)*($|[^A-Za-z0-9._+\-/])`)
		texto = re.ReplaceAllString(texto, "<tmp>${1}")
	}
	return texto
}

func verificarSinSecretosEnAuditoria(t *testing.T, b *db.Base, secretos ...string) {
	t.Helper()
	rows, err := b.Lector().QueryContext(t.Context(), "SELECT coalesce(detalle_json, '') FROM log_auditoria")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			t.Fatal(err)
		}
		verificarSinSecretosEnSalida(t, "log_auditoria.detalle_json", d, secretos...)
	}
}

func simularMigracionFutura(t *testing.T, rutaDB string) {
	t.Helper()
	raw, err := sql.Open("sqlite", rutaDB)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	var siguiente int
	if err := raw.QueryRow(`SELECT COALESCE(MAX(version), 0) + 1 FROM schema_migraciones`).Scan(&siguiente); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`CREATE TABLE futura_n1 (id INTEGER PRIMARY KEY) STRICT;`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`INSERT INTO schema_migraciones (version, nombre, checksum, aplicada_en)
		VALUES (?, 'futura.sql', 'deadbeef', '2026-12-08T12:00:00.000Z');`, siguiente); err != nil {
		t.Fatal(err)
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	// Verificar que la base queda con ErrBaseMasNueva para el binario N.
	if b, err := db.Abrir(t.Context(), rutaDB, migrations.Archivos); !errors.Is(err, db.ErrBaseMasNueva) {
		if b != nil {
			_ = b.Cerrar()
		}
		t.Fatalf("db.Abrir tras migración futura = %v; quiero ErrBaseMasNueva", err)
	}
}

func crearWALResiduales(t *testing.T, rutaDB string) {
	t.Helper()
	// El -wal es basura corta (SQLite lo ignora); el -shm es un índice vacío del
	// tamaño real (32 KiB): uno de 12 bytes no es un resto posible de un cierre
	// caído y SQLite no puede escribir con él (disk I/O error).
	contenidos := map[string][]byte{"-wal": []byte("resto-wal-n1"), "-shm": make([]byte, 32*1024)}
	for sufijo, contenido := range contenidos {
		if err := os.WriteFile(rutaDB+sufijo, contenido, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// RF-74, RN-21, RNF-04: crear-backup exige PIN y frase x2 sin eco, rechaza PIN
// erróneo (PIN_RECHAZADO), crea paquete POS-BKP1 en 0600, audita BACKUP_CREADO
// y no expone secretos en salidas ni en auditoría.
func TestCrearBackupCLI(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)

	t.Run("rechaza PIN incorrecto y audita PIN_RECHAZADO", func(t *testing.T) {
		var out, errOut bufferSeguro
		err := runCrearBackup(t.Context(), entorno(env),
			nuevoLectorFalso(pinMalo, frasePruebaAct, frasePruebaAct), &out, &errOut)
		if !errors.Is(err, usuarios.ErrPINIncorrecto) {
			t.Fatalf("runCrearBackup = %v; quiero ErrPINIncorrecto", err)
		}
		if got := archivosBackup(t, dirBackups); len(got) != 0 {
			t.Errorf("se crearon %d backups tras PIN inválido; quiero 0", len(got))
		}
		b := abrirBase(t, dir)
		if n := filasAuditoria(t, b, usuarios.AccionPINRechazado); n != 1 {
			t.Errorf("PIN_RECHAZADO = %d; quiero 1", n)
		}
		if n := filasAuditoria(t, b, AccionBackupCreado); n != 0 {
			t.Errorf("BACKUP_CREADO = %d; quiero 0", n)
		}
		// L2: terminaba sin decir nada y parecía que la copia estaba hecha.
		if s := errOut.String(); !strings.Contains(s, "PIN incorrecto. No se hizo la copia.") || strings.Contains(s+out.String(), pinMalo) {
			t.Errorf("salida = %q; quiero que diga que el PIN está mal y que no se hizo la copia", s)
		}
	})

	t.Run("rechaza frases distintas o vacía", func(t *testing.T) {
		for _, frases := range [][2]string{{"frase-a", "frase-b"}, {"", ""}} {
			var out, errOut bufferSeguro
			err := runCrearBackup(t.Context(), entorno(env),
				nuevoLectorFalso(pinBueno, frases[0], frases[1]), &out, &errOut)
			if err == nil {
				t.Fatalf("runCrearBackup(%q, %q) = nil; quiero error", frases[0], frases[1])
			}
			if got := archivosBackup(t, dirBackups); len(got) != 0 {
				t.Errorf("se creó backup con frases inválidas: %v", got)
			}
		}
	})

	// L2: con el PIN y la frase bien, una carpeta donde no se puede escribir también terminaba callada.
	t.Run("sin permiso en la carpeta de copias, lo dice", func(t *testing.T) {
		otro, dirOtro := envBase(t)
		fijarPINPrevio(t, otro)
		carpeta := crearDirBackups(t, dirOtro)
		if err := os.Chmod(carpeta, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(carpeta, 0o700) })
		var out, errOut bufferSeguro
		err := runCrearBackup(t.Context(), entorno(otro),
			nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut)
		if err == nil {
			t.Fatal("runCrearBackup = nil; quiero error")
		}
		if s := errOut.String(); !strings.Contains(s, "No se hizo la copia.") {
			t.Errorf("salida = %q; quiero que diga que no se hizo la copia", s)
		}
	})

	t.Run("crea POS-BKP1 y audita BACKUP_CREADO", func(t *testing.T) {
		var out, errOut bufferSeguro
		err := runCrearBackup(t.Context(), entorno(env),
			nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut)
		if err != nil {
			t.Fatalf("runCrearBackup = %v\nstdout:\n%s\nstderr:\n%s", err, out.String(), errOut.String())
		}
		bkps := archivosBackup(t, dirBackups)
		if len(bkps) != 1 {
			t.Fatalf("archivos .posbkp = %v; quiero 1", bkps)
		}
		info, err := os.Stat(bkps[0])
		if err != nil {
			t.Fatal(err)
		}
		if p := info.Mode().Perm(); p != 0o600 {
			t.Errorf("permisos backup = %04o; quiero 0600", p)
		}
		contenido, err := os.ReadFile(bkps[0])
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(contenido, []byte("POS-BKP1\n")) {
			t.Errorf("el paquete no comienza con POS-BKP1")
		}
		destino := filepath.Join(t.TempDir(), "verif")
		if err := backups.Restaurar(t.Context(), bkps[0], destino, registro.Secreto(frasePruebaAct)); err != nil {
			t.Fatalf("backups.Restaurar del paquete creado: %v", err)
		}

		b := abrirBase(t, dir)
		if n := filasAuditoria(t, b, AccionBackupCreado); n != 1 {
			t.Errorf("BACKUP_CREADO = %d; quiero 1", n)
		}
		verificarSinSecretosEnSalida(t, "stdout", out.String(), pinBueno, frasePruebaAct)
		verificarSinSecretosEnSalida(t, "stderr", errOut.String(), pinBueno, frasePruebaAct)
		verificarSinSecretosEnAuditoria(t, b, pinBueno, frasePruebaAct)
	})
}

// RF-74, CP-33, RNF-11, RN-21, RNF-04: restaurar-backup restaura en PC nueva
// (sin pos.db ni clave-datos previas, pidiendo solo frase) y soporta
// --volver-atras sobre una base con ErrBaseMasNueva y archivos -wal/-shm,
// auditando VOLVER_ATRAS.
func TestRestaurarBackup_VolverAtrasYPCNueva(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "comercio.json"),
		[]byte(`{"nombre_fantasia":"El Molino","direccion":"Luis Braille 763","telefono":"11 3443-8718"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	ventaID := sembrarVentaEnN(t, env, dir)

	var outBkp, errBkp bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env),
		nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &outBkp, &errBkp); err != nil {
		t.Fatalf("crear-backup previo: %v", err)
	}
	rutaBackup := archivosBackup(t, dirBackups)[0]

	t.Run("PC nueva sin DB ni clave previa (RNF-11)", func(t *testing.T) {
		dirNueva := t.TempDir()
		envNueva := map[string]string{
			"POS_DIR_DATOS":    dirNueva,
			"POS_DIR_CONFIG":   filepath.Join(dirNueva, "config"),
			"POS_DIR_SECRETOS": filepath.Join(dirNueva, "secretos"),
			"POS_DIR_BACKUPS":  filepath.Join(dirNueva, "backups"),
			"POS_DIRECCION":    "127.0.0.1:0",
			"POS_LOG_FORMATO":  "json",
		}
		for _, d := range []string{envNueva["POS_DIR_CONFIG"], envNueva["POS_DIR_SECRETOS"], envNueva["POS_DIR_BACKUPS"]} {
			if err := os.MkdirAll(d, 0o700); err != nil {
				t.Fatal(err)
			}
		}

		var out, errOut bufferSeguro
		err := runRestaurarBackup(t.Context(), entorno(envNueva),
			nuevoLectorFalso(frasePruebaAct), []string{rutaBackup}, &out, &errOut)
		if err != nil {
			t.Fatalf("runRestaurarBackup PC nueva = %v\nstdout:\n%s\nstderr:\n%s", err, out.String(), errOut.String())
		}

		// Arranca el servidor en la PC nueva y conserva ventas, config y PIN.
		e := arrancar(t, envNueva)
		apagar(t, e)

		b := abrirBase(t, dirNueva)
		var total int64
		if err := b.Lector().QueryRowContext(t.Context(),
			"SELECT total_final_centavos FROM venta WHERE id = ?", ventaID).Scan(&total); err != nil || total != 113_000 {
			t.Fatalf("venta restaurada = %d (%v); quiero 113000", total, err)
		}
		if n := filasAuditoria(t, b, AccionRestaurarBackup); n != 1 {
			t.Errorf("RESTAURAR_BACKUP = %d; quiero 1", n)
		}
		comercioBytes, err := os.ReadFile(filepath.Join(envNueva["POS_DIR_CONFIG"], "comercio.json"))
		if err != nil || !strings.Contains(string(comercioBytes), "El Molino") {
			t.Errorf("comercio.json no restaurado: %q (%v)", comercioBytes, err)
		}
		verificarSinSecretosEnSalida(t, "stdout PC nueva", out.String(), frasePruebaAct)
		verificarSinSecretosEnSalida(t, "stderr PC nueva", errOut.String(), frasePruebaAct)
	})

	// RNF-11: el servicio arranca solo al prender la PC y deja un Dueño sin PIN; no hay PIN que pedir.
	t.Run("PC nueva ya arrancada, sin PIN cargado (RNF-11)", func(t *testing.T) {
		envNueva, dirNueva := envBase(t)
		apagar(t, arrancar(t, envNueva))

		lector := nuevoLectorFalso(frasePruebaAct)
		var out, errOut bufferSeguro
		if err := runRestaurarBackup(t.Context(), entorno(envNueva), lector, []string{rutaBackup}, &out, &errOut); err != nil {
			t.Fatalf("runRestaurarBackup PC nueva ya arrancada = %v; pidió %q\nstdout:\n%s", err, lector.lecturas(), out.String())
		}
		apagar(t, arrancar(t, envNueva))

		b := abrirBase(t, dirNueva)
		var total int64
		if err := b.Lector().QueryRowContext(t.Context(),
			"SELECT total_final_centavos FROM venta WHERE id = ?", ventaID).Scan(&total); err != nil || total != 113_000 {
			t.Errorf("venta restaurada = %d (%v); quiero 113000", total, err)
		}
		if n := filasAuditoria(t, b, AccionRestaurarBackup); n != 1 {
			t.Errorf("RESTAURAR_BACKUP = %d; quiero 1", n)
		}
	})

	t.Run("volver-atras sobre ErrBaseMasNueva limpia -wal/-shm y audita VOLVER_ATRAS", func(t *testing.T) {
		rutaDB := filepath.Join(dir, "pos.db")
		simularMigracionFutura(t, rutaDB)

		// Con PIN erróneo no restaura y conserva la DB sin tocar.
		var outMal, errMal bufferSeguro
		if err := runRestaurarBackup(t.Context(), entorno(env),
			nuevoLectorFalso(pinMalo, frasePruebaAct), []string{"--volver-atras", rutaBackup}, &outMal, &errMal); !errors.Is(err, usuarios.ErrPINIncorrecto) {
			t.Fatalf("--volver-atras con PIN malo = %v; quiero ErrPINIncorrecto", err)
		}

		crearWALResiduales(t, rutaDB)
		var out, errOut bufferSeguro
		if err := runRestaurarBackup(t.Context(), entorno(env),
			nuevoLectorFalso(pinBueno, frasePruebaAct), []string{"--volver-atras", rutaBackup}, &out, &errOut); err != nil {
			t.Fatalf("--volver-atras = %v\nstdout:\n%s\nstderr:\n%s", err, out.String(), errOut.String())
		}

		for _, sufijo := range []string{"-wal", "-shm"} {
			if _, err := os.Stat(rutaDB + sufijo); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("quedó %s tras --volver-atras (err=%v)", rutaDB+sufijo, err)
			}
		}

		e := arrancar(t, env)
		apagar(t, e)

		b := abrirBase(t, dir)
		var existeFutura int
		if err := b.Lector().QueryRowContext(t.Context(),
			"SELECT count(*) FROM sqlite_schema WHERE name = 'futura_n1'").Scan(&existeFutura); err != nil || existeFutura != 0 {
			t.Errorf("tabla futura_n1 sigue presente (%d, %v)", existeFutura, err)
		}
		var total int64
		if err := b.Lector().QueryRowContext(t.Context(),
			"SELECT total_final_centavos FROM venta WHERE id = ?", ventaID).Scan(&total); err != nil || total != 113_000 {
			t.Errorf("venta en N tras volver-atras = %d (%v); quiero 113000", total, err)
		}
		if n := filasAuditoria(t, b, AccionVolverAtras); n != 1 {
			t.Errorf("VOLVER_ATRAS = %d; quiero 1", n)
		}
		verificarSinSecretosEnSalida(t, "stdout volver-atras", out.String(), pinBueno, frasePruebaAct)
		verificarSinSecretosEnSalida(t, "stderr volver-atras", errOut.String(), pinBueno, frasePruebaAct)
		verificarSinSecretosEnAuditoria(t, b, pinBueno, frasePruebaAct)
	})
}

// RF-74, RN-21, RNF-04: actualizar-guardia rechaza ejecución sin TTY, PIN
// inválido, frase vacía o flags faltantes antes de abrir FIFOs; con
// autorización válida ejecuta AUTORIZADO->RESPALDAR->LISTO->CONFIRMAR,
// audita ACTUALIZACION_SISTEMA y nunca filtra secretos.
func TestActualizarGuardia_ExitoYRechazos(t *testing.T) {
	t.Run("rechaza sin TTY", func(t *testing.T) {
		env, dir := envBase(t)
		fijarPINPrevio(t, env)
		crearDirBackups(t, dir)
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		defer w.Close()

		var out, errOut bufferSeguro
		args := []string{
			"--estado", filepath.Join(dir, "estado.fifo"),
			"--orden", filepath.Join(dir, "orden.fifo"),
			"--nueva-version", "1.2.0",
		}
		err = runActualizarGuardia(t.Context(), entorno(env), nuevoLectorTerminal(r, &errOut), args, &out, &errOut)
		if !errors.Is(err, errSinTerminal) {
			t.Fatalf("sin TTY = %v; quiero errSinTerminal", err)
		}
	})

	t.Run("rechaza PIN erróneo, frase vacía y flags faltantes", func(t *testing.T) {
		env, dir := envBase(t)
		fijarPINPrevio(t, env)
		dirBackups := crearDirBackups(t, dir)
		argsBase := []string{
			"--estado", filepath.Join(dir, "estado.fifo"),
			"--orden", filepath.Join(dir, "orden.fifo"),
			"--nueva-version", "1.2.0",
		}

		var out, errOut bufferSeguro
		if err := runActualizarGuardia(t.Context(), entorno(env),
			nuevoLectorFalso(pinMalo, frasePruebaAct), argsBase, &out, &errOut); !errors.Is(err, usuarios.ErrPINIncorrecto) {
			t.Fatalf("PIN erróneo = %v; quiero ErrPINIncorrecto", err)
		}
		if err := runActualizarGuardia(t.Context(), entorno(env),
			nuevoLectorFalso(pinBueno, ""), argsBase, &out, &errOut); err == nil {
			t.Fatal("frase vacía = nil; quiero error")
		}
		if err := runActualizarGuardia(t.Context(), entorno(env),
			nuevoLectorFalso(pinBueno, frasePruebaAct), []string{"--estado", filepath.Join(dir, "estado.fifo")}, &out, &errOut); err == nil {
			t.Fatal("flags incompletos = nil; quiero error")
		}
		if got := archivosBackup(t, dirBackups); len(got) != 0 {
			t.Errorf("se crearon backups tras rechazos: %v", got)
		}
		b := abrirBase(t, dir)
		if n := filasAuditoria(t, b, usuarios.AccionPINRechazado); n != 1 {
			t.Errorf("PIN_RECHAZADO = %d; quiero 1", n)
		}
		if n := filasAuditoria(t, b, AccionActualizacionSistema); n != 0 {
			t.Errorf("ACTUALIZACION_SISTEMA = %d; quiero 0", n)
		}
	})

	t.Run("protocolo FIFO AUTORIZADO->RESPALDAR->LISTO->CONFIRMAR", func(t *testing.T) {
		env, dir := envBase(t)
		fijarPINPrevio(t, env)
		crearDirBackups(t, dir)

		estadoFIFO := filepath.Join(dir, "estado.fifo")
		ordenFIFO := filepath.Join(dir, "orden.fifo")
		if err := syscall.Mkfifo(estadoFIFO, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := syscall.Mkfifo(ordenFIFO, 0o600); err != nil {
			t.Fatal(err)
		}
		fEstado, err := os.OpenFile(estadoFIFO, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer fEstado.Close()
		fOrden, err := os.OpenFile(ordenFIFO, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer fOrden.Close()

		var out, errOut bufferSeguro
		fin := make(chan error, 1)
		go func() {
			fin <- runActualizarGuardia(t.Context(), entorno(env),
				nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct),
				[]string{"--estado", estadoFIFO, "--orden", ordenFIFO, "--nueva-version", "1.2.0"},
				&out, &errOut)
		}()

		lineas := make(chan string, 8)
		go func() {
			sc := bufio.NewScanner(fEstado)
			for sc.Scan() {
				lineas <- sc.Text()
			}
		}()

		leerLinea := func() string {
			t.Helper()
			select {
			case l := <-lineas:
				verificarSinSecretosEnSalida(t, "FIFO estado", l, pinBueno, frasePruebaAct)
				return l
			case err := <-fin:
				// La guardia puede terminar justo después de escribir su última línea:
				// se espera esa línea antes de dar la prueba por fallada.
				select {
				case l := <-lineas:
					fin <- err
					verificarSinSecretosEnSalida(t, "FIFO estado", l, pinBueno, frasePruebaAct)
					return l
				case <-time.After(2 * time.Second):
				}
				t.Fatalf("actualizar-guardia terminó antes de tiempo (%v)\nstdout:\n%s\nstderr:\n%s", err, out.String(), errOut.String())
			case <-time.After(15 * time.Second):
				t.Fatalf("timeout esperando respuesta en FIFO estado\nstderr:\n%s", errOut.String())
			}
			return ""
		}

		if l := leerLinea(); l != "AUTORIZADO" {
			t.Fatalf("estado 1 = %q; quiero AUTORIZADO", l)
		}
		if _, err := fOrden.WriteString("RESPALDAR\n"); err != nil {
			t.Fatal(err)
		}
		l2 := leerLinea()
		rutaBkp, ok := strings.CutPrefix(l2, "LISTO ")
		if !ok || rutaBkp == "" {
			t.Fatalf("estado 2 = %q; quiero 'LISTO <ruta>'", l2)
		}
		info, err := os.Stat(rutaBkp)
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("backup %q stat=%v", rutaBkp, err)
		}
		if err := backups.Restaurar(t.Context(), rutaBkp, filepath.Join(t.TempDir(), "chk"), registro.Secreto(frasePruebaAct)); err != nil {
			t.Fatalf("backup de actualización inválido: %v", err)
		}
		if _, err := fOrden.WriteString("CONFIRMAR\n"); err != nil {
			t.Fatal(err)
		}

		select {
		case err := <-fin:
			if err != nil {
				t.Fatalf("runActualizarGuardia = %v\nstderr:\n%s", err, errOut.String())
			}
		case <-time.After(15 * time.Second):
			t.Fatal("timeout esperando fin de actualizar-guardia tras CONFIRMAR")
		}

		b := abrirBase(t, dir)
		// T-NUE-86: la copia previa queda en la lista con su origen.
		var origen, archivo string
		if err := b.Lector().QueryRowContext(t.Context(), "SELECT origen, archivo FROM backup").Scan(&origen, &archivo); err != nil ||
			origen != "ACTUALIZACION" || archivo != filepath.Base(rutaBkp) {
			t.Errorf("copia anotada = %q %q (%v)", origen, archivo, err)
		}
		if n := filasAuditoria(t, b, AccionActualizacionSistema); n != 1 {
			t.Errorf("ACTUALIZACION_SISTEMA = %d; quiero 1", n)
		}
		if n := filasAuditoria(t, b, AccionVolverAtras); n != 0 {
			t.Errorf("VOLVER_ATRAS = %d; quiero 0", n)
		}
		verificarSinSecretosEnSalida(t, "stdout", out.String(), pinBueno, frasePruebaAct)
		verificarSinSecretosEnSalida(t, "stderr", errOut.String(), pinBueno, frasePruebaAct)
		verificarSinSecretosEnAuditoria(t, b, pinBueno, frasePruebaAct)
	})
}

// RF-74, CP-33, RN-21, RNF-04: ventas en versión N; N+1 falla al migrar SQL
// (y variante ErrBaseMasNueva), REVERTIR restaura POS-BKP1, limpia -wal/-shm,
// audita VOLVER_ATRAS con modo "automatico" y conserva las ventas de N.
func TestActualizarGuardia_RollbackMigracionFallida_CP33(t *testing.T) {
	casos := []struct {
		nombre       string
		simularFallo func(t *testing.T, rutaDB string)
	}{
		{
			nombre: "migración SQL de N+1 falla",
			simularFallo: func(t *testing.T, rutaDB string) {
				t.Helper()
				fsRota := fstest.MapFS{}
				errWalk := fs.WalkDir(migrations.Archivos, ".", func(path string, d fs.DirEntry, err error) error {
					if err != nil || d.IsDir() {
						return err
					}
					data, err := fs.ReadFile(migrations.Archivos, path)
					if err != nil {
						return err
					}
					fsRota[path] = &fstest.MapFile{Data: data}
					return nil
				})
				if errWalk != nil {
					t.Fatal(errWalk)
				}
				// Siguiente número secuencial después de 0014_cuentas_cobro_mp.sql.
				fsRota["0015_rota.sql"] = &fstest.MapFile{
					Data: []byte("ALTER TABLE tabla_inexistente ADD COLUMN rota TEXT;"),
				}
				if b, err := db.Abrir(t.Context(), rutaDB, fsRota); err == nil {
					_ = b.Cerrar()
					t.Fatal("se esperaba fallo al migrar N+1 con SQL inválido")
				}
				crearWALResiduales(t, rutaDB)
			},
		},
		{
			nombre: "N+1 deja ErrBaseMasNueva y -wal/-shm",
			simularFallo: func(t *testing.T, rutaDB string) {
				t.Helper()
				simularMigracionFutura(t, rutaDB)
				crearWALResiduales(t, rutaDB)
			},
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			env, dir := envBase(t)
			fijarPINPrevio(t, env)
			crearDirBackups(t, dir)
			ventaID := sembrarVentaEnN(t, env, dir)

			estadoFIFO := filepath.Join(dir, "estado.fifo")
			ordenFIFO := filepath.Join(dir, "orden.fifo")
			if err := syscall.Mkfifo(estadoFIFO, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := syscall.Mkfifo(ordenFIFO, 0o600); err != nil {
				t.Fatal(err)
			}
			fEstado, err := os.OpenFile(estadoFIFO, os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer fEstado.Close()
			fOrden, err := os.OpenFile(ordenFIFO, os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer fOrden.Close()

			var out, errOut bufferSeguro
			fin := make(chan error, 1)
			go func() {
				fin <- runActualizarGuardia(t.Context(), entorno(env),
					nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct),
					[]string{"--estado", estadoFIFO, "--orden", ordenFIFO, "--nueva-version", "2.0.0-rota"},
					&out, &errOut)
			}()

			lineas := make(chan string, 8)
			go func() {
				sc := bufio.NewScanner(fEstado)
				for sc.Scan() {
					lineas <- sc.Text()
				}
			}()
			leerLinea := func() string {
				t.Helper()
				select {
				case l := <-lineas:
					return l
				case err := <-fin:
					// La guardia puede terminar justo después de escribir su última línea:
					// se espera esa línea antes de dar la prueba por fallada.
					select {
					case l := <-lineas:
						fin <- err
						return l
					case <-time.After(2 * time.Second):
					}
					t.Fatalf("actualizar-guardia terminó antes de tiempo (%v)\nstderr:\n%s", err, errOut.String())
				case <-time.After(15 * time.Second):
					t.Fatalf("timeout esperando FIFO estado\nstderr:\n%s", errOut.String())
				}
				return ""
			}

			if l := leerLinea(); l != "AUTORIZADO" {
				t.Fatalf("estado 1 = %q; quiero AUTORIZADO", l)
			}
			if _, err := fOrden.WriteString("RESPALDAR\n"); err != nil {
				t.Fatal(err)
			}
			if l := leerLinea(); !strings.HasPrefix(l, "LISTO ") {
				t.Fatalf("estado 2 = %q; quiero LISTO <ruta>", l)
			}

			rutaDB := filepath.Join(dir, "pos.db")
			tc.simularFallo(t, rutaDB)

			if _, err := fOrden.WriteString("REVERTIR\n"); err != nil {
				t.Fatal(err)
			}
			if l := leerLinea(); l != "REVERTIDO" {
				t.Fatalf("estado 3 = %q; quiero REVERTIDO", l)
			}

			select {
			case err := <-fin:
				if err != nil {
					t.Fatalf("runActualizarGuardia tras REVERTIR = %v\nstderr:\n%s", err, errOut.String())
				}
			case <-time.After(15 * time.Second):
				t.Fatal("timeout esperando fin de actualizar-guardia tras REVERTIR")
			}

			for _, sufijo := range []string{"-wal", "-shm"} {
				if _, err := os.Stat(rutaDB + sufijo); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("quedó %s tras rollback (err=%v)", rutaDB+sufijo, err)
				}
			}

			// N vuelve a arrancar sin pérdida de datos.
			e := arrancar(t, env)
			apagar(t, e)

			b := abrirBase(t, dir)
			var total int64
			var estado string
			if err := b.Lector().QueryRowContext(t.Context(),
				"SELECT total_final_centavos, estado FROM venta WHERE id = ?", ventaID).Scan(&total, &estado); err != nil {
				t.Fatalf("venta en N perdida tras rollback: %v", err)
			}
			if total != 113_000 || estado != "Confirmada" {
				t.Errorf("venta en N = (%d, %q); quiero (113000, 'Confirmada')", total, estado)
			}
			if n := filasAuditoria(t, b, AccionActualizacionSistema); n != 1 {
				t.Errorf("ACTUALIZACION_SISTEMA = %d; quiero 1", n)
			}
			var detalle string
			if err := b.Lector().QueryRowContext(t.Context(),
				"SELECT coalesce(detalle_json, '') FROM log_auditoria WHERE accion = ?", AccionVolverAtras).Scan(&detalle); err != nil {
				t.Fatalf("falta auditoría VOLVER_ATRAS: %v", err)
			}
			if !strings.Contains(detalle, "automatico") {
				t.Errorf("VOLVER_ATRAS detalle_json = %q; quiero modo 'automatico'", detalle)
			}
			verificarSinSecretosEnSalida(t, "stdout", out.String(), pinBueno, frasePruebaAct)
			verificarSinSecretosEnSalida(t, "stderr", errOut.String(), pinBueno, frasePruebaAct)
			verificarSinSecretosEnAuditoria(t, b, pinBueno, frasePruebaAct)
		})
	}
}

// RF-74 RNF-04 (auditoría 2026-12-26, B-009): la copia previa a una actualización se cifraba con la frase tipeada, sin
// compararla con la cargada. Con una letra de más no avisaba, la actualización decía que había terminado bien y esa
// copia no se abría con la frase de verdad. Ahora se compara antes de parar la caja y se vuelve a pedir, hasta 3 veces.
func TestActualizarGuardia_FraseDistintaDeLaCargada_B009(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	// La frase queda cargada con una copia a mano (se pide dos veces).
	var out, errOut bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
		t.Fatalf("cargar la frase: %v\n%s", err, errOut.String())
	}
	antes := len(archivosBackup(t, dirBackups))
	args := []string{"--estado", filepath.Join(dir, "estado.fifo"), "--orden", filepath.Join(dir, "orden.fifo"), "--nueva-version", "1.2.0"}

	// Tres veces mal: no autoriza, no hace ninguna copia y no llega a abrir los FIFO (que no existen).
	lector := nuevoLectorFalso(pinBueno, frasePruebaAct+"x", "otra frase", frasePruebaAct+"y")
	err := runActualizarGuardia(t.Context(), entorno(env), lector, args, &out, &errOut)
	if !errors.Is(err, errFraseDistinta) {
		t.Fatalf("frase distinta de la cargada = %v; quiero errFraseDistinta\n%s", err, errOut.String())
	}
	if got := len(lector.lecturas()); got != 4 {
		t.Errorf("lecturas = %d; quiero 4 (el PIN y tres veces la frase)", got)
	}
	if !strings.Contains(errOut.String(), "Esa no es la contraseña de las copias.") {
		t.Errorf("stderr = %q; quiero el aviso de frase distinta", errOut.String())
	}
	if got := len(archivosBackup(t, dirBackups)); got != antes {
		t.Errorf("copias = %d; quiero %d (ninguna con la frase equivocada)", got, antes)
	}
	b := abrirBase(t, dir)
	if n := filasAuditoria(t, b, AccionActualizacionSistema); n != 0 {
		t.Errorf("ACTUALIZACION_SISTEMA = %d; quiero 0", n)
	}
	// RN-21 (N-40): cada frase rechazada queda en la auditoría, como al poner un PIN nuevo con la frase (ADR 0121).
	var rechazos int
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM log_auditoria WHERE accion = 'PIN_RECHAZADO'
		AND json_extract(detalle_json, '$.motivo') = 'frase_incorrecta'
		AND json_extract(detalle_json, '$.accion_solicitada') = ?`, AccionActualizacionSistema).Scan(&rechazos); err != nil {
		t.Fatal(err)
	}
	if rechazos != 3 {
		t.Errorf("frases rechazadas auditadas = %d; quiero 3", rechazos)
	}
	verificarSinSecretosEnSalida(t, "stderr", errOut.String(), pinBueno, frasePruebaAct)

	// Mal una vez y bien la segunda: sigue adelante (falla recién al abrir los FIFO, que acá no existen).
	lector = nuevoLectorFalso(pinBueno, frasePruebaAct+"x", frasePruebaAct)
	err = runActualizarGuardia(t.Context(), entorno(env), lector, args, &out, &errOut)
	if err == nil || errors.Is(err, errFraseDistinta) || !strings.Contains(err.Error(), "FIFO") {
		t.Fatalf("frase buena al segundo intento = %v; quiero que pase la frase y falle al abrir el FIFO", err)
	}
}

// RNF-04 RF-74 (auditoría 2026-12-26, B-009; revisor de seguridad): si la frase guardada no se puede leer, no hay
// contra qué comparar la tipeada. Se sigue como siempre (ADR 0027), pero se avisa antes de pedirla.
func TestActualizarGuardia_FraseGuardadaIlegibleAvisa_B009(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	crearDirBackups(t, dir)
	var out, errOut bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
		t.Fatalf("cargar la frase: %v\n%s", err, errOut.String())
	}
	b := abrirBase(t, dir)
	if err := b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(t.Context(), "UPDATE secreto SET valor_cifrado = 'v1:roto' WHERE proposito = ?", cifrado.PropositoClaveFrase)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	errOut = bufferSeguro{}
	args := []string{"--estado", filepath.Join(dir, "estado.fifo"), "--orden", filepath.Join(dir, "orden.fifo"), "--nueva-version", "1.2.0"}
	lector := nuevoLectorFalso(pinBueno, "cualquier frase", "cualquier frase")
	err := runActualizarGuardia(t.Context(), entorno(env), lector, args, &out, &errOut)
	if err == nil || errors.Is(err, errFraseDistinta) || !strings.Contains(err.Error(), "FIFO") {
		t.Fatalf("con la frase guardada ilegible = %v; quiero que siga y falle al abrir el FIFO", err)
	}
	if !strings.Contains(errOut.String(), "No se pudo comprobar la frase") {
		t.Errorf("stderr = %q; quiero el aviso de que no se pudo comprobar", errOut.String())
	}
	verificarSinSecretosEnSalida(t, "stderr", errOut.String(), pinBueno, "cualquier frase")
}

// RF-74 RNF-04 (auditoría 2026-12-26, B-009, enmienda del ADR 0027): sin frase cargada no hay contra qué comparar, así
// que se pide dos veces y tienen que coincidir; con una letra de más la copia previa no se abriría después.
func TestActualizarGuardia_SinFraseCargadaSePideDosVeces_B009(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	args := []string{"--estado", filepath.Join(dir, "estado.fifo"), "--orden", filepath.Join(dir, "orden.fifo"), "--nueva-version", "1.2.0"}

	var out, errOut bufferSeguro
	mal := frasePruebaAct + "x"
	lector := nuevoLectorFalso(pinBueno, frasePruebaAct, mal, frasePruebaAct, mal, mal, frasePruebaAct)
	err := runActualizarGuardia(t.Context(), entorno(env), lector, args, &out, &errOut)
	if !errors.Is(err, dominio.ErrFrasesDistintas) {
		t.Fatalf("tres veces distintas = %v; quiero ErrFrasesDistintas\n%s", err, errOut.String())
	}
	if got := len(lector.lecturas()); got != 7 {
		t.Errorf("lecturas = %d; quiero 7 (el PIN y tres veces las dos frases)", got)
	}
	if !strings.Contains(errOut.String(), "Las dos frases no coinciden.") || !strings.Contains(errOut.String(), "No se actualizó nada.") {
		t.Errorf("stderr = %q", errOut.String())
	}
	if got := archivosBackup(t, dirBackups); len(got) != 0 {
		t.Errorf("se crearon copias: %v", got)
	}
	verificarSinSecretosEnSalida(t, "stderr", errOut.String(), pinBueno, frasePruebaAct)

	// Distintas una vez e iguales la segunda: sigue adelante (falla recién al abrir los FIFO, que acá no existen).
	lector = nuevoLectorFalso(pinBueno, frasePruebaAct, mal, frasePruebaAct, frasePruebaAct)
	err = runActualizarGuardia(t.Context(), entorno(env), lector, args, &out, &errOut)
	if err == nil || !strings.Contains(err.Error(), "FIFO") {
		t.Fatalf("iguales al segundo intento = %v; quiero que pase la frase y falle al abrir el FIFO", err)
	}
}
