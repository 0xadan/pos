/* eslint-disable svelte/prefer-svelte-reactivity -- la fecha solo se lee y el Set no se pinta */
// La cola de lo que se anotó sin conexión (RN-29). Las reglas:
// 1. Se guarda en el celular antes de mandarla: si no se pudo guardar, falla y se dice.
// 2. Viaja siempre con la misma clave; la PC la aplica una sola vez (CP-114).
// 3. Sale de acá solo cuando la PC contestó que está, o cuando alguien la descarta (CP-115).
import { ErrorApi } from '../../lib/api'
import { POR_ENVIO, leToca, llevaFoto, paraEnviar, type AlmacenAnotaciones, type Anotacion, type DatosAnotacion, type TipoAnotacion } from '../lib/anotaciones'
import type { NivelFaltante } from '../../lib/faltantesApi'
import type { ApiCelular, Rol } from '../lib/apiCelular'

/** Un lote de 50 por una conexión lenta. */
const ESPERA_SUBIR_MS = 30_000

interface Resultado {
  clave: string
  estado: 'APLICADA' | 'REPETIDA' | 'RECHAZADA' | 'FALLO'
  motivo?: string
}

export interface Nueva {
  tipo: TipoAnotacion
  nombre: string
  datos: DatosAnotacion
  clave?: string
  /** Si no es el que está adentro: en una compra, quien la hace. */
  quien?: { id: number; nombre: string } | null
  reemplazo?: string
  foto?: Blob
  /** Vienen más atrás: se avisa con la última. */
  siguen?: boolean
}

