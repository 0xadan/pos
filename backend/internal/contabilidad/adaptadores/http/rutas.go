// Package http expone el turno de caja por la API JSON (plan T-PC1-09,
// "API"): importes enteros en *_centavos, fechas UTC 2006-01-02T15:04:05.000Z
// y errores {"error":{"codigo","mensaje"}}. Las rutas se montan bajo
// servidor.ProtegerOrigen y sesion.Exigir (ADR 0003, ADR 0010).
package http

import (
	"errors"
	"log/slog"
	"net/http"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/usuarios"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/servidor"
)

// manejador junta el servicio y el registro de errores internos.
type manejador struct {
	svc    *servicio.Servicio
	logger *slog.Logger
}

// Rutas devuelve el registrador de las rutas del turno de caja (nil logger =
// slog.Default()).
func Rutas(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/caja/turno", m.verTurno)
		mux.HandleFunc("POST /api/caja/turno/apertura", m.abrirTurno)
		mux.HandleFunc("GET /api/caja/turno/mas-usados", m.masUsados)
		mux.HandleFunc("POST /api/caja/turno/efectivo-en-cajon", m.efectivoEnCajon)
		mux.HandleFunc("GET /api/caja/turno/aviso-retiro", m.avisoRetiro)
		mux.HandleFunc("POST /api/caja/movimientos", m.registrarMovimiento)
		mux.HandleFunc("POST /api/caja/turno/cierre-x", m.cierreX)
		mux.HandleFunc("POST /api/caja/turno/cierre-z/previa", m.previaZ)
		mux.HandleFunc("POST /api/caja/turno/cierre-z", m.cierreZ)
		mux.HandleFunc("GET /api/caja/tickets-celular", m.ticketsCelular) // solo la PC
		mux.HandleFunc("GET /api/caja/cierres", m.listarCierres)
		mux.HandleFunc("GET /api/caja/ultimo-cierre", m.ultimoCierre)
		mux.HandleFunc("POST /api/caja/cierres/{id}/reimprimir", m.reimprimirCierre)
		mux.HandleFunc("GET /api/caja/cierres/{id}/resumen-diario", m.resumenDiario)
		mux.HandleFunc("GET /api/lotes-tarjeta", m.lotesTarjeta)
		mux.HandleFunc("POST /api/lotes-tarjeta/controlar", m.controlarLote)
		mux.HandleFunc("GET /api/salud/avisos", m.avisosSalud)
		mux.HandleFunc("GET /api/notas-turno", m.listarNotas)
		mux.HandleFunc("POST /api/notas-turno", m.crearNota)
		mux.HandleFunc("POST /api/notas-turno/{id}/hecha", m.marcarNotaHecha)
		mux.HandleFunc("POST /api/mermas", m.registrarMerma)
		mux.HandleFunc("GET /api/mermas", m.listarMermas)
		mux.HandleFunc("GET /api/mermas.csv", m.mermasCSV)
		mux.HandleFunc("GET /api/mermas/vista-previa", m.vistaPreviaMerma)
		mux.HandleFunc("POST /api/mermas/imprimir", m.imprimirMermas)
		mux.HandleFunc("GET /api/configuracion/fiado/limite", m.verLimiteDefecto)
		mux.HandleFunc("PUT /api/configuracion/fiado/limite", m.fijarLimiteDefecto)
		mux.HandleFunc("GET /api/clientes", m.listarClientes)
		mux.HandleFunc("POST /api/clientes", m.crearCliente)
		mux.HandleFunc("GET /api/clientes/deudores", m.listarDeudores)
		mux.HandleFunc("POST /api/clientes/deudores/imprimir", m.imprimirDeudores)
		mux.HandleFunc("GET /api/clientes/transferencias", m.listarEsperas)
		mux.HandleFunc("GET /api/clientes/{id}", m.obtenerCliente)
		mux.HandleFunc("PUT /api/clientes/{id}", m.actualizarCliente)
		mux.HandleFunc("POST /api/clientes/{id}/baja", m.darDeBajaCliente)
		mux.HandleFunc("POST /api/clientes/{id}/reactivar", m.reactivarCliente)
		mux.HandleFunc("POST /api/clientes/{id}/deuda-inicial", m.corregirDeudaInicial)
		mux.HandleFunc("GET /api/clientes/{id}/movimientos", m.movimientosCliente)
		mux.HandleFunc("POST /api/clientes/{id}/pagos", m.cobrarCC)
		mux.HandleFunc("POST /api/clientes/{id}/transferencia", m.iniciarEspera)
		mux.HandleFunc("GET /api/clientes/{id}/transferencia", m.verEspera)
		mux.HandleFunc("POST /api/clientes/{id}/transferencia/{eid}/confirmar", m.confirmarEspera)
		mux.HandleFunc("POST /api/clientes/{id}/transferencia/{eid}/cancelar", m.cancelarEspera)
		mux.HandleFunc("POST /api/clientes/{id}/transferencia/{eid}/revisar", m.revisarEspera)
		mux.HandleFunc("GET /api/clientes/cobros-integrados", m.listarCobrosIntegrados)
		mux.HandleFunc("POST /api/clientes/{id}/cobro-integrado", m.iniciarCobroIntegrado)
		mux.HandleFunc("GET /api/clientes/{id}/cobro-integrado", m.verCobroIntegrado)
		mux.HandleFunc("POST /api/clientes/{id}/cobro-integrado/{iid}/verificar", m.accionCobroIntegrado(m.svc.VerificarCobroIntegrado))
		mux.HandleFunc("POST /api/clientes/{id}/cobro-integrado/{iid}/cancelar", m.accionCobroIntegrado(m.svc.CancelarCobroIntegrado))
		mux.HandleFunc("POST /api/clientes/{id}/cobro-integrado/{iid}/manual", m.accionCobroIntegrado(m.svc.PasarCobroIntegradoAManual))
		mux.HandleFunc("POST /api/clientes/{id}/cobro-integrado/{iid}/anotar", m.resolverPagoTardio(dominio.TardioAnotado))
		mux.HandleFunc("POST /api/clientes/{id}/cobro-integrado/{iid}/unir", m.unirPagoTardio)
		mux.HandleFunc("POST /api/clientes/{id}/cobro-integrado/{iid}/devuelto", m.resolverPagoTardio(dominio.TardioDevuelto))
		mux.HandleFunc("POST /api/clientes/{id}/cobro-integrado/{iid}/visto", m.entenderCobroIntegrado)
		mux.HandleFunc("GET /api/clientes/{id}/pagos/{pago_id}", m.detallePagoCC)
		mux.HandleFunc("POST /api/clientes/{id}/pagos/{pago_id}/imprimir", m.imprimirPagoCC)
		mux.HandleFunc("POST /api/clientes/{id}/pagos/{pago_id}/anular", m.anularCobroCC)
		mux.HandleFunc("GET /api/clientes/{id}/aptitud-cobro-cc", m.aptitudCobroCC)
		mux.HandleFunc("GET /api/clientes/{id}/cobro-previa", m.previaCobroCC)
	}
}

