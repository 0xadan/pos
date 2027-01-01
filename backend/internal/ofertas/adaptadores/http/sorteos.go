package http

// API del sorteo con cupones (RF-100, RN-32). Solo PC: ninguna ruta se abre al celular. El contrato JSON es el de
// frontend/src/lib/fixtures/sorteo.ts. Al Cajero no le llegan costos, margen ni importes.

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/usuarios"
)

// PINErrado responde un PIN del Dueño mal puesto con los intentos que le quedan (lo cumple shared/usuarios).
type PINErrado interface {
	ResponderErrorPINDe(ctx context.Context, w http.ResponseWriter, err error, usuarioID int64) bool
}

type manejadorSorteos struct {
	*manejador
	s   *servicio.Sorteos
	pin PINErrado
}

// fallo es el de ofertas, más los intentos que quedan en un PIN incorrecto (RN-21).
func (m *manejadorSorteos) fallo(w http.ResponseWriter, r *http.Request, err error) {
	if op, ok := operador.De(r.Context()); ok && errors.Is(err, usuarios.ErrPINIncorrecto) &&
		m.pin.ResponderErrorPINDe(r.Context(), w, err, op.UsuarioID) {
		return
	}
	m.manejador.fallo(w, r, err)
}

// RutasSorteos registra /api/sorteos.
func RutasSorteos(svc *servicio.Sorteos, pin PINErrado, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejadorSorteos{&manejador{logger: logger}, svc, pin}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/sorteos", m.listarSorteos)
		mux.HandleFunc("POST /api/sorteos", m.crearSorteo)
		mux.HandleFunc("GET /api/sorteos/en-marcha", m.enMarcha)
		mux.HandleFunc("POST /api/sorteos/simular", m.simularSorteo)
		mux.HandleFunc("GET /api/sorteos/{id}", m.verSorteo)
		mux.HandleFunc("PUT /api/sorteos/{id}", m.modificarSorteo)
		mux.HandleFunc("GET /api/sorteos/{id}/cupones", m.cupones)
		mux.HandleFunc("POST /api/sorteos/{id}/suspender", m.suspender)
		mux.HandleFunc("POST /api/sorteos/{id}/reanudar", m.reanudar)
		mux.HandleFunc("POST /api/sorteos/{id}/cupones-gratis", m.cuponGratis)
		mux.HandleFunc("POST /api/sorteos/cupones/{id}/reimprimir", m.reimprimir)
		mux.HandleFunc("POST /api/sorteos/{id}/ganador", m.ganador)
		mux.HandleFunc("POST /api/sorteos/{id}/retiro", m.retiro)
	}
}

// opcional da null para el valor vacío.
func opcional[T comparable](v T) *T {
	var cero T
	if v == cero {
		return nil
	}
	return &v
}

func instante(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := db.Fecha(t)
	return &s
}

// leer decodifica el cuerpo; si está mal, responde y devuelve false.
func (m *manejadorSorteos) leer(w http.ResponseWriter, r *http.Request, destino any) bool {
	if err := servidor.LeerJSON(w, r, destino); err != nil {
		m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return false
	}
	return true
}

func (m *manejadorSorteos) idRuta(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.fallo(w, r, dominio.NuevoError(dominio.CodigoNoExiste, "Ese sorteo no existe."))
		return 0, false
	}
	return id, true
}

type premioEntrada struct {
	ProductoID        int64 `json:"producto_id"`
	CantidadMilesimas int64 `json:"cantidad_milesimas"`
}

func aPremio(p []premioEntrada) []dominio.PremioSorteo {
	out := make([]dominio.PremioSorteo, len(p))
	for i, x := range p {
		out[i] = dominio.PremioSorteo{ProductoID: x.ProductoID, CantidadMilesimas: dinero.Milesimas(x.CantidadMilesimas)}
	}
	return out
}

