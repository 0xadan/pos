package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	catalogosqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/diagnostico"
	"pos/backend/internal/shared/diagnostico/adaptadores/linux"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
)

// Subcomando `pos-server diagnostico [imprimir]` (T-PC6-12, RNF-01, RNF-02,
// RNF-04, RNF-05): informe de puesta en marcha. Nunca abre la base del local.

const (
	subcomandoDiagnostico = "diagnostico"
	argImprimir           = "imprimir"
	txtUsoDiagnostico     = "Uso: pos-server diagnostico [imprimir]"
	etPaginaPrueba        = "Página de prueba"

	prefijoTrabajoDiagnostico = ".diagnostico-"
	plazoCargaDiagnostico     = 2 * time.Minute
	productosCarga            = 4000
	itemsCarga                = 50
	repeticionesHTTP          = 10
	repeticionesSQLite        = 20
)

// runDiagnostico corre el subcomando y devuelve el código de salida (0, 1 o 2).
func runDiagnostico(ctx context.Context, getenv func(string) string, args []string, sis diagnostico.Sistema, carga diagnostico.Carga, rel reloj.Reloj, stdout, stderr io.Writer) int {
	imprimir := false
	switch {
	case len(args) == 0:
	case len(args) == 1 && args[0] == argImprimir:
		imprimir = true
	default:
		fmt.Fprintln(stderr, txtUsoDiagnostico)
		return 2
	}
	cfg, err := config.Cargar(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "Configuración inválida: %v\n", err)
		return 2
	}

	inf := diagnostico.Diagnosticar(ctx, diagnostico.Parametros{
		Sis:   sis,
		Carga: carga,
		Rutas: diagnostico.Rutas{
			Datos: cfg.DirDatos, Config: cfg.DirConfig, Backups: cfg.DirBackups,
			Secretos: cfg.DirSecretos, Impresora: cfg.Impresora,
		},
		Version: version,
		Ahora:   rel.Ahora(),
		Getenv:  getenv,
	})
	if imprimir {
		var motivo bytes.Buffer
		ruta, _, err := enviarPaginaPrueba(ctx, cfg, &motivo)
		r := diagnostico.Resultado{Marca: diagnostico.OK, Etiqueta: etPaginaPrueba,
			Detalle: fmt.Sprintf("se mandó a %s.", ruta)}
		if err != nil {
			detalle := strings.TrimSpace(motivo.String())
			if detalle == "" {
				detalle = "no se pudo mandar."
			}
			r = diagnostico.Resultado{Marca: diagnostico.Falla, Etiqueta: etPaginaPrueba, Detalle: detalle}
		}
		inf.Resultados = append(inf.Resultados, r)
	}
	fmt.Fprint(stdout, inf.Texto())
	return inf.Codigo()
}

// cargaSintetica es la Carga real: servidor real en el mismo proceso sobre
// <dirTrabajo>/.diagnostico-* con 4.000 productos y un ticket de 50 ítems.
type cargaSintetica struct{}