// salidaTickets es la forma de los tickets que traban el cierre, en el 409 y en GET tickets-celular.
func salidaTickets(tickets []dominio.TicketAbierto) []map[string]any {
	out := make([]map[string]any, 0, len(tickets))
	for _, a := range tickets {
		m := map[string]any{"numero_ticket": a.NumeroTicket, "productos": a.Productos,
			"venta_id": a.VentaID, "dispositivo_nombre": a.DispositivoNombre, "es_celular": a.EsCelular,
			"dado_de_baja": a.DadoDeBaja, "estado": a.Estado, "total_centavos": int64(a.TotalCentavos),
			"usuario_nombre": a.UsuarioNombre, "desde": db.Fecha(a.Desde)}
		if a.Medio != "" {
			m["medio"], m["monto_centavos"] = a.Medio, int64(a.MontoCentavos)
		}
		out = append(out, m)
	}
	return out
}

// responderFallo responde un error de dominio con su código (400 datos inválidos,
// 404 no existe, 409 conflicto) o, si es otro error, 500 con un mensaje genérico
// y el detalle solo en el registro.
func (m *manejador) responderFallo(w http.ResponseWriter, r *http.Request, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	if t, ok := errors.AsType[*dominio.TicketEnCurso](err); ok {
		servidor.ResponderJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
			"codigo": dominio.ErrTicketEnCurso.Codigo, "mensaje": dominio.ErrTicketEnCurso.Mensaje, "tickets": salidaTickets(t.Tickets),
		}})
		return
	}
	if c, ok := errors.AsType[*dominio.EsperadoCambio](err); ok {
		servidor.ResponderJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
			"codigo": dominio.ErrEsperadoCambio.Codigo, "mensaje": dominio.ErrEsperadoCambio.Mensaje,
			"cambio_centavos": int64(c.CambioCentavos),
		}})
		return
	}
	if t, ok := errors.AsType[*dominio.TransferenciaRepetida](err); ok {
		parecidas := make([]map[string]any, 0, len(t.Parecidas))
		for _, p := range t.Parecidas {
			parecidas = append(parecidas, map[string]any{"clave": p.Clave, "numero_ticket": p.NumeroTicket, "creado": db.Fecha(p.CreadoEn), "a_mano": p.AMano})
		}
		servidor.ResponderJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
			"codigo": dominio.ErrTransferenciaRepetida.Codigo, "mensaje": dominio.ErrTransferenciaRepetida.Mensaje, "parecidas": parecidas,
		}})
		return
	}
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		estado := http.StatusConflict
		switch e.Codigo {
		case dominio.CodigoDatosInvalidos, dominio.ErrFaltaReceptor.Codigo, "pin_formato":
			estado = http.StatusBadRequest
		case dominio.CodigoNoExiste:
			estado = http.StatusNotFound
		case "pin_incorrecto":
			estado = http.StatusForbidden
		}
		servidor.ResponderError(w, estado, e.Codigo, e.Mensaje)
		return
	}
	m.logger.Error("contabilidad: error interno", "metodo", r.Method, "ruta", r.URL.Path, "error", err)
	servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", "Algo falló. Probá de nuevo.")
}
