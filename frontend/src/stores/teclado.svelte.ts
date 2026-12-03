// Mapa de teclas vigente de la caja (RF-27) y umbral del lector (10.5), del
// backend. Si no carga, la caja muestra un error con reintento y no ejecuta
// comandos de letra. Importar este módulo no hace pedidos. T-PC1-11.
import { crearClienteTeclado, type ClienteTeclado, type ConfigTeclado } from '../lib/teclado'
import { crearMapa, type MapaTeclas } from '../teclado/mapa'
import { api } from './sesion.svelte'

export type CargaTeclado = 'cargando' | 'listo' | 'error'

export const MENSAJE_SIN_MAPA = 'No se pudieron cargar las teclas de la caja.'

export interface DatosTeclado {
  carga: CargaTeclado
  config: ConfigTeclado | null
  mapa: MapaTeclas | null
  error: string | null
}

export interface EstadoTeclado {
  readonly estado: DatosTeclado
  cargar(): Promise<void>
}

export function crearEstadoTeclado(cliente: ClienteTeclado): EstadoTeclado {
  const estado = $state<DatosTeclado>({ carga: 'cargando', config: null, mapa: null, error: null })
  let lectura = 0

  return {
    get estado() {
      return estado
    },
    async cargar() {
      const mia = ++lectura
      try {
        const c = await cliente.obtener()
        if (mia !== lectura) return
        estado.config = c
        estado.mapa = crearMapa(c.atajos)
        estado.error = null
        estado.carga = 'listo'
      } catch {
        if (mia !== lectura) return
        // Si ya había un mapa válido, se conserva; si no, la caja queda sin comandos.
        if (estado.mapa === null) {
          estado.config = null
          estado.carga = 'error'
          estado.error = MENSAJE_SIN_MAPA
        }
      }
    },
  }
}

export const teclado = crearEstadoTeclado(crearClienteTeclado(api))