export function crearAnotaciones(op: {
  api: Pick<ApiCelular, 'pedir'>
  almacen: AlmacenAnotaciones
  nuevaClave: () => string
  /** Quién anota: el que está adentro o el Dueño con la app bloqueada. */
  autor: () => { id: number; nombre: string } | null
  /** Quién sube; null: nadie adentro o sin conexión. */
  sube: () => { usuarioId: number; rol: Rol } | null
  /** Manda la foto de una boleta o de un producto. */
  subirFoto?: (a: Anotacion) => Promise<void>
  /** Se cortó al mandar. */
  alCortar?: () => void
  /** Hay una nueva guardada. */
  alAnotar?: () => void
  /** Una rechazada que se descartó. */
  alDescartar?: (a: Anotacion) => void
  ahora?: () => Date
}) {
  const ahora = op.ahora ?? (() => new Date())
  let lista = $state.raw<Anotacion[]>([])
  let enviando = $state(0)
  let lectura: Promise<void> = Promise.resolve()
  let enCurso: Promise<void> | null = null
  // De estas no se sabe si llegaron: ya no se pueden deshacer.
  const mandadas = new Set<string>()

  const poner = (a: Anotacion) => (lista = lista.some((x) => x.clave === a.clave) ? lista.map((x) => (x.clave === a.clave ? a : x)) : [...lista, a])
  const pendientes = () => lista.filter((a) => a.motivo === undefined)

  async function sacarla(claves: string[]): Promise<void> {
    lista = lista.filter((a) => !claves.includes(a.clave))
    // Si no se pudo borrar vuelve al abrir la app, y la PC contesta que ya está.
    await op.almacen.sacar(claves).catch(() => {})
  }

  async function mandar(lote: Anotacion[]): Promise<void> {
    lote.forEach((a) => mandadas.add(a.clave))
    const { resultados } = await op.api.pedir<{ resultados: Resultado[] }>('POST', '/api/celular/anotaciones', { anotaciones: lote.map(paraEnviar) }, { esperaMs: ESPERA_SUBIR_MS })
    const listas: string[] = []
    for (const r of resultados) {
      const a = lote.find((x) => x.clave === r.clave)
      if (a === undefined) continue
      if (r.estado === 'APLICADA' || r.estado === 'REPETIDA') listas.push(a.clave)
      else if (r.estado === 'RECHAZADA') {
        await rechazar(a, r.motivo ?? 'La PC no la aceptó.')
      }
    }
    await sacarla(listas)
  }

  async function rechazar(a: Anotacion, motivo: string): Promise<void> {
    const mala = { ...a, motivo }
    poner(mala)
    await op.almacen.guardar(mala).catch(() => {})
  }

  /** Las fotos van de a una y después de lo demás: tardan. */
  async function mandarFoto(a: Anotacion): Promise<void> {
    mandadas.add(a.clave)
    try {
      await op.subirFoto!(a)
    } catch (e) {
      if (!(e instanceof ErrorApi) || e.codigo === 'sin_conexion') throw e
      // Un error de la PC (5xx) o la falta del PIN se vuelve a probar; lo demás no va a cambiar solo.
      if (e.estado >= 400 && e.estado < 500 && e.estado !== 401 && e.codigo !== 'sin_operador') await rechazar(a, e.message)
      return
    }
    await sacarla([a.clave])
  }

  async function subirTodas(): Promise<void> {
    await lectura
    const yo = op.sube()
    if (yo === null) return
    const mias = pendientes().filter((a) => leToca(a, yo))
    const van = mias.filter((a) => !llevaFoto(a.tipo))
    const fotos = op.subirFoto ? mias.filter((a) => llevaFoto(a.tipo)) : []
    // Cambió la persona o se cortó mientras subían.
    const sigue = () => op.sube()?.usuarioId === yo.usuarioId && op.sube()?.rol === yo.rol
    try {
      for (let i = 0; i < van.length; i += POR_ENVIO) {
        if (!sigue()) return
        enviando = van.length + fotos.length - i
        // Alguna pudo deshacerse mientras salían las anteriores.
        const lote = van.slice(i, i + POR_ENVIO).filter((a) => lista.includes(a))
        if (lote.length > 0) await mandar(lote)
      }
      // Si una no entró, las más nuevas del mismo producto la esperan: queda la última sacada.
      const trabados = new Set<number>()
      for (const [i, f] of fotos.entries()) {
        if (!sigue()) return
        enviando = fotos.length - i
        const id = f.tipo === 'FOTO' ? f.datos.producto_id : undefined
        if (!lista.includes(f) || (id !== undefined && trabados.has(id))) continue
        await mandarFoto(f)
        if (id !== undefined && lista.includes(f)) trabados.add(id)
      }
    } catch (e) {
      // Quedan guardadas y se mandan en la próxima.
      if (e instanceof ErrorApi && e.codigo === 'sin_conexion') op.alCortar?.()
    } finally {
      enviando = 0
    }
  }

  async function subir(): Promise<void> {
    // Lo recién anotado puede no estar en el envío que ya salió.
    while (enCurso !== null) await enCurso
    enCurso = subirTodas().finally(() => (enCurso = null))
    return enCurso
  }

  return {
    abrir(): Promise<void> {
      lectura = op.almacen.leer().then(
        (l) => (lista = [...l, ...lista.filter((a) => !l.some((x) => x.clave === a.clave))]),
        () => {},
      ).then(() => {})
      return lectura
    },
    get todas(): Anotacion[] {
      return lista
    },
    get porSubir(): Anotacion[] {
      return pendientes()
    },
    get rechazadas(): Anotacion[] {
      return lista.filter((a) => a.motivo !== undefined)
    },
    /** Cuántas están subiendo ahora. */
    get enviando(): number {
      return enviando
    },
    buscar: (clave: string): Anotacion | undefined => lista.find((a) => a.clave === clave),
    /** Ese producto ya está anotado y sin subir. */
    tiene: (tipo: TipoAnotacion, productoId: number): boolean => pendientes().some((a) => a.tipo === tipo && a.datos.producto_id === productoId),

    /** Lo último que se anotó de ese producto y todavía no subió. */
    nivelAnotado(productoId: number): NivelFaltante | null {
      const a = pendientes().findLast((x) => x.tipo === 'FALTANTE' && x.datos.producto_id === productoId)
      return a === undefined ? null : (a.datos.nivel ?? 'ACABADO')
    },

    /** Devuelve la clave. Falla si el celular no la pudo guardar. */
    async anotar(n: Nueva): Promise<string> {
      const a: Anotacion = {
        clave: n.clave ?? op.nuevaClave(),
        tipo: n.tipo,
        hora: ahora().toISOString(),
        quien: n.quien ?? op.autor(),
        nombre: n.nombre,
        datos: n.datos,
        ...(n.reemplazo === undefined ? {} : { reemplazo: n.reemplazo }),
        ...(n.foto === undefined ? {} : { foto: n.foto }),
      }
      try {
        await op.almacen.guardar(a)
      } catch {
        throw new ErrorApi('sin_lugar', 'Este celular no la pudo guardar. No quedó anotado.', 0)
      }
      poner(a)
      if (!n.siguen) op.alAnotar?.()
      return a.clave
    },
    subir,

    /** «Deshacer»: false si ya salió para la PC. */
    async deshacer(clave: string): Promise<boolean> {
      if (mandadas.has(clave) || !lista.some((a) => a.clave === clave)) return false
      await sacarla([clave])
      return true
    },
    async reintentar(clave: string): Promise<void> {
      const a = lista.find((x) => x.clave === clave)
      if (a === undefined) return
      const { motivo: _, ...limpia } = a
      poner(limpia)
      await op.almacen.guardar(limpia).catch(() => {})
      await subir()
    },
    /** Solo una rechazada. */
    async descartar(clave: string): Promise<void> {
      const a = lista.find((x) => x.clave === clave)
      if (a?.motivo === undefined) return
      await sacarla([clave])
      op.alDescartar?.(a)
    },
  }
}

export type Anotaciones = ReturnType<typeof crearAnotaciones>
