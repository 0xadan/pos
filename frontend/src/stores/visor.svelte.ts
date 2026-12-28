// Estado del visor del cliente (RF-52, HU-13, CP-16): el ticket que manda la caja por WebSocket
// (`ticket_visor`, `cobro_visor`, `venta_visor`), el «¡Gracias!» de 5 s (con el vuelto, si pagó en efectivo), el aviso de «Sin conexión» a los 5 s sin
// WebSocket y el flag apagado. Solo lectura: no muta nada en el backend. T-PC5-05.
import { qrDeJSON, qrEnEspera, ticketDeJSON, ventaDeJSON, TICKET_VACIO, type VisorTicket } from '../lib/visor'
import { leerTicketVisor, type RespuestaVisor } from '../lib/visorApi'
import type { FacturaVisor } from '../lib/visorFactura'
import type { EstadoConexion, MensajeWS } from '../lib/ws'
import { api as apiSesion } from './sesion.svelte'

/** Cuánto dura «¡Gracias!» y cuánto se espera antes de mostrar «Sin conexión». */
export const GRACIAS_MS = 5000
export const SIN_CONEXION_MS = 5000

export interface EstadoVisor {
  ticket: VisorTicket
  /** Monto aprobado mientras se muestra «¡Gracias!»; null fuera de esos segundos. */
  pagadoCentavos: number | null
  /** Vuelto de esa venta; 0 si no hay. */
  vueltoCentavos: number
  sinConexion: boolean
  apagado: boolean
  /** Factura cuyo QR pidió mostrar la caja (RF-55); se va con la venta siguiente. */
  factura: FacturaVisor | null
}

export function crearVisor(leer: () => Promise<RespuestaVisor>) {
  const estado = $state<EstadoVisor>({ ticket: TICKET_VACIO, pagadoCentavos: null, vueltoCentavos: 0, sinConexion: false, apagado: false, factura: null })
  let activo = false
  let versionWS = 0
  let lectura = 0
  let temporizadorGracias: ReturnType<typeof setTimeout> | null = null
  let temporizadorCorte: ReturnType<typeof setTimeout> | null = null

  function quitarGracias(): void {
    if (temporizadorGracias !== null) clearTimeout(temporizadorGracias)
    temporizadorGracias = null
    estado.pagadoCentavos = null
    estado.vueltoCentavos = 0
  }

  function mostrarGracias(pagado: number, vuelto = 0): void {
    quitarGracias()
    estado.pagadoCentavos = pagado
    estado.vueltoCentavos = vuelto
    temporizadorGracias = setTimeout(quitarGracias, GRACIAS_MS)
  }

  async function cargar(): Promise<void> {
    const mia = ++lectura
    const antes = versionWS
    let r: RespuestaVisor
    try {
      r = await leer()
    } catch {
      return // sin respuesta: queda lo último; si no hay WebSocket, «Sin conexión» lo tapa
    }
    if (mia !== lectura) return
    if (r.apagado) {
      estado.apagado = true
      estado.ticket = TICKET_VACIO
      return
    }
    estado.apagado = false
    if (antes === versionWS) estado.ticket = r.ticket // un mensaje en vivo posterior manda sobre la lectura
  }

  function aplicarTicket(t: VisorTicket): void {
    versionWS++
    estado.apagado = false
    estado.ticket = t
    // Sobrevive al ticket vacío que llega justo después del pago; se va con una venta nueva.
    if (t.items.length > 0) {
      quitarGracias()
      estado.factura = null
    }
  }

  function alMensajeWS(m: MensajeWS): void {
    if (!activo) return
    const datos = typeof m.datos === 'object' && m.datos !== null ? m.datos : m
    if (m.tipo === 'ticket_visor') {
      aplicarTicket(ticketDeJSON(datos))
    } else if (m.tipo === 'cobro_visor') {
      const q = qrDeJSON(datos)
      if (q === null) return
      versionWS++
      if (q.estado === 'Aprobado') {
        // «¡Gracias!» solo si el QR pagó todo (o el ticket ya quedó vacío): con una parte de un pago
        // mixto la venta sigue abierta y el total queda a la vista.
        const total = estado.ticket.totalCentavos
        if (total === 0 || q.montoCentavos >= total) {
          mostrarGracias(q.montoCentavos)
        }
        estado.ticket = { ...estado.ticket, cobroQR: null }
      } else {
        // Vencido, Cancelado y Rechazado quitan el aviso; Creado, EsperandoPago y Timeout lo ponen.
        estado.ticket = { ...estado.ticket, cobroQR: qrEnEspera(q.estado) ? q : null }
      }
    } else if (m.tipo === 'venta_visor') {
      const v = ventaDeJSON(datos)
      if (v !== null) mostrarGracias(v.pagadoCentavos, v.vueltoCentavos)
    } else if (m.tipo === 'configuracion_cambiada') {
      void cargar()
    }
  }

  /** Conexión en vivo: a los 5 s seguidos sin WebSocket aparece «Sin conexión»; al volver, se pide el estado. */
  function alCambiarConexion(e: EstadoConexion): void {
    if (!activo) return
    if (e === 'conectado') {
      if (temporizadorCorte !== null) clearTimeout(temporizadorCorte)
      temporizadorCorte = null
      estado.sinConexion = false
      void cargar()
      return
    }
    if (temporizadorCorte === null && !estado.sinConexion) {
      temporizadorCorte = setTimeout(() => {
        temporizadorCorte = null
        estado.sinConexion = true
      }, SIN_CONEXION_MS)
    }
  }

  /** La pantalla se montó: desde acá se atienden los mensajes y la conexión (en la caja no cuesta nada). */
  function iniciar(conexion: EstadoConexion): void {
    activo = true
    alCambiarConexion(conexion)
    if (conexion !== 'conectado') void cargar()
  }

  function detener(): void {
    activo = false
    if (temporizadorGracias !== null) clearTimeout(temporizadorGracias)
    if (temporizadorCorte !== null) clearTimeout(temporizadorCorte)
    temporizadorGracias = null
    temporizadorCorte = null
    lectura++
  }

  /** La caja pidió mostrar el QR de una factura. */
  function mostrarFactura(f: FacturaVisor): void {
    quitarGracias()
    estado.factura = f
  }

  return {
    estado,
    mostrarFactura,
    iniciar,
    cargar,
    alMensajeWS,
    alCambiarConexion,
    detener,
  }
}

export const visor = crearVisor(() => leerTicketVisor(apiSesion))
