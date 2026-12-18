// Avisos de pagos a proveedores (RF-43): cuántos y cuáles, desde GET /api/pagos-pendientes/avisos (solo Dueño).
// Alimenta el contador de «Compras» en la barra de gestión y las líneas de aviso de Compras y Control. Descarta
// respuestas viejas; si falla, queda lo último que se vio (o nada) y no avisa: el aviso es una ayuda.
import { crearClienteAgenda, type AvisoPago, type ClienteAgenda } from '../lib/agendaApi'
import { api } from './sesion.svelte'

export function crearPagosAvisos(cliente: Pick<ClienteAgenda, 'avisos'>) {
  const estado = $state<{ avisos: AvisoPago[] }>({ avisos: [] })
  let lectura = 0
  let pedido = false

  async function cargar(): Promise<void> {
    pedido = true
    const mia = ++lectura
    try {
      const a = await cliente.avisos()
      if (mia === lectura) estado.avisos = a
    } catch {
      // sin aviso
    }
  }

  /** Pide los avisos solo si nadie los pidió todavía (la caja sin turno y la Gestión comparten el store). */
  async function cargarUnaVez(): Promise<void> {
    if (pedido) return
    await cargar()
  }

  return {
    get cantidad(): number {
      return estado.avisos.length
    },
    get avisos(): readonly AvisoPago[] {
      return estado.avisos
    },
    cargar,
    cargarUnaVez,
  }
}

export const clienteAgenda: ClienteAgenda = crearClienteAgenda(api)
export const pagosAvisos = crearPagosAvisos(clienteAgenda)
