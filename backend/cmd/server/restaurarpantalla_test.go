// RF-74 RF-25 RNF-11 RN-21: «Recuperar una copia» desde la pantalla, en dos pasos y con la base reemplazada al reiniciar.
package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
)

type recupera struct {
	cajaOperador
	e   ejecucion
	env map[string]string
}

// conCopia arranca, carga la frase, hace una copia y después agrega lo que la recuperación tiene que borrar.
func conCopia(t *testing.T) (recupera, int64) {
	t.Helper()
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	crearDirBackups(t, dir)
	r := recupera{env: env}
	r.cajaOperador, r.e = operadorConEjecucion(t, env, dir)
	r.cargarFrase()
	sembrarNormalPorAPI(t, r.clienteAPI, "Antes de la copia", 100_000, "7799001000011", 1, nil)
	s, b := r.post("/api/backups", map[string]any{"pin": pinBueno})
	var c struct {
		ID int64 `json:"id"`
	}
	if s != http.StatusAccepted || json.Unmarshal(b, &c) != nil {
		t.Fatalf("copiar = %d %s", s, b)
	}
	sembrarNormalPorAPI(t, r.clienteAPI, "Después de la copia", 100_000, "7799001000028", 1, nil)
	return r, c.ID
}

func (r recupera) preparar(id int64, pin, frase string) (int, []byte) {
	r.t.Helper()
	return r.post("/api/backups/"+itoa(id)+"/restaurar/preparar", map[string]any{"pin": pin, "frase": frase})
}

func (r recupera) confirmar(id, palabra string) (int, []byte) {
	r.t.Helper()
	return r.post("/api/backups/restaurar/confirmar", map[string]any{"pin": pinBueno, "restauracion_id": id, "confirmacion": palabra})
}

// esperarApagado espera a que el servidor se apague solo, como tras confirmar.
func (r recupera) esperarApagado() {
	r.t.Helper()
	select {
	case err := <-r.e.fin:
		if err != nil {
			r.t.Fatalf("run = %v\n%s", err, r.e.stderr.String())
		}
	case <-time.After(15 * time.Second):
		r.t.Fatal("el servidor no se apagó solo")
	}
}

func (r recupera) reiniciar() recupera {
	r.t.Helper()
	e := arrancar(r.t, r.env)
	r.e, r.addr = e, e.addr
	r.origin = map[string]string{"Origin": "http://" + e.addr}
	return r
}

// estaProducto mira la base y la suelta enseguida: una conexión de la prueba abierta mientras se reemplaza la ensucia.
func (r recupera) estaProducto(codigo string) bool {
	r.t.Helper()
	base, err := db.AbrirExistenteSinMigrar(r.t.Context(), filepath.Join(r.dir, archivoBase))
	if err != nil {
		r.t.Fatal(err)
	}
	defer func() { _ = base.Cerrar() }()
	var n int
	if err := base.Lector().QueryRowContext(r.t.Context(), "SELECT count(*) FROM codigo_barra WHERE codigo = ?", codigo).Scan(&n); err != nil {
		r.t.Fatal(err)
	}
	return n > 0
}

func sinStaging(t *testing.T, dir string) {
	t.Helper()
	for _, patron := range []string{".restauracion-*", "restauracion-pendiente.json"} {
		if quedan, _ := filepath.Glob(filepath.Join(dir, patron)); len(quedan) > 0 {
			t.Errorf("quedaron temporales: %v", quedan)
		}
	}
}

