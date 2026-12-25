// RF-16 (ADR 0068, plan T-PC5-03): tabla de estados del modal «Cartel» y cuenta del lote.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import type { Cartel, Partes } from './cartelesApi'
import {
  cargaConError,
  cartelesDelLote,
  clasificarErrorImprimir,
  elegirMedio,
  elegirModelo,
  elegirPorHoja,
  MAX_COPIAS,
  orientacionDe,
  pieDeCartel,
  puedeImprimir,
  puedeRestarCopia,
  puedeSumarCopia,
  mensajeLoteParcial,
  rearmar,
  restarCopia,
  seleccionInicial,
  sumarCopia,
  textoImprimirLote,
  type CargaCartel,
} from './cartelesModal'

function partes(extra: Partial<Partes> = {}): Partes {
  return {
    oferta_id: 5,
    version: '0123456789abcdef',
    tipo: 'CANTIDAD',
    estado: 'ACTIVA',
    vigente_ahora: true,
    titulo: 'Coca-Cola',
    banda: 'LLEVANDO 3',
    comercio: 'Almacén',
    productos: [],
    precio_centavos: 420000,
    antes_centavos: 450000,
    ahorro_centavos: 30000,
    porcentaje: 6,
    cada_una_centavos: 140000,
    condicion: null,
    descuento_centavos: null,
    descuento_pb: null,
    precio_unidad: null,
    vigencia: { desde: '2026-12-14T03:00:00Z', hasta: '2026-12-20T03:00:00Z', dias: 6, dias_semana: [], solo_hoy: false, texto: '' },
    modelos: {
      vertical: ['precio_gigante', 'semana', 'estrella'],
      horizontal: ['precio_gigante', 'semana', 'estrella'],
      tira: [],
      a4: ['precio', 'fiambreria'],
    },
    ...extra,
  }
}

const CRUZADA = partes({ oferta_id: 7, tipo: 'CRUZADA', modelos: { vertical: [], horizontal: [], tira: [], a4: ['condicion'] } })
const err = (estado: number, codigo: string, mensaje: string) => new ErrorApi(codigo, mensaje, estado)
const cartel = (extra: Partial<Cartel>): Cartel => ({ id: 1, oferta_id: 5, version: 'x', descripcion: '', copias: 1, alto_px: 880, estado: 'IMPRESA', puede_haber_salido: false, impresa_en: null, created_at: '', ...extra })

describe('carga', () => {
  it('404 → «Esa oferta no existe.», sin Reintentar', () => {
    expect(cargaConError(err(404, 'no_existe', 'x'))).toEqual({ estado: 'error', mensaje: 'Esa oferta no existe.', reintentar: false })
  })
  it('500 → «Algo falló. Probá de nuevo.» con Reintentar', () => {
    expect(cargaConError(err(500, 'error_interno', 'raro'))).toEqual({ estado: 'error', mensaje: 'Algo falló. Probá de nuevo.', reintentar: true })
  })
  it('sin red → mensaje genérico con Reintentar', () => {
    expect(cargaConError(new Error('boom'))).toMatchObject({ estado: 'error', reintentar: true })
  })
})

