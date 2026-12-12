// Estado vivo de la facturación pendiente (T-PC3-08): consulta cada 60 s mientras alguien lo observa (el
// indicador de la caja o la pantalla) y tras cada acción. Un fallo no borra lo último que se vio.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
import { cuentaAlertas } from '../lib/pendientes'
import { crearClientePendientes, type ClientePendientes, type Pendientes } from '../lib/pendientesApi'
import { api } from './sesion.svelte'

export const INTERVALO_MS = 60_000

export interface EstadoFacturacionPendiente {
  datos: Pendientes | null
  cargando: boolean
  error: string | null
}

function mensajeError(e: unknown): string {
  if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
  return MENSAJE_GENERICO
}

export function crearFacturacionPendiente(cliente: ClientePendientes, intervaloMs = INTERVALO_MS) {
  const estado = $state<EstadoFacturacionPendiente>({ datos: null, cargando: false, error: null })
  let lectura = 0
  let observadores = 0
  let timer: ReturnType<typeof setInterval> | null = null

  async function cargar(): Promise<void> {
    const mia = ++lectura
    estado.cargando = true
    try {
      const d = await cliente.listar()
      if (mia !== lectura) return
      estado.datos = d
      estado.error = null
    } catch (e) {
      if (mia !== lectura) return
      estado.error = mensajeError(e)
    } finally {
      if (mia === lectura) estado.cargando = false
    }
  }

  /** Empieza a consultar (ahora y cada intervalo); devuelve la función que deja de observar. */
  function observar(): () => void {
    observadores++
    if (observadores === 1) {
      void cargar()
      timer = setInterval(() => void cargar(), intervaloMs)
    }
    let activo = true
    return () => {
      if (!activo) return
      activo = false
      observadores--
      if (observadores === 0 && timer !== null) {
        clearInterval(timer)
        timer = null
      }
    }
  }

  return {
    estado,
    get alertas(): number {
      return cuentaAlertas(estado.datos)
    },
    cargar,
    observar,
  }
}

export const clientePendientes: ClientePendientes = crearClientePendientes(api)
export const facturacionPendiente = crearFacturacionPendiente(clientePendientes)
