package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"pos/backend/internal/fiscal/adaptadores/cortes"
	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/migrations"
)

// Subcomando de homologación (T-PC3-10, ADR 0049): corre la mezcla de cortes de red contra el WSAA y el WSFE que le
// pase main.go, en una base propia y nueva dentro de --dir. Nunca abre la base del local ni llama a inicializar.
// Los clientes reales los arma solo main.go: este archivo no importa wsaa ni wsfe.
const (
	subcomandoHomologacion = "homologacion"
	txtUsoHomologacion     = "Uso: pos-server homologacion --dir D --cert C.pem --clave K.pem --cuit N --pv P [--cantidad N] [--nc N] [--semilla S] [--condicion-invalida] [--conservar] (con POS_ARCA=homologacion)"

	limiteArchivoCredencial = 64 << 10
	maxIntentosHomologacion = 60
	pausaHomologacion       = time.Second
	nombreBaseHomologacion  = "homologacion.db"
	txtTAYaEmitido          = "ARCA ya entregó un permiso a este certificado; esperá a que venza o usá otro certificado de homologación"
)

// puertosHomologacion son los puertos de ARCA que le pasa quien llama (main.go, o las pruebas con falsos).
type puertosHomologacion struct {
	wsaa fiscaldominio.WSAA
	wsfe fiscaldominio.WSFE
	// raizTemporalProhibida: "" = os.TempDir(). --dir no puede estar bajo esa raíz.
	raizTemporalProhibida string
	// urlWSAA y urlWSFE: las URL en uso, solo para mostrarlas al arrancar (sin secretos).
	urlWSAA, urlWSFE string
	// dormir: nil = espera real entre reintentos.
	dormir func(ctx context.Context, d time.Duration) error
}

type opcionesHomologacion struct {
	dir, cert, clave, cuit string
	pv, cantidad, nc       int
	semilla                uint64
	condicionInvalida      bool
	conservar              bool
}

func parsearHomologacion(args []string) (opcionesHomologacion, error) {
	var o opcionesHomologacion
	fs := flag.NewFlagSet(subcomandoHomologacion, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.dir, "dir", "", "")
	fs.StringVar(&o.cert, "cert", "", "")
	fs.StringVar(&o.clave, "clave", "", "")
	fs.StringVar(&o.cuit, "cuit", "", "")
	fs.IntVar(&o.pv, "pv", 0, "")
	fs.IntVar(&o.cantidad, "cantidad", 40, "")
	fs.IntVar(&o.nc, "nc", 10, "")
	fs.Uint64Var(&o.semilla, "semilla", 1, "")
	fs.BoolVar(&o.condicionInvalida, "condicion-invalida", false, "")
	fs.BoolVar(&o.conservar, "conservar", false, "")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return o, fmt.Errorf("argumentos inválidos\n%s", txtUsoHomologacion)
	}
	for _, f := range []struct{ nombre, valor string }{{"--dir", o.dir}, {"--cert", o.cert}, {"--clave", o.clave}, {"--cuit", o.cuit}} {
		if f.valor == "" {
			return o, fmt.Errorf("falta %s\n%s", f.nombre, txtUsoHomologacion)
		}
	}
	if o.pv <= 0 {
		return o, fmt.Errorf("hace falta --pv, un punto de venta exclusivo de esta prueba\n%s", txtUsoHomologacion)
	}
	if o.cantidad <= 0 || o.nc < 0 || o.nc > o.cantidad {
		return o, errors.New("--cantidad tiene que ser mayor que cero y --nc no puede pasar de --cantidad")
	}
	return o, nil
}

// rutaReal resuelve enlaces; si la ruta no existe, la limpia y la hace absoluta.
func rutaReal(r string) string {
	if a, err := filepath.Abs(r); err == nil {
		r = a
	}
	if e, err := filepath.EvalSymlinks(r); err == nil {
		return e
	}
	return filepath.Clean(r)
}

