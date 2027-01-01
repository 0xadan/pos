// Package http expone la API JSON del ticket y panel de caja (T-PC1-10, T-PC1-12):
// GET /api/caja/panel, GET /api/caja/ticket, GET /api/caja/ticket/codigo/{codigo},
// POST /api/caja/ticket/escanear, POST /api/caja/ticket/pesables,
// POST /api/caja/ticket/productos, POST /api/caja/ticket/items/{id}/supr,
// POST /api/caja/ticket/items/{id}/quitar, POST /api/caja/ticket/items/{id}/sumar, POST /api/caja/ticket/producto-rapido (T-PC1-10, T-PC1-12), GET /api/caja/busqueda,
// GET /api/caja/consultor/{codigo} (T-PC1-13), GET /api/caja/espera,
// POST /api/caja/ticket/espera y POST /api/caja/espera/{id}/retomar (T-PC1-14),
// POST /api/ventas/{id}/descartar (T-NUE-01), PUT /api/ventas/{id}/nota (T-NUE-02), PUT /api/ventas/{id}/sena (T-NUE-128),
// POST /api/ventas/{id}/items/{item_id}/restaurar (T-NUE-03),
// POST /api/caja/ticket/reimprimir-ultimo (T-PC1-17), POST /api/ventas/{id}/reimprimir
// y GET /api/informes/ventas[.csv] y /hora-pico (T-PC1-22). T-PC5-01: GET /api/caja/ofertas/aviso y POST .../aviso/{mostrado,aceptado} (RF-84). T-DIS-04: POST /api/informes/ventas/imprimir,
// POST /api/caja/ticket/ajustes/previa y GET /api/caja/consultor?q=. T-PC4-05: GET /api/informes/control[.csv] (RF-76).
// Importes enteros *_centavos / *_milesimas; fechas UTC 2006-01-02T15:04:05.000Z.
package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"pos/backend/internal/shared/usuarios"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type manejador struct {
	svc    *servicio.Servicio
	logger *slog.Logger
	refact Refacturador
}

// Refacturador dice cuánto de una venta se puede volver a facturar; lo decide fiscal (B-060).
type Refacturador interface {
	RefacturableDeVenta(ctx context.Context, ventaID int64) (dinero.Centavos, error)
}

// Opcion completa el manejador con lo que no sale de pos.
type Opcion func(*manejador)

// ConRefacturable agrega «refacturable_centavos» al detalle de una venta; sin él vale 0.
func ConRefacturable(r Refacturador) Opcion { return func(m *manejador) { m.refact = r } }

