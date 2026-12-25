// Marcas «Se acabó» que ven la búsqueda y la consulta de precio (RF-18, RF-30, CP-87). Se cargan al abrir cada una.
// Si la lista no llega no se avisa: el botón queda en «Se acabó» y volver a anotar no cambia nada. T-NUE-136.
import { SvelteSet } from 'svelte/reactivity'
import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
import { crearClienteFaltantes, type Anotado, type ClienteFaltantes, type Faltante } from '../lib/faltantesApi'
import { api } from './sesion.svelte'

export function crearEstadoFaltantes(cliente: ClienteFaltantes) {
  let marcas = $state<Record<number, Faltante>>({})
  let error = $state<string | null>(null)
  const ocupados = new SvelteSet<number>()
  // Cada cambio invalida la lista que venía en camino: podría no traerlo.
  let version = 0

  async function cambiar(id: number, hacer: () => Promise<void>): Promise<void> {
    if (ocupados.has(id)) return
    ocupados.add(id)
    error = null
    try {
      await hacer()
      version++
    } catch (e) {
      error = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      ocupados.delete(id)
    }
  }

  return {
    get error(): string | null {
      return error
    },
    de(id: number): Anotado | null {
      return marcas[id] ?? null
    },
    async cargar(): Promise<void> {
      error = null
      const mia = ++version
      try {
        const lista = await cliente.listar()
        if (mia === version) marcas = Object.fromEntries(lista.map((f) => [f.productoId, f]))
      } catch {
        // Queda lo que se sabía.
      }
    },
    anotar(id: number): Promise<void> {
      return cambiar(id, async () => {
        marcas[id] = await cliente.anotar(id)
      })
    },
    quitar(id: number): Promise<void> {
      return cambiar(id, async () => {
        await cliente.quitar(id)
        delete marcas[id]
      })
    },
  }
}

export const clienteFaltantes = crearClienteFaltantes(api)
export const faltantes = crearEstadoFaltantes(clienteFaltantes)
