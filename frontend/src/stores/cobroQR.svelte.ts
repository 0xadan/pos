// Estado vivo del cobro QR. Vive fuera de la caja para no perder los avisos
// (D1, D6) si llegan con otra pantalla abierta. T-PC2-03.
import {
  alEntendido,
  alLeer,
  alMensajeQR,
  alRespuesta,
  avisosNuevos,
  estadoInicialQR,
  type CobroQR,
  type EstadoQR,
  type LecturaQR,
  type PagoSinVenta,
} from '../lib/cobroQR'
import type { MensajeWS } from '../lib/ws'

let estado = $state<EstadoQR>(estadoInicialQR())
// Cambia con cada novedad: una lectura pedida antes ya no vale.
let version = 0
// Avisos que ya sonaron, aunque se cambie de pantalla.
const sonados = new Set<string>()

function poner(e: EstadoQR): void {
  version++
  estado = e
}

export const cobroQR = {
  get estado() {
    return estado
  },
  version: () => version,
  alMensajeWS(m: MensajeWS): void {
    if (m.tipo.startsWith('cobro_qr') || m.tipo === 'cobro_point_cuotas') poner(alMensajeQR(estado, m).estado)
  },
  /** true: la lectura se aplicó (no llegó nada más nuevo en el medio). */
  leido(r: LecturaQR, pedidaEn: number): boolean {
    if (pedidaEn !== version) return false
    poner(alLeer(estado, r))
    return true
  },
  respuesta(c: CobroQR): void {
    poner(alRespuesta(estado, c))
  },
  cerrar(): void {
    poner({ ...estado, cobro: null })
  },
  entendido(pendientes: PagoSinVenta[], intentoId: number): void {
    poner(alEntendido(estado, pendientes, intentoId))
  },
  hayAvisosNuevos: () => avisosNuevos(estado, sonados),
}
