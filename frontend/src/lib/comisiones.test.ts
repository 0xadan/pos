// T-PC5-06 tanda 2: conversión % ↔ puntos básicos y textos de las comisiones. RN-26, RN-21, RN-15.
import { describe, expect, it } from 'vitest'
import {
  campoDeError,
  filaGuardadaDe,
  cuotasParaEnviar,
  entradaComisionPermitida,
  fechaCorta,
  fechaHoraCorta,
  medioInicial,
  motivoPin,
  ordenarHistorial,
  ordenarVigentes,
  parsearComision,
  textoInformada,
  textoMedio,
  textoPb,
} from './comisiones'
import type { Comision, ComisionInformada } from './comisionesApi'

const ok = (pb: number) => ({ tipo: 'ok', pb })
const RANGO = { tipo: 'error', mensaje: 'La comisión va de 0 % a 100 %.' }

describe('parsearComision (RN-26)', () => {
  it.each([
    ['0,99', 99],
    ['0.99', 99],
    ['22,5', 2250],
    ['15', 1500],
    [' 1,5 ', 150],
    ['0', 0],
    ['100', 10000],
    ['100,00', 10000],
    ['0,9', 90],
    ['0,09', 9],
    ['5,', 500],
  ])('«%s» da %i pb', (texto, pb) => expect(parsearComision(texto)).toEqual(ok(pb)))
  it.each(['100,01', '150'])('«%s» da error de rango', (t) => expect(parsearComision(t)).toEqual(RANGO))
  it('vacío', () => expect(parsearComision('')).toEqual({ tipo: 'vacio' }))
  it('lo que no se entiende da el mismo error', () => expect(parsearComision('abc')).toEqual(RANGO))
})

describe('entradaComisionPermitida', () => {
  it.each(['', '0', '0,99', '0.99', '15', '100', '5,', '22,5', ' 1,5 '])('acepta «%s»', (t) => expect(entradaComisionPermitida(t)).toBe(true))
  it.each(['0,999', '1.234,5', '-1', 'abc', ',5', ',', '.', '1000', '1,2,3'])('rechaza «%s»', (t) => expect(entradaComisionPermitida(t)).toBe(false))
})

describe('textoPb', () => {
  it.each([
    [99, '0,99 %'],
    [80, '0,8 %'],
    [1500, '15 %'],
    [0, '0 %'],
    [2937, '29,37 %'],
    [-150, '− 1,5 %'],
    [10000, '100 %'],
  ])('%i da «%s»', (pb, t) => expect(textoPb(pb)).toBe(t))
  it('va y vuelve', () => {
    for (const pb of [0, 1, 80, 99, 1500, 2250, 9999, 10000]) expect(parsearComision(textoPb(pb).replace(' %', ''))).toEqual(ok(pb))
  })
})

describe('cuotasParaEnviar', () => {
  it.each([['', null], ['1', null], ['6', 6], ['99', 99], ['2', 2]])('Tarjeta «%s»', (t, n) => expect(cuotasParaEnviar('TARJETA', t)).toEqual({ tipo: 'ok', cuotas: n }))
  it.each(['0', '100', '1,5', 'x'])('Tarjeta «%s» da error', (t) => expect(cuotasParaEnviar('TARJETA', t)).toEqual({ tipo: 'error', mensaje: 'Las cuotas van de 1 a 99.' }))
  it('fuera de Tarjeta, null', () => expect(cuotasParaEnviar('QR', '6')).toEqual({ tipo: 'ok', cuotas: null }))
})

describe('campoDeError', () => {
  it.each([
    ['Elegí Transferencia, QR o Tarjeta.', 'medio'],
    ['Las cuotas solo van con Tarjeta.', 'cuotas'],
    ['Las cuotas van de 1 a 99.', 'cuotas'],
    ['La comisión va de 0 % a 100 %.', 'comision'],
    ['Esa fecha no es válida.', 'fecha'],
    ['Ya hay una comisión cargada: la nueva rige desde hoy o más adelante.', 'fecha'],
    ['Esa cuenta está dada de baja.', 'general'],
    ['No encontramos esa cuenta de cobro.', 'general'],
    ['Algo falló. Probá de nuevo.', 'general'],
  ])('«%s» va a %s', (m, c) => expect(campoDeError(m)).toBe(c))
})

function fila(id: number, medio: Comision['medio'], cuotas: number | null, createdAt = '2026-11-01T12:00:00Z'): Comision {
  return { id, medio, cuotas, comisionPb: 100, vigenteDesde: '2026-11-01T03:00:00Z', usuarioId: 1, createdAt }
}

describe('listas', () => {
  it('textoMedio', () => {
    expect(textoMedio('TRANSFERENCIA', null)).toBe('Transferencia')
    expect(textoMedio('QR', null)).toBe('QR')
    expect(textoMedio('TARJETA', null)).toBe('Tarjeta · 1 pago')
    expect(textoMedio('TARJETA', 1)).toBe('Tarjeta · 1 pago')
    expect(textoMedio('TARJETA', 6)).toBe('Tarjeta · 6 cuotas')
  })
  it('ordenarVigentes: medio y cuotas', () => {
    const r = ordenarVigentes([fila(1, 'TARJETA', 3), fila(2, 'QR', null), fila(3, 'TARJETA', null), fila(4, 'TRANSFERENCIA', null)])
    expect(r.map((f) => f.id)).toEqual([4, 2, 3, 1])
  })
  it('ordenarHistorial: del más nuevo al más viejo', () => {
    const r = ordenarHistorial([fila(1, 'QR', null, '2026-11-01T12:00:00Z'), fila(2, 'QR', null, '2026-11-28T13:14:00Z'), fila(3, 'QR', null, '2026-11-01T12:00:00Z')])
    expect(r.map((f) => f.id)).toEqual([2, 3, 1])
  })
  it('medioInicial', () => {
    expect(medioInicial({ admiteTransferencia: true, admiteQr: true, admiteTarjeta: true })).toBe('TRANSFERENCIA')
    expect(medioInicial({ admiteTransferencia: false, admiteQr: true, admiteTarjeta: true })).toBe('QR')
    expect(medioInicial({ admiteTransferencia: false, admiteQr: false, admiteTarjeta: true })).toBe('TARJETA')
    expect(medioInicial({ admiteTransferencia: false, admiteQr: false, admiteTarjeta: false })).toBe('TRANSFERENCIA')
  })
})

