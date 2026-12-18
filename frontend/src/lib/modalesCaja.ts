// Modales de la caja como UNA tabla (T-DIS-01 Tanda 4a, F1; RN-15, ADR 0013).
// Reemplaza las cinco listas de CajaPC.svelte (abierto, sin consultor, tipo,
// Esc y Enter) y el bloqueo de lectura. Cada fila dice qué cuenta de cada lista;
// las diferencias son explícitas: `reabriendo` cuenta como abierto y como modal
// de cobro pero no actúa con Esc/Enter, el consultor no cuenta «sin consultor» y
// `esperaQR` solo actúa al cancelar. Pura, sin runas.
// T-DIS-04 tanda 0: la bandera `cajon` (modal de G con campo de PIN) pasa a ser `pin`, la ventanita del
// PIN del Dueño (components/marco/VentanaPin): se abre con G o encima del modal que pide el PIN (Ajuste,
// Devolución, Seña/Envase), así que va primera en Esc y Enter y en el tipo (la lectura se ignora con error).
import { tipoModalCobro, type TipoModal } from '../teclado/modos'

export const BANDERAS_MODAL = [
  'fondo',
  'generico',
  'pesable',
  'rapido',
  'ayuda',
  'consultor',
  'espera',
  'cliente',
  'cobroCC',
  'cobro',
  'reabriendo',
  'esperaQR',
  'cancelar',
  'caja',
  'ajuste',
  'pin',
  'consultarVentas',
  'senaEnvase',
  'informe',
  'etiquetas',
  'cobrosRecibidos',
  'operador',
  'notas',
  'avisosSalud',
  'informeControl',
  'rentabilidad',
  'asistente',
  'mermas',
  'mermaBaja',
] as const

export type BanderaModal = (typeof BANDERAS_MODAL)[number]
// `operador` (T-PC4-02), `notas` (T-PC4-08), `avisosSalud` (T-PC4-04), `informeControl` (T-PC4-05) `rentabilidad` (T-PC5-06) y `asistente` (T-PC5-10), `mermas` y `mermaBaja` (T-PC5-07) son opcionales: las pruebas de referencia de T-DIS-01 arman el estado con las 21 históricas.
export type EstadoModalesCaja = Record<Exclude<BanderaModal, 'operador' | 'notas' | 'avisosSalud' | 'informeControl' | 'rentabilidad' | 'asistente' | 'mermas' | 'mermaBaja'>, boolean> & { operador?: boolean; notas?: boolean; avisosSalud?: boolean; informeControl?: boolean; rentabilidad?: boolean; asistente?: boolean; mermas?: boolean; mermaBaja?: boolean }

interface FilaModal {
  bandera: BanderaModal
  /** Cuenta en «hay otro modal además del consultor». */
  sinConsultor: boolean
  /** Con Esc actúa sobre este modal. */
  cancelar: boolean
  /** Con Enter actúa sobre este modal (`esperaQR` y `reabriendo` no). */
  confirmar: boolean
  /** Cobro: corta la lectura en el paso 1; modal: en el paso 2. */
  bloqueo: 'cobro' | 'modal' | null
  /** Tipo de modal cuando ninguno de mayor precedencia está abierto. */
  tipo: 'ignorar' | null
}

