// T-PC3-06. RF-55, RN-13, ADR 0028: lista de comprobantes de una venta dentro del detalle de Alt+T, solo vista
// (la lógica vive en lib/comprobantesApi.ts y lib/whatsapp.ts). Sin librería de componentes ni DOM, se prueba el HTML
// que genera Svelte en el servidor (`render` de svelte/server); los clics van en Playwright
// (e2e/consultar-ventas-factura.spec.ts).
//
// Contrato de ComprobantesVenta.svelte:
//   props: {
//     comprobantes: ComprobanteVenta[]          // de lib/comprobantesApi
//     telefono: string | null                   // el que tipeó/precargó el cajero
//     ocupado?: boolean                         // deshabilita los tres botones mientras hay un pedido en vuelo
//     alImprimir: (id: number) => void
//     alWhatsApp: (id: number) => void          // se llama al hacer clic en el enlace (registra DIGITAL)
//     alRechazar: (id: number) => void          // "No la quiere" (registra RECHAZADO)
//   }
//   data-testid: comprobantes-venta (raíz), sin-comprobantes (lista vacía), comprobante-{id} (fila),
//   estado-{id}, entrega-{id}, btn-imprimir-factura-{id}, btn-whatsapp-factura-{id}, btn-no-la-quiere-{id}
//   Fila: "Factura C 00002-00000123 · $4.950 · Autorizada · Entregada: —"; textos de estado: Autorizada (FacturadaCAE, ConNCParcial),
//   En trámite (PendienteCAE), Rechazada (RechazadaARCA); anulada con NC: "Anulada"; entrega: Impresa, Abierta en WhatsApp, No la quiso, —.
//   Botones: <button> "Imprimir factura" y "No la quiere", deshabilitados sin CAE o con ocupado.
//   WhatsApp: con CAE y teléfono válido es un <a href="https://wa.me/549…" target="_blank" rel="noopener noreferrer">
//   "Enviar por WhatsApp"; sin teléfono válido es un <button disabled> "Sin teléfono"; sin CAE, <button disabled> "Enviar por WhatsApp".
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import ComprobantesVenta from './ComprobantesVenta.svelte'
import type { ComprobanteVenta } from '../lib/comprobantesApi'

const CON_CAE: ComprobanteVenta = {
  id: 501, tipoCbte: 11, puntoVenta: 2, numero: 123, fechaCbte: '2026-12-05', montoCentavos: 495_000,
  estado: 'FacturadaCAE', cae: '70123456789012', caeVto: '2026-12-15', entrega: null, cuit: '20123456786',
  razonSocial: 'Pérez Juan Carlos', urlQr: 'https://www.afip.gob.ar/fe/qr/?p=eyJ2ZXIiOjF9',
}
const PENDIENTE: ComprobanteVenta = {
  ...CON_CAE, id: 502, numero: null, fechaCbte: null, estado: 'PendienteCAE', cae: null, caeVto: null, urlQr: null, montoCentavos: 100_000,
}

const noop = () => {}

function html(comprobantes: ComprobanteVenta[], telefono: string | null = null, ocupado = false): string {
  return render(ComprobantesVenta, {
    props: { comprobantes, telefono, ocupado, alImprimir: noop, alWhatsApp: noop, alRechazar: noop },
  }).body
}

/** Etiqueta de apertura del elemento con ese data-testid. */
function apertura(h: string, testid: string): string {
  const m = h.match(new RegExp(`<(?:button|a)[^>]*data-testid="${testid}"[^>]*>`))
  if (!m) throw new Error(`no hay un botón o enlace con data-testid ${testid} en:\n${h}`)
  return m[0]
}

function texto(h: string, testid: string): string {
  const m = h.match(new RegExp(`data-testid="${testid}"[^>]*>([\\s\\S]*?)</(?:button|a|span|div|li|p|td|tr)>`))
  if (!m) throw new Error(`no hay un elemento con data-testid ${testid}`)
  return m[1].replace(/<[^>]+>/g, '').replace(/\s+/g, ' ').trim()
}

