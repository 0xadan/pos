// Avisos de salud de la banda de la caja (RF-75, CP-19; T-PC4-04 tanda 3, decisiones 6 y 7). Pide
// `GET /api/salud/avisos` cada vez que el turno pasa a uno abierto (al cargar con turno o al abrir con F), saca
// PENDIENTE_CAE (decisión 2 del Dueño) y respeta la ✕ guardada por turno. Si el pedido falla no se muestra nada.
import { avisosParaCaja, claveDescarteSalud, claveDescarteTurnoSinCerrar, TURNO_SIN_CERRAR } from '../lib/salud'
import { crearClienteSalud, type Aviso, type ClienteSalud } from '../lib/saludApi'
import { api } from './sesion.svelte'

export interface EstadoSaludCaja {
  /** Avisos para la banda: sin PENDIENTE_CAE y sin los que el turno ya descartó. */
  readonly avisos: Aviso[]
  /** Avisar que el turno cambió (null = sin turno abierto). Repetir el mismo turno no vuelve a pedir. */
  alCambiarTurno(turnoId: number | null): void
  /** La ✕ de la banda: se guarda por turno y vuelve en el próximo. */
  descartar(): void
}

export function crearEstadoSaludCaja(
  cliente: ClienteSalud,
  deps: { almacen?: () => Pick<Storage, 'getItem' | 'setItem'> | null } = {},
): EstadoSaludCaja {
  let lista = $state<Aviso[]>([])
  let turnoId = $state<number | null>(null)
  let version = $state(0) // reactividad del descarte
  let pedido = 0
  const almacen = deps.almacen ?? (() => (typeof localStorage === 'undefined' ? null : localStorage))

  function descartado(clave: string): boolean {
    try {
      return almacen()?.getItem(clave) === '1'
    } catch {
      return false
    }
  }

  return {
    get avisos() {
      void version
      if (turnoId === null) return []
      const id = turnoId
      if (!descartado(claveDescarteSalud(id))) return lista
      return lista.filter((a) => a.codigo === TURNO_SIN_CERRAR && !descartado(claveDescarteTurnoSinCerrar(id)))
    },
    alCambiarTurno(id) {
      if (id === turnoId) return
      turnoId = id
      const mio = ++pedido
      lista = []
      if (id === null) return
      void cliente
        .avisos()
        .then((l) => {
          if (mio === pedido) lista = avisosParaCaja(l)
        })
        .catch(() => {
          if (mio === pedido) lista = []
        })
    },
    descartar() {
      if (turnoId === null) return
      try {
        almacen()?.setItem(claveDescarteSalud(turnoId), '1')
        if (lista.some((a) => a.codigo === TURNO_SIN_CERRAR)) almacen()?.setItem(claveDescarteTurnoSinCerrar(turnoId), '1')
      } catch {
        /* sin almacenamiento: la ✕ vale hasta recargar */
      }
      version++
    },
  }
}

export const saludCaja = crearEstadoSaludCaja(crearClienteSalud(api))
