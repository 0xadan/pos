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

  it('RF-80: una lista larga sale de a 200 con «Ver más cobros», y el cobro que pide la ruta se ve siempre', () => {
    const muchos = Array.from({ length: 450 }, (_, i) => ({ ...cobro, id: i + 1 }))
    const filas = (h: string) => h.split('data-testid="fila-cobro-recibido"').length - 1
    const h = render(TablaCobros, { props: { ...propsTabla, cobros: muchos } }).body
    expect(filas(h)).toBe(200)
    expect(texto(h)).toContain('Ver más cobros')
    const conPedida = render(TablaCobros, { props: { ...propsTabla, cobros: muchos, pedida: 430 } }).body
    expect(conPedida).toContain('data-elegida="true"')
    expect(texto(render(TablaCobros, { props: { ...propsTabla, cobros: muchos.slice(0, 200) } }).body)).not.toContain('Ver más')
  })

  it('RN-23: un cobro «A revisar» sin motivo no dice que no coincide con ninguna venta', () => {
    const h = texto(render(TablaCobros, { props: { ...propsTabla, cobros: [{ ...cobro, estado: 'ARevisar' }] } }).body)
    expect(h).toContain('Para revisar')
    expect(h).not.toContain('no coincide')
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

  it('RF-80, ADR 0002: se ve el final del código del comprobante, y sin el dato no dice nada', () => {
    const salidas = (e2eFin: string | null) => [
      render(FilaCobroRecibido, { props: { variante: 'caja', cobro: { ...cobro, e2eFin }, acciones } }).body,
      render(TablaCobros, { props: { ...propsTabla, cobros: [{ ...cobro, e2eFin }] } }).body,
    ]
    for (const h of salidas('4F7K2Q')) expect(texto(h)).toContain('termina en 4F7K2Q')
    for (const h of salidas(null)) expect(texto(h)).not.toContain('termina en')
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

describe('factura con el cierre de caja y devoluciones (RF-20, RN-23, ADR 0114)', () => {
  it('el que entra en el cierre dice «Se factura con el cierre de caja», no «para revisar»', () => {
    const tabla = texto(render(TablaCobros, { props: { ...propsTabla, cobros: [cobro], alCierre: [cobro.id] } }).body)
    expect(tabla).toContain('Se factura con el cierre de caja')
    expect(tabla).not.toContain('no coincide con ninguna venta')
    const fila = texto(render(FilaCobroRecibido, { props: { variante: 'caja', cobro, acciones, alCierre: true } }).body)
    expect(fila).toContain('Se factura con el cierre de caja')
  })

  it('motivo devuelto con el monto, en la pantalla y en la columna de la caja', () => {
    const devuelto: CobroRecibido = { ...cobro, estado: 'ARevisar', motivoARevisar: 'devuelto', montoDevueltoCentavos: 50_000 }
    for (const h of [
      render(TablaCobros, { props: { ...propsTabla, cobros: [devuelto] } }).body,
      render(FilaCobroRecibido, { props: { variante: 'caja', cobro: devuelto, acciones } }).body,
    ]) {
      expect(texto(h)).toContain('Tiene plata devuelta: $500')
    }
  })

  it('«No es venta» queda en gris y con «Deshacer» en la fila', () => {
    const c: CobroRecibido = { ...cobro, estado: 'NoEsVenta' }
    const h = render(FilaCobroRecibido, { props: { variante: 'caja', cobro: c, acciones: accionesCobro(cobroComoFactura(c), { rubroId: 1 }, null), onVolverARevisar: () => {} } }).body
    expect(h).toContain('data-testid="boton-deshacer-no-es-venta"')
    expect(h).toContain('data-testid="cobro-no-es-venta"')
    expect(h).not.toContain('text-atencion')
    expect(h).not.toContain('data-testid="boton-no-es-venta"')
  })

  it('sin rubro en la cuenta dice por qué «Facturar» está apagado y lleva a elegirlo; al Cajero no', () => {
    const sin = accionesCobro(cobroComoFactura(cobro), { rubroId: null }, 0)
    const h = render(FilaCobroRecibido, { props: { variante: 'caja', cobro, acciones: sin } }).body
    expect(texto(h)).toContain('Falta elegir el rubro de la cuenta.')
    expect(h).toContain('href="#/configuracion/cuentas-de-cobro/1"')
    const cajero = render(FilaCobroRecibido, { props: { variante: 'caja', cobro, acciones: sin, sinFacturar: true } }).body
    expect(cajero).not.toContain('cobro-falta-rubro')
  })
})
