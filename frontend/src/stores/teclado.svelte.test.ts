// Estado del mapa de teclas de la caja: RF-27 (la caja usa el mapa vigente
// de config/atajos.json, que trae el backend) y 10.5 (lector_umbral_ms). Plan
// T-PC1-11, "CajaPC": si el mapa no cargó, la caja muestra un error con
// reintento y no ejecuta comandos de letra. Importar el módulo no hace
// pedidos. Cliente falso, sin red ni DOM. T-PC1-11.
//
// Contrato que asumen estas pruebas (frontend/src/stores/teclado.svelte.ts):
//
//   export type CargaTeclado = 'cargando' | 'listo' | 'error'
//   export const MENSAJE_SIN_MAPA = 'No se pudieron cargar las teclas de la caja.'
//   export interface EstadoTeclado {
//     readonly estado: {
//       carga: CargaTeclado
//       config: ConfigTeclado | null   // de ../lib/teclado
//       mapa: MapaTeclas | null        // crearMapa(config.atajos), de ../teclado/mapa
//       error: string | null           // MENSAJE_SIN_MAPA si falló
//     }
//     cargar(): Promise<void>          // no tira; un error deja carga 'error'
//   }
//   export function crearEstadoTeclado(cliente: ClienteTeclado): EstadoTeclado
//   export const teclado: EstadoTeclado   // instancia de la app (api de sesion.svelte.ts)
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { ClienteTeclado, ConfigTeclado } from '../lib/teclado'
import { accionPara } from '../teclado/mapa'
import { MENSAJE_SIN_MAPA, crearEstadoTeclado } from './teclado.svelte'

const CONFIG: ConfigTeclado = {
  lectorUmbralMs: 50,
  atajos: [
    { accion: 'retiro', tecla: 'R', modo: 'escaneo', descripcion: 'Retiro de valores (sangría)', etapa: 'PC-1' },
    { accion: 'volver', tecla: 'Alt+V', modo: 'global', descripcion: 'Volver a la venta o cerrar la ventana', etapa: 'PC-1' },
  ],
  fijas: ['Enter', 'Esc'],
  eliminadas: ['N'],
  reservadas: ['K'],
  bloqueadas: ['F12'],
}

function clienteFalso(...respuestas: Array<ConfigTeclado | Error>) {
  return {
    obtener: vi.fn(async (): Promise<ConfigTeclado> => {
      const r = respuestas.length > 1 ? respuestas.shift() : respuestas[0]
      if (r === undefined) throw new Error('cliente falso sin respuestas')
      if (r instanceof Error) throw r
      return r
    }),
  } satisfies ClienteTeclado
}

describe('teclado store: carga', () => {
  it('el mensaje de error es el del plan', () => {
    expect(MENSAJE_SIN_MAPA).toBe('No se pudieron cargar las teclas de la caja.')
  })

  it('arranca cargando y sin pedir nada', () => {
    const c = clienteFalso(CONFIG)
    const s = crearEstadoTeclado(c)
    expect(s.estado.carga).toBe('cargando')
    expect(s.estado.config).toBeNull()
    expect(s.estado.mapa).toBeNull()
    expect(c.obtener).not.toHaveBeenCalled()
  })

  it('con la respuesta queda listo, con config y mapa', async () => {
    const s = crearEstadoTeclado(clienteFalso(CONFIG))
    await s.cargar()
    expect(s.estado.carga).toBe('listo')
    expect(s.estado.error).toBeNull()
    expect(s.estado.config).toEqual(CONFIG)
    expect(s.estado.config?.lectorUmbralMs).toBe(50)
    expect(s.estado.mapa).not.toBeNull()
    expect(accionPara(s.estado.mapa!, 'R', 'escaneo')).toBe('retiro')
    expect(accionPara(s.estado.mapa!, 'Alt+V', 'busqueda')).toBe('volver')
  })
})

describe('teclado store: error con reintento', () => {
  it('sin conexión → error con mensaje, sin mapa; no tira', async () => {
    const s = crearEstadoTeclado(clienteFalso(new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0)))
    await expect(s.cargar()).resolves.toBeUndefined()
    expect(s.estado.carga).toBe('error')
    expect(s.estado.error).toBe(MENSAJE_SIN_MAPA)
    expect(s.estado.mapa).toBeNull()
  })

  it('forma inválida (error_interno) → error', async () => {
    const s = crearEstadoTeclado(clienteFalso(new ErrorApi('error_interno', 'Algo falló. Probá de nuevo.', 200)))
    await s.cargar()
    expect(s.estado.carga).toBe('error')
  })

  it('reintentar después de un error carga el mapa', async () => {
    const c = clienteFalso(new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0), CONFIG)
    const s = crearEstadoTeclado(c)
    await s.cargar()
    expect(s.estado.carga).toBe('error')
    await s.cargar()
    expect(s.estado.carga).toBe('listo')
    expect(s.estado.error).toBeNull()
    expect(s.estado.mapa).not.toBeNull()
    expect(c.obtener).toHaveBeenCalledTimes(2)
  })
})
