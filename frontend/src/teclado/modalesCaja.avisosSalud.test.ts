// RN-15, RF-75 (@PC-4 HU-19), T-PC4-04 tanda 3: bandera `avisosSalud` (lista «Ver los N» de la banda de la caja).
import { describe, expect, it } from 'vitest'
import { BANDERAS_MODAL, bloqueoDeLectura, hayModalAbierto, modalActivo, tipoModalCaja, type EstadoModalesCaja } from './modalesCaja'

function estado(...activas: string[]): EstadoModalesCaja {
  const e = Object.fromEntries(BANDERAS_MODAL.map((b) => [b, false])) as Record<string, boolean>
  for (const a of activas) e[a] = true
  return e as unknown as EstadoModalesCaja
}

describe('modalesCaja: bandera `avisosSalud`', () => {
  it('con la lista abierta hay modal, modo Modal y la lectura se ignora con error', () => {
    const e = estado('avisosSalud')
    expect(BANDERAS_MODAL as readonly string[]).toContain('avisosSalud')
    expect(hayModalAbierto(e)).toBe(true)
    expect(tipoModalCaja(e)).toBe('ignorar')
    expect(bloqueoDeLectura(e)).toBe('modal')
  })
  it('Esc y Enter la cierran', () => {
    expect(modalActivo(estado('avisosSalud'), 'cancelar')).toBe('avisosSalud')
    expect(modalActivo(estado('avisosSalud'), 'confirmar')).toBe('avisosSalud')
  })
  it('la PIN encima de ella manda', () => {
    expect(modalActivo(estado('avisosSalud', 'pin'), 'cancelar')).toBe('pin')
  })
})
