// Cobros de cuenta que esperan una transferencia (RF-08, RF-21, ADR 0102): la caja avisa cuando llegó aunque la ventana
// esté cerrada. El aviso del WebSocket viene sin datos: se relee la lista. Si falla, queda lo último que se vio.
import { crearClienteClientesApi, type ClienteClientesApi, type EsperaCuenta } from '../lib/clientesApi'
import type { MensajeWS } from '../lib/ws'
import { api } from './sesion.svelte'

export function crearEsperasCuenta(cliente: Pick<ClienteClientesApi, 'listarEsperasCC'>) {
  const estado = $state<{ esperas: EsperaCuenta[]; cerradas: number[] }>({ esperas: [], cerradas: [] })
  let lectura = 0

  async function cargar(): Promise<void> {
    const mia = ++lectura
    try {
      const l = await cliente.listarEsperasCC()
      if (mia === lectura) estado.esperas = l
    } catch {
      // se relee con el próximo aviso o al volver la conexión
    }
  }

  return {
    /** Las que llegaron y nadie confirmó, sin las que se cerraron en esta pantalla. */
    get avisos(): EsperaCuenta[] {
      return estado.esperas.filter((e) => e.llego && !estado.cerradas.includes(e.esperaId))
    },
    cargar,
    cerrar(esperaId: number): void {
      estado.cerradas = [...estado.cerradas, esperaId]
    },
    alMensajeWS(m: MensajeWS): void {
      if (m.tipo === 'esperas_cuenta_cambio') void cargar()
    },
  }
}

export const esperasCuenta = crearEsperasCuenta(crearClienteClientesApi(api))