describe('ComprobantesVenta (RF-55, RN-13)', () => {
  it('sin comprobantes avisa y no muestra botones', () => {
    const h = html([])
    expect(h).toContain('data-testid="sin-comprobantes"')
    expect(h).not.toContain('btn-imprimir-factura')
  })

  it('una fila con CAE muestra tipo, PV-número, importe, estado y entrega', () => {
    const h = html([CON_CAE], '11 5555-1234')
    const fila = texto(h, 'comprobante-501')
    expect(fila).toContain('Factura C 00002-00000123')
    expect(fila).toContain('$4.950')
    expect(texto(h, 'estado-501')).toBe('Autorizada')
    expect(texto(h, 'entrega-501')).toContain('—')
  })

  it('estados: En trámite y Rechazada; entrega: Impresa, Abierta en WhatsApp, No la quiso', () => {
    expect(texto(html([PENDIENTE]), 'estado-502')).toBe('En trámite')
    expect(texto(html([{ ...PENDIENTE, estado: 'RechazadaARCA' }]), 'estado-502')).toBe('Rechazada')
    for (const [entrega, quiero] of [['IMPRESO', 'Impresa'], ['DIGITAL', 'Abierta en WhatsApp'], ['RECHAZADO', 'No la quiso']] as const) {
      expect(texto(html([{ ...CON_CAE, entrega }]), 'entrega-501')).toContain(quiero)
    }
  })

  it('con CAE los tres botones están habilitados (con teléfono)', () => {
    const h = html([CON_CAE], '11 5555-1234')
    expect(apertura(h, 'btn-imprimir-factura-501')).not.toMatch(/\sdisabled/)
    expect(apertura(h, 'btn-no-la-quiere-501')).not.toMatch(/\sdisabled/)
    const wa = apertura(h, 'btn-whatsapp-factura-501')
    expect(wa).toMatch(/^<a /)
    expect(wa).toContain('href="https://wa.me/5491155551234?text=')
    expect(wa).toContain('target="_blank"')
    expect(wa).toContain('rel="noopener noreferrer"')
    expect(texto(h, 'btn-whatsapp-factura-501')).toBe('Enviar por WhatsApp')
  })

  it('el texto del enlace lleva el enlace del QR de ARCA, URL-encoded', () => {
    const wa = apertura(html([CON_CAE], '11 5555-1234'), 'btn-whatsapp-factura-501')
    const href = wa.match(/href="([^"]+)"/)![1].replace(/&amp;/g, '&')
    const texto = new URL(href).searchParams.get('text')
    expect(texto).toContain('Factura C 00002-00000123')
    expect(texto).toContain('CAE 70123456789012')
    expect(texto).toContain('https://www.afip.gob.ar/fe/qr/?p=eyJ2ZXIiOjF9')
  })

  it('sin teléfono: WhatsApp deshabilitado con "Sin teléfono" (enmienda 2); imprimir y rechazar siguen', () => {
    for (const tel of [null, '', '   ', '12345']) {
      const h = html([CON_CAE], tel)
      const wa = apertura(h, 'btn-whatsapp-factura-501')
      expect(wa).toMatch(/^<button /)
      expect(wa).toMatch(/\sdisabled/)
      expect(wa).not.toContain('href=')
      expect(texto(h, 'btn-whatsapp-factura-501')).toBe('Sin teléfono')
      expect(apertura(h, 'btn-imprimir-factura-501')).not.toMatch(/\sdisabled/)
      expect(apertura(h, 'btn-no-la-quiere-501')).not.toMatch(/\sdisabled/)
    }
  })

  it('sin CAE los tres botones están deshabilitados y no hay enlace wa.me', () => {
    const h = html([PENDIENTE], '11 5555-1234')
    for (const id of ['btn-imprimir-factura-502', 'btn-whatsapp-factura-502', 'btn-no-la-quiere-502']) {
      expect(apertura(h, id)).toMatch(/\sdisabled/)
    }
    expect(h).not.toContain('wa.me')
  })

  it('ocupado deshabilita todo mientras hay un pedido en vuelo', () => {
    const h = html([CON_CAE], '11 5555-1234', true)
    for (const id of ['btn-imprimir-factura-501', 'btn-whatsapp-factura-501', 'btn-no-la-quiere-501']) {
      expect(apertura(h, id)).toMatch(/\sdisabled/)
    }
  })

  it('no muestra el documento del receptor ni el CUIT emisor sin necesidad', () => {
    const h = html([{ ...CON_CAE, entrega: 'DIGITAL' }], '11 5555-1234')
    expect(h).not.toContain('doc_nro')
    expect(h).not.toMatch(/\b3012345\d\b/)
  })

  it('una venta mixta lista las dos facturas en orden', () => {
    const h = html([CON_CAE, PENDIENTE], '11 5555-1234')
    expect(h.indexOf('comprobante-501')).toBeLessThan(h.indexOf('comprobante-502'))
  })

  // Revisión ronda 1 (caja 1): error de carga visible con reintento, no sección vacía.
  it('errorCarga muestra aviso con Reintentar y no dice que no hay facturas', () => {
    const h = render(ComprobantesVenta, {
      props: { comprobantes: [], telefono: null, errorCarga: true, alImprimir: noop, alWhatsApp: noop, alRechazar: noop },
    }).body
    expect(h).toContain('data-testid="error-facturas"')
    expect(h).toContain('No pudimos traer las facturas')
    expect(texto(h, 'btn-reintentar-facturas')).toBe('Reintentar')
    expect(h).not.toContain('data-testid="sin-comprobantes"')
  })

  // Revisión ronda 1 (caja menor 1): "Sin teléfono" solo cuando falta el teléfono.
  it('con CAE pero sin URL del QR no dice "Sin teléfono"', () => {
    const h = html([{ ...CON_CAE, urlQr: null }], '11 5555-1234')
    expect(texto(h, 'btn-whatsapp-factura-501')).toBe('Enviar por WhatsApp')
  })

  // Revisión de pruebas r2 (menor 9): sin fecha del comprobante (o sin vencimiento) tampoco dice "Sin teléfono".
  it('con CAE pero sin fecha o sin vencimiento no dice "Sin teléfono"', () => {
    for (const falta of [{ fechaCbte: null }, { caeVto: null }]) {
      const h = html([{ ...CON_CAE, ...falta }], '11 5555-1234')
      expect(texto(h, 'btn-whatsapp-factura-501')).toBe('Enviar por WhatsApp')
      expect(apertura(h, 'btn-whatsapp-factura-501')).toMatch(/^<button /)
    }
  })
})
