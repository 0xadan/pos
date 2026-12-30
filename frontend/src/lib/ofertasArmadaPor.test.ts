// RF-99, RN-30, CP-126 (T-AND1-04): un borrador armado desde el celular dice quién lo armó.
import { describe, expect, it } from 'vitest'
import fixture from './fixtures/oferta.json'
import { mapearOferta } from './ofertasApi'
import { textoArmadaPor } from './ofertasVista'

describe('armada_por', () => {
  it('se mapea; null o ausente no deja la clave', () => {
    expect(mapearOferta({ ...fixture.oferta, armada_por: 'Marta' }).armadaPor).toBe('Marta')
    expect(mapearOferta({ ...fixture.oferta, armada_por: null }).armadaPor).toBeUndefined()
    expect(mapearOferta(fixture.oferta).armadaPor).toBeUndefined()
  })

  it('solo en un borrador que no es del Dueño', () => {
    expect(textoArmadaPor({ estado: 'BORRADOR', armadaPor: 'Marta' }, 'Carlos')).toBe('La armó Marta')
    expect(textoArmadaPor({ estado: 'BORRADOR', armadaPor: 'Carlos' }, 'Carlos')).toBeNull()
    expect(textoArmadaPor({ estado: 'ACTIVA', armadaPor: 'Marta' }, 'Carlos')).toBeNull()
    expect(textoArmadaPor({ estado: 'BORRADOR' }, 'Carlos')).toBeNull()
  })
})
