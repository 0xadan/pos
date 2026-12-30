// Cobros de deudas con QR que la caja tiene que mostrar (T-NUE-124, propuesta 0131, ADR 0128): el que quedó esperando al
// reiniciar, los pagos que llegaron tarde y los que no se pudieron confirmar. El aviso del WebSocket viene sin datos: se relee
// la lista. Los avisos son fijos: salen recién cuando alguien los resuelve en el backend.
import { cobroCCAbierto, crearClienteCobroIntegradoCC, type ClienteCobroIntegradoCC, type CobroIntegradoCC } from '../lib/cobroIntegradoCC'
import type { MensajeWS } from '../lib/ws'
import { api } from './sesion.svelte'

export function crearCobrosCuenta(cliente: Pick<ClienteCobroIntegradoCC, 'listar'>) {
  let lista = $state.raw<CobroIntegradoCC[]>([])
  let lectura = 0
  let aplicada = 0
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- solo recuerda cuáles ya sonaron, no se pinta
  const sonados = new Set<number>()
  const avisos = $derived(lista.filter((c) => c.tardio === 'PENDIENTE' || c.estado === 'Cancelado'))

  async function cargar(): Promise<void> {
    const mia = ++lectura
    try {
      const l = await cliente.listar()
      // Una respuesta vieja no pisa a una más nueva. Con otra en camino esta sirve igual: la caja la espera para reabrir el cobro.
      if (mia < aplicada) return
      aplicada = mia
      lista = l
    } catch {
      // se relee con el próximo aviso o al volver la conexión
    }
  }

  return {
    get avisos() { return avisos },
    get esperando(): CobroIntegradoCC | null {
      return lista.find((c) => cobroCCAbierto(c) && !c.pasadoManual) ?? null
    },
    cargar,
    /** Hay un aviso que todavía no sonó (y lo da por sonado). */
    hayNuevos(): boolean {
      const antes = sonados.size
      for (const c of avisos) sonados.add(c.id)
      return sonados.size > antes
    },
    alMensajeWS(m: MensajeWS): void {
      if (m.tipo === 'cobro_cc_cambio') void cargar()
    },
  }
}

export const cobrosCuenta = crearCobrosCuenta(crearClienteCobroIntegradoCC(api))