// Medir arma el entorno temporal (las cuatro rutas POS_DIR_* dentro de
// .diagnostico-*, todos los adaptadores falsos, sin heredar ninguna POS_* del
// proceso), carga el catálogo con el importador real y mide. Lo borra siempre.
func (cargaSintetica) Medir(ctx context.Context, dirTrabajo, dirConfig string) (m diagnostico.Medicion, err error) {
	limpiarRestosDiagnostico(dirTrabajo, time.Now())
	raiz, err := os.MkdirTemp(dirTrabajo, prefijoTrabajoDiagnostico)
	if err != nil {
		return m, fmt.Errorf("no se pudo crear la carpeta temporal: %w", err)
	}
	defer func() { _ = os.RemoveAll(raiz) }()

	ctx, cancelarPlazo := context.WithTimeout(ctx, plazoCargaDiagnostico)
	defer cancelarPlazo()

	dirs := map[string]string{}
	for _, n := range []string{"datos", "secretos", "backups", "config"} {
		dirs[n] = filepath.Join(raiz, n)
		if err := os.Mkdir(dirs[n], 0o700); err != nil {
			return m, err
		}
	}
	if err := copiarConfigJSON(dirConfig, dirs["config"]); err != nil {
		return m, fmt.Errorf("%w: %w", diagnostico.ErrConfigCarga, err)
	}
	env := map[string]string{
		"POS_DIR_DATOS": dirs["datos"], "POS_DIR_CONFIG": dirs["config"],
		"POS_DIR_SECRETOS": dirs["secretos"], "POS_DIR_BACKUPS": dirs["backups"],
		"POS_DIRECCION": "127.0.0.1:0", "POS_LOG_FORMATO": "texto",
		"POS_ARCA": "falso", "POS_MP": "falso", "POS_DRIVE": "falso", "POS_LLM": "falso",
		"POS_TERMINAL": "falso", "POS_IMPRESORA": "falso", "POS_EAN": "apagado",
	}
	getenv := func(k string) string { return env[k] }
	cfg, err := config.Cargar(getenv)
	if err != nil {
		return m, fmt.Errorf("%w: %w", diagnostico.ErrConfigCarga, err)
	}

	pin, err := pinAleatorio()
	if err != nil {
		return m, err
	}
	if err := prepararBaseCarga(ctx, cfg, pin); err != nil {
		return m, err
	}

	runCtx, parar := context.WithCancel(ctx)
	defer parar()
	listo := make(chan string, 1)
	fin := make(chan error, 1)
	go func() { fin <- run(runCtx, getenv, io.Discard, func(a string) { listo <- a }) }()
	var addr string
	select {
	case addr = <-listo:
	case err := <-fin:
		return m, fmt.Errorf("%w: el servidor temporal no arrancó: %w", diagnostico.ErrConfigCarga, err)
	case <-ctx.Done():
		// El RemoveAll del defer no puede correr con el servidor escribiendo.
		parar()
		select {
		case <-fin:
		case <-time.After(15 * time.Second):
		}
		return m, ctx.Err()
	}
	// Siempre se apaga el servidor antes de borrar la carpeta.
	apagado := false
	apagar := func() error {
		if apagado {
			return nil
		}
		apagado = true
		parar()
		select {
		case err := <-fin:
			return err
		case <-time.After(15 * time.Second):
			return errors.New("el servidor temporal no se apagó")
		}
	}
	defer func() {
		if e := apagar(); err == nil && e != nil {
			err = e
		}
	}()

	cli := &cargaHTTP{ctx: ctx, base: "http://" + addr, cli: &http.Client{Timeout: 30 * time.Second}}
	eans := eansSinteticos(productosCarga)
	if err := cli.emparejar(pin); err != nil {
		return m, err
	}
	importados, err := cli.importar(csvSintetico(eans))
	if err != nil {
		return m, err
	}
	if importados != productosCarga {
		return m, fmt.Errorf("se importaron %d productos y tenían que ser %d", importados, productosCarga)
	}
	if err := cli.apertura(); err != nil {
		return m, err
	}
	for _, c := range eans[:itemsCarga] {
		if m.Items, err = cli.escanear(c); err != nil {
			return m, err
		}
	}
	if m.Items != itemsCarga {
		return m, fmt.Errorf("el ticket tiene %d ítems y tenían que ser %d", m.Items, itemsCarga)
	}

	consultas := [][2]string{
		{"articulo", eans[1234]}, {"articulo", eans[1234][:9]},
		{"nombre", "arroz"}, {"nombre", "arros"}, // la segunda es con error de tipeo (RF-87)
		{"referencia", "101234"},
	}
	for _, q := range consultas {
		peor, err := cli.peorBusqueda(q[0], q[1])
		if err != nil {
			return m, err
		}
		m.PeorBusqueda = max(m.PeorBusqueda, peor)
	}
	if m.RSSBytes, err = linux.Nuevo().RSS(os.Getpid()); err != nil {
		return m, err
	}
	if err := apagar(); err != nil {
		return m, err
	}
	if m.PeorSQLite, m.Productos, err = medirSQLite(ctx, cfg.DirDatos, eans); err != nil {
		return m, err
	}
	return m, nil
}

