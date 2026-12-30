/* eslint-disable svelte/prefer-svelte-reactivity -- la fecha solo se lee y el Set no se pinta */
// La cola de lo que se anotó sin conexión (RN-29). Las reglas:
// 1. Se guarda en el celular antes de mandarla: si no se pudo guardar, falla y se dice.
// 2. Viaja siempre con la misma clave; la PC la aplica una sola vez (CP-114).
// 3. Sale de acá solo cuando la PC contestó que está, o cuando alguien la descarta (CP-115).
import { ErrorApi } from '../../lib/api'
import { POR_ENVIO, paraEnviar, puedeSubir, type AlmacenAnotaciones, type Anotacion, type DatosAnotacion, type TipoAnotacion } from '../lib/anotaciones'
import type { ApiCelular, Rol } from '../lib/apiCelular'

/** Un lote de 50 por una conexión lenta. */
const ESPERA_SUBIR_MS = 30_000

interface Resultado {
  clave: string
  estado: 'APLICADA' | 'REPETIDA' | 'RECHAZADA' | 'FALLO'
  motivo?: string
}

export function crearAnotaciones(op: {
  api: Pick<ApiCelular, 'pedir'>
  almacen: AlmacenAnotaciones
  nuevaClave: () => string
  /** Quién anota: el que está adentro o el Dueño con la app bloqueada. */
  autor: () => { id: number; nombre: string } | null
  /** Con qué rol se sube; null: nadie adentro o sin conexión. */
  sube: () => Rol | null
  /** Se cortó al mandar. */
  alCortar?: () => void
  /** Hay una nueva guardada. */
  alAnotar?: () => void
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
        const mala = { ...a, motivo: r.motivo ?? 'La PC no la aceptó.' }
        poner(mala)
        await op.almacen.guardar(mala).catch(() => {})
      }
    }
    await sacarla(listas)
  }

  async function subirTodas(): Promise<void> {
    await lectura
    const rol = op.sube()
    if (rol === null) return
    const van = pendientes().filter((a) => puedeSubir(a.tipo, rol))
    try {
      for (let i = 0; i < van.length; i += POR_ENVIO) {
        // Cambió la persona o se cortó mientras subían.
        if (op.sube() !== rol) return
        enviando = van.length - i
        // Alguna pudo deshacerse mientras salían las anteriores.
        const lote = van.slice(i, i + POR_ENVIO).filter((a) => lista.includes(a))
        if (lote.length > 0) await mandar(lote)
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

    /** Devuelve la clave. Falla si el celular no la pudo guardar. */
    async anotar(n: { tipo: TipoAnotacion; nombre: string; datos: DatosAnotacion; clave?: string }): Promise<string> {
      const a: Anotacion = { clave: n.clave ?? op.nuevaClave(), tipo: n.tipo, hora: ahora().toISOString(), quien: op.autor(), nombre: n.nombre, datos: n.datos }
      try {
        await op.almacen.guardar(a)
      } catch {
        throw new ErrorApi('sin_lugar', 'Este celular no la pudo guardar. No quedó anotado.', 0)
      }
      poner(a)
      op.alAnotar?.()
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
      if (lista.find((a) => a.clave === clave)?.motivo !== undefined) await sacarla([clave])
    },
  }
}

export type Anotaciones = ReturnType<typeof crearAnotaciones>