// Rutas registra los endpoints del ticket y panel de caja en el mux del servidor.
func Rutas(svc *servicio.Servicio, logger *slog.Logger, opciones ...Opcion) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	for _, o := range opciones {
		o(m)
	}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/caja/ventas-en-celulares", m.ventasEnCelulares)
		mux.HandleFunc("GET /api/caja/panel", m.panel)
		mux.HandleFunc("GET /api/caja/recargos-cuotas", m.recargosCuotas)
		mux.HandleFunc("GET /api/visor/ticket", m.visorTicket)
		mux.HandleFunc("GET /api/caja/ticket", m.verTicket)
		mux.HandleFunc("GET /api/caja/ticket/codigo/{codigo}", m.consultarCodigo)
		mux.HandleFunc("POST /api/caja/ticket/escanear", m.escanear)
		mux.HandleFunc("POST /api/caja/ticket/pesables", m.agregarPesable)
		mux.HandleFunc("POST /api/caja/ticket/productos", m.agregarProducto)
		mux.HandleFunc("POST /api/caja/ticket/items/{id}/supr", m.suprimirItem)
		mux.HandleFunc("POST /api/caja/ticket/items/{id}/quitar", m.quitarItem)
		mux.HandleFunc("POST /api/caja/ticket/items/{id}/sumar", m.sumarItem)
		mux.HandleFunc("POST /api/caja/ticket/producto-rapido", m.productoRapido)
		mux.HandleFunc("GET /api/caja/busqueda", m.buscar)
		mux.HandleFunc("GET /api/caja/consultor/{codigo}", m.consultor)
		mux.HandleFunc("GET /api/caja/consultor/{codigo}/extra", m.consultorExtra)
		mux.HandleFunc("GET /api/caja/consultor", m.consultorPorNombre)
		mux.HandleFunc("GET /api/caja/espera", m.listarEspera)
		mux.HandleFunc("POST /api/caja/ticket/espera", m.pausarTicket)
		mux.HandleFunc("POST /api/caja/espera/{id}/retomar", m.retomarEspera)
		mux.HandleFunc("POST /api/caja/ticket/cliente", m.asignarCliente)
		mux.HandleFunc("PUT /api/caja/ticket/factura", m.alternarFactura)
		mux.HandleFunc("GET /api/caja/ticket/aptitud-cobro", m.aptitudCobro)
		mux.HandleFunc("POST /api/caja/ticket/cobrar", m.cobrar)
		mux.HandleFunc("POST /api/caja/ticket/cancelar", m.cancelar)
		mux.HandleFunc("POST /api/caja/tickets-celular/{venta_id}/cancelar", m.cancelarCelular) // solo la PC
		mux.HandleFunc("POST /api/caja/ticket/cobro-partes/devolver", m.devolverPartes)
		mux.HandleFunc("GET /api/caja/devoluciones-tramo", m.devolucionesPartes)
		mux.HandleFunc("POST /api/caja/devoluciones-tramo/{id}/reintentar", m.operarDevolucionParte(svc.ReintentarDevolucionParte))
		mux.HandleFunc("POST /api/caja/devoluciones-tramo/{id}/hecha", m.operarDevolucionParte(svc.MarcarParteDevueltaAMano))
		mux.HandleFunc("POST /api/caja/devoluciones-tramo/{id}/no-salio", m.devolucionNoSalio)
		mux.HandleFunc("GET /api/caja/ticket/cobro-qr", m.verCobroQR)
		mux.HandleFunc("POST /api/caja/ticket/cobro-qr", m.iniciarCobroQR)
		mux.HandleFunc("POST /api/caja/ticket/cobro-qr/entendido", m.entenderPagoQR)
		mux.HandleFunc("POST /api/caja/ticket/cobro-transferencia", m.iniciarCobroTransferencia)
		mux.HandleFunc("POST /api/caja/ticket/cobro-transferencia/confirmar", m.confirmarTransferencia)
		mux.HandleFunc("POST /api/caja/ticket/cobro-point", m.iniciarCobroPoint)
		mux.HandleFunc("POST /api/caja/ticket/cobro-qr/verificar", m.operarCobroQR(svc.VerificarCobroQR))
		mux.HandleFunc("POST /api/caja/ticket/cobro-qr/cancelar", m.operarCobroQR(svc.CancelarCobroQR))
		mux.HandleFunc("POST /api/caja/ticket/cobro-qr/manual", m.operarCobroQR(svc.PasarCobroQRAManual))
		mux.HandleFunc("POST /api/caja/ticket/reimprimir-ultimo", m.reimprimirUltimo)
		mux.HandleFunc("POST /api/caja/ticket/ajustes", m.agregarAjuste)
		mux.HandleFunc("POST /api/caja/ticket/ajustes/previa", m.previaAjuste)
		mux.HandleFunc("POST /api/caja/ticket/senas-envases", m.agregarSenaOEnvase)
		mux.HandleFunc("POST /api/caja/cajon/abrir", m.abrirCajon)
		mux.HandleFunc("GET /api/ventas", m.listarVentas)
		mux.HandleFunc("GET /api/ventas/{id}", m.detalleVenta)
		mux.HandleFunc("POST /api/ventas/{id}/descartar", m.descartarEspera)
		mux.HandleFunc("POST /api/ventas/{id}/recuperar", m.recuperarDescartado)
		mux.HandleFunc("PUT /api/ventas/{id}/nota", m.fijarNota)
		mux.HandleFunc("PUT /api/ventas/{id}/sena", m.fijarSena)
		mux.HandleFunc("POST /api/ventas/{id}/items/{item_id}/restaurar", m.restaurarItem)
		mux.HandleFunc("POST /api/ventas/{id}/devoluciones", m.registrarDevolucion)
		mux.HandleFunc("POST /api/ventas/{id}/devoluciones/previa", m.previaDevolucion)
		mux.HandleFunc("POST /api/ventas/{id}/reimprimir", m.reimprimirVenta)
		mux.HandleFunc("POST /api/ventas/{id}/comprobantes/{cid}/imprimir", m.reimprimirComprobante)
		mux.HandleFunc("GET /api/informes/ventas", m.informeVentas)
		mux.HandleFunc("GET /api/informes/ventas.csv", m.informeVentasCSV)
		mux.HandleFunc("GET /api/informes/ventas/hora-pico", m.horaPicoVentas)
		mux.HandleFunc("POST /api/informes/ventas/imprimir", m.imprimirInformeVentas)
		mux.HandleFunc("GET /api/informes/rentabilidad", m.rentabilidad)
		mux.HandleFunc("GET /api/informes/mapa-productos", m.mapaProductos)
		mux.HandleFunc("GET /api/informes/control", m.informeControl)
		mux.HandleFunc("GET /api/informes/control.csv", m.informeControlCSV)
		mux.HandleFunc("GET /api/informes/rentabilidad.csv", m.rentabilidadCSV)
		mux.HandleFunc("POST /api/informes/rentabilidad/imprimir", m.imprimirPeriodo(m.svc.ImprimirRentabilidad))
		mux.HandleFunc("POST /api/informes/control/imprimir", m.imprimirPeriodo(m.svc.ImprimirControl))
		mux.HandleFunc("POST /api/caja/senas-envases/devolucion", m.devolverSenaEnvase)
		mux.HandleFunc("GET /api/caja/ofertas/aviso", m.avisoOferta)
		mux.HandleFunc("POST /api/caja/ofertas/aviso/mostrado", m.marcarAviso(false))
		mux.HandleFunc("POST /api/caja/ofertas/aviso/aceptado", m.marcarAviso(true))
	}
}

