// Las ventas hechas sin sistema, en su propia base (RN-28.10): la baja del celular borra la copia de datos, nunca esta.
import type { VentaGuardada } from './ventaSinSistema'

const BASE = 'pos-ventas'
const VENTAS = 'ventas'
const DATOS = 'datos'
const CELULAR = 'celular'

export interface AlmacenVentas {
  leer(): Promise<VentaGuardada[]>
  /** Vuelve recién cuando quedaron escritas. Si falla, no cambió nada. */
  guardar(ventas: readonly VentaGuardada[]): Promise<void>
  /** Solo lo que ya está en la caja, o lo cargado por error que se acaba de informar al pasar. */
  sacar(claves: readonly string[]): Promise<void>
  /** Con qué nombre avisa este celular lo que le falta pasar. Se genera una vez y no cambia al vincularlo de nuevo. */
  celular(nuevo: () => string): Promise<string>
}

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

export function crearVentasIDB(fabrica: () => IDBFactory = () => indexedDB): AlmacenVentas {
  let base: Promise<IDBDatabase> | null = null

  function abrir(): Promise<IDBDatabase> {
    base ??= new Promise<IDBDatabase>((si, no) => {
      const r = fabrica().open(BASE, 1)
      r.onupgradeneeded = () => {
        r.result.createObjectStore(VENTAS, { keyPath: 'clave' })
        r.result.createObjectStore(DATOS)
      }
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

  // «strict»: es plata. La venta está guardada cuando llegó al disco, no a la memoria del sistema.
  const escribir = async (tienda: string): Promise<IDBTransaction> => (await abrir()).transaction(tienda, 'readwrite', { durability: 'strict' })

  return {
    async leer(): Promise<VentaGuardada[]> {
      const t = (await abrir()).transaction(VENTAS)
      return pedido(t.objectStore(VENTAS).getAll() as IDBRequest<VentaGuardada[]>)
    },
    async guardar(ventas: readonly VentaGuardada[]): Promise<void> {
      const t = await escribir(VENTAS)
      for (const v of ventas) t.objectStore(VENTAS).put(v)
      await fin(t)
    },
    async sacar(claves: readonly string[]): Promise<void> {
      if (claves.length === 0) return
      const t = await escribir(VENTAS)
      for (const c of claves) t.objectStore(VENTAS).delete(c)
      await fin(t)
    },
    async celular(nuevo: () => string): Promise<string> {
      const t = await escribir(DATOS)
      const d = t.objectStore(DATOS)
      const previo = await pedido(d.get(CELULAR) as IDBRequest<string | undefined>)
      const id = previo ?? nuevo()
      if (previo === undefined) d.put(id, CELULAR)
      await fin(t)
      return id
    },
  }
}
