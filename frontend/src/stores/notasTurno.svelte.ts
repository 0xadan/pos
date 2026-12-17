// Estado de las notas para el turno siguiente (T-PC4-08; RF-91, CP-72). El backend es la fuente de verdad: la lista se
// recarga al abrir el modal, al guardar y al marcar; no hay sondeo. La ✕ de la banda se guarda por turno en localStorage.
import { ErrorApi } from '../lib/api'
import { claveCierre, notasDeLaBanda as filtrarBanda } from '../lib/notasTurno'
import { crearClienteNotasTurno, type ClienteNotasTurno, type EstadoNotas, type NotaTurno } from '../lib/notasTurnoApi'
import type { Turno } from '../lib/turno'
import { api } from './sesion.svelte'
import { turno as turnoApp } from './turno.svelte'

export const MENSAJE_ERROR_MARCAR = 'No se pudo marcar la nota.'
export const MENSAJE_ERROR_GUARDAR = 'No se pudo guardar la nota.'
export const MENSAJE_ERROR_CARGAR = 'No se pudieron cargar las notas.'

export type CargaNotas = 'inicial' | 'cargando' | 'listo' | 'error'

export interface EstadoNotasTurno {
  readonly estado: {
    pendientes: NotaTurno[]
    hechas: NotaTurno[]
    /** Carga de la última lista pedida con `cargar` (la del modal). */
    carga: CargaNotas
    /** Aviso rojo de la banda al fallar «Hecha»; null si no hay. */
    errorMarcar: string | null
    /** «No se pudo guardar la nota.» en «Nueva nota»; null si no hay. */
    errorCrear: string | null
    guardando: boolean
  }
  /** Pendientes creadas antes de la apertura del turno actual (las de la banda); [] sin turno. */
  readonly notasDeLaBanda: NotaTurno[]
  /** La ✕ de este turno ya se apretó. */
  readonly cerradaConX: boolean
  cargar(estado: EstadoNotas): Promise<void>
  alAbrirTurno(lista: readonly NotaTurno[]): void
  marcar(id: number): Promise<void>
  crear(texto: string): Promise<boolean>
  cerrarBanda(): void
  limpiarErrorMarcar(): void
  limpiarErrorCrear(): void
}

export function crearEstadoNotasTurno(
  cliente: ClienteNotasTurno,
  deps: { turno: () => Turno | null; almacen?: () => Pick<Storage, 'getItem' | 'setItem'> | null },
): EstadoNotasTurno {
  const estado = $state<EstadoNotasTurno['estado']>({
    pendientes: [],
    hechas: [],
    carga: 'inicial',
    errorMarcar: null,
    errorCrear: null,
    guardando: false,
  })
  let version = $state(0) // reactividad de la ✕ guardada
  const lecturas = { pendientes: 0, hechas: 0 }
  let marcando: number[] = []

  const almacen = deps.almacen ?? (() => (typeof localStorage === 'undefined' ? null : localStorage))

  async function cargar(cual: EstadoNotas): Promise<void> {
    const mia = ++lecturas[cual]
    estado.carga = 'cargando'
    try {
      const lista = await cliente.listarNotas(cual)
      if (mia !== lecturas[cual]) return
      estado[cual] = lista
      estado.carga = 'listo'
    } catch {
      if (mia === lecturas[cual]) estado.carga = 'error'
    }
  }

  async function marcar(id: number): Promise<void> {
    if (marcando.includes(id)) return
    marcando = [...marcando, id]
    estado.errorMarcar = null
    try {
      await cliente.marcarHecha(id)
    } catch (e) {
      // Otra pantalla ya la marcó (o ya no existe): se toma como hecha.
      if (!(e instanceof ErrorApi && (e.codigo === 'nota_ya_hecha' || e.codigo === 'no_existe'))) {
        estado.errorMarcar = MENSAJE_ERROR_MARCAR
        marcando = marcando.filter((x) => x !== id)
        return
      }
    }
    estado.pendientes = estado.pendientes.filter((n) => n.id !== id)
    marcando = marcando.filter((x) => x !== id)
    await cargar('pendientes')
  }

  async function crear(texto: string): Promise<boolean> {
    if (estado.guardando) return false
    estado.guardando = true
    estado.errorCrear = null
    try {
      await cliente.crearNota(texto)
    } catch {
      estado.errorCrear = MENSAJE_ERROR_GUARDAR
      return false
    } finally {
      estado.guardando = false
    }
    await cargar('pendientes')
    return true
  }

  function leerCerrada(id: number): boolean {
    try {
      return almacen()?.getItem(claveCierre(id)) === '1'
    } catch {
      return false
    }
  }

  return {
    get estado() {
      return estado
    },
    get notasDeLaBanda() {
      const t = deps.turno()
      return t === null ? [] : filtrarBanda(estado.pendientes, t.apertura)
    },
    get cerradaConX() {
      void version
      const t = deps.turno()
      return t !== null && leerCerrada(t.id)
    },
    cargar,
    alAbrirTurno(lista) {
      lecturas.pendientes++ // una lectura vieja en vuelo no pisa las de la apertura
      estado.pendientes = [...lista]
      estado.errorMarcar = null
    },
    marcar,
    crear,
    cerrarBanda() {
      const t = deps.turno()
      if (t === null) return
      try {
        almacen()?.setItem(claveCierre(t.id), '1')
      } catch {
        /* sin almacenamiento: la ✕ vale hasta recargar */
      }
      version++
      estado.errorMarcar = null
    },
    limpiarErrorMarcar() {
      estado.errorMarcar = null
    },
    limpiarErrorCrear() {
      estado.errorCrear = null
    },
  }
}

/** Instancia de la app, con la api de la sesión. */
export const notasTurno = crearEstadoNotasTurno(crearClienteNotasTurno(api), { turno: () => turnoApp.estado.turno })
