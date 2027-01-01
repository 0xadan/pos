// T-NUE-161 (tandas 2a y 2b): ayudas de las pruebas del sorteo por la API, con el cableado real de main, base
// temporal, impresora falsa y sin red. RF-100, RN-32, RN-21, CP-138 a CP-142, CP-148, CP-149.
//
// Contrato de las costuras de prueba (cmd/server/main.go, como alCerrarBase):
//
//	var relojSorteo reloj.Reloj = reloj.Sistema{}   // el reloj del servicio de sorteos (situación, elegir, gratis, mes)
//	var azarSorteo <interfaz de ofertas/servicio> = ...crypto/rand    // Indice(n int) (int, error): índice en [0, n)
//
// Una venta participa por SU hora de confirmación, no por relojSorteo.
//
// API: los nombres son los de frontend/src/lib/fixtures/sorteo.ts. Días "AAAA-MM-DD" de Buenos Aires.
//
//	POST /api/sorteos  {nombre, premio:[{producto_id, cantidad_milesimas}], desde, hasta, fecha_sorteo,
//	    monto_por_numero_centavos, tope, plazo_dias, enlace, activar, pin?, clave_solicitud} -> {sorteo: FICHA}
//	PUT /api/sorteos/{id}  el mismo cuerpo sin clave_solicitud -> {sorteo: FICHA}
//	GET /api/sorteos -> {sorteos:[{id,nombre,situacion,desde,hasta,fecha_sorteo,en_juego,premio_centavos,ganador}]}
//	GET /api/sorteos/en-marcha -> {sorteo: null | {id,nombre,situacion,premio:[{nombre,cantidad_milesimas}],desde,hasta,
//	    fecha_sorteo,retira_hasta,monto_por_numero_centavos,tope,en_juego,anulados,ventas,gratis}, gratis_hoy, gratis_tope}
//	GET /api/sorteos/{id} -> FICHA sin envoltorio {id,nombre,situacion,…,enlace,premio,costo_centavos,margen_pb,
//	    ventas_de_mas_centavos,en_juego,anulados,ventas,gratis,suspendido_el,motivo_suspension,
//	    resultado: null|{id,numero,numero_ticket,venta_en,venta_total_centavos,elegido_en,usuario,retira_hasta,anulado_en},
//	    retiro, anteriores:[{numero,numero_ticket,venta_en,elegido_en,motivo NO_RETIRADO|ANULADO}], otro_desde}
//	GET /api/sorteos/{id}/cupones -> {cupones:[{id,cuando,numero_ticket,gratis,numeros:[{numero,anulado}],tope_aplicado,
//	    sin_imprimir,venta_anulada,total_centavos,fiado_centavos,devuelto_centavos}], total}   (al Cajero, sin importes ni total)
//	POST /api/sorteos/simular {premio, monto_por_numero_centavos, tope} -> {costo_centavos, margen_pb,
//	    ventas_de_mas_centavos, ejemplos:[{compra_centavos,numeros}]}   (monto-1 peso, 3,5 montos y 8 montos)
//	POST …/{id}/suspender {motivo, pin?} · …/reanudar {pin?} -> {sorteo} · …/cupones-gratis {clave_solicitud, pin?} ->
//	    {cupon:{id,numeros:[{numero}]}, gratis_hoy} · …/cupones/{cupon}/reimprimir {clave_solicitud, pin?} -> {cupon}
//	POST …/{id}/ganador {clave_solicitud, pin, reemplaza_a? (id del resultado vigente)} -> {resultado:{id,numero,retira_hasta}}
//	POST …/{id}/retiro {clave_solicitud, resultado_id} -> {retiro}
//	Errores {error:{codigo,mensaje,campo}}.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/shared/reloj"
)

// azarFalso anota cuántos había en juego y devuelve el índice fijado.
type azarFalso struct {
	mu     sync.Mutex
	indice int
	pidio  []int
}

func (a *azarFalso) Indice(n int) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pidio = append(a.pidio, n)
	if n <= 0 {
		return 0, fmt.Errorf("azar de prueba: n=%d", n)
	}
	return a.indice % n, nil
}

func (a *azarFalso) fijar(i int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.indice = i
}

func (a *azarFalso) pedidos() []int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.pidio)
}

type cajaSorteo struct {
	cajaOfertas
	env   map[string]string
	reloj *reloj.Falso
	azar  *azarFalso
}

