// T-AND2-04, RF-95: quién ve «Vender sin sistema» y cuándo se pasa de una venta a la otra. Un cobro en duda nunca lleva a otra venta.
import { describe, expect, it } from 'vitest'
import { cambioDeVenta, seVeSinSistema } from './rutaSinSistema'

describe('quién lo ve', () => {
  const ve = (o: Partial<Parameters<typeof seVeSinSistema>[0]>) => seVeSinSistema({ pantalla: 'secciones', rol: 'CAJERO', sinRed: true, enCurso: false, ...o })
  it('sin conexión, con o sin alguien adentro; el Encargado nunca', () => {
    expect(ve({})).toBe(true)
    for (const pantalla of ['sin_conexion', 'quien_sos', 'pin'] as const) expect(ve({ pantalla, rol: null })).toBe(true)
    expect(ve({ rol: 'ENCARGADO' })).toBe(false)
    expect(ve({ rol: 'ENCARGADO', enCurso: true })).toBe(false)
  })
  it('un celular dado de baja o sin vincular no vende', () => {
    for (const pantalla of ['cargando', 'vincular', 'instalar', 'dado_de_baja'] as const) expect(ve({ pantalla, rol: null, enCurso: true })).toBe(false)
  })
  it('CP-109 RN-28.3: con un cobro en línea en duda no se empieza otra venta sin sistema; la empezada se termina', () => {
    expect(ve({ hayPendiente: true })).toBe(false)
    for (const pantalla of ['sin_conexion', 'quien_sos', 'pin'] as const) expect(ve({ pantalla, rol: null, hayPendiente: true })).toBe(false)
    expect(ve({ hayPendiente: true, enCurso: true })).toBe(true)
  })
  it('con conexión y nadie adentro, solo para terminar la venta empezada', () => {
    expect(ve({ pantalla: 'quien_sos', rol: null, sinRed: false })).toBe(false)
    expect(ve({ pantalla: 'quien_sos', rol: null, sinRed: false, enCurso: true })).toBe(true)
  })
})

describe('de una venta a la otra', () => {
  const va = (partes: string[], o: Partial<Parameters<typeof cambioDeVenta>[0]> = {}) =>
    cambioDeVenta({ partes, rol: 'CAJERO', sinRed: true, hayCopia: true, enCurso: false, enLineaLibre: true, ...o })
  it('sin conexión y sin nada empezado, «Vender» pasa a la venta sin sistema', () => {
    expect(va(['mas', 'vender'])).toBe('#/sin-sistema')
    expect(va(['mas', 'vender'], { hayCopia: false })).toBeNull()
    expect(va(['mas', 'vender'], { sinRed: false })).toBeNull()
  })
  it('con un ticket o un cobro sin resolver en la caja no se va solo', () => {
    expect(va(['mas', 'vender'], { enLineaLibre: false })).toBeNull()
    expect(va(['mas', 'vender'], { enLineaLibre: false, enCurso: true })).toBeNull()
  })
  it('una venta sin sistema a medias se termina primero, aunque haya vuelto la conexión', () => {
    expect(va(['mas', 'vender'], { sinRed: false, enCurso: true })).toBe('#/sin-sistema')
    expect(va(['sin-sistema'], { sinRed: false, enCurso: true })).toBeNull()
  })
  it('con conexión y sin nada empezado vuelve a la venta común; las guardadas se pueden mirar', () => {
    expect(va(['sin-sistema'], { sinRed: false })).toBe('#/mas/vender')
    expect(va(['sin-sistema', 'quien'], { sinRed: false })).toBe('#/mas/vender')
    expect(va(['sin-sistema', 'guardadas'], { sinRed: false })).toBeNull()
  })
  it('sin nadie adentro no hay a dónde ir', () => {
    expect(va(['sin-sistema'], { rol: null, sinRed: false })).toBeNull()
  })
})