type sorteoEntrada struct {
	Nombre      string           `json:"nombre"`
	Premio      []premioEntrada  `json:"premio"`
	Desde       string           `json:"desde"`
	Hasta       string           `json:"hasta"`
	FechaSorteo string           `json:"fecha_sorteo"`
	Monto       int64            `json:"monto_por_numero_centavos"`
	Tope        int              `json:"tope"`
	PlazoDias   int              `json:"plazo_dias"`
	Enlace      string           `json:"enlace"`
	Activar     bool             `json:"activar"`
	PIN         registro.Secreto `json:"pin"`
	Clave       string           `json:"clave_solicitud"`
}

func (e sorteoEntrada) pedido() servicio.PedidoSorteo {
	return servicio.PedidoSorteo{Activar: e.Activar, PIN: e.PIN, Clave: e.Clave, Datos: dominio.DatosSorteo{
		Nombre: e.Nombre, Premio: aPremio(e.Premio), Desde: e.Desde, Hasta: e.Hasta, FechaSorteo: e.FechaSorteo,
		MontoPorNumero: dinero.Centavos(e.Monto), Tope: e.Tope, PlazoDias: e.PlazoDias, Enlace: e.Enlace}}
}

type premioSalida struct {
	ProductoID        int64  `json:"producto_id,omitempty"`
	Nombre            string `json:"nombre"`
	CantidadMilesimas int64  `json:"cantidad_milesimas"`
	CostoCentavos     *int64 `json:"costo_centavos,omitempty"`
}

// comunSalida es lo que ven los dos: la ficha y «en marcha».
type comunSalida struct {
	ID          int64          `json:"id"`
	Nombre      string         `json:"nombre"`
	Situacion   string         `json:"situacion"`
	Premio      []premioSalida `json:"premio"`
	Desde       *string        `json:"desde"`
	Hasta       *string        `json:"hasta"`
	FechaSorteo *string        `json:"fecha_sorteo"`
	RetiraHasta *string        `json:"retira_hasta"`
	Monto       *int64         `json:"monto_por_numero_centavos"`
	Tope        *int           `json:"tope"`
	EnJuego     int            `json:"en_juego"`
	Anulados    int            `json:"anulados"`
	Ventas      int            `json:"ventas"`
	Gratis      int            `json:"gratis"`
}

func comun(v servicio.VistaSorteo, conCostos bool) comunSalida {
	d := v.Datos
	out := comunSalida{ID: v.ID, Nombre: d.Nombre, Situacion: string(v.Situacion), Premio: make([]premioSalida, len(d.Premio)),
		Desde: opcional(d.Desde), Hasta: opcional(d.Hasta), FechaSorteo: opcional(d.FechaSorteo), RetiraHasta: opcional(v.RetiraHasta),
		Monto: opcional(int64(d.MontoPorNumero)), Tope: opcional(d.Tope), EnJuego: v.Conteos.EnJuego,
		Anulados: v.Conteos.Anulados, Ventas: v.Conteos.Ventas, Gratis: v.Conteos.Gratis}
	for i, p := range d.Premio {
		out.Premio[i] = premioSalida{Nombre: p.Nombre, CantidadMilesimas: int64(p.CantidadMilesimas)}
		if conCostos {
			c := int64(p.CostoCentavos)
			out.Premio[i].ProductoID, out.Premio[i].CostoCentavos = p.ProductoID, &c
		}
	}
	return out
}

type resultadoSalida struct {
	ID           int64   `json:"id"`
	Numero       int     `json:"numero"`
	NumeroTicket *int64  `json:"numero_ticket"`
	VentaEn      *string `json:"venta_en"`
	VentaTotal   *int64  `json:"venta_total_centavos"`
	ElegidoEn    *string `json:"elegido_en"`
	Usuario      string  `json:"usuario"`
	RetiraHasta  string  `json:"retira_hasta"`
	AnuladoEn    *string `json:"anulado_en"`
}

func aResultado(g servicio.VistaGanador) resultadoSalida {
	out := resultadoSalida{ID: g.ID, Numero: g.Numero, ElegidoEn: instante(g.ElegidoEn), Usuario: g.Usuario,
		RetiraHasta: g.RetiraHasta, AnuladoEn: instante(g.AnuladoEn)}
	if g.Venta != nil {
		total := int64(g.Venta.Total)
		out.NumeroTicket, out.VentaEn, out.VentaTotal = &g.Venta.NumeroTicket, instante(g.Venta.FechaHora), &total
	}
	return out
}

