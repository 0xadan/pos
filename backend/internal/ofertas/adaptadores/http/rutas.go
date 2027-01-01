// Package http expone el ABM de ofertas, el simulador y las alertas de piso por la API
// JSON (RF-14, RN-25). Importes en *_centavos, cantidades en *_milesimas, porcentajes en
// *_pb; fechas UTC 2006-01-02T15:04:05.000Z; errores {"error":{"codigo","mensaje"}}.
// Las rutas son del Dueño (vedadas al Cajero en shared/permisos).
package http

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
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/usuarios"
)

type manejador struct {
	svc    *servicio.Servicio
	logger *slog.Logger
}

// Rutas registra los endpoints /api/ofertas en el mux.
func Rutas(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/ofertas", m.listar)
		mux.HandleFunc("POST /api/ofertas", m.crear)
		mux.HandleFunc("POST /api/ofertas/simular", m.simular)
		mux.HandleFunc("GET /api/ofertas/alertas", m.alertas)
		mux.HandleFunc("GET /api/ofertas/salidas", m.salidas)
		mux.HandleFunc("POST /api/ofertas/{id}/salidas/vistas", m.salidasVistas)
		mux.HandleFunc("POST /api/ofertas/{id}/participantes/{producto_id}/aceptar", m.aceptarParticipante)
		mux.HandleFunc("GET /api/ofertas/sugerencias", m.sugerencias)
		mux.HandleFunc("POST /api/ofertas/sugerencias/aceptar", m.aceptarSugerencia)
		mux.HandleFunc("GET /api/ofertas/{id}/resultado", m.resultado)
		mux.HandleFunc("GET /api/ofertas/{id}/cartel", m.partesCartel)
		mux.HandleFunc("GET /api/ofertas/carteles", m.cartelesLote)
		mux.HandleFunc("GET /api/ofertas/carteles/colgados", m.cartelesColgados)
		mux.HandleFunc("POST /api/ofertas/carteles/sacados", m.cartelesSacados)
		mux.HandleFunc("POST /api/carteles/imprimir", m.imprimirCartel)
		mux.HandleFunc("GET /api/carteles", m.listarCarteles)
		mux.HandleFunc("GET /api/carteles/modelos-fijos", m.modelosFijos)
		mux.HandleFunc("POST /api/carteles/modelos-fijos/{clave}/baja", m.eliminarModeloFijo)
		mux.HandleFunc("POST /api/carteles/modelos-fijos/{clave}/restaurar", m.restaurarModeloFijo)
		mux.HandleFunc("POST /api/carteles/modelo-predeterminado", m.predeterminarModeloCartel)
		mux.HandleFunc("POST /api/carteles/pdf", m.cartelesPDF)
		mux.HandleFunc("POST /api/carteles/{id}/imprimir", m.reintentarCartel)
		mux.HandleFunc("POST /api/carteles/{id}/descartar", m.descartarCartel)
		mux.HandleFunc("POST /api/asistente/borradores/oferta", m.borradorConProductos)
		mux.HandleFunc("GET /api/ofertas/{id}/publicacion", m.publicacion)
		mux.HandleFunc("POST /api/ofertas/publicacion", m.publicacionVarias)
		mux.HandleFunc("GET /api/ofertas/publicacion/disenos", m.listarDisenos)
		mux.HandleFunc("POST /api/ofertas/publicacion/disenos", m.crearDiseno)
		mux.HandleFunc("POST /api/ofertas/publicacion/disenos/{id}/baja", m.bajaDiseno)
		mux.HandleFunc("POST /api/ofertas/{id}/publicada", m.publicada)
		mux.HandleFunc("GET /api/ofertas/{id}", m.ver)
		mux.HandleFunc("PUT /api/ofertas/{id}", m.modificar)
		mux.HandleFunc("POST /api/ofertas/{id}/activar", m.activar)
		mux.HandleFunc("POST /api/ofertas/{id}/finalizar", m.finalizar)
	}
}

