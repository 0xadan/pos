// T-PC5-12 tanda 1: lógica pura de combos sugeridos. RF-85, RN-25, RN-17, HU-11 @PC-5, CP-61.
import { describe, expect, it } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import {
  accionSugerencia,
  claveSugerencia,
  cuerpoAceptar,
  encabezadoTickets,
  errorAceptar,
  insignias,
  pideRefrescar,
  textoBorradorCreado,
  textoFrecuencia,
  textoFrecuenciaSugerencia,
  textoMaximo,
  textoPropuesto,
  textoTickets,
} from './combos'
import { mapearSugerencias, type Sugerencia } from './combosApi'
import fixture from './fixtures/combos.json'

const filas = mapearSugerencias(fixture).sugerencias
const sinCreadas = new Map<string, number>()
const con = (s: Sugerencia, c: Partial<Sugerencia>): Sugerencia => ({ ...s, ...c })

describe('combos: textos de la fila (RF-85, HU-11)', () => {
  it('120/35 da «35 de 120» y «29,2 %»', () => {
    expect(textoTickets(filas[0].ticketsGrupo, filas[0].ticketsDisparadores)).toBe('35 de 120')
    expect(textoFrecuenciaSugerencia(filas[0])).toBe('29,2 %')
  })
  it('las 7 filas del dibujo', () => {
    expect(filas.map((s) => textoFrecuenciaSugerencia(s))).toEqual(['29,2 %', '7,5 %', '14,7 %', '27,3 %', '6,1 %', '6,7 %', '5,4 %'])
    expect(filas.map(textoMaximo)).toEqual(['$420', '$1.150', '$180', '$360', '$240', '$0', '$130'])
    expect(filas.map(textoPropuesto)).toEqual(['$210', '$575', '$90', '$90', '$120', '—', '$65'])
  })
  it('frecuencia: la décima es mitad lejos de cero, con aritmética entera', () => {
    expect(textoFrecuencia(2916)).toBe('29,2 %')
    expect(textoFrecuencia(752)).toBe('7,5 %')
    expect(textoFrecuencia(666)).toBe('6,7 %')
    expect(textoFrecuencia(536)).toBe('5,4 %')
    expect(textoFrecuencia(0)).toBe('0,0 %')
    expect(textoFrecuencia(10000)).toBe('100,0 %')
    expect(textoFrecuencia(5)).toBe('0,1 %')
    expect(textoFrecuencia(4)).toBe('0,0 %')
  })
  it('nunca «100,0 %» si el grupo tuvo menos tickets que los disparadores (tope «99,9 %»)', () => {
    expect(textoFrecuencia(9996, 999, 1000)).toBe('99,9 %')
    expect(textoFrecuencia(10000, 1000, 1000)).toBe('100,0 %')
  })
  it('tickets con miles con punto', () => {
    expect(textoTickets(1234, 5678)).toBe('1.234 de 5.678')
  })
  it('«Tickets · 90 días» y 90 por defecto', () => {
    expect(encabezadoTickets()).toBe('Tickets · 90 días')
    expect(encabezadoTickets(60)).toBe('Tickets · 60 días')
  })
  it('textoPropuesto(0) es «—»; el máximo seguro siempre lleva importe', () => {
    expect(textoPropuesto(filas[5])).toBe('—')
    expect(textoMaximo(filas[5])).toBe('$0')
  })
})

describe('combos: acción de la fila (RF-85, RN-25)', () => {
  it('precedencia: existente > solapa > sin margen > crear', () => {
    expect(accionSugerencia(filas[0], sinCreadas)).toEqual({ tipo: 'crear' })
    expect(accionSugerencia(filas[2], sinCreadas)).toEqual({ tipo: 'ver', id: 7 })
    expect(accionSugerencia(filas[4], sinCreadas)).toEqual({ tipo: 'ver', id: 9 })
    expect(accionSugerencia(filas[5], sinCreadas)).toEqual({ tipo: 'sin-margen' })
    expect(accionSugerencia(con(filas[2], { ofertaExistenteId: 4 }), sinCreadas)).toEqual({ tipo: 'ver', id: 4 })
    expect(accionSugerencia(con(filas[0], { aceptable: false }), sinCreadas)).toEqual({ tipo: 'sin-margen' })
    expect(accionSugerencia(con(filas[0], { descuentoPropuestoCentavos: 0 }), sinCreadas)).toEqual({ tipo: 'sin-margen' })
  })
  it('una creada en esta pantalla gana a todo', () => {
    const creadas = new Map([[claveSugerencia(filas[2]), 99]])
    expect(accionSugerencia(filas[2], creadas)).toEqual({ tipo: 'ver', id: 99 })
    expect(accionSugerencia(filas[5], new Map([[claveSugerencia(filas[5]), 5]]))).toEqual({ tipo: 'ver', id: 5 })
  })
  it('claveSugerencia ordena los disparadores', () => {
    expect(claveSugerencia(filas[0])).toBe('3,4>5')
    expect(claveSugerencia({ disparadores: [filas[0].disparadores[1], filas[0].disparadores[0]], complemento: filas[0].complemento })).toBe('3,4>5')
  })
})

