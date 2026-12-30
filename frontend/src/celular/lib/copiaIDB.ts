// La copia de datos en IndexedDB (RF-24). Cada escritura es una sola transacción: queda entera o no cambia nada.
import { VERSION_COPIA, type AlmacenCopia, type Cambio, type Copia, type Meta, type Partes, type ProductoCopia } from './copia'

const BASE = 'pos-copia'
const PRODUCTOS = 'productos'
const DATOS = 'datos'

const pedido = <T>(r: IDBRequest<T>): Promise<T> =>
  new Promise((si, no) => {
    r.onsuccess = () => si(r.result)
    r.onerror = () => no(r.error)
  })

const fin = (t: IDBTransaction): Promise<void> =>
  new Promise((si, no) => {
    t.oncomplete = () => si()
    t.onerror = () => no(t.error)
    t.onabort = () => no(t.error ?? new Error('la escritura se cortó'))
  })

export function crearCopiaIDB(fabrica: () => IDBFactory = () => indexedDB): AlmacenCopia {
  let base: Promise<IDBDatabase> | null = null

  function abrir(): Promise<IDBDatabase> {
    base ??= new Promise<IDBDatabase>((si, no) => {
      const r = fabrica().open(BASE, 1)
      r.onupgradeneeded = () => {
        r.result.createObjectStore(PRODUCTOS, { keyPath: 'id' })
        r.result.createObjectStore(DATOS)
      }
      r.onsuccess = () => {
        // Android puede cerrarla sola: la próxima vez se abre de nuevo.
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

  async function borrar(): Promise<void> {
    const t = (await abrir()).transaction([PRODUCTOS, DATOS], 'readwrite')
    t.objectStore(PRODUCTOS).clear()
    t.objectStore(DATOS).clear()
    await fin(t)
  }

  return {
    async leer(): Promise<Copia | null> {
      const t = (await abrir()).transaction([PRODUCTOS, DATOS])
      const [meta, partes, productos] = await Promise.all([
        pedido(t.objectStore(DATOS).get('meta') as IDBRequest<Meta | undefined>),
        pedido(t.objectStore(DATOS).get('partes') as IDBRequest<Partes | undefined>),
        pedido(t.objectStore(PRODUCTOS).getAll() as IDBRequest<ProductoCopia[]>),
      ])
      if (meta === undefined || partes === undefined) return null
      if (meta.version !== VERSION_COPIA) {
        // La de otra versión de la app no se puede leer, y puede tener costos.
        await borrar()
        return null
      }
      return { meta, partes, productos: new Map(productos.map((p) => [p.id, p])) }
    },

    async escribir(c: Cambio): Promise<void> {
      const t = (await abrir()).transaction([PRODUCTOS, DATOS], 'readwrite')
      const productos = t.objectStore(PRODUCTOS)
      if (c.vaciar) productos.clear()
      for (const id of c.sacar) productos.delete(id)
      for (const p of c.poner) productos.put(p)
      t.objectStore(DATOS).put(c.meta, 'meta')
      t.objectStore(DATOS).put(c.partes, 'partes')
      await fin(t)
    },

    borrar,
  }
}