// El orden de la tabla es el de Esc y Enter (el primero abierto actúa).
const TABLA: readonly FilaModal[] = [
  { bandera: 'pin', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  // T-PC4-02: «Cambiar operador» (U; RF-32, HU-03). Lista y PIN del elegido en el mismo modal: la lectura se ignora (RN-15).
  { bandera: 'operador', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  // T-PC4-08: modales «Notas» y «Nueva nota» (RF-91). La lectura se ignora con error (RN-15).
  { bandera: 'notas', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  // T-PC4-04: lista «Ver los N» de la banda de salud (RF-75). La lectura se ignora con error (RN-15).
  { bandera: 'avisosSalud', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'etiquetas', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: null, tipo: null },
  // T-PC4-05: «Informe de control» (RF-76, HU-19). La lectura se ignora con error (RN-15).
  { bandera: 'informeControl', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  // T-PC5-06: «Rentabilidad» (RF-22, RN-26, HU-12). La lectura se ignora con error (RN-15).
  { bandera: 'rentabilidad', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  // T-PC5-10: «Asistente» (RF-82, RN-24, HU-23). La lectura se ignora con error (RN-15).
  { bandera: 'asistente', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  // T-PC5-07: «Mermas y consumo» (RF-51, CP-15). El formulario «Dar de baja» va primero (Esc y Enter actúan sobre él)
  // y tiene campo de código: la lectura llena su buscador (RN-15). El listado ignora la lectura con error.
  { bandera: 'mermaBaja', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: null, tipo: null },
  { bandera: 'mermas', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'informe', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'ajuste', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'consultarVentas', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'senaEnvase', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'caja', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'ayuda', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'consultor', sinConsultor: false, cancelar: true, confirmar: true, bloqueo: null, tipo: null },
  { bandera: 'espera', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'cliente', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'cobroCC', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'esperaQR', sinConsultor: true, cancelar: true, confirmar: false, bloqueo: 'cobro', tipo: null },
  { bandera: 'cobro', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'cobro', tipo: null },
  { bandera: 'cancelar', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'fondo', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: null, tipo: 'ignorar' },
  { bandera: 'generico', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: null, tipo: 'ignorar' },
  { bandera: 'pesable', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: null, tipo: null },
  { bandera: 'rapido', sinConsultor: true, cancelar: true, confirmar: true, bloqueo: null, tipo: null },
  // T-DIS-02: ventana de cobros recibidos. Va al final de Esc (no cambia las prioridades de las demás); Enter no actúa.
  { bandera: 'cobrosRecibidos', sinConsultor: true, cancelar: true, confirmar: false, bloqueo: 'modal', tipo: 'ignorar' },
  { bandera: 'reabriendo', sinConsultor: false, cancelar: false, confirmar: false, bloqueo: null, tipo: null },
]

/** Hay algún modal abierto (cualquier bandera). */
export function hayModalAbierto(e: EstadoModalesCaja): boolean {
  return BANDERAS_MODAL.some((b) => e[b])
}

/** Hay otro modal además del consultor (que se abre solo desde Escaneo). */
export function hayModalSinConsultor(e: EstadoModalesCaja): boolean {
  return TABLA.some((f) => f.sinConsultor && e[f.bandera])
}

/** Tipo de modal para el modo de teclado y el destino de la lectura. */
export function tipoModalCaja(e: EstadoModalesCaja): TipoModal | null {
  // La ventanita de PIN tapa al modal que la pidió: su lectura se ignora aunque abajo haya un campo de código.
  if (e.pin) return 'ignorar'
  if (e.rapido || e.etiquetas || e.mermaBaja) return 'campo_codigo'
  if (e.consultor) return 'consultor'
  if (e.pesable) return 'pesable'
  if (tipoModalCobro({ cobroAbierto: e.cobro, esperaQR: e.esperaQR, reabriendo: e.reabriendo }) !== null) return 'cobro'
  return TABLA.some((f) => f.tipo === 'ignorar' && e[f.bandera]) ? 'ignorar' : null
}

/** Qué corta la lectura antes de decidir su destino: el cobro (paso 1) o un modal que ignora (paso 2). */
export function bloqueoDeLectura(e: EstadoModalesCaja): 'cobro' | 'modal' | null {
  if (TABLA.some((f) => f.bloqueo === 'cobro' && e[f.bandera])) return 'cobro'
  if (TABLA.some((f) => f.bloqueo === 'modal' && e[f.bandera])) return 'modal'
  return null
}

/** Modal sobre el que actúa Esc (`cancelar`) o Enter (`confirmar`), o null si no hace nada. */
export function modalActivo(e: EstadoModalesCaja, accion: 'cancelar' | 'confirmar'): BanderaModal | null {
  for (const f of TABLA) if (f[accion] && e[f.bandera]) return f.bandera
  return null
}
