// Estado del control de stock global (RF-19, RN-05, T-PC6-04): se lee de `stock_control_global` en
// GET /api/configuracion (ruta que también puede usar el Cajero) y se relee al guardar en Configuración, así
// la ficha, las categorías y el mapa esconden todo lo de stock sin reiniciar. Importar el módulo no hace pedidos.
import { crearClienteConfiguracion } from '../lib/configuracionApi'
import { api } from './sesion.svelte'

export interface EstadoStockGlobal {
  /** true solo si el backend dice `true`; sin cargar, con error o dato raro = false (no se muestra nada). */
  readonly activo: boolean
  readonly cargado: boolean
  /** Lee la configuración; nunca tira. Devuelve el valor vigente. */
  cargar(): Promise<boolean>
  /** Alias de `cargar`, para llamarlo después de guardar los flags. */
  releer(): Promise<boolean>
  /** Fija el valor recién guardado, sin pedir nada; la relectura posterior lo confirma. */
  fijar(valor: boolean): void
}

/** `valores.stock_control_global` de la sección de flags: solo `true` activa. */
export function leerStockGlobal(valores: Record<string, unknown> | undefined): boolean {
  return valores?.stock_control_global === true
}

export function crearEstadoStockGlobal(leer: () => Promise<{ flags: { valores: Record<string, unknown> } }>): EstadoStockGlobal {
  const e = $state({ activo: false, cargado: false })
  let ultimo = 0
  async function cargar(): Promise<boolean> {
    const n = ++ultimo
    try {
      const c = await leer()
      if (n === ultimo) {
        e.activo = leerStockGlobal(c.flags.valores)
        e.cargado = true
      }
    } catch {
      // Sin dato confiable no se muestra nada de stock; se conserva el último valor leído.
      if (n === ultimo && !e.cargado) e.activo = false
    }
    return e.activo
  }
  return {
    get activo() {
      return e.activo
    },
    get cargado() {
      return e.cargado
    },
    cargar,
    releer: cargar,
    fijar(valor: boolean) {
      ++ultimo
      e.activo = valor
      e.cargado = true
    },
  }
}

const cliente = crearClienteConfiguracion(api)
export const stockGlobal = crearEstadoStockGlobal(() => cliente.obtener())
