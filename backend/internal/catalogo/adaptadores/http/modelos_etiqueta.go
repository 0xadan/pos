package http

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/servidor"
)

// Rutas de modelos de etiqueta del Dueño (T-PC6-21, RF-15, CP-76). Sin PIN ni auditoría (D4);
// los roles los filtra shared/permisos antes de leer el cuerpo (A5).

const (
	maxCuerpoModelo       = 300 << 10
	maxCuerpoPrueba       = 3 << 19 // 1,5 MiB
	maxCuerpoPruebaSVG    = 2 << 20 // el SVG sin guardar suma hasta 256 KiB al PNG (desvío del plan: 1,5 MiB no alcanza)
	maxCuerpoImprimir     = 28 << 20
	mensajeDatosInvalidos = "Los datos enviados no son válidos."
)

// leerJSONHasta decodifica el cuerpo con un tope propio; si se pasa, responde 413 con el código dado.
func leerJSONHasta(w http.ResponseWriter, r *http.Request, destino any, tope int64, errGrande *dominio.Error) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, tope))
	dec.DisallowUnknownFields()
	err := dec.Decode(destino)
	if err == nil {
		if e2 := dec.Decode(&struct{}{}); !errors.Is(e2, io.EOF) {
			err = errors.New("varios valores")
		}
	}
	if err != nil {
		if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
			servidor.ResponderError(w, http.StatusRequestEntityTooLarge, errGrande.Codigo, errGrande.Mensaje)
			return false
		}
		invalido(w, mensajeDatosInvalidos)
		return false
	}
	return true
}

type modeloSalida struct {
	ID                int64    `json:"id"`
	Nombre            string   `json:"nombre"`
	Clasica           bool     `json:"clasica"`
	AltoPx            *int     `json:"alto_px"`
	ParaPesables      bool     `json:"para_pesables"`
	Predeterminado    bool     `json:"predeterminado"`
	Marcas            []string `json:"marcas"`
	TieneCodigoBarras bool     `json:"tiene_codigo_barras"`
	Fabrica           string   `json:"fabrica,omitempty"`
}

type modeloConSVG struct {
	modeloSalida
	SVG *string `json:"svg"`
}

func salidaModelo(m dominio.ModeloEtiqueta) modeloSalida {
	marcas := m.Marcas
	if marcas == nil {
		marcas = []string{}
	}
	return modeloSalida{m.ID, m.Nombre, m.Clasica, m.AltoPx, m.ParaPesables, m.Predeterminado, marcas, m.TieneCodigoBarras, m.Fabrica}
}

func listaNoNula(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func (m *manejador) listarModelos(w http.ResponseWriter, r *http.Request) {
	ls, err := m.svc.ModelosEtiqueta(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]modeloSalida, 0, len(ls))
	for _, x := range ls {
		out = append(out, salidaModelo(x))
	}
	el, err := m.svc.ModelosEtiquetaEliminados(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	eliminados := make([]modeloSalida, 0, len(el))
	for _, x := range el {
		eliminados = append(eliminados, salidaModelo(x))
	}
	// eliminados: los del sistema que el Dueño sacó y puede volver a poner (ADR 0082).
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"modelos": out, "eliminados": eliminados})
}

func (m *manejador) verModelo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	x, err := m.svc.ModeloEtiqueta(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, modeloConSVG{salidaModelo(x), x.SVG})
}

type svgEntrada struct {
	SVG *string `json:"svg"`
}

func (m *manejador) validarModelo(w http.ResponseWriter, r *http.Request) {
	var e svgEntrada
	if !leerJSONHasta(w, r, &e, maxCuerpoModelo, dominio.ErrModeloMuyGrande) {
		return
	}
	if e.SVG == nil {
		invalido(w, mensajeDatosInvalidos)
		return
	}
	a, err := m.svc.ValidarModelo([]byte(*e.SVG))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"alto_px": a.AltoPx, "para_pesables": a.ParaPesables, "marcas": listaNoNula(a.Marcas),
		"tiene_codigo_barras": a.TieneCodigoBarras, "avisos": listaNoNula(a.Avisos),
	})
}

func (m *manejador) subirModelo(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Nombre *string `json:"nombre"`
		SVG    *string `json:"svg"`
	}
	if !leerJSONHasta(w, r, &e, maxCuerpoModelo, dominio.ErrModeloMuyGrande) {
		return
	}
	if e.Nombre == nil || e.SVG == nil {
		invalido(w, mensajeDatosInvalidos)
		return
	}
	mod, avisos, err := m.svc.SubirModelo(r.Context(), *e.Nombre, []byte(*e.SVG))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, map[string]any{"modelo": salidaModelo(mod), "avisos": listaNoNula(avisos)})
}

func (m *manejador) predeterminarModelo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	x, err := m.svc.PredeterminarModelo(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaModelo(x))
}

// bajaModelo: la clásica no se elimina (409, a diferencia de imprimir con ella, que es 400).
func (m *manejador) bajaModelo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	x, err := m.svc.BajaModelo(r.Context(), id)
	if e, esDominio := errors.AsType[*dominio.Error](err); esDominio && e.Codigo == dominio.ErrModeloClasicoBaja.Codigo {
		servidor.ResponderError(w, http.StatusConflict, e.Codigo, e.Mensaje)
		return
	}
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaModelo(x))
}

// restaurarModelo vuelve a poner un modelo del sistema eliminado (ADR 0082).
func (m *manejador) restaurarModelo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	x, err := m.svc.RestaurarModelo(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaModelo(x))
}

