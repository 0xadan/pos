// RN-15, RF-82, RN-24 (@PC-5 HU-23), T-PC5-10: bandera `asistente` (Asistente, menú Otros).
import { describe, expect, it } from 'vitest'
import { BANDERAS_MODAL, bloqueoDeLectura, hayModalAbierto, modalActivo, tipoModalCaja, type EstadoModalesCaja } from './modalesCaja'

function estado(...activas: string[]): EstadoModalesCaja {
  const e = Object.fromEntries(BANDERAS_MODAL.map((b) => [b, false])) as Record<string, boolean>
  for (const a of activas) e[a] = true
  return e as unknown as EstadoModalesCaja
}

describe('modalesCaja: bandera `asistente`', () => {
  it('abierto hay modal, modo Modal y la lectura se ignora con error', () => {
    const e = estado('asistente')
    expect(BANDERAS_MODAL as readonly string[]).toContain('asistente')
    expect(hayModalAbierto(e)).toBe(true)
    expect(tipoModalCaja(e)).toBe('ignorar')
    expect(bloqueoDeLectura(e)).toBe('modal')
  })
  it('Esc y Enter actúan sobre él', () => {
    expect(modalActivo(estado('asistente'), 'cancelar')).toBe('asistente')
    expect(modalActivo(estado('asistente'), 'confirmar')).toBe('asistente')
  })
})