func estadoDe(codigo string) int {
	switch codigo {
	case dominio.CodigoDatosInvalidos, dominio.CodigoPINFormato:
		return http.StatusBadRequest
	case dominio.CodigoPINIncorrecto, dominio.CodigoSinPermiso:
		return http.StatusForbidden
	case dominio.CodigoNoExiste:
		return http.StatusNotFound
	case dominio.CodigoImagenInvalida:
		return http.StatusBadRequest
	case dominio.CodigoImagenMuyGrande:
		return http.StatusRequestEntityTooLarge
	default:
		return http.StatusConflict
	}
}

func (m *manejador) fallo(w http.ResponseWriter, r *http.Request, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		if e.Escalon != nil || e.Campo != "" { // qué campo, o qué celda de la escalera, está mal
			cuerpo := map[string]any{"codigo": e.Codigo, "mensaje": e.Mensaje, "campo": e.Campo}
			if e.Escalon != nil {
				cuerpo["escalon"] = *e.Escalon
			}
			servidor.ResponderJSON(w, estadoDe(e.Codigo), map[string]any{"error": cuerpo})
			return
		}
		servidor.ResponderError(w, estadoDe(e.Codigo), e.Codigo, e.Mensaje)
		return
	}
	m.logger.Error("ofertas: error interno", "metodo", r.Method, "ruta", r.URL.Path, "error", err)
	servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", "Algo falló. Probá de nuevo.")
}

type itemEntrada struct {
	ProductoID        int64  `json:"producto_id"`
	CantidadMilesimas int64  `json:"cantidad_milesimas"`
	Rol               string `json:"rol"`
}

type escalonJSON struct {
	CantidadDesde  int64 `json:"cantidad_desde"`
	PrecioCentavos int64 `json:"precio_centavos"`
}

type ofertaEntrada struct {
	Titulo            string `json:"titulo"`
	Tipo              string `json:"tipo"`
	PrecioCentavos    int64  `json:"precio_centavos"`
	CantidadMinima    int64  `json:"cantidad_minima"`
	DescuentoCentavos int64  `json:"descuento_centavos"`
	DescuentoPB       int64  `json:"descuento_pb"`
	MargenMinimoPB    *int64 `json:"margen_minimo_pb"`
	VigenciaDesde     string `json:"vigencia_desde"`
	VigenciaHasta     string `json:"vigencia_hasta"`
	// DiasSemana son los días en que rige, 1 = lunes … 7 = domingo; vacío = todos.
	DiasSemana []int `json:"dias_semana"`
	// OfertaID: solo al simular una oferta ya guardada, para que no avise que se pisa consigo misma.
	OfertaID       int64            `json:"oferta_id"`
	Escalones      []escalonJSON    `json:"escalones"` // solo en una ESCALERA
	Items          []itemEntrada    `json:"items"`
	GrupoPrecioID  int64            `json:"grupo_precio_id"` // la oferta es para todo el grupo; items no se mira
	Estado         string           `json:"estado"`
	ForzarBajoPiso bool             `json:"forzar_bajo_piso"`
	PIN            registro.Secreto `json:"pin"`
	CategoriaID    int64            `json:"categoria_id"`          // solo en una CATEGORIA
	MontoMinimo    int64            `json:"monto_minimo_centavos"` // solo en una MONTO
	// ClaveSolicitud solo en el alta: repetir el envío devuelve la oferta que ya se creó.
	ClaveSolicitud *string `json:"clave_solicitud"`
}

func fecha(texto string) (time.Time, bool) {
	if t, err := db.LeerFecha(texto); err == nil {
		return t, true
	}
	t, err := time.Parse(time.RFC3339, texto)
	return t.UTC(), err == nil
}