// soZona es la hora de Buenos Aires.
var soZona = time.FixedZone("AR", -3*60*60)

// soFecha es la hora fija de las pruebas que no venden: domingo 03/01/2027 a las 12:00 de Buenos Aires.
var soFecha = time.Date(2027, 1, 3, 15, 0, 0, 0, time.UTC)

const (
	soDesde, soHasta, soDia = "2027-01-02", "2027-01-05", "2027-01-06"
	soNombre                = "Canasta de Reyes"
	soEnlace                = "https://chat.whatsapp.com/Ab12Cd34Ef56"
	soCodDiez               = "7797000000013"
	soCodCinco              = "7797000000020"
	soCodCuatro             = "7797000000037"
)

// arrancarSorteo levanta el servidor con el reloj de sorteos en «ahora» y los cambios de features.json pedidos.
func arrancarSorteo(t *testing.T, ahora time.Time, features map[string]any, impresora string) cajaSorteo {
	t.Helper()
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	if features != nil {
		escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], features)
	}
	if impresora != "" {
		env["POS_IMPRESORA"] = impresora
	}
	az, rl := &azarFalso{}, reloj.NuevoFalso(ahora)
	relojViejo, azarViejo := relojSorteo, azarSorteo
	relojSorteo, azarSorteo = rl, az
	t.Cleanup(func() { relojSorteo, azarSorteo = relojViejo, azarViejo }) // corre después de apagar el servidor
	e := arrancar(t, env)
	c := cajaOfertas{e: e, cajaOperador: cajaOperador{
		clienteAPI: clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 10 * time.Second}, cookie: sembrarSesion(t, dir)},
		origin:     map[string]string{"Origin": "http://" + e.addr},
		dir:        dir,
	}}
	if s, b := c.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != http.StatusCreated {
		t.Fatalf("apertura de turno = %d %s", s, b)
	}
	return cajaSorteo{cajaOfertas: c, env: env, reloj: rl, azar: az}
}

// impresoraCaida es una ruta que no existe: no sale ningún byte.
func impresoraCaida(t *testing.T) string { return filepath.Join(t.TempDir(), "no-existe", "lp0") }

// reiniciar apaga el servidor y lo levanta de nuevo con esa impresora ("falso" = anda). Los pendientes quedan vencidos.
func (c *cajaSorteo) reiniciar(impresora string) {
	c.t.Helper()
	apagar(c.t, c.e)
	ejecutar(c.t, c.dir, "UPDATE outbox SET proximo_intento = '2000-01-01T00:00:00.000Z' WHERE estado = 'PENDIENTE'")
	c.env["POS_IMPRESORA"] = impresora
	c.e = arrancar(c.t, c.env)
	c.addr = c.e.addr
	c.origin = map[string]string{"Origin": "http://" + c.e.addr}
}

// irA pone el reloj de sorteos en esa hora.
func (c cajaSorteo) irA(t time.Time) { c.reloj.Avanzar(t.Sub(c.reloj.Ahora())) }

// soQuiere exige un error con ese estado y código; con mensaje no vacío, también ese.
func soQuiere(t *testing.T, donde string, s int, b []byte, estado int, codigo, mensaje string) {
	t.Helper()
	cod, msj := errorDe(b)
	if s != estado || (codigo != "" && cod != codigo) || (mensaje != "" && msj != mensaje) {
		t.Errorf("%s = %d %s; quiero %d %s %q", donde, s, b, estado, codigo, mensaje)
	}
}

// soOK decodifica una respuesta 200 o 201.
func soOK(t *testing.T, donde string, s int, b []byte, destino any) {
	t.Helper()
	if s != http.StatusOK && s != http.StatusCreated {
		t.Fatalf("%s = %d %s", donde, s, b)
	}
	if destino != nil {
		if err := json.Unmarshal(b, destino); err != nil {
			t.Fatalf("%s: %v en %s", donde, err, b)
		}
	}
}

func (c cajaSorteo) premioNuevo(nombre, codigo string, costo int64) int64 {
	c.t.Helper()
	return c.producto(nombre, "NORMAL", costo*2+100, costo, codigo, 0)
}