func TestRecuperarCopiaDesdeLaPantalla(t *testing.T) {
	r, id := conCopia(t)
	// Armar la copia con el PIN dejó al Dueño verificado (ADR 0133): los rechazos del PIN se prueban después de salir.
	if s, b := r.post("/api/operador/salir", map[string]any{}); s != http.StatusOK {
		t.Fatalf("salir = %d %s", s, b)
	}

	// Sin PIN, con PIN malo, con frase mala o una copia que no existe: nada queda preparado.
	if s, b := r.preparar(id, "", fraseCopias); s != 409 || codigoDe(b) != "pin_requerido" {
		t.Fatalf("sin PIN = %d %s", s, b)
	}
	if s, b := r.preparar(id, "0000", fraseCopias); s != 403 || codigoDe(b) != "pin_incorrecto" {
		t.Fatalf("PIN malo = %d %s", s, b)
	}
	if s, b := r.preparar(id, pinBueno, "otra frase"); s != 403 || codigoDe(b) != "frase_incorrecta" {
		t.Fatalf("frase mala = %d %s", s, b)
	}
	if s, b := r.preparar(999, pinBueno, fraseCopias); s != 404 {
		t.Fatalf("copia inexistente = %d %s", s, b)
	}
	// Con la caja abierta no.
	if s, b := r.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != 201 {
		t.Fatalf("apertura = %d %s", s, b)
	}
	if s, b := r.preparar(id, pinBueno, fraseCopias); s != 409 || codigoDe(b) != "no_ahora" {
		t.Fatalf("con turno abierto = %d %s", s, b)
	}
	if s, b := r.post("/api/caja/ticket/escanear", map[string]any{"codigo": "7799001000011", "origen": "lector", "multiplicador": 1}); s != 200 {
		t.Fatalf("escanear = %d %s", s, b)
	}
	if s, b := r.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 100_000, "efectivo_recibido_centavos": 100_000}}}); s != 200 {
		t.Fatalf("cobrar = %d %s", s, b)
	}
	s, b := r.post("/api/caja/turno/cierre-z/previa", map[string]any{"contado_efectivo_centavos": 0})
	var previa struct {
		Esperado int64 `json:"esperado_efectivo_centavos"`
	}
	if s != 200 || json.Unmarshal(b, &previa) != nil {
		t.Fatalf("previa = %d %s", s, b)
	}
	if s, b := r.post("/api/caja/turno/cierre-z", map[string]any{"contado_efectivo_centavos": 0, "esperado_visto_centavos": previa.Esperado}); s != 200 {
		t.Fatalf("cierre Z = %d %s", s, b)
	}

	s, b = r.preparar(id, pinBueno, fraseCopias)
	var p struct {
		ID       string `json:"restauracion_id"`
		CopiaDe  string `json:"copia_de"`
		Perdidas struct {
			Ventas int `json:"ventas"`
		} `json:"perdidas"`
		Avisos []string `json:"avisos"`
	}
	if s != 200 || json.Unmarshal(b, &p) != nil || p.ID == "" || p.CopiaDe == "" || p.Perdidas.Ventas != 1 || p.Avisos == nil {
		t.Fatalf("preparar = %d %s", s, b)
	}
	// Sin facturas que perder no hay avisos de más; y en pantalla se llama «contraseña», no «frase».
	if aviso := strings.Join(p.Avisos, " "); aviso != "" {
		t.Errorf("avisos = %q", aviso)
	}
	if s, b := r.confirmar(p.ID, ""); s != 400 || codigoDe(b) != "falta_confirmar" {
		t.Fatalf("sin confirmar = %d %s", s, b)
	}
	if s, b := r.confirmar("otro", "RECUPERAR"); s != 409 || codigoDe(b) != "preparacion_vencida" {
		t.Fatalf("otro id = %d %s", s, b)
	}
	if !r.estaProducto("7799001000028") {
		t.Fatal("la base cambió antes de confirmar")
	}
	if s, b := r.confirmar(p.ID, "recuperar"); s != 202 {
		t.Fatalf("confirmar = %d %s", s, b)
	}
	r.esperarApagado()
	// El servidor que se apaga no toca la base.
	if !r.estaProducto("7799001000028") {
		t.Fatal("la base cambió con el servicio andando")
	}

	r = r.reiniciar()
	if r.estaProducto("7799001000028") || !r.estaProducto("7799001000011") {
		t.Fatalf("la base no es la de la copia\n%s", r.e.stderr.String())
	}
	_, b = r.pedir("GET", "/api/backups/restauracion", nil, nil)
	if !contiene(b, `"estado":"restaurada"`) || !contiene(b, txtFraseRestaurada) {
		t.Errorf("resultado = %s", b)
	}
	sinStaging(t, r.dir)
	base := abrirBase(t, r.dir)
	if n := filasAuditoria(t, base, AccionRestaurarBackup); n != 1 {
		t.Errorf("RESTAURAR_BACKUP = %d; quiero 1", n)
	}
	if viejos, _ := filepath.Glob(filepath.Join(r.dir, "*.rollback")); len(viejos) > 0 {
		t.Errorf("quedó lo anterior: %v", viejos)
	}
}

