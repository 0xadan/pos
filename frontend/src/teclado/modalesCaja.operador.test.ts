// RN-15, RF-32, HU-03 (@PC-4), T-PC4-02 tanda 1: bandera nueva `operador` de teclado/modalesCaja (ModalOperador, tecla U).
// Contrato: BANDERAS_MODAL suma 'operador' (bloqueo: 'modal', tipo: 'ignorar', Esc y Enter actúan sobre ella,
// cuenta en «hay otro modal además del consultor»). La lectura del lector se ignora con sonido de error.
// Aparte de modalesCaja.test.ts (que compara las 21 banderas históricas con el oráculo de T-DIS-01).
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

describe('modalesCaja: bandera `operador` (RN-15, RF-32)', () => {
  it('está entre las banderas', () => {
    expect(BANDERAS_MODAL as readonly string[]).toContain('operador')
  })
  it('con el modal abierto: hay modal, el modo es Modal y la lectura se ignora con error', () => {
    const e = estado('operador')
    expect(hayModalAbierto(e)).toBe(true)
    expect(hayModalSinConsultor(e)).toBe(true)
    expect(tipoModalCaja(e)).toBe('ignorar')
    expect(bloqueoDeLectura(e)).toBe('modal')
  })
  it('Esc y Enter actúan sobre él', () => {
    const e = estado('operador')
    expect(modalActivo(e, 'cancelar')).toBe('operador')
    expect(modalActivo(e, 'confirmar')).toBe('operador')
  })
  it('sin la bandera nada cambia: ni modal ni bloqueo', () => {
    const e = estado()
    expect(hayModalAbierto(e)).toBe(false)
    expect(tipoModalCaja(e)).toBeNull()
    expect(bloqueoDeLectura(e)).toBeNull()
    expect(modalActivo(e, 'cancelar')).toBeNull()
  })
})