describe('combos: insignias (RF-85, RN-17)', () => {
  it('solapada: «Ya está en otra oferta»; costo estimado: «Costo estimado»', () => {
    expect(insignias(filas[2])).toEqual([{ tono: 'aviso', texto: 'Ya está en otra oferta' }])
    expect(insignias(filas[3])).toEqual([{ tono: 'neutra', texto: 'Costo estimado' }])
    expect(insignias(filas[0])).toEqual([])
  })
  it('las dos a la vez, en ese orden; nunca la frase aviso', () => {
    const r = insignias(con(filas[2], { costoEstimado: true }))
    expect(r.map((i) => i.texto)).toEqual(['Ya está en otra oferta', 'Costo estimado'])
    expect(r.map((i) => i.texto).join(' ')).not.toContain('Combo mate')
  })
  it('con oferta existente o creada acá no sale «Ya está en otra oferta»', () => {
    expect(insignias(con(filas[2], { ofertaExistenteId: 4 }))).toEqual([])
    expect(insignias(filas[2], new Map([[claveSugerencia(filas[2]), 8]]))).toEqual([])
  })
})

describe('combos: cuerpo y errores del aceptar (RF-85, CP-61)', () => {
  it('el cuerpo lleva solo ids, en el orden de la sugerencia', () => {
    expect(cuerpoAceptar(filas[0])).toEqual({ disparadores: [3, 4], complemento_id: 5 })
  })
  it('los códigos del contrato van tal cual; vencida lleva «Actualizar»', () => {
    const e = (codigo: string, mensaje: string, estado = 409) => new ErrorApi(codigo, mensaje, estado)
    expect(errorAceptar(e('sugerencia_vencida', 'Esa sugerencia ya no sale de las ventas.'))).toMatchObject({ texto: 'Esa sugerencia ya no sale de las ventas.', actualizar: true })
    for (const [c, m, est] of [
      ['sugerencia_ya_aceptada', 'Ya hay un borrador de ese combo.', 409],
      ['oferta_solapada', 'Ya está en otra oferta.', 409],
      ['sin_margen', 'Sin margen para ese combo.', 409],
      ['datos_invalidos', 'Los datos no sirven.', 400],
    ] as const) {
      expect(errorAceptar(e(c, m, est))).toEqual({ texto: m, actualizar: false, codigo: c })
    }
  })
  it('sin conexión y error raro', () => {
    expect(errorAceptar(new ErrorApi('sin_conexion', 'x', 0)).texto).toBe(MENSAJE_SIN_CONEXION)
    expect(errorAceptar(new ErrorApi('error_interno', 'x', 500)).texto).toBe(MENSAJE_GENERICO)
    expect(errorAceptar(new Error('boom')).texto).toBe(MENSAJE_GENERICO)
  })
  it('se vuelve a pedir la lista tras sin conexión y todo 409', () => {
    expect(pideRefrescar('sin_conexion', 0)).toBe(true)
    expect(pideRefrescar('oferta_solapada', 409)).toBe(true)
    expect(pideRefrescar('datos_invalidos', 400)).toBe(false)
  })
})

describe('combos: aviso del 201 (condición 4)', () => {
  const creada = (d: number | null, est = false) => ({ descuentoCentavos: d, evaluacion: { costoEstimado: est } })
  it('muestra el descuento de la oferta creada', () => {
    expect(textoBorradorCreado(filas[0], creada(21000))).toEqual({ texto: 'Borrador creado.', resto: 'Descuento $210.' })
  })
  it('avisa si difiere del de la fila o si pasó a costo estimado', () => {
    expect(textoBorradorCreado(filas[0], creada(20000)).resto).toBe('Descuento $200. No es el de la lista ($210): se recalculó.')
    expect(textoBorradorCreado(filas[0], creada(21000, true)).resto).toBe('Descuento $210. Pasó a costo estimado.')
    expect(textoBorradorCreado(filas[0], creada(null))).toEqual({ texto: 'Borrador creado.' })
  })
})