func TestRecuperarCopia_SiAlgoCambiaQuedaLaBaseQueEstaba(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		romper func(m *marcaRestauracion, dir string)
		quiero string
	}{
		{"vencida", func(m *marcaRestauracion, _ string) { m.VenceEn = time.Now().Add(-time.Minute) }, "demasiado tiempo"},
		{"copia rota", func(m *marcaRestauracion, dir string) {
			_ = os.WriteFile(filepath.Join(dir, m.Staging, "datos", archivoBase), []byte("no es una base"), 0o600)
		}, "Quedó todo como estaba"},
		{"falla al instalar (sin la clave de datos)", func(m *marcaRestauracion, dir string) {
			_ = os.Remove(filepath.Join(dir, m.Staging, "secretos", "clave-datos"))
		}, "No se pudo instalar"},
		{"ruta ajena", func(m *marcaRestauracion, _ string) { m.Staging = "../secretos" }, "no se entiende"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			r, id := conCopia(t)
			s, b := r.preparar(id, pinBueno, fraseCopias)
			var p struct {
				ID string `json:"restauracion_id"`
			}
			if s != 200 || json.Unmarshal(b, &p) != nil {
				t.Fatalf("preparar = %d %s", s, b)
			}
			if s, b := r.confirmar(p.ID, "RECUPERAR"); s != 202 {
				t.Fatalf("confirmar = %d %s", s, b)
			}
			r.esperarApagado()
			ruta := filepath.Join(r.dir, archivoRestauracionPendiente)
			var m marcaRestauracion
			datos, err := os.ReadFile(ruta)
			if err != nil || json.Unmarshal(datos, &m) != nil {
				t.Fatalf("marca: %v %s", err, datos)
			}
			if i, _ := os.Stat(ruta); i.Mode().Perm() != 0o600 {
				t.Errorf("permisos de la marca = %v", i.Mode().Perm())
			}
			if contiene(datos, fraseCopias) {
				t.Error("la frase quedó en la marca")
			}
			caso.romper(&m, r.dir)
			if err := escribirJSON(ruta, m); err != nil {
				t.Fatal(err)
			}
			r = r.reiniciar()
			if !r.estaProducto("7799001000028") {
				t.Fatal("se perdió la base que estaba")
			}
			_, b = r.pedir("GET", "/api/backups/restauracion", nil, nil)
			if !contiene(b, `"estado":"fallida"`) || !contiene(b, caso.quiero) {
				t.Errorf("resultado = %s", b)
			}
			if _, err := os.Stat(ruta); !errors.Is(err, fs.ErrNotExist) {
				t.Error("la marca sigue")
			}
		})
	}
}

// Un corte a mitad de la instalación: al arrancar vuelve lo que había y no se reintenta.
func TestRecuperarCopia_Cortada(t *testing.T) {
	env, dir := envMigrada(t)
	cfg, err := config.Cargar(entorno(env))
	if err != nil {
		t.Fatal(err)
	}
	escribir := func(ruta, texto string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	rutaDB := filepath.Join(dir, archivoBase)
	// Se había movido la base y la configuración; la base nueva ya estaba puesta y los secretos, sin mover.
	escribir(rutaDB+".rollback", "la base de antes")
	escribir(rutaDB, "la de la copia")
	escribir(rutaDB+"-wal", "wal de la copia")
	escribir(filepath.Join(cfg.DirConfig+".rollback", "de-antes"), "x")
	m := marcaRestauracion{Estado: restauracionAplicando, Staging: prefijoStaging + "1", Existian: []string{rutaDB, cfg.DirConfig, cfg.DirSecretos}}
	for range 2 { // se puede repetir
		if err := volverDeRestauracionCortada(cfg, m); err != nil {
			t.Fatal(err)
		}
	}
	if b, _ := os.ReadFile(rutaDB); string(b) != "la base de antes" {
		t.Errorf("base = %q", b)
	}
	if _, err := os.Stat(filepath.Join(cfg.DirConfig, "de-antes")); err != nil {
		t.Errorf("no volvió la configuración: %v", err)
	}
	if _, err := os.Stat(rutaDB + "-wal"); !errors.Is(err, fs.ErrNotExist) {
		t.Error("quedó el wal de la copia")
	}
	if _, err := os.Stat(cfg.DirSecretos); err != nil {
		t.Errorf("se perdieron los secretos: %v", err)
	}
}

// Los comandos que cambian la base anulan lo que haya quedado pedido desde la pantalla.
func TestRecuperarCopia_ElComandoLaAnula(t *testing.T) {
	r, id := conCopia(t)
	s, b := r.preparar(id, pinBueno, fraseCopias)
	var p struct {
		ID string `json:"restauracion_id"`
	}
	if s != 200 || json.Unmarshal(b, &p) != nil {
		t.Fatalf("preparar = %d %s", s, b)
	}
	if s, b := r.confirmar(p.ID, "RECUPERAR"); s != 202 {
		t.Fatalf("confirmar = %d %s", s, b)
	}
	r.esperarApagado()
	cfg, err := config.Cargar(entorno(r.env))
	if err != nil {
		t.Fatal(err)
	}
	if err := descartarRestauracionPendiente(cfg); err != nil {
		t.Fatal(err)
	}
	sinStaging(t, r.dir)
	r = r.reiniciar()
	if !r.estaProducto("7799001000028") {
		t.Fatal("se aplicó una restauración anulada")
	}
}