func contieneRuta(padre, hijo string) bool {
	rel, err := filepath.Rel(padre, hijo)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// guardarDirHomologacion revisa --dir sin escribir nada.
func guardarDirHomologacion(dir string, getenv func(string) string, raizTemp string) error {
	if err := cifrado.VerificarCarpetaPrivada(dir, 0o077); err != nil {
		return fmt.Errorf("--dir tiene que ser una carpeta tuya y privada (0700): %w", err)
	}
	real := rutaReal(dir)
	if raizTemp == "" {
		raizTemp = os.TempDir()
	}
	if contieneRuta(rutaReal(raizTemp), real) {
		return fmt.Errorf("--dir no puede estar en la carpeta de temporales (%s): usá una carpeta propia", raizTemp)
	}
	cfg, err := config.Cargar(getenv)
	if err != nil {
		return fmt.Errorf("configuración inválida: %w", err)
	}
	for _, r := range []string{cfg.DirDatos, cfg.DirSecretos, cfg.DirConfig, cfg.DirBackups} {
		rr := rutaReal(r)
		if contieneRuta(rr, real) || contieneRuta(real, rr) {
			return fmt.Errorf("--dir no puede ser ni tocar las carpetas del local (%s): la prueba no se mezcla con la caja", r)
		}
	}
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("no se pudo leer --dir: %w", err)
	}
	for _, e := range entradas {
		n := e.Name()
		if strings.HasSuffix(n, ".db") || strings.HasSuffix(n, ".db-wal") || strings.HasSuffix(n, ".db-shm") {
			return fmt.Errorf("--dir ya tiene una base (%s): elegí una carpeta vacía, no la de una caja", n)
		}
	}
	return nil
}

// leerCredencial lee un certificado o una clave. La clave privada tiene que ser tuya y sin permisos para otros (0600).
func leerCredencial(ruta string, privada bool) ([]byte, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return nil, fmt.Errorf("no se pudo abrir %s", ruta)
	}
	defer f.Close()
	if privada {
		if err := cifrado.VerificarArchivoPrivado(f); err != nil {
			return nil, fmt.Errorf("la clave %s tiene que ser solo tuya: hacé chmod 600 y probá de nuevo", ruta)
		}
	}
	b, err := io.ReadAll(io.LimitReader(f, limiteArchivoCredencial+1))
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer %s", ruta)
	}
	if len(b) > limiteArchivoCredencial {
		return nil, fmt.Errorf("%s es demasiado grande para ser un certificado o una clave", ruta)
	}
	return b, nil
}

// runHomologacion corre la prueba de homologación completa (ver el comentario de arriba).
func runHomologacion(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer, p puertosHomologacion) (err error) {
	defer func() {
		if err != nil {
			// Los errores de este subcomando no llevan secretos; por las dudas, se tapa lo que parezca uno.
			if t := redactarSecretos(err.Error()); t != err.Error() {
				err = errors.New(t)
			}
			fmt.Fprintln(stderr, err)
		}
	}()
	if getenv("POS_ARCA") != arcaHomologacion {
		return errors.New("este subcomando exige POS_ARCA=homologacion (nunca produccion ni falso)")
	}
	if p.wsaa == nil || p.wsfe == nil {
		return errors.New("faltan los puertos de ARCA")
	}
	o, err := parsearHomologacion(args)
	if err != nil {
		return err
	}
	if err := guardarDirHomologacion(o.dir, getenv, p.raizTemporalProhibida); err != nil {
		return err
	}
	certPEM, err := leerCredencial(o.cert, false)
	if err != nil {
		return err
	}
	clavePEM, err := leerCredencial(o.clave, true)
	if err != nil {
		return err
	}
	clave := registro.Secreto(clavePEM)
	par, err := fiscaldominio.ValidarParCertificado(certPEM, clavePEM, o.cuit, reloj.Sistema{}.Ahora())
	if err != nil {
		return fmt.Errorf("el certificado y la clave no sirven para el CUIT %s: %w", o.cuit, err)
	}

	ctx, parar := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer parar()

	carpeta, err := os.MkdirTemp(o.dir, "homologacion-*")
	if err != nil {
		return fmt.Errorf("no se pudo crear la carpeta de trabajo: %w", err)
	}
	// Con --conservar la carpeta queda aunque la corrida dé fallas o se corte, si ya se creó la base.
	queda := false
	defer func() {
		if queda {
			return
		}
		_ = os.RemoveAll(carpeta)
	}()

	informeOK, err := correrHomologacion(ctx, o, p, carpeta, certPEM, clave, par.NotAfter, stdout)
	if o.conservar {
		if _, e := os.Stat(filepath.Join(carpeta, nombreBaseHomologacion)); e == nil {
			queda = true
		}
	}
	if err != nil {
		if queda {
			fmt.Fprintf(stdout, "Se conservó la carpeta de la prueba (la corrida se cortó; la base no lleva clave legible).\nBorrá la carpeta %s cuando termines de revisarla.\n", carpeta)
		}
		return err
	}
	if queda {
		fmt.Fprintf(stdout, "Se conservó la base sin certificado, clave ni permiso de acceso.\nBorrá la carpeta %s cuando termines de revisarla.\n", carpeta)
	}
	if !informeOK {
		return errors.New("la corrida terminó con fallas (mirá el informe)")
	}
	return nil
}

