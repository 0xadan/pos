// Las compras encargadas, guardadas para hacerlas sin conexión (RF-78). En su propia base: la copia de datos se borra
// entera con cada cambio de forma, y acá puede haber una compra a medias.
import type { Compra } from './compra'

const BASE = 'pos-compras'
const TIENDA = 'compras'
const CLAVE = 'lista'

export interface AlmacenCompras {
  leer(): Promise<Compra[]>
  guardar(cs: readonly Compra[]): Promise<void>
}

export function crearComprasIDB(fabrica: () => IDBFactory = () => indexedDB): AlmacenCompras {
  let base: Promise<IDBDatabase> | null = null

  function abrir(): Promise<IDBDatabase> {
    base ??= new Promise<IDBDatabase>((si, no) => {
      const r = fabrica().open(BASE, 1)
      r.onupgradeneeded = () => r.result.createObjectStore(TIENDA)
      r.onsuccess = () => {
        r.result.onclose = () => (base = null)
        si(r.result)
      }
      r.onerror = () => no(r.error)
    }).catch((e: unknown) => {
      base = null
      throw e
    })
    return base
  }

  return {
    async leer() {
      const r = (await abrir()).transaction(TIENDA).objectStore(TIENDA).get(CLAVE) as IDBRequest<Compra[] | undefined>
      return new Promise((si, no) => {
        r.onsuccess = () => si(r.result ?? [])
        r.onerror = () => no(r.error)
      })
    },
    async guardar(cs) {
      const t = (await abrir()).transaction(TIENDA, 'readwrite', { durability: 'strict' })
      t.objectStore(TIENDA).put(cs, CLAVE)
      await new Promise<void>((si, no) => {
        t.oncomplete = () => si()
        t.onerror = () => no(t.error)
        t.onabort = () => no(t.error ?? new Error('la escritura se cortó'))
      })
    },
  }
}