type retiroSalida struct {
	EntregadoEn *string `json:"entregado_en"`
	Usuario     string  `json:"usuario"`
}

type anteriorSalida struct {
	Numero       int     `json:"numero"`
	NumeroTicket *int64  `json:"numero_ticket"`
	VentaEn      *string `json:"venta_en"`
	ElegidoEn    *string `json:"elegido_en"`
	Motivo       string  `json:"motivo"`
}

type fichaSalida struct {
	comunSalida
	PlazoDias  *int             `json:"plazo_dias"`
	Enlace     *string          `json:"enlace"`
	Costo      int64            `json:"costo_centavos"`
	Margen     *int64           `json:"margen_pb"`
	DeMas      *int64           `json:"ventas_de_mas_centavos"`
	Suspendido *string          `json:"suspendido_el"`
	Motivo     *string          `json:"motivo_suspension"`
	Resultado  *resultadoSalida `json:"resultado"`
	Retiro     *retiroSalida    `json:"retiro"`
	Anteriores []anteriorSalida `json:"anteriores"`
	OtroDesde  *string          `json:"otro_desde"`
}

func aFicha(v servicio.VistaSorteo) fichaSalida {
	out := fichaSalida{comunSalida: comun(v, true), PlazoDias: opcional(v.Datos.PlazoDias), Enlace: opcional(v.Datos.Enlace),
		Costo: int64(v.Costo.Costo), Margen: (*int64)(v.Costo.Margen), DeMas: (*int64)(v.Costo.VentasDeMas),
		Motivo: opcional(v.MotivoSuspension), Anteriores: make([]anteriorSalida, 0, len(v.Anteriores)),
		OtroDesde: opcional(v.OtroDesde)}
	if !v.SuspendidoEn.IsZero() {
		dia := dominio.DiaAR(v.SuspendidoEn)
		out.Suspendido = &dia
	}
	if v.Ganador != nil {
		r := aResultado(*v.Ganador)
		out.Resultado = &r
		if x := v.Ganador.Retiro; x != nil {
			out.Retiro = &retiroSalida{instante(x.RetiradoEn), x.Usuario}
		}
	}
	for _, a := range v.Anteriores {
		r := aResultado(a)
		motivo := "NO_RETIRADO"
		if r.AnuladoEn != nil {
			motivo = "ANULADO"
		}
		out.Anteriores = append(out.Anteriores, anteriorSalida{r.Numero, r.NumeroTicket, r.VentaEn, r.ElegidoEn, motivo})
	}
	return out
}

func (m *manejadorSorteos) responderFicha(w http.ResponseWriter, r *http.Request, v servicio.VistaSorteo, err error) {
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"sorteo": aFicha(v)})
}

func (m *manejadorSorteos) listarSorteos(w http.ResponseWriter, r *http.Request) {
	filas, err := m.s.Listar(r.Context())
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	type filaSalida struct {
		ID          int64   `json:"id"`
		Nombre      string  `json:"nombre"`
		Situacion   string  `json:"situacion"`
		Desde       *string `json:"desde"`
		Hasta       *string `json:"hasta"`
		FechaSorteo *string `json:"fecha_sorteo"`
		EnJuego     int     `json:"en_juego"`
		Premio      int64   `json:"premio_centavos"`
		Ganador     *int    `json:"ganador"`
	}
	out := make([]filaSalida, len(filas))
	for i, f := range filas {
		d := f.Datos
		out[i] = filaSalida{f.ID, d.Nombre, string(f.Situacion), opcional(d.Desde), opcional(d.Hasta), opcional(d.FechaSorteo),
			f.EnJuego, int64(f.Premio), opcional(f.Ganador)}
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"sorteos": out})
}