// edadMinimaResto: un .diagnostico-* más nuevo puede ser de otro diagnóstico en
// curso; no se toca (así no hace falta un archivo de candado permanente en
// DirDatos, que contradiría «no deja restos»).
const edadMinimaResto = 10 * time.Minute

// limpiarRestosDiagnostico borra los restos de corridas cortadas: solo
// directorios reales (Lstat; nunca enlaces ni archivos) con más de 10 minutos.
func limpiarRestosDiagnostico(dirTrabajo string, ahora time.Time) {
	restos, _ := filepath.Glob(filepath.Join(dirTrabajo, prefijoTrabajoDiagnostico+"*"))
	for _, r := range restos {
		fi, err := os.Lstat(r)
		if err != nil || !fi.IsDir() || ahora.Sub(fi.ModTime()) < edadMinimaResto {
			continue
		}
		_ = os.RemoveAll(r)
	}
}

func copiarConfigJSON(origen, destino string) error {
	ents, err := os.ReadDir(origen)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(origen, e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(destino, e.Name()), b, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// pinAleatorio: 6 dígitos solo en memoria; nunca se imprime ni se registra.
func pinAleatorio() (registro.Secreto, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = '0' + b[i]%10
	}
	return registro.Secreto(b[:]), nil
}

// prepararBaseCarga crea la base temporal y fija el PIN del Dueño.
func prepararBaseCarga(ctx context.Context, cfg config.Config, pin registro.Secreto) error {
	logger, err := registro.Nuevo(io.Discard, cfg.LogFormato, cfg.LogNivel)
	if err != nil {
		return err
	}
	ini, err := inicializar(ctx, cfg, logger)
	if err != nil {
		return fmt.Errorf("no se pudo preparar la base temporal: %w", err)
	}
	defer func() { _ = ini.base.Cerrar() }()
	caja, err := idCajaPC(ctx, ini.base)
	if err != nil {
		return err
	}
	return ini.usuarios.FijarPINDueno(ctx, pin, caja)
}

// eansSinteticos genera n EAN-13 válidos con prefijo 779.
func eansSinteticos(n int) []string {
	r := make([]string, n)
	for i := range r {
		base := fmt.Sprintf("779%09d", 100000+i)
		suma := 0
		for j, c := range base {
			d := int(c - '0')
			if j%2 == 1 {
				d *= 3
			}
			suma += d
		}
		r[i] = base + string(rune('0'+(10-suma%10)%10))
	}
	return r
}

var (
	palabrasA = []string{"arroz", "fideos", "harina", "azucar", "yerba", "aceite", "galletitas", "leche", "queso", "jamon",
		"tomate", "papa", "cebolla", "manzana", "banana", "gaseosa", "agua", "cafe", "te", "mermelada"}
	palabrasB = []string{"largo", "fino", "integral", "clasico", "premium", "light", "dulce", "salado", "natural", "familiar"}
)

// csvSintetico arma el formato de testdata/starpos (separador ;), ASCII.
func csvSintetico(eans []string) []byte {
	var b bytes.Buffer
	b.WriteString("referencia;nombre;barra;precio;costo;iva;tipo;activo\n")
	for i, e := range eans {
		fmt.Fprintf(&b, "%d;%s %s %d;%s;%d.0;%d.0;21.0;NORMAL;S\n", 100000+i,
			palabrasA[i%len(palabrasA)], palabrasB[(i/len(palabrasA))%len(palabrasB)], i, e, 100+i%900, 50+i%400)
	}
	return b.Bytes()
}

// cargaHTTP es el cliente de la carga (solo el loopback del servidor temporal).
type cargaHTTP struct {
	ctx    context.Context
	base   string
	cli    *http.Client
	cookie string
}

func (c *cargaHTTP) hacer(metodo, ruta, tipo string, cuerpo []byte) ([]byte, error) {
	var r io.Reader
	if cuerpo != nil {
		r = bytes.NewReader(cuerpo)
	}
	req, err := http.NewRequestWithContext(c.ctx, metodo, c.base+ruta, r)
	if err != nil {
		return nil, err
	}
	if tipo != "" {
		req.Header.Set("Content-Type", tipo)
	}
	req.Header.Set("Origin", c.base)
	if c.cookie != "" {
		req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: c.cookie})
	}
	resp, err := c.cli.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", metodo, ruta, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%s %s: respondió %d", metodo, ruta, resp.StatusCode)
	}
	for _, ck := range resp.Cookies() {
		if ck.Name == sesion.NombreCookie {
			c.cookie = ck.Value
		}
	}
	return b, nil
}