describe('errores al imprimir', () => {
  it('oferta_no_imprimible apaga Imprimir con el mensaje del backend', () => {
    expect(clasificarErrorImprimir(err(409, 'oferta_no_imprimible', 'Esa oferta no está activa o ya venció.'))).toEqual({
      mensaje: 'Esa oferta no está activa o ya venció.',
      apagaImprimir: true,
      rearmar: false,
    })
  })
  it('403 sin_permiso apaga Imprimir', () => {
    expect(clasificarErrorImprimir(err(403, 'sin_permiso', 'Esto lo puede hacer solo el Dueño.'))).toMatchObject({ apagaImprimir: true, mensaje: 'Esto lo puede hacer solo el Dueño.' })
  })
  it('cola_llena no apaga', () => {
    expect(clasificarErrorImprimir(err(409, 'cola_llena', 'Hay 20 carteles en la cola. Imprimí o descartá alguno.'))).toEqual({
      mensaje: 'Hay 20 carteles en la cola. Imprimí o descartá alguno.',
      apagaImprimir: false,
      rearmar: false,
    })
  })
  it('cartel_desactualizado: texto propio, rearma y no apaga', () => {
    expect(clasificarErrorImprimir(err(409, 'cartel_desactualizado', 'otro texto'))).toEqual({ mensaje: 'La oferta cambió. Revisá el cartel.', apagaImprimir: false, rearmar: true })
  })
  it('imagen_*, datos_invalidos, 413 y 500 no apagan', () => {
    for (const e of [err(400, 'imagen_invalida', 'La imagen no sirve.'), err(400, 'datos_invalidos', 'Datos.'), err(413, 'demasiado_grande', 'Pesa mucho.'), err(500, 'error_interno', 'x')]) {
      expect(clasificarErrorImprimir(e).apagaImprimir).toBe(false)
    }
  })
  it('404 al imprimir: la oferta ya no existe y apaga', () => {
    expect(clasificarErrorImprimir(err(404, 'no_existe', 'x'))).toMatchObject({ mensaje: 'Esa oferta no existe.', apagaImprimir: true })
  })
})

describe('pie y botón', () => {
  it('IMPRESA → impreso; PENDIENTE → en cola con «La impresora no responde.»', () => {
    expect(pieDeCartel(cartel({ estado: 'IMPRESA' }))).toEqual({ tipo: 'impreso' })
    expect(pieDeCartel(cartel({ estado: 'PENDIENTE', mensaje: 'x' }))).toEqual({ tipo: 'en_cola', mensaje: 'La impresora no responde.' })
  })
  it('Imprimir se prende solo con la oferta cargada, sin apagar, sin pedido en vuelo y con tamaño válido', () => {
    const listo: CargaCartel = { estado: 'listo', partes: partes() }
    const base = { carga: listo, apagado: false, ocupado: false, errorTamano: null }
    expect(puedeImprimir(base)).toBe(true)
    expect(puedeImprimir({ ...base, carga: { estado: 'cargando' } })).toBe(false)
    expect(puedeImprimir({ ...base, carga: cargaConError(err(404, 'x', 'x')) })).toBe(false)
    expect(puedeImprimir({ ...base, apagado: true })).toBe(false)
    expect(puedeImprimir({ ...base, ocupado: true })).toBe(false)
    expect(puedeImprimir({ ...base, errorTamano: 'El cartel es demasiado largo.' })).toBe(false)
  })
})

describe('copias', () => {
  it('de 1 a 10, con − y + apagados en los topes', () => {
    expect(restarCopia(1)).toBe(1)
    expect(sumarCopia(MAX_COPIAS)).toBe(10)
    expect(puedeRestarCopia(1)).toBe(false)
    expect(puedeSumarCopia(1)).toBe(true)
    expect(puedeSumarCopia(10)).toBe(false)
    expect(puedeRestarCopia(10)).toBe(true)
    expect(sumarCopia(9)).toBe(10)
  })
})