func (m *manejadorSorteos) verSorteo(w http.ResponseWriter, r *http.Request) {
	id, ok := m.idRuta(w, r)
	if !ok {
		return
	}
	v, err := m.s.Ver(r.Context(), id)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, aFicha(v))
}

func (m *manejadorSorteos) enMarcha(w http.ResponseWriter, r *http.Request) {
	v, err := m.s.EnMarcha(r.Context())
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	var so *comunSalida
	if v.Sorteo != nil {
		c := comun(*v.Sorteo, false)
		so = &c
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"sorteo": so, "gratis_hoy": v.GratisHoy, "gratis_tope": v.GratisTope})
}

func (m *manejadorSorteos) crearSorteo(w http.ResponseWriter, r *http.Request) {
	var e sorteoEntrada
	if !m.leer(w, r, &e) {
		return
	}
	v, err := m.s.Crear(r.Context(), e.pedido())
	m.responderFicha(w, r, v, err)
}

func (m *manejadorSorteos) modificarSorteo(w http.ResponseWriter, r *http.Request) {
	id, ok := m.idRuta(w, r)
	var e sorteoEntrada
	if !ok || !m.leer(w, r, &e) {
		return
	}
	v, err := m.s.Modificar(r.Context(), id, e.pedido())
	m.responderFicha(w, r, v, err)
}

func (m *manejadorSorteos) simularSorteo(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Premio []premioEntrada `json:"premio"`
		Monto  int64           `json:"monto_por_numero_centavos"`
		Tope   int             `json:"tope"`
	}
	if !m.leer(w, r, &e) {
		return
	}
	c, err := m.s.Simular(r.Context(), aPremio(e.Premio), dinero.Centavos(e.Monto), e.Tope)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	type ejemplo struct {
		Compra  int64 `json:"compra_centavos"`
		Numeros int   `json:"numeros"`
	}
	ejemplos := make([]ejemplo, len(c.Ejemplos))
	for i, x := range c.Ejemplos {
		ejemplos[i] = ejemplo{int64(x.Compra), x.Numeros}
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"costo_centavos": int64(c.Costo), "margen_pb": (*int64)(c.Margen),
		"ventas_de_mas_centavos": (*int64)(c.VentasDeMas), "ejemplos": ejemplos})
}

type numeroSalida struct {
	Numero  int  `json:"numero"`
	Anulado bool `json:"anulado"`
}

// cuponSalida: los importes van solo al Dueño (al Cajero las claves no viajan).
type cuponSalida struct {
	ID           int64          `json:"id"`
	Cuando       *string        `json:"cuando"`
	NumeroTicket *int64         `json:"numero_ticket"`
	Gratis       bool           `json:"gratis"`
	Numeros      []numeroSalida `json:"numeros"`
	TopeAplicado bool           `json:"tope_aplicado"`
	SinImprimir  bool           `json:"sin_imprimir"`
	VentaAnulada bool           `json:"venta_anulada"`
	Total        *int64         `json:"total_centavos,omitempty"`
	Fiado        *int64         `json:"fiado_centavos,omitempty"`
	Devuelto     *int64         `json:"devuelto_centavos,omitempty"`
}

func aCupon(c servicio.VistaCupon, conPlata bool) cuponSalida {
	out := cuponSalida{ID: c.ID, Cuando: instante(c.CreadoEn), Gratis: c.VentaID == 0, TopeAplicado: c.TopeAplicado,
		SinImprimir: c.SinImprimir, Numeros: make([]numeroSalida, len(c.Numeros))}
	for i, n := range c.Numeros {
		out.Numeros[i] = numeroSalida{n.Numero, n.Anulado}
	}
	if v := c.Venta; v != nil {
		out.NumeroTicket, out.VentaAnulada = &v.NumeroTicket, v.Anulada
		if conPlata {
			total, fiado, devuelto := int64(v.Total), int64(c.Fiado), int64(v.Devuelto)
			out.Total, out.Fiado, out.Devuelto = &total, &fiado, &devuelto
		}
	}
	return out
}

