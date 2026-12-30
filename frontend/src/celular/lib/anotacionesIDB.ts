// Las anotaciones sin subir, en su propia base (RN-29): la baja del celular borra la copia de datos, no lo que se anotó.
import type { AlmacenAnotaciones, Anotacion } from './anotaciones'

const BASE = 'pos-anotaciones'
const TIENDA = 'anotaciones'

export function crearAnotacionesIDB(fabrica: () => IDBFactory = () => indexedDB): AlmacenAnotaciones {
  let base: Promise<IDBDatabase> | null = null

  function abrir(): Promise<IDBDatabase> {
    base ??= new Promise<IDBDatabase>((si, no) => {
      const r = fabrica().open(BASE, 1)
      r.onupgradeneeded = () => r.result.createObjectStore(TIENDA, { keyPath: 'clave' })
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

  async function escribir(hacer: (t: IDBObjectStore) => void): Promise<void> {
    const t = (await abrir()).transaction(TIENDA, 'readwrite', { durability: 'strict' })
    const fin = new Promise<void>((si, no) => {
      t.oncomplete = () => si()
      t.onerror = () => no(t.error)
      t.onabort = () => no(t.error ?? new Error('la escritura se cortó'))
    })
    hacer(t.objectStore(TIENDA))
    await fin
  }

  return {
    async leer(): Promise<Anotacion[]> {
      const r = (await abrir()).transaction(TIENDA).objectStore(TIENDA).getAll() as IDBRequest<Anotacion[]>
      const l = await new Promise<Anotacion[]>((si, no) => {
        r.onsuccess = () => si(r.result)
        r.onerror = () => no(r.error)
      })
      return l.sort((a, b) => a.hora.localeCompare(b.hora))
    },
    guardar: (a) => escribir((t) => t.put(a)),
    sacar: (claves) => (claves.length === 0 ? Promise.resolve() : escribir((t) => claves.forEach((c) => t.delete(c)))),
  }
}