func (c *cargaHTTP) json(metodo, ruta string, v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return c.hacer(metodo, ruta, "application/json", b)
}

func (c *cargaHTTP) emparejar(pin registro.Secreto) error {
	_, err := c.json("POST", "/api/sesion/emparejar", map[string]string{"pin": string(pin)})
	return err
}

func (c *cargaHTTP) importar(csv []byte) (int, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("archivo", "articulos.csv")
	if err != nil {
		return 0, err
	}
	fw.Write(csv)
	if err := mw.Close(); err != nil {
		return 0, err
	}
	b, err := c.hacer("POST", "/api/catalogo/importar/starpos", mw.FormDataContentType(), buf.Bytes())
	if err != nil {
		return 0, err
	}
	var r struct {
		Totales struct {
			Importados int `json:"importados"`
		} `json:"totales"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return 0, err
	}
	return r.Totales.Importados, nil
}

func (c *cargaHTTP) apertura() error {
	_, err := c.json("POST", "/api/caja/turno/apertura", map[string]int64{"fondo_fijo_centavos": 2000000})
	return err
}

// escanear agrega un código al ticket y devuelve cuántos ítems tiene.
func (c *cargaHTTP) escanear(codigo string) (int, error) {
	b, err := c.json("POST", "/api/caja/ticket/escanear",
		map[string]any{"codigo": codigo, "origen": "lector", "multiplicador": 1})
	if err != nil {
		return 0, err
	}
	var r struct {
		Venta struct {
			Items []json.RawMessage `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return 0, err
	}
	return len(r.Venta.Items), nil
}

// peorBusqueda: una consulta de calentamiento descartada y 10 medidas.
func (c *cargaHTTP) peorBusqueda(tipo, texto string) (time.Duration, error) {
	ruta := "/api/caja/busqueda?" + url.Values{"tipo": {tipo}, "texto": {texto}}.Encode()
	if _, err := c.hacer("GET", ruta, "", nil); err != nil {
		return 0, err
	}
	var peor time.Duration
	for range repeticionesHTTP {
		t0 := time.Now()
		if _, err := c.hacer("GET", ruta, "", nil); err != nil {
			return 0, err
		}
		peor = max(peor, time.Since(t0))
	}
	return max(peor, 1), nil
}

// medirSQLite abre la base temporal ya apagada y mide la consulta del
// escaneo con el repositorio real; devuelve también los códigos cargados.
func medirSQLite(ctx context.Context, dirDatos string, eans []string) (time.Duration, int, error) {
	base, err := db.AbrirExistenteSinMigrar(ctx, filepath.Join(dirDatos, archivoBase))
	if err != nil {
		return 0, 0, fmt.Errorf("no se pudo abrir la base temporal: %w", err)
	}
	defer func() { _ = base.Cerrar() }()
	var n int
	if err := base.Lector().QueryRowContext(ctx, "SELECT count(*) FROM codigo_barra").Scan(&n); err != nil {
		return 0, 0, err
	}
	repo := catalogosqlite.NuevoRepositorio(base)
	if _, _, err := repo.BuscarActivoPorCodigoBarra(ctx, base.Lector(), eans[0]); err != nil {
		return 0, 0, err
	}
	var peor time.Duration
	for i := range repeticionesSQLite {
		t0 := time.Now()
		_, ok, err := repo.BuscarActivoPorCodigoBarra(ctx, base.Lector(), eans[(i*197)%len(eans)])
		if err != nil {
			return 0, 0, err
		}
		if !ok {
			return 0, 0, errors.New("la consulta no encontró un producto cargado")
		}
		peor = max(peor, time.Since(t0))
	}
	return max(peor, 1), n, nil
}