func (m *manejadorSorteos) cupones(w http.ResponseWriter, r *http.Request) {
	id, ok := m.idRuta(w, r)
	if !ok {
		return
	}
	var antesDe int64
	if t := r.URL.Query().Get("antes_de"); t != "" {
		var err error
		if antesDe, err = strconv.ParseInt(t, 10, 64); err != nil || antesDe <= 0 {
			m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
			return
		}
	}
	p, err := m.s.Cupones(r.Context(), id, antesDe)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	lista := make([]cuponSalida, len(p.Cupones))
	for i, c := range p.Cupones {
		lista[i] = aCupon(c, p.ConPlata)
	}
	cuerpo := map[string]any{"cupones": lista}
	if p.ConPlata {
		cuerpo["total"] = p.Total
	}
	servidor.ResponderJSON(w, http.StatusOK, cuerpo)
}

func (m *manejadorSorteos) suspender(w http.ResponseWriter, r *http.Request) {
	id, ok := m.idRuta(w, r)
	var e struct {
		Motivo string           `json:"motivo"`
		PIN    registro.Secreto `json:"pin"`
	}
	if !ok || !m.leer(w, r, &e) {
		return
	}
	v, err := m.s.Suspender(r.Context(), id, e.Motivo, e.PIN)
	m.responderFicha(w, r, v, err)
}

func (m *manejadorSorteos) reanudar(w http.ResponseWriter, r *http.Request) {
	id, ok := m.idRuta(w, r)
	var e struct {
		PIN registro.Secreto `json:"pin"`
	}
	if !ok || !m.leer(w, r, &e) {
		return
	}
	v, err := m.s.Reanudar(r.Context(), id, e.PIN)
	m.responderFicha(w, r, v, err)
}

type pedidoCupon struct {
	Clave string           `json:"clave_solicitud"`
	PIN   registro.Secreto `json:"pin"`
}

// esCajero: el operador del pedido no ve importes.
func esCajero(r *http.Request) bool {
	op, ok := operador.De(r.Context())
	return !ok || op.Rol == operador.RolCajero
}

func (m *manejadorSorteos) cuponGratis(w http.ResponseWriter, r *http.Request) {
	id, ok := m.idRuta(w, r)
	var e pedidoCupon
	if !ok || !m.leer(w, r, &e) {
		return
	}
	c, hoy, err := m.s.CuponGratis(r.Context(), id, e.Clave, e.PIN)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cupon": aCupon(c, !esCajero(r)), "gratis_hoy": hoy})
}

func (m *manejadorSorteos) reimprimir(w http.ResponseWriter, r *http.Request) {
	id, ok := m.idRuta(w, r)
	var e pedidoCupon
	if !ok || !m.leer(w, r, &e) {
		return
	}
	c, err := m.s.Reimprimir(r.Context(), id, e.Clave, e.PIN)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cupon": aCupon(c, !esCajero(r))})
}

func (m *manejadorSorteos) ganador(w http.ResponseWriter, r *http.Request) {
	id, ok := m.idRuta(w, r)
	var e struct {
		Clave      string           `json:"clave_solicitud"`
		PIN        registro.Secreto `json:"pin"`
		ReemplazaA int64            `json:"reemplaza_a"`
	}
	if !ok || !m.leer(w, r, &e) {
		return
	}
	g, err := m.s.ElegirGanador(r.Context(), id, e.Clave, e.ReemplazaA, e.PIN)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"resultado": map[string]any{"id": g.ID, "numero": g.Numero,
		"retira_hasta": g.RetiraHasta}})
}

func (m *manejadorSorteos) retiro(w http.ResponseWriter, r *http.Request) {
	id, ok := m.idRuta(w, r)
	var e struct {
		Clave       string `json:"clave_solicitud"`
		ResultadoID int64  `json:"resultado_id"`
	}
	if !ok || !m.leer(w, r, &e) {
		return
	}
	x, err := m.s.Retirar(r.Context(), id, e.Clave, e.ResultadoID)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"retiro": retiroSalida{instante(x.RetiradoEn), x.Usuario}})
}
