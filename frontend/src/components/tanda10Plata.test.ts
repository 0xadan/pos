// Tanda 10 de la auditoría: F-026, F-027, F-041 y «hoy» en las cuentas de cobro (HTML inicial, `render` de svelte/server).
import { afterEach, describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import ComprobantesVenta from './ComprobantesVenta.svelte'
import CuitFicha from './configuracion/CuitFicha.svelte'
import CuentaFicha from './configuracion/CuentaFicha.svelte'
import VentanaNotaCreditoVenta from './consultar/VentanaNotaCreditoVenta.svelte'

afterEach(() => void vi.useRealTimers())

describe('F-026: la ficha del CUIT dice si es prueba o producción', () => {
  function entorno(estado: string, puntoVenta: number | null, ent: string): string {
    const props = {
      c: { cuit: '20123456786', razonSocial: 'Almacén' },
      f: { cuit: '20123456786', domicilio: '', inicioActividades: '', iibb: '', puntoVenta, categoria: 'B', probadoEn: null, certificado: { estado, vence: '2027-12-01T00:00:00Z', cargadoEn: '2026-12-01T00:00:00Z', diasRestantes: 20 } },
      tope: null, entorno: ent, fiscal: {}, admin: {}, pedirPin: vi.fn(), recargar: vi.fn(), rubros: vi.fn(), onResultado: vi.fn(),
    }
    const h = render(CuitFicha, { props: props as never }).body
    // Modo prueba sin cartel va en un aviso (un `div`); lo demás, en el rótulo chico.
    return /<div[^>]*data-testid="entorno-arca"[\s\S]*?<\/span>/.exec(h)?.[0] ?? /<span[^>]*data-testid="entorno-arca"[^>]*>[^<]*<\/span>/.exec(h)?.[0] ?? ''
  }
  it.each<[string, number | null]>([['SIN_CERTIFICADO', 3], ['VENCIDO', 3], ['POR_VENCER', 3], ['VIGENTE', null]])('a la vista con %s y punto de venta %s', (estado, pv) => {
    const prueba = entorno(estado, pv, 'falso')
    expect(prueba).toContain('Modo prueba: las facturas de este negocio no valen ante ARCA.')
    expect(prueba).toContain('<svg')
    const produccion = entorno(estado, pv, 'produccion')
    expect(produccion).toContain('>Producción<')
    expect(produccion).not.toContain('sr-only')
  })
  it('con todo bien no se repite: ya lo dice el cartel', () => {
    expect(entorno('VIGENTE', 3, 'produccion')).toContain('sr-only')
  })
})

describe('F-027: qué CUIT emitió cada factura', () => {
  const c = (id: number, cuit: string, razonSocial: string) => ({ id, tipoCbte: 11, puntoVenta: 3, numero: id, fechaCbte: null, montoCentavos: 100, estado: 'FacturadaCAE', cae: '1', caeVto: null, entrega: null, cuit, razonSocial, urlQr: null, medio: null, pagoId: null, cbteAsociadoId: null, asociado: null, ncConCaeCentavos: 0, saldoCentavos: 100 })
  const html = (comprobantes: unknown[]) => render(ComprobantesVenta, { props: { comprobantes, telefono: null, alImprimir: vi.fn(), alWhatsApp: vi.fn(), alRechazar: vi.fn() } as never }).body
  const linea = (h: string, id: number) => new RegExp(`<p data-testid="comprobante-${id}"[^>]*>.*?</p>`, 's').exec(h)?.[0] ?? ''
  it('con dos CUIT, la razón social en cada una', () => {
    const h = html([c(1, '20111111112', 'El Molino'), c(2, '27222222229', 'Verdulería')])
    expect(linea(h, 1)).toContain('El Molino')
    expect(linea(h, 2)).toContain('Verdulería')
  })
  it('con uno solo no se agrega', () => {
    expect(linea(html([c(1, '20111111112', 'El Molino'), c(2, '20111111112', 'El Molino')]), 1)).not.toContain('El Molino')
  })
})

describe('F-041: la nota de un cobro de cuenta muestra cuánto queda', () => {
  const html = (saldoCentavos: number | null, ncConCaeCentavos: number) =>
    render(VentanaNotaCreditoVenta, { props: { cuenta: { nombre: 'Juan' }, facturas: [{ id: 1, puntoVenta: 3, numero: 9, montoCentavos: 800_000, saldoCentavos, ncConCaeCentavos, medio: null }], onListo: vi.fn(), onVolver: vi.fn() } }).body
  it('con una parte ya anulada', () => {
    const h = html(300_000, 500_000)
    expect(h).toContain('Como mucho se puede hacer por')
    expect(h).toContain('$3.000')
  })
  it('entera, como antes', () => {
    expect(html(800_000, 0)).not.toContain('Como mucho se puede hacer por')
  })
})

describe('«Hoy» en Cuentas de cobro', () => {
  it('una prueba de hace justo un año no sale como «hoy»', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-27T15:00:00Z'))
    const cuenta = { id: 3, cuit: '20123456786', tipo: 'MP', nombre: 'MP', admiteTransferencia: true, admiteQr: false, admiteTarjeta: false, admitePoint: false, activo: true, tieneToken: true, probadaEn: '2025-12-27T15:00:00Z' }
    const h = render(CuentaFicha, { props: { cuenta, cuits: [], llaves: { mp_integracion_enabled: true, terminales: ['manual'] }, guardarLlaves: vi.fn(), esCajero: false, admin: {}, mp: {} } as never }).body
    expect(h).toContain('Última prueba: 27/12/2025 12:00')
    expect(h).not.toContain('Hoy 12:00')
  })
})
