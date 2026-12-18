// T-DIS-09 (propuestas 0053 y 0056): Informe de control, Rentabilidad, Mermas y Asistente ya no son modales de la
// caja: viven en Gestión (#/informes, #/asistente). La caja no tiene sus banderas ni el destino de lectura de «Dar de baja».
import { describe, expect, it } from 'vitest'
import { BANDERAS_MODAL } from './modalesCaja'

describe('modalesCaja: lo que salió de la caja', () => {
  it('no hay banderas de informe de control, rentabilidad, mermas ni asistente', () => {
    for (const b of ['informeControl', 'rentabilidad', 'asistente', 'mermas', 'mermaBaja']) expect(BANDERAS_MODAL as readonly string[]).not.toContain(b)
  })
  it('el informe de ventas (Alt+Z, CP-42) sigue siendo modal de la caja', () => {
    expect(BANDERAS_MODAL as readonly string[]).toContain('informe')
  })
})
