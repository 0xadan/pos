// RF-16, ADR 0068 (T-PC6-18): lógica pura de las filas de «Carteles» en Alt+E.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import type { Cartel } from './cartelesApi'
import { AVISO_PUDO_SALIR, accionesFila, estadoCartel, etiquetaChip, textoDetalleFila, textoErrorFila, textoFechaFila, textoPestana } from './colaCarteles'

const BASE: Cartel = {
  id: 1, oferta_id: 5, version: '0123456789abcdef', descripcion: 'Fideos', copias: 2, alto_px: 800,
  estado: 'PENDIENTE', puede_haber_salido: false, impresa_en: null, created_at: '2026-12-17T13:42:00Z',
}
// 17/12/2026 14:00 en Buenos Aires (UTC-3) = 17:00Z.
const AHORA = new Date('2026-12-17T17:00:00Z')

describe('accionesFila', () => {
  it('pendiente: Reintentar y Descartar', () => {
    expect(accionesFila(BASE, null)).toEqual({ reintentar: true, descartar: true })
  })
  it('tras un 409 desactualizado o no imprimible queda solo Descartar', () => {
    expect(accionesFila(BASE, 'cartel_desactualizado')).toEqual({ reintentar: false, descartar: true })
    expect(accionesFila(BASE, 'oferta_no_imprimible')).toEqual({ reintentar: false, descartar: true })
  })
  it('impresos y descartados no llevan botones', () => {
    expect(accionesFila({ ...BASE, estado: 'IMPRESA' }, null)).toEqual({ reintentar: false, descartar: false })
    expect(accionesFila({ ...BASE, estado: 'DESCARTADA' }, null)).toEqual({ reintentar: false, descartar: false })
  })
})

describe('textoFechaFila (hora de Buenos Aires)', () => {
  it('hoy HH:MM', () => expect(textoFechaFila('2026-12-17T13:42:00Z', AHORA)).toBe('hoy 10:42'))
  it('ayer HH:MM', () => expect(textoFechaFila('2026-12-16T21:32:00Z', AHORA)).toBe('ayer 18:32'))
  it('otro día dd/mm HH:MM', () => expect(textoFechaFila('2026-12-12T14:05:00Z', AHORA)).toBe('12/12 11:05'))
  it('cerca de medianoche cuenta el día de Buenos Aires, no el de UTC', () => {
    // 18/12 01:30Z = 17/12 22:30 en Buenos Aires: es hoy.
    expect(textoFechaFila('2026-12-18T01:30:00Z', AHORA)).toBe('hoy 22:30')
  })
})

describe('textoDetalleFila', () => {
  it('1 copia / N copias con la hora de alta', () => {
    expect(textoDetalleFila(BASE, AHORA)).toBe('2 copias · hoy 10:42')
    expect(textoDetalleFila({ ...BASE, copias: 1 }, AHORA)).toBe('1 copia · hoy 10:42')
  })
  it('impresos usan impresa_en', () => {
    expect(textoDetalleFila({ ...BASE, estado: 'IMPRESA', copias: 3, impresa_en: '2026-12-16T21:32:00Z' }, AHORA)).toBe('3 copias · ayer 18:32')
  })
})

describe('textos', () => {
  it('aviso ámbar y chips', () => {
    expect(AVISO_PUDO_SALIR).toBe('Puede haber salido: revisá la impresora.')
    expect(etiquetaChip('PENDIENTE', 3)).toBe('Pendientes · 3')
    expect(etiquetaChip('PENDIENTE', 0)).toBe('Pendientes')
    expect(textoPestana('Carteles', 3)).toBe('Carteles · 3')
    expect(textoPestana('Carteles', 0)).toBe('Carteles')
    expect(etiquetaChip('IMPRESA', 3)).toBe('Impresos')
    expect(etiquetaChip('DESCARTADA', 3)).toBe('Descartados')
  })
  it('textoErrorFila: desactualizado por código; el resto, el mensaje del backend', () => {
    expect(textoErrorFila(new ErrorApi('cartel_desactualizado', 'La oferta cambió. Armá el cartel de nuevo.', 409))).toBe('La oferta cambió. Revisá el cartel.')
    expect(textoErrorFila(new ErrorApi('oferta_no_imprimible', 'Esa oferta no está activa o ya venció.', 409))).toBe('Esa oferta no está activa o ya venció.')
    expect(textoErrorFila(new ErrorApi('cartel_no_pendiente', 'Ese cartel ya no está en la cola.', 409))).toBe('Ese cartel ya no está en la cola.')
    expect(textoErrorFila(new Error('x'))).toBe('Algo falló. Probá de nuevo.')
  })
})

// 0160 punto 6 (U-015): sin cartel impreso no es un problema.
describe('estadoCartel', () => {
  const impreso: Cartel = { ...BASE, estado: 'IMPRESA', impresa_en: '2026-12-17T13:42:00Z' }
  it('sin imprimir va en gris («apagado») y sin triángulo', () => {
    expect(estadoCartel(5, [], [], {})).toEqual({ tono: 'apagado', texto: 'Sin imprimir', icono: 'impresora' })
  })
  it('en cola, cambiada y ya impreso, como antes', () => {
    expect(estadoCartel(5, [BASE], [], {})).toEqual({ tono: 'atencion', texto: 'En cola: no salió' })
    expect(estadoCartel(5, [], [impreso], { 5: 'otra' })).toEqual({ tono: 'atencion', texto: 'Pendiente: cambió la oferta' })
    expect(estadoCartel(5, [], [impreso], { 5: BASE.version })).toEqual({ tono: 'listo', texto: 'Ya impreso el 17/12' })
  })
})