describe('fechas en Buenos Aires', () => {
  it('fechaCorta', () => {
    expect(fechaCorta('2026-12-01')).toBe('01/12/2026')
    expect(fechaCorta('2026-12-01T03:00:00Z')).toBe('01/12/2026')
    expect(fechaCorta('2026-12-01T02:59:00Z')).toBe('30/11/2026')
  })
  it('fechaHoraCorta', () => expect(fechaHoraCorta('2026-11-28T13:14:00Z')).toBe('28/11 10:14'))
})

describe('motivoPin (condición 2)', () => {
  it('dice cuenta, medio, porcentaje y fecha', () => {
    expect(motivoPin('Almacén MP', 'QR', null, 99, null)).toEqual({ para: '', que: 'Guardar 0,99 % para QR en Almacén MP desde hoy.' })
    expect(motivoPin('Almacén MP', 'TARJETA', 6, 2250, '2026-12-05').que).toBe('Guardar 22,5 % para Tarjeta, 6 cuotas en Almacén MP desde 05/12/2026.')
  })
})

// RN-26, CP-92 (propuesta 0132): el bloque de arriba de la lista.
describe('textoInformada', () => {
  const qr: ComisionInformada = { medio: 'QR', cuotas: null, pagos: 23, montoCentavos: 23000000, comisionCentavos: 276000, promedioPb: 120, cargadaPb: 80, desde: '2026-12-07T12:00:00.000Z', avisar: true }
  it('dice el promedio, lo cargado y de dónde sale', () => {
    expect(textoInformada(qr)).toEqual({
      titulo: 'En QR te cobran 1,2 % y tenés cargado 0,8 %.',
      detalle: 'Son 23 pagos desde el 07/12/2026: $230.000 cobrados y $2.760 descontados.',
    })
  })
  it('sin comisión cargada', () => {
    expect(textoInformada({ ...qr, medio: 'TRANSFERENCIA', cargadaPb: null }).titulo).toBe('En transferencia te cobran 1,2 % y no tenés cargada la comisión.')
  })
  it('en tarjeta dice las cuotas y recuerda el recargo', () => {
    const t = textoInformada({ ...qr, medio: 'TARJETA', cuotas: 6 })
    expect(t.titulo).toBe('En tarjeta en 6 cuotas te cobran 1,2 % y tenés cargado 0,8 %.')
    expect(t.detalle).toMatch(/ Revisá también el recargo por cuotas\.$/)
    expect(textoInformada({ ...qr, medio: 'TARJETA' }).titulo).toContain('En tarjeta en 1 pago te cobran')
  })
})

// RN-26, RN-21: tras un error de red el alta no se reintenta a ciegas; se mira la lista primero (revisión de pagos, ronda 2).
describe('filaGuardadaDe', () => {
  const fila = (id: number, medio: Comision['medio'], cuotas: number | null, comisionPb: number): Comision => ({
    id, medio, cuotas, comisionPb, vigenteDesde: '2026-12-17T03:00:00Z', usuarioId: 1, createdAt: '2026-12-17T15:00:00Z',
  })
  const antes = new Set([1, 2])
  const nuevo = { medio: 'QR' as const, cuotas: null, comisionPb: 99 }
  it('encuentra la fila nueva igual a la pedida (en vigentes o historial)', () => {
    expect(filaGuardadaDe(antes, { vigentes: [fila(1, 'QR', null, 99), fila(3, 'QR', null, 99)], historial: [] }, nuevo)?.id).toBe(3)
    expect(filaGuardadaDe(antes, { vigentes: [], historial: [fila(4, 'QR', null, 99)] }, nuevo)?.id).toBe(4)
  })
  it('una fila vieja igual no cuenta', () => {
    expect(filaGuardadaDe(antes, { vigentes: [fila(1, 'QR', null, 99)], historial: [fila(2, 'QR', null, 99)] }, nuevo)).toBeNull()
  })
  it('otro medio, otras cuotas u otro valor no cuentan', () => {
    expect(filaGuardadaDe(antes, { vigentes: [fila(5, 'TARJETA', null, 99)], historial: [] }, nuevo)).toBeNull()
    expect(filaGuardadaDe(antes, { vigentes: [fila(6, 'QR', null, 98)], historial: [] }, nuevo)).toBeNull()
    expect(filaGuardadaDe(antes, { vigentes: [fila(7, 'TARJETA', 3, 99)], historial: [] }, { medio: 'TARJETA', cuotas: 6, comisionPb: 99 })).toBeNull()
  })
  it('cuotas null y 1 son lo mismo (Tarjeta · 1 pago)', () => {
    expect(filaGuardadaDe(antes, { vigentes: [fila(8, 'TARJETA', 1, 150)], historial: [] }, { medio: 'TARJETA', cuotas: null, comisionPb: 150 })?.id).toBe(8)
  })
})