func correrHomologacion(ctx context.Context, o opcionesHomologacion, p puertosHomologacion, carpeta string, certPEM []byte,
	clave registro.Secreto, vence time.Time, stdout io.Writer) (ok bool, err error) {
	rel := reloj.Sistema{}
	if p.urlWSAA != "" || p.urlWSFE != "" {
		fmt.Fprintf(stdout, "WSAA en uso: %s\nWSFEv1 en uso: %s\n", p.urlWSAA, p.urlWSFE)
	}
	b, err := db.Abrir(ctx, filepath.Join(carpeta, nombreBaseHomologacion), migrations.Archivos)
	if err != nil {
		return false, fmt.Errorf("no se pudo preparar la base de la prueba: %w", err)
	}
	cerrada := false
	defer func() {
		if !cerrada {
			_ = b.Cerrar()
		}
	}()
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria()) // clave efímera: solo en memoria
	if err != nil {
		return false, err
	}
	repo := fiscalsqlite.NuevoRepositorio(b, cif)
	ahora := rel.Ahora()
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		f := db.Fecha(ahora)
		if _, err := tx.ExecContext(ctx, `INSERT INTO cuit_monotributo (cuit, razon_social, activo, punto_venta, created_at, updated_at)
			VALUES (?, 'Homologación', 1, ?, ?, ?)`, o.cuit, o.pv, f, f); err != nil {
			return err
		}
		return repo.GuardarCertificado(ctx, tx, o.cuit, certPEM, clave, vence, ahora)
	})
	if err != nil {
		return false, fmt.Errorf("no se pudo guardar el CUIT de la prueba: %w", err)
	}

	ta := fiscalservicio.NuevoProveedorTA(b, repo, p.wsaa, rel, arcaHomologacion)
	verdad := fiscalservicio.NuevoClienteWSFE(b, repo, ta, p.wsfe)
	dec := cortes.Nuevo(p.wsfe, cortes.PlanSubcomando(o.semilla))
	emisor := fiscalservicio.NuevoEmisor(b, repo, fiscalservicio.NuevoClienteWSFE(b, repo, ta, dec), rel)

	// Arrastres de solo lectura: WSAA (permiso), lista de condiciones IVA, último autorizado y el siguiente.
	if _, err := ta.ObtenerTA(ctx, o.cuit, fiscaldominio.ServicioWSFE); err != nil {
		var e *fiscaldominio.Error
		if errors.Is(err, fiscaldominio.ErrTAYaEmitido) || (errors.As(err, &e) && e.Codigo == fiscaldominio.CodigoTAYaEmitido) {
			return false, errors.New(txtTAYaEmitido)
		}
		return false, fmt.Errorf("WSAA no entregó el permiso: %w", err)
	}
	fmt.Fprintf(stdout, "WSAA: permiso obtenido para el CUIT %s\n", o.cuit)
	lista, err := verdad.CondicionesIVAReceptor(ctx, o.cuit, "C")
	if err != nil {
		return false, fmt.Errorf("no se pudo leer la lista de condiciones IVA: %w", err)
	}
	ids := make([]int, 0, len(lista))
	idsLista := make([]string, 0, len(lista))
	for _, c := range lista {
		ids = append(ids, c.ID)
	}
	sort.Ints(ids)
	for _, id := range ids {
		idsLista = append(idsLista, strconv.Itoa(id))
	}
	fmt.Fprintf(stdout, "Condiciones IVA del receptor que lista ARCA: %s\n", strings.Join(idsLista, ", "))

	tipos := []int{11}
	if o.nc > 0 {
		tipos = append(tipos, 13)
	}
	inicio := map[fiscaldominio.Serie]int64{}
	for _, t := range tipos {
		s := fiscaldominio.Serie{CUIT: o.cuit, PuntoVenta: o.pv, Tipo: t}
		n, err := verdad.UltimoEnPV(ctx, o.cuit, o.pv, t)
		if err != nil {
			return false, fmt.Errorf("no se pudo leer el último autorizado (tipo %d): %w", t, err)
		}
		inicio[s] = n
		_, existe, err := verdad.ConsultarEnPV(ctx, o.cuit, o.pv, t, n+1)
		if err != nil {
			return false, fmt.Errorf("no se pudo consultar el siguiente al último (tipo %d): %w", t, err)
		}
		fmt.Fprintf(stdout, "Serie PV %d tipo %d: último autorizado %d; el %d %s en ARCA\n", o.pv, t, n, n+1, mapaSiNo(existe, "ya existe", "no existe"))
	}

	esp, err := fiscalsqlite.SembrarHomologacion(ctx, b, []fiscalsqlite.SerieHomologacion{
		{CUIT: o.cuit, PV: o.pv, Facturas: o.cantidad, NC: o.nc}}, ahora)
	if err != nil {
		return false, fmt.Errorf("no se pudo sembrar la corrida: %w", err)
	}
	reabrir := func(ctx context.Context, id int64) error {
		return b.EnTransaccion(ctx, func(tx db.Ejecutor) error { return repo.VolverAPendiente(ctx, tx, id, nil, rel.Ahora()) })
	}
	inf, err := fiscalservicio.Corrida(ctx, fiscalservicio.OpcionesCorrida{
		Base: b, Emisor: emisor, Cliente: verdad, Registro: dec.Registro, Esperados: esp, Inicio: inicio, Reabrir: reabrir,
		MaxIntentos: maxIntentosHomologacion, Pausa: pausaHomologacion, Dormir: p.dormir})
	if err != nil {
		return false, fmt.Errorf("la corrida se cortó: %w", err)
	}
	ok = inf.OK()
	fmt.Fprintf(stdout, "Comprobantes: %d en %d series; emitidos %d, intentos %d, inciertos %d, series ocupadas %d, rechazos reabiertos %d\n",
		inf.Comprobantes, inf.Series, inf.Emitidos, inf.Intentos, inf.Inciertos, inf.SerieOcupada, inf.Reabiertos)
	fmt.Fprintf(stdout, "Códigos de observación vistos: %s\n", codigosVistos(dec.Registro()))
	for _, f := range inf.Fallas {
		fmt.Fprintf(stdout, "FALLA: %s\n", f)
	}
	for _, f := range inf.Secuencia {
		fmt.Fprintf(stdout, "FALLA de secuencia: %s\n", f)
	}

	if o.condicionInvalida {
		r, err := fiscalservicio.CondicionInvalida(ctx, fiscalservicio.OpcionesCondicion{Emisor: emisor, Lista: ids,
			Sembrar: func(ctx context.Context, condicion int) (fiscalservicio.Esperado, error) {
				x, err := fiscalsqlite.SembrarHomologacion(ctx, b, []fiscalsqlite.SerieHomologacion{{CUIT: o.cuit, PV: o.pv, Facturas: 1}}, rel.Ahora())
				if err != nil || len(x) != 1 {
					return fiscalservicio.Esperado{}, fmt.Errorf("no se pudo sembrar: %v", err)
				}
				err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
					_, err := tx.ExecContext(ctx, `UPDATE comprobante_fiscal SET condicion_iva_receptor = ? WHERE id = ?`, condicion, x[0].ComprobanteID)
					return err
				})
				return x[0], err
			}})
		if err != nil {
			return false, fmt.Errorf("el paso 10245 se cortó: %w", err)
		}
		fmt.Fprintln(stdout, r.Texto)
		if r.Hallazgo {
			ok = false
			fmt.Fprintln(stdout, "FALLA: hallazgo para reabrir el ADR 0038")
		}
	}

	if ok {
		fmt.Fprintln(stdout, "Resultado: OK")
	} else {
		fmt.Fprintln(stdout, "Resultado: FALLA")
	}
	if o.conservar {
		if err := fiscalsqlite.BorrarCredenciales(ctx, b); err != nil {
			return false, err
		}
	}
	if err := b.Cerrar(); err != nil {
		return false, err
	}
	cerrada = true
	return ok, nil
}

var reSecretos = []*regexp.Regexp{
	regexp.MustCompile(`(?is)<(token|sign)>.*?</(token|sign)>`),
	regexp.MustCompile(`(?i)\b(token|sign)\b\s*[=:]\s*\S+`),
	regexp.MustCompile(`[A-Za-z0-9+/=_-]{60,}`),
}

// redactarSecretos tapa token, sign y blobs largos (base64) que pudieran venir en un mensaje de error.
func redactarSecretos(t string) string {
	for _, re := range reSecretos {
		t = re.ReplaceAllString(t, "[oculto]")
	}
	return t
}

func mapaSiNo(v bool, si, no string) string {
	if v {
		return si
	}
	return no
}

func codigosVistos(reg []cortes.Llamada) string {
	vistos := map[int]bool{}
	for _, l := range reg {
		for _, c := range l.Codigos {
			vistos[c] = true
		}
	}
	if len(vistos) == 0 {
		return "ninguno"
	}
	cs := make([]int, 0, len(vistos))
	for c := range vistos {
		cs = append(cs, c)
	}
	sort.Ints(cs)
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = strconv.Itoa(c)
	}
	return strings.Join(out, ", ")
}
