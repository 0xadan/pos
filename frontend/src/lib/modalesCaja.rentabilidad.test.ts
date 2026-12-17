// RN-15, RF-22, RN-26 (@PC-5 HU-12), T-PC5-06: bandera `rentabilidad` (Rentabilidad, menú Otros).
import { describe, expect, it } from 'vitest'
import { BANDERAS_MODAL, bloqueoDeLectura, hayModalAbierto, modalActivo, tipoModalCaja, type EstadoModalesCaja } from './modalesCaja'

function estado(...activas: string[]): EstadoModalesCaja {
  const e = Object.fromEntries(BANDERAS_MODAL.map((b) => [b, false])) as Record<string, boolean>
  for (const a of activas) e[a] = true
  return e as unknown as EstadoModalesCaja
}

describe('modalesCaja: bandera `rentabilidad`', () => {
  it('abierto hay modal, modo Modal y la lectura se ignora con error', () => {
    const e = estado('rentabilidad')
    expect(BANDERAS_MODAL as readonly string[]).toContain('rentabilidad')
    expect(hayModalAbierto(e)).toBe(true)
    expect(tipoModalCaja(e)).toBe('ignorar')
    expect(bloqueoDeLectura(e)).toBe('modal')
  })
  it('Esc y Enter actúan sobre él', () => {
    expect(modalActivo(estado('rentabilidad'), 'cancelar')).toBe('rentabilidad')
    expect(modalActivo(estado('rentabilidad'), 'confirmar')).toBe('rentabilidad')
  })
})
