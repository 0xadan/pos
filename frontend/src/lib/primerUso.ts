// Primer uso (lienzo 64be, PrimerUso): los 5 pasos que aparecen la primera vez que se abre el sistema. Lo que no tiene
// backend todavía devuelve «Todavía no está disponible.» sin tocar la red (PENDIENTE-BACKEND, ver
// docs/tareas/BACKEND-PENDIENTE.md). Mientras tanto «ya lo hice» se recuerda en esta PC, como «Achicar menú».
import { ErrorApi } from './api'
import { MENSAJE_NO_DISPONIBLE } from './gestionPanelesApi'
import { PENDIENTE } from './pendientesGestion'

export { mensajePendiente } from './gestionPanelesApi'

export type ClavePaso = 'local' | 'impresora' | 'cobros' | 'usuarios' | 'productos'
export interface DefPaso {
  clave: ClavePaso
  nombre: string
  titulo: string
  bajada: string
}

const TODOS_LOS_PASOS: readonly (DefPaso & { visible: boolean })[] = [
  { clave: 'local', nombre: 'Tu local', titulo: '¿Cómo se llama tu local?', bajada: 'Es lo que sale arriba del ticket.', visible: true },
  // La prueba de impresora y el cajón no tienen backend: el paso se ve cuando lleguen (BACKEND-PENDIENTE.md).
  { clave: 'impresora', nombre: 'Impresora', titulo: 'Probemos la impresora', bajada: 'Imprimí un ticket de prueba para ver que salga bien.', visible: PENDIENTE.primerUsoImpresora },
  { clave: 'cobros', nombre: 'Cobros', titulo: '¿Cómo te pagan tus clientes?', bajada: 'Prendé los medios que usás. Se cambian cuando quieras.', visible: true },
  { clave: 'usuarios', nombre: 'Usuarios', titulo: '¿Quién usa la caja?', bajada: 'El Dueño tiene un PIN para lo delicado. Los cajeros no ven costos ni ganancias.', visible: true },
  { clave: 'productos', nombre: 'Productos', titulo: 'Cargá tus primeros productos', bajada: 'Elegí por dónde empezar. Con 20 o 30 productos ya podés vender.', visible: true },
]

/** Los pasos que se ven, en orden y sin huecos: el número de cada uno es su lugar en esta lista. */
export function pasosPrimerUso(todos: readonly (DefPaso & { visible: boolean })[] = TODOS_LOS_PASOS): readonly DefPaso[] {
  return todos.filter((p) => p.visible)
}

/** `#/primer-uso/3` → 3; sin número o fuera de 1 a `total`, el primero. */
export function pasoDe(partes: readonly string[], total: number = pasosPrimerUso().length): number {
  const n = Number(partes[0])
  return Number.isInteger(n) && n >= 1 && n <= total ? n : 1
}

export const hrefPaso = (n: number): string => `#/primer-uso/${n}`

const CLAVE = 'pos.primerUso'

function almacen(): Storage | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage
  } catch {
    return null
  }
}

/** Recordado en esta PC hasta que el backend guarde «primer uso terminado». */
export function primerUsoTerminado(): boolean {
  return almacen()?.getItem(CLAVE) === '1'
}

export function marcarPrimerUsoTerminado(): void {
  almacen()?.setItem(CLAVE, '1')
}

/**
 * Cuándo aparece solo: sin terminar y sin ningún dato del local cargado. Cuando el backend sepa «primera vez»
 * (`GET /api/primer-uso`), pasa a decidirlo él.
 */
export function debeMostrarsePrimerUso(nombreDelLocal: string): boolean {
  return !primerUsoTerminado() && nombreDelLocal.trim() === ''
}

export interface ClientePrimerUso {
  /** `GET /api/primer-uso`: ¿ya se terminó? */
  estado(): Promise<{ terminado: boolean }>
  /** `POST /api/primer-uso/terminado`: queda guardado en la base. */
  terminar(): Promise<void>
  /** Paso 2: ¿hay una impresora de tickets conectada? */
  buscarImpresora(): Promise<{ encontrada: boolean }>
  /** Paso 5 «Subir una lista o planilla»: lee un archivo de productos y los da de alta. */
  subirLista(archivo: File): Promise<{ productos: number }>
}

function noDisponible(): never {
  throw new ErrorApi('no_disponible', MENSAJE_NO_DISPONIBLE, 501)
}

// PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
export function crearClientePrimerUso(): ClientePrimerUso {
  return {
    estado: async () => noDisponible(),
    terminar: async () => noDisponible(),
    buscarImpresora: async () => noDisponible(),
    subirLista: async () => noDisponible(),
  }
}
