// T-DIS-01 Tanda 0. Transcripción LITERAL (no se edita después) de las listas de
// modales de frontend/src/views/CajaPC.svelte en 1c8e6bc: `modalAbierto`,
// `tipoModal`, `modalAbiertoSinConsultor`, `cancelarModalActivo` y
// `confirmarModalActivo`, como funciones puras sobre 20 banderas.
// RN-15 ADR-0013 F1. Las banderas con `!== null` del original (genérico,
// pesable, esperaQR, caja, ajuste, seña/envase) entran acá como booleanos.
// T-DIS-04 tanda 0: `cajon` pasa a ser `pin` (ventanita del PIN del Dueño), que actúa primero con Esc y Enter
// y hace ignorar la lectura aunque esté encima de un modal con campo de código.
import { tipoModalCobro } from '../../teclado/modos'

export const BANDERAS = [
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
] as const

export type Bandera = (typeof BANDERAS)[number]
export type Banderas = Record<Bandera, boolean>
export type TipoModalRef = 'campo_codigo' | 'consultor' | 'pesable' | 'cobro' | 'ignorar'

export function sinBanderas(): Banderas {
  return Object.fromEntries(BANDERAS.map((b) => [b, false])) as Banderas
}

export function soloBandera(...activas: Bandera[]): Banderas {
  const b = sinBanderas()
  for (const a of activas) b[a] = true
  return b
}

export function modalAbierto(b: Banderas): boolean {
  return (
    b.fondo ||
    b.generico ||
    b.pesable ||
    b.rapido ||
    b.ayuda ||
    b.consultor ||
    b.espera ||
    b.cliente ||
    b.cobroCC ||
    b.cobro ||
    b.reabriendo ||
    b.esperaQR ||
    b.cancelar ||
    b.caja ||
    b.ajuste ||
    b.pin ||
    b.consultarVentas ||
    b.senaEnvase ||
    b.informe ||
    b.etiquetas ||
    b.cobrosRecibidos
  )
}

export function tipoModal(b: Banderas): TipoModalRef | null {
  if (b.pin) return 'ignorar'
  return b.rapido || b.etiquetas
    ? 'campo_codigo'
    : b.consultor
      ? 'consultor'
      : b.pesable
        ? 'pesable'
        : tipoModalCobro({ cobroAbierto: b.cobro, esperaQR: b.esperaQR, reabriendo: b.reabriendo }) !== null
          ? 'cobro'
          : b.fondo ||
              b.generico ||
              b.ayuda ||
              b.espera ||
              b.cliente ||
              b.cobroCC ||
              b.cancelar ||
              b.caja ||
              b.ajuste ||
              b.pin ||
              b.consultarVentas ||
              b.informe ||
              b.senaEnvase ||
              b.cobrosRecibidos
            ? 'ignorar'
            : null
}

export function modalAbiertoSinConsultor(b: Banderas): boolean {
  return (
    b.fondo ||
    b.generico ||
    b.pesable ||
    b.rapido ||
    b.ayuda ||
    b.espera ||
    b.cliente ||
    b.cobroCC ||
    b.cobro ||
    b.esperaQR ||
    b.cancelar ||
    b.caja ||
    b.ajuste ||
    b.pin ||
    b.consultarVentas ||
    b.senaEnvase ||
    b.informe ||
    b.etiquetas ||
    b.cobrosRecibidos
  )
}

/** Bandera cuyo cierre dispara `cancelarModalActivo` (Esc), o null si no hace nada. */
export function cancelarModalActivo(b: Banderas): Bandera | null {
  if (b.pin) return 'pin'
  else if (b.etiquetas) return 'etiquetas'
  else if (b.informe) return 'informe'
  else if (b.ajuste) return 'ajuste'
  else if (b.consultarVentas) return 'consultarVentas'
  else if (b.senaEnvase) return 'senaEnvase'
  else if (b.caja) return 'caja'
  else if (b.ayuda) return 'ayuda'
  else if (b.consultor) return 'consultor'
  else if (b.espera) return 'espera'
  else if (b.cliente) return 'cliente'
  else if (b.cobroCC) return 'cobroCC'
  else if (b.esperaQR) return 'esperaQR'
  else if (b.cobro) return 'cobro'
  else if (b.cancelar) return 'cancelar'
  else if (b.fondo) return 'fondo'
  else if (b.generico) return 'generico'
  else if (b.pesable) return 'pesable'
  else if (b.rapido) return 'rapido'
  else if (b.cobrosRecibidos) return 'cobrosRecibidos'
  return null
}

/**
 * Bandera cuyo confirmar dispara `confirmarModalActivo` (Enter), o null. Con
 * `ayuda` el original solo la cierra; con `consultor` consulta el precio.
 */
export function confirmarModalActivo(b: Banderas): Bandera | null {
  if (b.pin) return 'pin'
  else if (b.etiquetas) return 'etiquetas'
  else if (b.informe) return 'informe'
  else if (b.ajuste) return 'ajuste'
  else if (b.consultarVentas) return 'consultarVentas'
  else if (b.senaEnvase) return 'senaEnvase'
  else if (b.caja) return 'caja'
  else if (b.ayuda) return 'ayuda'
  else if (b.consultor) return 'consultor'
  else if (b.espera) return 'espera'
  else if (b.cliente) return 'cliente'
  else if (b.cobroCC) return 'cobroCC'
  else if (b.cobro) return 'cobro'
  else if (b.cancelar) return 'cancelar'
  else if (b.fondo) return 'fondo'
  else if (b.generico) return 'generico'
  else if (b.pesable) return 'pesable'
  else if (b.rapido) return 'rapido'
  return null
}

/** Orden de Esc (posición 0 = actúa primero); `reabriendo` no figura. */
export const ORDEN_CANCELAR: readonly Bandera[] = [
  'pin', 'etiquetas', 'informe', 'ajuste', 'consultarVentas', 'senaEnvase', 'caja', 'ayuda', 'consultor', 'espera',
  'cliente', 'cobroCC', 'esperaQR', 'cobro', 'cancelar', 'fondo', 'generico', 'pesable', 'rapido', 'cobrosRecibidos',
]

/** Orden de Enter: igual que Esc sin `esperaQR` ni `cobrosRecibidos` (T-DIS-02: Enter no actúa). */
export const ORDEN_CONFIRMAR: readonly Bandera[] = ORDEN_CANCELAR.filter((x) => x !== 'esperaQR' && x !== 'cobrosRecibidos')
