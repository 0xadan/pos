// RN-15, RF-91, CP-72 (@PC-4 HU-06), T-PC4-08 tanda 1: bandera nueva `notas` de teclado/modalesCaja (ModalNotas y ModalNotaNueva).
// Contrato: BANDERAS_MODAL suma 'notas' (bloqueo: 'modal', tipo: 'ignorar', Esc la cierra, cuenta en «hay otro modal
// además del consultor»); EstadoModalesCaja la deja opcional, como `operador`. La lectura se ignora con sonido de error.
import { describe, expect, it } from 'vitest'
import {
  BANDERAS_MODAL,
  bloqueoDeLectura,
  hayModalAbierto,
  hayModalSinConsultor,
  modalActivo,
  tipoModalCaja,
  type EstadoModalesCaja,
} from './modalesCaja'

function estado(...activas: string[]): EstadoModalesCaja {
  const e = Object.fromEntries(BANDERAS_MODAL.map((b) => [b, false])) as Record<string, boolean>
  for (const a of activas) e[a] = true
  return e as unknown as EstadoModalesCaja
}

describe('modalesCaja: bandera `notas` (RN-15, RF-91)', () => {
  it('está entre las banderas', () => {
    expect(BANDERAS_MODAL as readonly string[]).toContain('notas')
  })
  it('con el modal abierto: hay modal, el modo es Modal y la lectura se ignora con error', () => {
    const e = estado('notas')
    expect(hayModalAbierto(e)).toBe(true)
    expect(hayModalSinConsultor(e)).toBe(true)
    expect(tipoModalCaja(e)).toBe('ignorar')
    expect(bloqueoDeLectura(e)).toBe('modal')
  })
  it('Esc la cierra', () => {
    expect(modalActivo(estado('notas'), 'cancelar')).toBe('notas')
  })
  it('sin la bandera nada cambia', () => {
    const e = estado()
    expect(hayModalAbierto(e)).toBe(false)
    expect(tipoModalCaja(e)).toBeNull()
    expect(bloqueoDeLectura(e)).toBeNull()
  })
})
