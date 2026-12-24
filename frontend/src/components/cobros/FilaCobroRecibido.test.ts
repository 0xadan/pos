// RF-80, RN-23, RNF-03, RNF-04, CP-51, T-DIS-12: la fila de cobros recibidos es una sola para la caja y la pantalla.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { accionesCobro } from '../../lib/cobrosFacturacion'
import { cobroComoFactura, type CobroRecibido } from '../../lib/cobrosRecibidos'
import FilaCobroRecibido from './FilaCobroRecibido.svelte'
import TablaCobros from './TablaCobros.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const cobro: CobroRecibido = {
  id: 7,
  cuentaCobroId: 1,
  cuentaNombre: 'Cuenta Mostrador',
  operacionId: '123456',
  montoCentavos: 125050,
  fechaPago: '2026-12-18T15:30:00Z',
  tipo: 'TRANSFERENCIA_CVU',
  estado: 'Recibido',
  pagoId: null,
  ventaNumeroTicket: null,
  e2eFin: null,
}
const acciones = accionesCobro(cobroComoFactura(cobro), { rubroId: 1 }, null)

const propsTabla = {
  ahora: new Date('2026-12-18T18:00:00Z'),
  accionesDe: () => acciones,
  elegida: null,
  pedidas: [],
  resaltados: [],
  ocupado: false,
}

describe('FilaCobroRecibido y TablaCobros', () => {
  it('caja: tarjeta con monto en centavos formateado, cuenta, «Facturar» y «No es venta» sin tomar foco', () => {
    const h = render(FilaCobroRecibido, { props: { variante: 'caja', cobro, acciones } }).body
    expect(h).toContain('data-testid="cobro-recibido-item"')
    expect(texto(h)).toContain('$1.250,50')
    expect(texto(h)).toContain('Cuenta Mostrador')
    expect(h).toContain('data-testid="boton-facturar-cobro"')
    expect(h).toContain('data-testid="boton-no-es-venta"')
    expect(h).toContain('tabindex="-1"')
  })

  it('pantalla: cuándo, cuenta, operación, qué es, importe y estado', () => {
    const h = render(TablaCobros, { props: { ...propsTabla, cobros: [cobro] } }).body
    expect(h).toContain('data-testid="fila-cobro-recibido"')
    for (const t of ['Hoy 12:30', 'Cuenta Mostrador', '#123456', 'Transferencia', '$1.250,50', 'Para revisar']) expect(texto(h)).toContain(t)
  })

  it('RF-80: se ve el nombre corto de quien pagó, y nunca el documento ni el correo', () => {
    const conPagador = { ...cobro, nombrePagador: 'Juan P.', documento: '30111222', email: 'juan@correo.test' } as unknown as CobroRecibido
    for (const h of [
      render(FilaCobroRecibido, { props: { variante: 'caja', cobro: conPagador, acciones } }).body,
      render(TablaCobros, { props: { ...propsTabla, cobros: [conPagador] } }).body,
    ]) {
      expect(texto(h)).toContain('Transferencia de Juan P.')
      expect(h).not.toContain('30111222')
      expect(h).not.toContain('juan@correo.test')
    }
  })

  it('RF-81: con la factura rechazada, «Resolver» lleva a esa factura; en trámite no aparece', () => {
    const con = (estado: 'RechazadaARCA' | 'PendienteCAE'): CobroRecibido => ({
      ...cobro,
      estado: 'AFacturar',
      comprobante: { id: 45, estado, numero: null, montoCentavos: 125050, cobroRecibidoId: 7 },
    })
    const salidas = (estado: 'RechazadaARCA' | 'PendienteCAE') => [
      render(FilaCobroRecibido, { props: { variante: 'caja', cobro: con(estado), acciones } }).body,
      render(TablaCobros, { props: { ...propsTabla, cobros: [con(estado)] } }).body,
    ]
    for (const h of salidas('RechazadaARCA')) {
      expect(h).toContain('href="#/facturacion-pendiente/45"')
      expect(texto(h)).toContain('Resolver')
      expect(texto(h)).toMatch(/rechazada/i)
    }
    for (const h of salidas('PendienteCAE')) expect(h).not.toContain('resolver-factura-cobro')
  })
})

describe('«Facturar» y el Cajero (RF-81, RN-21, ADR 0111)', () => {
  it('pide el PIN del Dueño: el Cajero solo ve «No es venta»', () => {
    const h = render(FilaCobroRecibido, { props: { variante: 'caja', cobro, acciones, sinFacturar: true } }).body
    expect(h).not.toContain('boton-facturar-cobro')
    expect(h).toContain('boton-no-es-venta')
  })
})
