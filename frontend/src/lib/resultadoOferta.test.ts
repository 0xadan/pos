// T-PC5-12 tanda 1: lógica pura del panel «Resultado». RF-85 b, RN-25, RN-17, RN-26, HU-11 @PC-5.
import { describe, expect, it } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import { mapearResultado, type ResultadoOferta } from './combosApi'
import fixture from './fixtures/resultadoOferta.json'
import { celdaComision, estadoErrorResultado, fichaSinVerificar, pestanaInicial, vistaResultado, type VistaResultado } from './resultadoOferta'

const R = (k: 'parcial' | 'final' | 'bajoPiso' | 'sinComision' | 'estimada' | 'sinVentas'): ResultadoOferta => mapearResultado(fixture[k])
function v(r: ResultadoOferta): VistaResultado {
  const x = vistaResultado(r)
  if ('sinVentas' in x && x.sinVentas === true) throw new Error('se esperaba una vista con datos')
  return x as VistaResultado
}
const fila = (x: VistaResultado, id: string) => x.filas.find((f) => f.id === id)

describe('resultadoOferta: parcial de venta cruzada (RF-85 b, RN-26)', () => {
  const x = v(R('parcial'))
  it('«Va dejando» $10.150, «… Parcial» y sin marcas', () => {
    expect(x).toMatchObject({ rotulo: 'Va dejando', cifra: '$10.150', estado: 'parcial', bajoPiso: false, costoEstimado: false, comisionEstimada: false })
  })
  it('renglones con sus valores exactos', () => {
    expect(x.filas.map((f) => [f.rotulo, f.valor])).toEqual([
      ['Avisos aceptados', '12 de 31'],
      ['Ventas', '12'],
      ['Vendido', '$73.200'],
      ['Costo real', '$62.400'],
      ['Ganancia', '$10.800'],
      ['Margen mínimo', '$9.360'],
      ['Comisiones', '− $650'],
    ])
  })
  it('«Solo el producto ofrecido» con la neta negativa', () => {
    expect(x.soloOfrecido).toBe('− $710')
  })
})

describe('resultadoOferta: final, bajo el piso y sin comisión (RN-25, RN-17)', () => {
  it('final: «La oferta dejó», «Costo estimado» y su renglón', () => {
    const x = v(R('final'))
    expect(x).toMatchObject({ rotulo: 'La oferta dejó', cifra: '$14.150', estado: 'final', costoEstimado: true })
    expect(fila(x, 'costo')?.rotulo).toBe('Costo estimado')
    expect(fila(x, 'comisiones')?.valor).toBe('− $1.050')
  })
  it('bajo el piso: ganancia $13.000 < requerido $19.500', () => {
    const x = v(R('bajoPiso'))
    expect(x.bajoPiso).toBe(true)
    expect(fila(x, 'minimo')?.valor).toBe('$19.500')
    expect(fila(x, 'ganancia')?.valor).toBe('$13.000')
  })
  it('un PRECIO no tiene «Avisos aceptados» ni «Solo el producto ofrecido»', () => {
    const x = v(R('bajoPiso'))
    expect(fila(x, 'avisos')).toBeUndefined()
    expect(x.soloOfrecido).toBeNull()
  })
  it('el aviso de comisión faltante se pasa tal cual', () => {
    expect(v(R('sinComision')).avisos).toEqual(['La cuenta «Almacén MP» no tiene comisión de QR cargada: se toma como cero.'])
  })
})