// pedido convierte el cuerpo; responde 400 y devuelve false si no se puede leer.
func (m *manejador) pedido(w http.ResponseWriter, r *http.Request) (servicio.PedidoOferta, bool) {
	var e ofertaEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return servicio.PedidoOferta{}, false
	}
	desde, ok1 := fecha(e.VigenciaDesde)
	hasta, ok2 := fecha(e.VigenciaHasta)
	if !ok1 || !ok2 {
		m.fallo(w, r, dominio.DatosInvalidos("La vigencia tiene que tener fecha de inicio y de fin."))
		return servicio.PedidoOferta{}, false
	}
	dias, err := dominio.MascaraDias(e.DiasSemana)
	if err != nil {
		m.fallo(w, r, err)
		return servicio.PedidoOferta{}, false
	}
	p := servicio.PedidoOferta{DiasSemana: dias,
		Titulo: e.Titulo, Tipo: dominio.TipoOferta(e.Tipo), PrecioCentavos: dinero.Centavos(e.PrecioCentavos),
		CantidadMinima: e.CantidadMinima, DescuentoCentavos: dinero.Centavos(e.DescuentoCentavos),
		DescuentoPB: dinero.PuntosBasicos(e.DescuentoPB), VigenciaDesde: desde, VigenciaHasta: hasta,
		Estado: servicio.Estado(e.Estado), ForzarBajoPiso: e.ForzarBajoPiso, PIN: e.PIN, OfertaID: e.OfertaID, GrupoPrecioID: e.GrupoPrecioID,
		CategoriaID: e.CategoriaID, MontoMinimoCentavos: dinero.Centavos(e.MontoMinimo),
		ClaveSolicitud: e.ClaveSolicitud,
	}
	if e.MargenMinimoPB != nil {
		v := dinero.PuntosBasicos(*e.MargenMinimoPB)
		p.MargenMinimoPB = &v
	}
	for _, x := range e.Escalones {
		p.Escalones = append(p.Escalones, dominio.Escalon{CantidadDesde: x.CantidadDesde, PrecioCentavos: dinero.Centavos(x.PrecioCentavos)})
	}
	for _, it := range e.Items {
		p.Items = append(p.Items, servicio.ItemPedido{ProductoID: it.ProductoID,
			CantidadMilesimas: dinero.Milesimas(it.CantidadMilesimas), Rol: dominio.Rol(it.Rol)})
	}
	return p, true
}

func (m *manejador) id(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.fallo(w, r, dominio.DatosInvalidos("El identificador de la oferta no es válido."))
		return 0, false
	}
	return id, true
}

// salida suma a la oferta si tiene un cartel colgado y las que se le pisan; una terminada ya no se pisa con nada.
func (m *manejador) salida(ctx context.Context, o servicio.Oferta) (ofertaSalida, error) {
	x := aSalida(o)
	var err error
	if x.CartelColgado, err = m.svc.TieneCartelColgado(ctx, o.ID); err != nil {
		return x, err
	}
	if o.Estado == servicio.EstadoFinalizada {
		return x, nil
	}
	cs, err := m.svc.SePisaCon(ctx, o.Oferta, o.ID)
	x.SePisaCon = aPisadas(cs)
	return x, err
}

func (m *manejador) responderOferta(w http.ResponseWriter, r *http.Request, estado int, o servicio.Oferta) {
	x, err := m.salida(r.Context(), o)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, estado, map[string]any{"oferta": x})
}

func (m *manejador) listar(w http.ResponseWriter, r *http.Request) {
	estado := servicio.Estado(r.URL.Query().Get("estado"))
	switch estado {
	case "", servicio.EstadoBorrador, servicio.EstadoActiva, servicio.EstadoFinalizada:
	default:
		m.fallo(w, r, dominio.DatosInvalidos("Elegí un estado válido."))
		return
	}
	lista, err := m.svc.Ofertas(r.Context(), estado)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	resumen, err := m.svc.ResumenDeLista(r.Context())
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	salida := make([]ofertaSalida, 0, len(lista))
	for _, o := range lista {
		x, err := m.salida(r.Context(), o)
		if err != nil {
			m.fallo(w, r, err)
			return
		}
		if resumen != nil {
			v := int64(resumen.Vendido[o.ID])
			x.VendidoMilesimas = &v
		}
		x.Participantes = nil // la lista lleva solo las cuentas
		salida = append(salida, x)
	}
	cuerpo := map[string]any{"ofertas": salida}
	if resumen != nil {
		tipo := "real"
		if resumen.GananciaEstimada {
			tipo = "estimada"
		}
		cuerpo["ganancia_mes_centavos"], cuerpo["ganancia_mes_tipo"] = int64(resumen.GananciaMes), tipo
	}
	servidor.ResponderJSON(w, http.StatusOK, cuerpo)
}

