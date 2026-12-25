// RF-20, RN-22 (auditoría M4): lo contado en el Cierre Z se conserva solo dentro de su turno.
import { describe, expect, it } from 'vitest'
import { crearConteoCierre, type BorradorCierre } from './conteoCierre'

const borrador: BorradorCierre = {
  soloTotal: false,
  textos: { b10000: '1', monedas: '9500' },
  textoTotal: '',
  nota: 'Faltó cambio',
  lotes: { '3:12': { textoDeclarado: '1500', conciliado: true, esperadoCentavos: 150_000 } },
  lotesAbiertos: { '3:12': true },
}

describe('conteoCierre', () => {
  it('devuelve lo guardado en el mismo turno, las veces que haga falta', () => {
    const c = crearConteoCierre()
    expect(c.recuperar(7)).toBeNull()
    c.guardar(7, borrador)
    expect(c.recuperar(7)).toEqual(borrador)
    expect(c.recuperar(7)).toEqual(borrador)
  })

  it('al cambiar de turno se descarta, aunque se vuelva a preguntar por el anterior', () => {
    const c = crearConteoCierre()
    c.guardar(7, borrador)
    expect(c.recuperar(8)).toBeNull()
    expect(c.recuperar(7)).toBeNull()
  })

  it('al cerrar el Z se limpia', () => {
    const c = crearConteoCierre()
    c.guardar(7, borrador)
    c.limpiar()
    expect(c.recuperar(7)).toBeNull()
  })
})
