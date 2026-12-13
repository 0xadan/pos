// T-DIS-01 Tanda 0. Tabla de la máquina de ráfaga (F6), compartida por
// rafaga.referencia.test.ts y, en la Tanda 1, por src/lib/rafaga.test.ts.
import type { TeclaRef } from './rafaga.referencia'

export interface PasoRafaga {
  /** Teclas en orden; `estadoAntes` es el campo justo antes de cada tecla. */
  teclas: (TeclaRef & { campoAntes: string })[]
}

const rafaga = (campo: string): TeclaRef & { campoAntes: string } => ({ key: '1', deRafaga: true, campoAntes: campo })
const humana = (key: string, campo: string, extra: Partial<TeclaRef> = {}): TeclaRef & { campoAntes: string } => ({
  key,
  campoAntes: campo,
  ...extra,
})

export interface CasoRafaga {
  nombre: string
  teclas: (TeclaRef & { campoAntes: string })[]
  restaurar: { isTrusted: boolean; valorCampo: string }
  esperado: {
    enRafagaTrasTeclas: boolean
    previo: string | null
    candidato: string | null
    restaura: boolean
    /** Estado de la máquina tras intentar restaurar. */
    enRafagaFinal: boolean
    previoFinal: string | null
    candidatoFinal: string | null
  }
}

export const CASOS_RAFAGA: CasoRafaga[] = [
  {
    nombre: 'ráfaga de 3 teclas a menos del umbral captura el estado previo (campo 50) y restaura con isTrusted=false y valor igual',
    teclas: [rafaga('50'), rafaga('50'), rafaga('50')],
    restaurar: { isTrusted: false, valorCampo: '50' },
    esperado: { enRafagaTrasTeclas: true, previo: '50', candidato: null, restaura: true, enRafagaFinal: false, previoFinal: null, candidatoFinal: null },
  },
  {
    nombre: 'tecla humana "a" captura candidato; la ráfaga siguiente usa ese candidato como previo',
    teclas: [humana('a', '50'), rafaga('50a'), rafaga('50a')],
    restaurar: { isTrusted: false, valorCampo: '50' },
    esperado: { enRafagaTrasTeclas: true, previo: '50', candidato: '50', restaura: true, enRafagaFinal: false, previoFinal: null, candidatoFinal: null },
  },
  {
    nombre: 'tecla humana sola: candidato capturado, sin ráfaga, no restaura',
    teclas: [humana('a', '50')],
    restaurar: { isTrusted: false, valorCampo: '50' },
    esperado: { enRafagaTrasTeclas: false, previo: null, candidato: '50', restaura: false, enRafagaFinal: false, previoFinal: null, candidatoFinal: '50' },
  },
  {
    nombre: 'Shift no cambia nada (candidato anterior intacto)',
    teclas: [humana('a', '50'), humana('Shift', '50a')],
    restaurar: { isTrusted: false, valorCampo: '50' },
    esperado: { enRafagaTrasTeclas: false, previo: null, candidato: '50', restaura: false, enRafagaFinal: false, previoFinal: null, candidatoFinal: '50' },
  },
  {
    nombre: 'Ctrl+a deja candidato null',
    teclas: [humana('a', '50'), humana('a', '50a', { ctrlKey: true })],
    restaurar: { isTrusted: false, valorCampo: '50' },
    esperado: { enRafagaTrasTeclas: false, previo: null, candidato: null, restaura: false, enRafagaFinal: false, previoFinal: null, candidatoFinal: null },
  },
  {
    nombre: 'Alt+a deja candidato null',
    teclas: [humana('a', '50'), humana('a', '50a', { altKey: true })],
    restaurar: { isTrusted: false, valorCampo: '50' },
    esperado: { enRafagaTrasTeclas: false, previo: null, candidato: null, restaura: false, enRafagaFinal: false, previoFinal: null, candidatoFinal: null },
  },
  {
    nombre: 'Meta+a deja candidato null',
    teclas: [humana('a', '50'), humana('a', '50a', { metaKey: true })],
    restaurar: { isTrusted: false, valorCampo: '50' },
    esperado: { enRafagaTrasTeclas: false, previo: null, candidato: null, restaura: false, enRafagaFinal: false, previoFinal: null, candidatoFinal: null },
  },
  {
    nombre: 'tecla repetida (repeat) deja candidato null',
    teclas: [humana('a', '50'), humana('a', '50a', { repeat: true })],
    restaurar: { isTrusted: false, valorCampo: '50' },
    esperado: { enRafagaTrasTeclas: false, previo: null, candidato: null, restaura: false, enRafagaFinal: false, previoFinal: null, candidatoFinal: null },
  },
  {
    nombre: 'tecla no imprimible (Backspace) deja candidato null',
    teclas: [humana('a', '50'), humana('Backspace', '50a')],
    restaurar: { isTrusted: false, valorCampo: '50' },
    esperado: { enRafagaTrasTeclas: false, previo: null, candidato: null, restaura: false, enRafagaFinal: false, previoFinal: null, candidatoFinal: null },
  },
  {
    nombre: 'evento de confianza (isTrusted=true) no restaura aunque el valor coincida',
    teclas: [rafaga('50'), rafaga('50')],
    restaurar: { isTrusted: true, valorCampo: '50' },
    esperado: { enRafagaTrasTeclas: true, previo: '50', candidato: null, restaura: false, enRafagaFinal: true, previoFinal: '50', candidatoFinal: null },
  },
  {
    nombre: 'valor distinto al previo no restaura y deja la ráfaga como estaba',
    teclas: [rafaga('50'), rafaga('50')],
    restaurar: { isTrusted: false, valorCampo: '5012345' },
    esperado: { enRafagaTrasTeclas: true, previo: '50', candidato: null, restaura: false, enRafagaFinal: true, previoFinal: '50', candidatoFinal: null },
  },
  {
    nombre: 'sin ráfaga no restaura aunque el valor coincida',
    teclas: [],
    restaurar: { isTrusted: false, valorCampo: '' },
    esperado: { enRafagaTrasTeclas: false, previo: null, candidato: null, restaura: false, enRafagaFinal: false, previoFinal: null, candidatoFinal: null },
  },
  {
    nombre: 'una tecla humana después de la ráfaga la termina (enRafaga=false, previo null)',
    teclas: [rafaga('50'), humana('b', '5012')],
    restaurar: { isTrusted: false, valorCampo: '50' },
    esperado: { enRafagaTrasTeclas: false, previo: null, candidato: '5012', restaura: false, enRafagaFinal: false, previoFinal: null, candidatoFinal: '5012' },
  },
]

