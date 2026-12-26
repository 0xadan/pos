// T-PC6-15 tanda 2: textos y recuadros de los paneles del cobro de cuenta (render de servidor, sin DOM).
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { ResultadoCobroCC } from '../../lib/clientesApi'
import PanelCobroCC from './PanelCobroCC.svelte'
import PiePanelCobroCC from './PiePanelCobroCC.svelte'

const res = (extra: Record<string, unknown> = {}, saldoFicha = 180_000): ResultadoCobroCC =>
  ({
    yaRegistrado: false, saldoAnteriorCentavos: 1_250_000, saldoActualCentavos: 0, efectivoRecibidoCentavos: 1_250_000,
    cliente: { id: 7, nombre: 'María Gómez', telefono: '1155551234', saldoCentavos: saldoFicha },
    pago: { montoCentavos: 1_250_000, vueltoCentavos: 0, medio: 'EFECTIVO' },
    ...extra,
  }) as unknown as ResultadoCobroCC

const texto = (html: string) =>
  html.replace(/<!--.*?-->/g, '').replace(/<[^>]*>/g, '|').split('|').map((x) => x.trim()).filter((x) => x !== '').join('|')
const panel = (props: Record<string, unknown>) =>
  render(PanelCobroCC, { props: { nombre: 'María Gómez', montoCentavos: 1_250_000, nombreMedio: 'Efectivo', ...props } as never }).body
const pie = (props: Record<string, unknown>) =>
  render(PiePanelCobroCC, { props: { onReintentar() {}, onVerCuenta() {}, onCerrar() {}, ...props } as never }).body

describe('PanelCobroCC', () => {
  it('revisando: el título y el cobro, sin subtítulo', () => {
    const t = texto(panel({ estado: 'revisando' }))
    expect(t).toContain('Revisando el cobro anterior')
    expect(t).toContain('María Gómez · $12.500 · Efectivo')
    expect(t).not.toContain('Reintentá')
  })
  it('incierto: «No sabemos si se registró» y «No se cobra dos veces», sin saldo', () => {
    const t = texto(panel({ estado: 'incierto' }))
    expect(t).toContain('No sabemos si se registró')
    expect(t).toContain('Reintentá. No se cobra dos veces.')
    expect(t).not.toContain('Debe')
  })
  it('201: quién pagó cuánto, lo que debe ahora y «Sin factura» en efectivo', () => {
    const t = texto(panel({ estado: 'registrado', resultado: res() }))
    expect(t).toContain('María Gómez pagó $12.500')
    expect(t).toContain('Ahora debe $0')
    expect(t).toContain('Sin factura.')
  })
  it('201 digital: el comprobante en trámite, o «ya estaba facturado» si no queda nada', () => {
    const resultado = res({ pago: { montoCentavos: 1_250_000, vueltoCentavos: 0, medio: 'QR' } })
    expect(texto(panel({ estado: 'registrado', resultado, facturableCentavos: 1_250_000 }))).toContain('Comprobante en trámite.')
    expect(texto(panel({ estado: 'registrado', resultado, facturableCentavos: 0 }))).toContain('Lo que pagó ya estaba facturado.')
  })
  it('200: Pagó y lo que debe, con el saldo vigente de la ficha', () => {
    const t = texto(panel({ estado: 'yaRegistrado', resultado: res({ yaRegistrado: true }) }))
    expect(t).toContain('El cobro ya estaba registrado')
    expect(t).toContain('No se cobró dos veces.')
    expect(t).toContain('Pagó $12.500')
    expect(t).toContain('Ahora debe $1.800')
  })
  it('«Vuelto» solo si hay', () => {
    expect(texto(panel({ estado: 'registrado', resultado: res() }))).not.toContain('Vuelto')
    const t = texto(panel({ estado: 'registrado', resultado: res({ pago: { montoCentavos: 1_250_000, vueltoCentavos: 50_000, medio: 'EFECTIVO' } }) }))
    expect(t).toContain('Vuelto')
    expect(t).toContain('$500')
  })
  it('409: texto del contrato y solo el nombre en la tarjeta', () => {
    const t = texto(panel({ estado: 'otrosDatos' }))
    expect(t).toContain('Ese cobro ya se registró con otros datos.')
    expect(t).toContain('Revisá la cuenta del cliente.')
    expect(t).not.toContain('$12.500')
  })
})

describe('PiePanelCobroCC', () => {
  it('incierto: «Reintentar» o «Reintentar · PIN»', () => {
    expect(texto(pie({ estado: 'incierto' }))).toContain('Reintentar')
    expect(texto(pie({ estado: 'incierto' }))).not.toContain('PIN')
    // Con PIN: candado a la vista y « · PIN» solo en el nombre accesible (como el resto de los botones con PIN).
    expect(pie({ estado: 'incierto', conPin: true })).toContain('aria-label="Reintentar · PIN"')
    expect(texto(pie({ estado: 'incierto', conPin: true }))).not.toContain('PIN')
  })
  it('revisando: «Revisando…» apagado', () => {
    const h = pie({ estado: 'revisando' })
    expect(texto(h)).toContain('Revisando…')
    expect(h).toContain(' disabled=""')
  })
  it('409: «Ver cuenta» y sin «Reintentar»', () => {
    const t = texto(pie({ estado: 'otrosDatos' }))
    expect(t).toContain('Ver cuenta')
    expect(t).not.toContain('Reintentar')
  })
  it('hecho: WhatsApp secundario y después «Listo» como principal', () => {
    const h = pie({ estado: 'registrado', resultado: res() })
    expect(h.indexOf('Enviar el saldo por WhatsApp')).toBeGreaterThan(-1)
    expect(h.indexOf('Enviar el saldo por WhatsApp')).toBeLessThan(h.indexOf('Listo'))
    expect(h).toContain('data-testid="cobro-cc-cerrar"')
  })
})