describe('resultadoOferta: sin ventas y comisión (condiciones 1, 3 y 8)', () => {
  it('sin ventas, sin avisos mostrados y todo en 0: vacío', () => {
    expect(vistaResultado(R('sinVentas'))).toEqual({ sinVentas: true })
  })
  it('0 ventas pero avisos mostrados: panel completo con «0 de N»', () => {
    const j = JSON.parse(JSON.stringify(fixture.sinVentas))
    j.tipo = 'CRUZADA'
    j.avisos_mostrados = 5
    const x = v(mapearResultado(j))
    expect(fila(x, 'avisos')?.valor).toBe('0 de 5')
  })
  it('0 ventas pero comisión distinta de 0 (neta negativa): panel completo', () => {
    const j = JSON.parse(JSON.stringify(fixture.sinVentas))
    j.conjunto.comision_centavos = 5000
    j.conjunto.neta_centavos = -5000
    const x = v(mapearResultado(j))
    expect(x.cifra).toBe('− $50')
  })
  it('0 ventas y solo la neta distinta de 0: panel completo (condición 1)', () => {
    const j = JSON.parse(JSON.stringify(fixture.sinVentas))
    j.conjunto.neta_centavos = 100
    expect(vistaResultado(mapearResultado(j))).not.toEqual({ sinVentas: true })
  })
  it('comisión estimada: «≈» en la cifra, insignia y marca en el renglón', () => {
    const x = v(R('estimada'))
    expect(x.cifra).toBe('≈ $1.800')
    expect(x.comisionEstimada).toBe(true)
    expect(fila(x, 'comisiones')).toMatchObject({ valor: '− $200', estimada: true })
  })
  it('celdaComision: ninguna, estimada y real; «$0» sin avisos y «—» con avisos', () => {
    expect(celdaComision({ comisionCentavos: 0, comisionTipo: 'ninguna' })).toEqual({ texto: '$0', estimada: false })
    expect(celdaComision({ comisionCentavos: 0, comisionTipo: 'ninguna' }, true)).toEqual({ texto: '—', estimada: false })
    expect(celdaComision({ comisionCentavos: 65000, comisionTipo: 'estimada' })).toEqual({ texto: '− $650', estimada: true })
    expect(celdaComision({ comisionCentavos: 65000, comisionTipo: 'real' })).toEqual({ texto: '− $650', estimada: false })
    expect(celdaComision({ comisionCentavos: 0, comisionTipo: 'real' })).toEqual({ texto: '$0', estimada: false })
  })
  it('neta negativa: «− $…»', () => {
    const j = JSON.parse(JSON.stringify(fixture.parcial))
    j.conjunto.neta_centavos = -123456
    expect(v(mapearResultado(j)).cifra).toBe('− $1.234,56')
  })
})

describe('resultadoOferta: pestañas y errores (RF-85 b)', () => {
  it('pestanaInicial: borrador en Simulador; vigente y terminada en Resultado', () => {
    expect(pestanaInicial('BORRADOR')).toBe('simulador')
    expect(pestanaInicial('ACTIVA')).toBe('resultado')
    expect(pestanaInicial('FINALIZADA')).toBe('resultado')
  })
  it('409 oferta_sin_resultado y 404: mensaje tal cual y sin reintentar', () => {
    const m = 'Esa oferta todavía es un borrador: no tiene resultado.'
    expect(estadoErrorResultado(new ErrorApi('oferta_sin_resultado', m, 409))).toEqual({ texto: m, reintentar: false })
    expect(estadoErrorResultado(new ErrorApi('no_existe', 'Esa oferta no existe.', 404))).toEqual({ texto: 'Esa oferta no existe.', reintentar: false })
  })
  it('500, sin conexión y error raro piden reintentar', () => {
    expect(estadoErrorResultado(new ErrorApi('error_interno', 'x', 500))).toEqual({ texto: MENSAJE_GENERICO, reintentar: true })
    expect(estadoErrorResultado(new ErrorApi('sin_conexion', 'x', 0))).toEqual({ texto: MENSAJE_SIN_CONEXION, reintentar: true })
    expect(estadoErrorResultado(new Error('x'))).toEqual({ texto: MENSAJE_GENERICO, reintentar: true })
  })
})

// RF-85 b, condición v2 nº2: si el GET resultado falla o no llegó, una ACTIVA queda bloqueada (falla cerrado).
describe('fichaSinVerificar', () => {
  it('una ACTIVA sin respuesta 200 del resultado queda bloqueada', () => {
    expect(fichaSinVerificar('ACTIVA', false)).toBe(true)
  })
  it('con la respuesta 200 se libera', () => {
    expect(fichaSinVerificar('ACTIVA', true)).toBe(false)
  })
  it('borrador y terminada no dependen del resultado', () => {
    expect(fichaSinVerificar('BORRADOR', false)).toBe(false)
    expect(fichaSinVerificar('FINALIZADA', false)).toBe(false)
  })
})