type textosSalida struct {
	Nombre     string `json:"nombre"`
	Precio     string `json:"precio"`
	PrecioKilo string `json:"precio_kilo"`
	Precio100g string `json:"precio_100g"`
	Antes      string `json:"antes"`
	Fecha      string `json:"fecha"`
	PorMedida  string `json:"por_medida"`
}

type datosEtiquetaSalida struct {
	EtiquetaID     *int64       `json:"etiqueta_id,omitempty"`
	ProductoID     int64        `json:"producto_id"`
	Pesable        bool         `json:"pesable"`
	CodigoBarras   string       `json:"codigo_barras"`
	Textos         textosSalida `json:"textos"`
	PrecioCentavos int64        `json:"precio_centavos"`
	Version        string       `json:"version"`
}

func salidaDatos(d servicio.DatosEtiquetaModelo) datosEtiquetaSalida {
	out := datosEtiquetaSalida{ProductoID: d.ProductoID, Pesable: d.Pesable, CodigoBarras: d.CodigoBarras,
		Textos:         textosSalida{d.Textos.Nombre, d.Textos.Precio, d.Textos.PrecioKilo, d.Textos.Precio100g, d.Textos.Antes, d.Textos.Fecha, d.Textos.PorMedida},
		PrecioCentavos: int64(d.PrecioCentavos), Version: d.Version}
	if d.EtiquetaID != 0 {
		id := d.EtiquetaID
		out.EtiquetaID = &id
	}
	return out
}

func (m *manejador) datosEtiquetas(w http.ResponseWriter, r *http.Request) {
	var ids []int64
	for _, p := range strings.Split(r.URL.Query().Get("ids"), ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if err != nil || id <= 0 {
			invalido(w, dominio.ErrEtiquetasPedidas.Mensaje)
			return
		}
		ids = append(ids, id)
	}
	ds, err := m.svc.DatosEtiquetas(r.Context(), ids)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]datosEtiquetaSalida, 0, len(ds))
	for _, d := range ds {
		out = append(out, salidaDatos(d))
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"etiquetas": out})
}

func (m *manejador) datosEtiquetaProducto(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	d, err := m.svc.DatosEtiquetaProducto(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaDatos(d))
}

type etiquetaImagenEntrada struct {
	ID      int64  `json:"id"`
	Version string `json:"version"`
	PNG     string `json:"png"`
}

// pngDe decodifica el base64 de la imagen; uno roto es imagen_invalida.
func pngDe(b64 string) ([]byte, error) {
	b, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, dominio.ErrImagenInvalida
	}
	return b, nil
}

func (m *manejador) imprimirConModelo(w http.ResponseWriter, r *http.Request) {
	var e struct {
		ModeloID  int64                   `json:"modelo_id"`
		Etiquetas []etiquetaImagenEntrada `json:"etiquetas"`
	}
	if !leerJSONHasta(w, r, &e, maxCuerpoImprimir, dominio.ErrImagenMuyGrande) {
		return
	}
	if len(e.Etiquetas) < 1 || len(e.Etiquetas) > 20 {
		m.responderFallo(w, r, dominio.ErrEtiquetasPedidas)
		return
	}
	ets := make([]servicio.EtiquetaImagen, 0, len(e.Etiquetas))
	for _, x := range e.Etiquetas {
		png, err := pngDe(x.PNG)
		if err != nil {
			m.responderFallo(w, r, err)
			return
		}
		ets = append(ets, servicio.EtiquetaImagen{ID: x.ID, Version: x.Version, PNG: png})
	}
	res, err := m.svc.ImprimirConModelo(r.Context(), e.ModeloID, ets)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := imprimirSalida{Impresas: res.Impresas, Mensaje: res.Mensaje}
	if out.Impresas == nil {
		out.Impresas = []int64{}
	}
	if res.FallidaID != 0 {
		out.FallidaID = &res.FallidaID
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type pruebaEntrada struct {
	SVG        *string `json:"svg,omitempty"`
	ProductoID int64   `json:"producto_id"`
	Version    string  `json:"version"`
	PNG        string  `json:"png"`
}

func (m *manejador) pruebaModelo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e pruebaEntrada
	if !leerJSONHasta(w, r, &e, maxCuerpoPrueba, dominio.ErrImagenMuyGrande) {
		return
	}
	png, err := pngDe(e.PNG)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	res, err := m.svc.ImprimirPruebaModelo(r.Context(), id, e.ProductoID, e.Version, png)
	m.responderPrueba(w, r, res, err)
}

func (m *manejador) pruebaSVG(w http.ResponseWriter, r *http.Request) {
	var e pruebaEntrada
	if !leerJSONHasta(w, r, &e, maxCuerpoPruebaSVG, dominio.ErrImagenMuyGrande) {
		return
	}
	if e.SVG == nil {
		invalido(w, mensajeDatosInvalidos)
		return
	}
	png, err := pngDe(e.PNG)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	res, err := m.svc.ImprimirPruebaSVG(r.Context(), []byte(*e.SVG), e.ProductoID, e.Version, png)
	m.responderPrueba(w, r, res, err)
}

func (m *manejador) responderPrueba(w http.ResponseWriter, r *http.Request, res servicio.ResultadoPrueba, err error) {
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := map[string]any{"impresa": res.Impresa, "repetida": res.Repetida}
	if res.Mensaje != "" {
		out["mensaje"] = res.Mensaje
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}