func (m *manejador) ver(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	o, err := m.svc.Oferta(r.Context(), id)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	ritmo, err := m.svc.RitmoDeOferta(r.Context(), o)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	x, err := m.salida(r.Context(), o)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	x.Ritmo = aRitmo(ritmo)
	ejemplo, err := m.svc.EjemploDeOferta(r.Context(), o)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	x.Ejemplo = aEjemplo(ejemplo)
	compra, err := m.svc.CostoCompraFecha(r.Context(), o.Oferta, o.Evaluacion)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	x.Evaluacion = conCompra(x.Evaluacion, compra)
	servidor.ResponderJSON(w, http.StatusOK, x)
}

func (m *manejador) crear(w http.ResponseWriter, r *http.Request) {
	p, ok := m.pedido(w, r)
	if !ok {
		return
	}
	o, err := m.svc.Crear(r.Context(), p)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	m.responderOferta(w, r, http.StatusCreated, o)
}

func (m *manejador) modificar(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	p, ok := m.pedido(w, r)
	if !ok {
		return
	}
	p.Estado = ""
	o, err := m.svc.Modificar(r.Context(), id, p)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	m.responderOferta(w, r, http.StatusOK, o)
}

func (m *manejador) activar(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	var e struct {
		ForzarBajoPiso bool             `json:"forzar_bajo_piso"`
		PIN            registro.Secreto `json:"pin"`
	}
	if r.ContentLength != 0 {
		if err := servidor.LeerJSON(w, r, &e); err != nil {
			m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
			return
		}
	}
	o, err := m.svc.Activar(r.Context(), id, servicio.Forzado{Forzar: e.ForzarBajoPiso, PIN: e.PIN})
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	m.responderOferta(w, r, http.StatusOK, o)
}

func (m *manejador) finalizar(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	o, err := m.svc.Finalizar(r.Context(), id)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	m.responderOferta(w, r, http.StatusOK, o)
}

func (m *manejador) simular(w http.ResponseWriter, r *http.Request) {
	p, ok := m.pedido(w, r)
	if !ok {
		return
	}
	ev, ritmo, pisa, compra, err := m.svc.SimularConRitmo(r.Context(), p)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	bajo, err := m.svc.QuedaBajoCosto(r.Context(), p)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	participantes, err := m.svc.ParticipantesDePedido(r.Context(), p)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	ejemplo, err := m.svc.EjemploDePedido(r.Context(), p)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	evaluacion := conCompra(aEvaluacion(ev), compra)
	evaluacion.BajoCosto = &bajo
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"evaluacion": evaluacion, "ritmo": aRitmo(ritmo), "se_pisa_con": aPisadas(pisa),
		"participantes": aParticipantes(participantes), "ejemplo": aEjemplo(ejemplo)})
}

func (m *manejador) alertas(w http.ResponseWriter, r *http.Request) {
	al, err := m.svc.Alertas(r.Context())
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	salida := make([]map[string]any, 0, len(al))
	for _, a := range al {
		salida = append(salida, map[string]any{"oferta_id": a.OfertaID, "titulo": a.Titulo, "evaluacion": aEvaluacion(a.Evaluacion), "apagada": a.Apagada})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"alertas": salida})
}

func conCompra(e evaluacionSalida, fecha *string) evaluacionSalida {
	e.CostoCompraFecha = fecha
	return e
}