// cuerpo es el alta de un sorteo activo: un número cada $10.000, tope 5, plazo 7.
func (c cajaSorteo) cuerpo(premio int64, desde, hasta, dia string, extra map[string]any) map[string]any {
	m := map[string]any{"nombre": soNombre, "premio": []map[string]any{{"producto_id": premio, "cantidad_milesimas": 2000}},
		"desde": desde, "hasta": hasta, "fecha_sorteo": dia, "monto_por_numero_centavos": 1_000_000, "tope": 5, "plazo_dias": 7,
		"enlace": soEnlace, "activar": true, "pin": pinBueno, "clave_solicitud": "alta-" + desde + "-" + hasta}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

// soFicha es lo que se mira del sorteo (la FICHA de la API).
type soFicha struct {
	ID         int64        `json:"id"`
	Nombre     string       `json:"nombre"`
	Situacion  string       `json:"situacion"`
	Enlace     string       `json:"enlace"`
	Motivo     *string      `json:"motivo_suspension"`
	Suspendido *string      `json:"suspendido_el"`
	EnJuego    int          `json:"en_juego"`
	Gratis     int          `json:"gratis"`
	Anulados   int          `json:"anulados"`
	Costo      int64        `json:"costo_centavos"`
	Margen     *int64       `json:"margen_pb"`
	DeMas      *int64       `json:"ventas_de_mas_centavos"`
	Resultado  *soResultado `json:"resultado"`
	Anteriores []struct {
		Numero int    `json:"numero"`
		Motivo string `json:"motivo"`
	} `json:"anteriores"`
	OtroDesde *string   `json:"otro_desde"`
	Retiro    *struct{} `json:"retiro"`
}

type soResultado struct {
	ID          int64   `json:"id"`
	Numero      int     `json:"numero"`
	RetiraHasta string  `json:"retira_hasta"`
	AnuladoEn   *string `json:"anulado_en"`
}

func (c cajaSorteo) alta(cuerpo map[string]any) soFicha {
	c.t.Helper()
	s, b := c.post("/api/sorteos", cuerpo)
	var r struct {
		Sorteo soFicha `json:"sorteo"`
	}
	soOK(c.t, "POST /api/sorteos", s, b, &r)
	if r.Sorteo.ID <= 0 {
		c.t.Fatalf("sorteo sin id: %s", b)
	}
	return r.Sorteo
}

// fijo arma el sorteo del 02/01 al 05/01 con su producto de premio.
func (c cajaSorteo) fijo() int64 {
	c.t.Helper()
	premio := c.premioNuevo("Sidra premio", "7797000000999", 1_125_080)
	return c.alta(c.cuerpo(premio, soDesde, soHasta, soDia, nil)).ID
}

// enCurso arma un sorteo en marcha hoy (de ayer a dentro de 3 días) y tres productos de $10.000, $5.000 y $4.000.
func (c cajaSorteo) enCurso(extra map[string]any) int64 {
	c.t.Helper()
	c.producto("Diez mil", "NORMAL", 1_000_000, 790_000, soCodDiez, 0)
	c.producto("Cinco mil", "NORMAL", 500_000, 395_000, soCodCinco, 0)
	c.producto("Cuatro mil", "NORMAL", 400_000, 316_000, soCodCuatro, 0)
	premio := c.premioNuevo("Sidra premio", "7797000000999", 1_125_080)
	return c.alta(c.cuerpo(premio, soHoy(-1), soHoy(3), soHoy(4), extra)).ID
}

// soHoy es el día de Buenos Aires corrido «n» días.
func soHoy(n int) string { return time.Now().In(soZona).AddDate(0, 0, n).Format("2006-01-02") }

func (c cajaSorteo) detalle(id int64) soFicha {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/sorteos/%d", id))
	var d soFicha
	soOK(c.t, "GET /api/sorteos/{id}", s, b, &d)
	if d.ID != id {
		c.t.Fatalf("ficha sin envoltorio: %s", b)
	}
	return d
}

type soCupon struct {
	ID        int64  `json:"id"`
	Gratis    bool   `json:"gratis"`
	Ticket    *int64 `json:"numero_ticket"`
	Tope      bool   `json:"tope_aplicado"`
	SinImprim bool   `json:"sin_imprimir"`
	Numeros   []struct {
		Numero  int  `json:"numero"`
		Anulado bool `json:"anulado"`
	} `json:"numeros"`
}

func (c cajaSorteo) cupones(id int64) ([]soCupon, []byte) {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/sorteos/%d/cupones", id))
	var r struct {
		Cupones []soCupon `json:"cupones"`
	}
	soOK(c.t, "GET cupones", s, b, &r)
	return r.Cupones, b
}

// gratis pide un cupón gratis y devuelve el estado y el cuerpo.
func (c cajaSorteo) gratis(id int64, clave, pin string) (int, []byte) {
	c.t.Helper()
	cuerpo := map[string]any{"clave_solicitud": clave}
	if pin != "" {
		cuerpo["pin"] = pin
	}
	return c.post(fmt.Sprintf("/api/sorteos/%d/cupones-gratis", id), cuerpo)
}

// gratisOK saca un cupón gratis y devuelve su id y su número.
func (c cajaSorteo) gratisOK(id int64, clave string) (int64, int) {
	c.t.Helper()
	s, b := c.gratis(id, clave, "")
	var r struct {
		Cupon soCupon `json:"cupon"`
	}
	soOK(c.t, "cupón gratis", s, b, &r)
	if r.Cupon.ID <= 0 || len(r.Cupon.Numeros) != 1 {
		c.t.Fatalf("cupón gratis = %s; quiero un número", b)
	}
	return r.Cupon.ID, r.Cupon.Numeros[0].Numero
}

func (c cajaSorteo) elegir(id int64, cuerpo map[string]any) (int, []byte) {
	c.t.Helper()
	return c.post(fmt.Sprintf("/api/sorteos/%d/ganador", id), cuerpo)
}

func (c cajaSorteo) ganador(id int64, clave string, reemplaza int64) soResultado {
	c.t.Helper()
	cuerpo := map[string]any{"clave_solicitud": clave, "pin": pinBueno}
	if reemplaza != 0 {
		cuerpo["reemplaza_a"] = reemplaza
	}
	s, b := c.elegir(id, cuerpo)
	var r struct {
		Resultado soResultado `json:"resultado"`
	}
	soOK(c.t, "ganador", s, b, &r)
	if r.Resultado.ID <= 0 {
		c.t.Fatalf("resultado sin id: %s", b)
	}
	return r.Resultado
}

func (c cajaSorteo) reimprimir(cupon int64, clave, pin string) (int, []byte) {
	c.t.Helper()
	cuerpo := map[string]any{"clave_solicitud": clave}
	if pin != "" {
		cuerpo["pin"] = pin
	}
	return c.post(fmt.Sprintf("/api/sorteos/cupones/%d/reimprimir", cupon), cuerpo)
}

// auditadas cuenta las filas de auditoría de una acción.
func (c cajaSorteo) auditadas(accion string) int {
	c.t.Helper()
	return consultar(c.t, c.dir, "SELECT count(*) FROM log_auditoria WHERE accion = ?", accion)
}

// cuponesImpresos son los cupones que salieron: cada tramo cortado que lleva la leyenda obligatoria.
func (c cajaSorteo) cuponesImpresos() [][]byte {
	var r [][]byte
	for _, tramo := range bytes.Split(leerImpresora(filepath.Join(c.dir, "impresora-falsa.bin")), []byte{0x1D, 'V', 66, 0}) {
		if bytes.Contains(tramo, []byte("SIN OBLIGACI")) {
			r = append(r, tramo)
		}
	}
	return r
}

// esperarCupones espera a que hayan salido n y a que la cola quede vacía; devuelve los cupones.
func (c cajaSorteo) esperarCupones(n int) [][]byte {
	c.t.Helper()
	esperarQue(c.t, fmt.Sprintf("salgan %d cupones", n), func() bool {
		return len(c.cuponesImpresos()) >= n && c.pendientes() == 0
	})
	r := c.cuponesImpresos()
	if len(r) != n {
		c.t.Fatalf("salieron %d cupones; quiero %d", len(r), n)
	}
	return r
}

func (c cajaSorteo) pendientes() int {
	c.t.Helper()
	return consultar(c.t, c.dir, "SELECT count(*) FROM outbox WHERE evento = 'CuponSorteoImpresionPedida' AND estado <> 'PROCESADO'")
}

// sinCupones asegura que la impresora falsa no recibió ningún cupón.
func (c cajaSorteo) sinCupones(donde string) {
	c.t.Helper()
	if n := len(c.cuponesImpresos()); n != 0 {
		c.t.Errorf("%s: salieron %d cupones", donde, n)
	}
}

// registro es todo lo que escribió el servidor en su log, en minúsculas.
func (c cajaSorteo) registro() string { return strings.ToLower(c.e.stderr.String()) }
