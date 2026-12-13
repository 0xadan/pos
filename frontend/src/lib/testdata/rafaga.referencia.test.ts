// T-DIS-01 Tanda 0. F6. Verifica la transcripción de la máquina de ráfaga de
// ModalCobro y ModalConsultarVentas. La tabla (CASOS_RAFAGA, en rafaga.casos.ts) se comparte para que
// la Tanda 1 (src/lib/rafaga.test.ts) corra los MISMOS casos contra el módulo
// nuevo. RN-15 ADR-0013 "Ráfaga del lector con el campo ya escrito".
import { describe, expect, it } from 'vitest'
import { alTeclearModal, intentarRestaurarTrasRafaga, maquinaNueva } from './rafaga.referencia'
import { CASOS_RAFAGA } from './rafaga.casos'

type Estado = { campo: string }

describe('rafaga.referencia: máquina de ráfaga de ModalCobro / ModalConsultarVentas (T-DIS-01 F6)', () => {
  it.each(CASOS_RAFAGA)('$nombre', (c) => {
    const m = maquinaNueva<Estado>()
    for (const t of c.teclas) alTeclearModal(m, t, () => ({ campo: t.campoAntes }))
    expect(m.enRafaga).toBe(c.esperado.enRafagaTrasTeclas)
    expect(m.previoALaRafaga?.campo ?? null).toBe(c.esperado.previo)
    // El candidato esperado se anota tras las teclas humanas.
    if (c.esperado.candidato !== undefined) expect(m.candidatoPrevio?.campo ?? null).toBe(c.esperado.candidato)

    const r = intentarRestaurarTrasRafaga(m, c.restaurar.isTrusted, (previo) => c.restaurar.valorCampo === previo.campo)
    expect(r !== null).toBe(c.esperado.restaura)
    if (r !== null) expect(r.campo).toBe(c.esperado.previo)
    expect(m.enRafaga).toBe(c.esperado.enRafagaFinal)
    expect(m.previoALaRafaga?.campo ?? null).toBe(c.esperado.previoFinal)
    expect(m.candidatoPrevio?.campo ?? null).toBe(c.esperado.candidatoFinal)
  })

  it('tras restaurar quedan enRafaga=false, previo y candidato null (tabla de ModalCobro L593-601)', () => {
    const m = maquinaNueva<Estado>()
    alTeclearModal(m, { key: 'a' }, () => ({ campo: '50' }))
    alTeclearModal(m, { key: '1', deRafaga: true }, () => ({ campo: '50a' }))
    expect(intentarRestaurarTrasRafaga(m, false, () => true)).toEqual({ campo: '50' })
    expect(m).toEqual({ enRafaga: false, previoALaRafaga: null, candidatoPrevio: null })
  })
})