func estadoDe(codigo string) int {
	switch codigo {
	case dominio.CodigoDatosInvalidos, dominio.CodigoPINFormato, dominio.CodigoElegirComprobante,
		dominio.CodigoComprobanteNoCorresponde, dominio.CodigoNotaCreditoObligatoria,
		dominio.CodigoEtiquetaBalanzaInvalida:
		return http.StatusBadRequest
	case dominio.CodigoPINIncorrecto, "sin_permiso":
		return http.StatusForbidden
	case dominio.CodigoNoExiste, dominio.CodigoCodigoInexistente,
		dominio.CodigoGenericoNoCargado, dominio.CodigoPLUNoCargado, dominio.CodigoSinTicket, "venta_no_encontrada":
		return http.StatusNotFound
	default:
		return http.StatusConflict
	}
}

func (m *manejador) responderFallo(w http.ResponseWriter, r *http.Request, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	if c, ok := errors.AsType[*dominio.CuponRepetido](err); ok {
		servidor.ResponderJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
			"codigo": dominio.ErrCuponRepetido.Codigo, "mensaje": c.Mensaje(), "venta_numero_ticket": c.VentaNumeroTicket,
		}})
		return
	}
	if t, ok := errors.AsType[*dominio.TransferenciaRepetida](err); ok {
		e := dominio.ErrTransferenciaRepetida
		parecidas := make([]map[string]any, 0, len(t.Parecidas))
		for _, p := range t.Parecidas {
			parecidas = append(parecidas, map[string]any{"clave": p.Clave, "numero_ticket": p.NumeroTicket, "creado": db.Fecha(p.CreadoEn), "a_mano": p.AMano})
		}
		servidor.ResponderJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
			"codigo": e.Codigo, "mensaje": e.Mensaje, "parecidas": parecidas,
		}})
		return
	}
	if c, ok := errors.AsType[*dominio.CobroDeCelularEnCurso](err); ok {
		e := dominio.ErrCobroDeCelularEnCurso
		servidor.ResponderJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
			"codigo": e.Codigo, "mensaje": e.Mensaje, "medio": c.Medio, "monto_centavos": int64(c.MontoCentavos),
		}})
		return
	}
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		servidor.ResponderError(w, estadoDe(e.Codigo), e.Codigo, e.Mensaje)
		return
	}
	m.logger.Error("pos: error interno", "metodo", r.Method, "ruta", r.URL.Path, "error", err)
	servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", "Algo falló. Probá de nuevo.")
}

type recargosSalida struct {
	Configurado bool                  `json:"configurado"`
	Cuotas      dominio.TablaRecargos `json:"cuotas"`
}

// recargosCuotas es la tabla que fijó el Dueño, para que la caja muestre los botones de cuotas (RF-53).
func (m *manejador) recargosCuotas(w http.ResponseWriter, _ *http.Request) {
	t := m.svc.RecargosCuotas()
	servidor.ResponderJSON(w, http.StatusOK, recargosSalida{Configurado: len(t) > 0, Cuotas: t})
}