describe('selección y rearmado', () => {
  const almacen = null
  it('abre en Mostrador con el primer modelo', () => {
    expect(seleccionInicial(partes(), almacen)).toMatchObject({ medio: 'mostrador', modelo: 'precio_gigante', copias: 1, porHoja: 1 })
  })
  it('cambiar de medio y de por hoja ajusta lo que depende', () => {
    let s = seleccionInicial(partes(), almacen)
    s = elegirMedio(s, partes(), 'vidriera', almacen)
    expect(s).toMatchObject({ medio: 'vidriera', modelo: 'precio' })
    s = elegirPorHoja(s, partes(), 2)
    expect(orientacionDe(s)).toBe('horizontal')
    s = elegirModelo(s, partes(), 'fiambreria')
    expect(orientacionDe(s)).toBe('vertical')
    expect(elegirPorHoja(s, partes(), 4).porHoja).toBe(4)
  })
  it('un medio sin modelos no se puede elegir', () => {
    const s = seleccionInicial(CRUZADA, almacen)
    expect(s.medio).toBe('vidriera')
    expect(elegirMedio(s, CRUZADA, 'mostrador', almacen).medio).toBe('vidriera')
  })
  it('desactualizado: con las partes nuevas se conserva lo elegido si sirve y se pierde si no', () => {
    let s = elegirModelo(seleccionInicial(partes(), almacen), partes(), 'estrella')
    s = { ...s, copias: 3 }
    const nuevas = partes({ version: 'fedcba9876543210', modelos: { vertical: ['precio_gigante', 'semana'], horizontal: [], tira: [], a4: ['precio'] } })
    const r = rearmar(s, nuevas, almacen)
    expect(r).toMatchObject({ medio: 'mostrador', modelo: 'precio_gigante', copias: 3 })
    const sinMostrador = rearmar(s, partes({ modelos: { vertical: [], horizontal: ['semana'], tira: [], a4: [] } }), almacen)
    expect(sinMostrador).toMatchObject({ medio: 'gondola', modelo: 'semana' })
  })
  it('desactualizado: un modelo que no es el inicial se conserva si sigue sirviendo', () => {
    const s = { ...elegirModelo(seleccionInicial(partes(), almacen), partes(), 'estrella'), copias: 2 }
    expect(s.modelo).toBe('estrella')
    const r = rearmar(s, partes({ version: 'fedcba9876543210' }), almacen)
    expect(r).toMatchObject({ medio: 'mostrador', modelo: 'estrella', copias: 2 })
  })
  it('lote cortado en el medio: «Salieron 2 de 3.» antes del motivo; si no salió ninguno, solo el motivo', () => {
    expect(mensajeLoteParcial(2, 3, 'La impresora no responde.')).toBe('Salieron 2 de 3. La impresora no responde.')
    expect(mensajeLoteParcial(0, 3, 'Algo falló.')).toBe('Algo falló.')
  })
  it('sin ahorro nuevo, Destacar vuelve a precio', () => {
    const s = { ...seleccionInicial(partes(), almacen), destacar: 'ahorro' as const }
    expect(rearmar(s, partes({ ahorro_centavos: null }), almacen).destacar).toBe('precio')
  })
})

describe('lote', () => {
  const ahora = new Date('2026-12-16T12:00:00Z')
  const tres = [partes({ oferta_id: 1 }), CRUZADA, partes({ oferta_id: 2 })]
  it('3 con una CRUZADA en Mostrador → «Imprimir 2 carteles»', () => {
    const r = cartelesDelLote(tres, 'mostrador', ahora)
    expect(r.salen).toHaveLength(2)
    expect(r.salteadas).toBe(1)
    expect(textoImprimirLote(r.salen.length)).toBe('Imprimir 2 carteles')
  })
  it('en Vidriera salen las 3 → «Imprimir 3 carteles»', () => {
    const r = cartelesDelLote(tres, 'vidriera', ahora)
    expect(textoImprimirLote(r.salen.length)).toBe('Imprimir 3 carteles')
  })
  it('una vencida o inactiva se saltea', () => {
    const vencida = partes({ oferta_id: 3, vigencia: { ...partes().vigencia, hasta: '2026-12-15T03:00:00Z' } })
    const pausada = partes({ oferta_id: 4, estado: 'PAUSADA' })
    expect(cartelesDelLote([vencida, pausada, partes()], 'vidriera', ahora).salen).toHaveLength(1)
  })
  it('textos: uno solo y ninguno', () => {
    expect(textoImprimirLote(1)).toBe('Imprimir 1 cartel')
    expect(textoImprimirLote(0)).toBe('Imprimir carteles')
  })
})
