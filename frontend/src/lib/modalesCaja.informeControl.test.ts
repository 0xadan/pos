// RN-15, RF-76 (@PC-4 HU-19), T-PC4-05: bandera `informeControl` (Informe de control, menú Otros).
import { describe, expect, it } from 'vitest'
import { BANDERAS_MODAL, bloqueoDeLectura, hayModalAbierto, modalActivo, tipoModalCaja, type EstadoModalesCaja } from './modalesCaja'

function estado(...activas: string[]): EstadoModalesCaja {
  const e = Object.fromEntries(BANDERAS_MODAL.map((b) => [b, false])) as Record<string, boolean>
  for (const a of activas) e[a] = true
  return e as unknown as EstadoModalesCaja
}

describe('modalesCaja: bandera `informeControl`', () => {
  it('abierto hay modal, modo Modal y la lectura se ignora con error', () => {
    const e = estado('informeControl')
    expect(BANDERAS_MODAL as readonly string[]).toContain('informeControl')
    expect(hayModalAbierto(e)).toBe(true)
    expect(tipoModalCaja(e)).toBe('ignorar')
    expect(bloqueoDeLectura(e)).toBe('modal')
  })
  it('Esc y Enter actúan sobre él', () => {
    expect(modalActivo(estado('informeControl'), 'cancelar')).toBe('informeControl')
    expect(modalActivo(estado('informeControl'), 'confirmar')).toBe('informeControl')
  })
})
