// T-DIS-06 carril D: vista de Cobros recibidos (RF-80, RF-81, RN-23, RNF-03, RNF-04, CP-51, ADR 0047).
import { describe, expect, it } from 'vitest'
import type { CobroRecibido } from './cobrosRecibidos'
import {
  accionFacturacionGlobal,
  avisoNcCobro,
  avisoSinRubro,
  cobroPedido,
  categoriaCobro,
  contarARevisar,
  cuandoCobro,
  filtrarCobrosVista,
  opcionesFiltroEstado,
  sumarMontos,
  textoCambioParcial,
} from './cobrosRecibidosVista'

function cobro(p: Partial<CobroRecibido> = {}): CobroRecibido {
  return {
    id: 1,
    cuentaCobroId: 7,
    cuentaNombre: 'Mercado Pago Adán',
    operacionId: '89887700009004',
    montoCentavos: 830_000,
    fechaPago: '2026-12-14T16:52:00Z',
    tipo: 'TRANSFERENCIA_CVU',
    estado: 'ARevisar',
    pagoId: null,
    ventaNumeroTicket: null,
    e2eFin: null,
    ...p,
  }
}

describe('opcionesFiltroEstado', () => {
  it('Todos, Para revisar, Facturados, No es venta', () => {
    expect(opcionesFiltroEstado().map((o) => o.nombre)).toEqual(['Todos', 'Para revisar', 'Facturados', 'No es venta'])
  })
})

describe('categoriaCobro', () => {
  const cbte = { id: 5, numero: 46, montoCentavos: 1_500_000, cobroRecibidoId: 1 }
  it('para revisar lo que espera una decisión; facturado lo que tiene venta o CAE', () => {
    expect(categoriaCobro(cobro({ estado: 'ARevisar' }))).toBe('revisar')
    expect(categoriaCobro(cobro({ estado: 'Recibido' }))).toBe('revisar')
    expect(categoriaCobro(cobro({ estado: 'Recibido', pagoId: 3 }))).toBe('facturados')
    expect(categoriaCobro(cobro({ estado: 'NoEsVenta' }))).toBe('no_venta')
    expect(categoriaCobro(cobro({ estado: 'AFacturar', comprobante: { ...cbte, estado: 'FacturadaCAE' } }))).toBe('facturados')
    expect(categoriaCobro(cobro({ estado: 'AFacturar', comprobante: { ...cbte, estado: 'PendienteCAE' } }))).toBe('en_tramite')
  })
})

describe('filtrarCobrosVista y contarARevisar', () => {
  const lista = [
    cobro({ id: 1, estado: 'ARevisar' }),
    cobro({ id: 2, estado: 'NoEsVenta' }),
    cobro({ id: 3, estado: 'ARevisar', cuentaCobroId: 8 }),
    cobro({ id: 4, estado: 'Recibido', cuentaCobroId: 9 }),
  ]
  it('solo las cuentas que se consultan, por cuenta y por estado', () => {
    expect(filtrarCobrosVista(lista, { cuentas: [7, 8], cuenta: null, estado: 'todos' }).map((c) => c.id)).toEqual([1, 2, 3])
    expect(filtrarCobrosVista(lista, { cuentas: [7, 8], cuenta: 7, estado: 'todos' }).map((c) => c.id)).toEqual([1, 2])
    expect(filtrarCobrosVista(lista, { cuentas: [7, 8], cuenta: null, estado: 'revisar' }).map((c) => c.id)).toEqual([1, 3])
  })
  it('por importe u operación', () => {
    const f = { cuentas: [7], cuenta: null, estado: 'todos' as const }
    expect(filtrarCobrosVista(lista, { ...f, busqueda: '$8.300' })).toHaveLength(2)
    expect(filtrarCobrosVista(lista, { ...f, busqueda: '9004' })).toHaveLength(2)
    expect(filtrarCobrosVista(lista, { ...f, busqueda: '999999' })).toHaveLength(0)
  })
  it('«Hoy y ayer» no esconde lo que hay que revisar', () => {
    const viejos = [cobro({ id: 1, estado: 'ARevisar', fechaPago: '2026-12-01T15:00:00Z' }), cobro({ id: 2, estado: 'NoEsVenta', fechaPago: '2026-12-01T15:00:00Z' })]
    const r = filtrarCobrosVista(viejos, { cuentas: [7], cuenta: null, estado: 'todos', periodo: 'recientes', ahora: new Date('2026-12-14T20:00:00Z') })
    expect(r.map((c) => c.id)).toEqual([1])
  })
  it('el contador de A revisar respeta la cuenta elegida', () => {
    expect(contarARevisar(lista, { cuentas: [7, 8], cuenta: null })).toBe(2)
    expect(contarARevisar(lista, { cuentas: [7, 8], cuenta: 8 })).toBe(1)
    expect(sumarMontos(lista.slice(0, 2))).toBe(1_660_000)
  })
})

describe('cuandoCobro', () => {
  const ahora = new Date('2026-12-14T20:00:00Z')
  it('hoy, ayer, día/mes y otro año, en hora de Buenos Aires', () => {
    expect(cuandoCobro('2026-12-14T16:52:00Z', ahora)).toBe('Hoy 13:52')
    // 01:30 UTC del 14 es 22:30 del 13 en Buenos Aires.
    expect(cuandoCobro('2026-12-14T01:30:00Z', ahora)).toBe('Ayer 22:30')
    expect(cuandoCobro('2026-12-10T15:00:00Z', ahora)).toBe('10/12 12:00')
    expect(cuandoCobro('2025-12-31T15:00:00Z', ahora)).toBe('31/12/25 12:00')
    expect(cuandoCobro('cualquiera', ahora)).toBe('cualquiera')
  })
})

describe('accionFacturacionGlobal (8.3, ADR 0047: pausar no factura nada)', () => {
  const base = { activo: true, verCobros: true, rubroId: 3, facturarDesde: '2026-12-01T00:00:00Z' }
  it('pausa las cuentas consultadas que facturan solas', () => {
    const r = accionFacturacionGlobal([
      { id: 1, ...base, facturarAutomatico: true, pausada: false },
      { id: 2, ...base, facturarAutomatico: false, pausada: true },
      { id: 3, ...base, verCobros: false, facturarAutomatico: true, pausada: false },
      { id: 4, ...base, activo: false, facturarAutomatico: true, pausada: false },
    ])
    expect(r).toEqual({ accion: 'pausar', cuentas: [{ id: 1, rubroId: 3 }] })
  })
  it('si ninguna factura y hay pausadas, ofrece reanudar', () => {
    const r = accionFacturacionGlobal([
      { id: 1, ...base, facturarAutomatico: false, pausada: true },
      { id: 2, ...base, rubroId: null, facturarDesde: null, facturarAutomatico: false, pausada: false },
    ])
    expect(r).toEqual({ accion: 'reanudar', cuentas: [{ id: 1, rubroId: 3 }] })
  })
  it('sin facturación configurada no hay botón', () => {
    expect(accionFacturacionGlobal([{ id: 1, ...base, rubroId: null, facturarAutomatico: false, pausada: false }])).toBeNull()
    expect(accionFacturacionGlobal([])).toBeNull()
  })
})

// Revisión F4 (8.3): si el PUT de una cuenta falla a mitad, el aviso dice cuántas quedaron y cuáles no.
describe('textoCambioParcial', () => {
  it('pausar: cuántas, cuáles quedaron y cuáles no, con el motivo', () => {
    expect(textoCambioParcial('pausar', ['MP Adán'], ['MP Local', 'MP Feria'], 'No hay conexión con el sistema.')).toBe(
      'Se pausó la facturación de 1 de 3 cuentas (MP Adán). Quedaron sin pausar: MP Local y MP Feria. No hay conexión con el sistema.',
    )
  })
  it('reanudar en plural', () => {
    expect(textoCambioParcial('reanudar', ['A', 'B'], ['C'], 'Falló.')).toBe(
      'Se reanudó la facturación de 2 de 3 cuentas (A y B). Quedó sin reanudar: C. Falló.',
    )
  })
})

// T-PC5-08 tanda 2 (HU-12): `#/cobros-recibidos/<id>`.
describe('cobroPedido', () => {
  it('da el id o null', () => {
    expect(cobroPedido(['17'])).toBe(17)
    expect(cobroPedido([])).toBeNull()
    expect(cobroPedido(['0'])).toBeNull()
    expect(cobroPedido(['-3'])).toBeNull()
    expect(cobroPedido(['1.5'])).toBeNull()
    expect(cobroPedido(['abc'])).toBeNull()
    expect(cobroPedido(['07'])).toBeNull()
    expect(cobroPedido([''])).toBeNull()
  })
})

// I32 (RF-81, RN-04, ADR 0124): anulada la factura de un cobro que ya es de una venta, se rehace desde esa venta; la de
// un cobro de cuenta, no.
describe('avisoNcCobro', () => {
  it('avisa solo si el cobro ya está unido a un pago', () => {
    expect(avisoNcCobro(cobro({ pagoId: 3, ventaNumeroTicket: 1284 }))).toMatchObject({
      tipo: 'info',
      texto: 'Cuando ARCA la autorice, vas a poder hacer la factura de nuevo desde la venta 1.284, si no tiene devoluciones.',
    })
    expect(avisoNcCobro(cobro({ pagoId: 3, ventaNumeroTicket: null }))?.texto).toBe('Lo que anules no se va a poder volver a facturar desde el sistema.')
    expect(avisoNcCobro(cobro({ pagoId: null }))).toBeNull()
  })
})

// Auditoría 2026-12-26, U-081: el cartel nombra una cuenta y el botón abre esa, no la primera de la lista.
describe('avisoSinRubro', () => {
  it('sin cuentas frenadas no hay cartel', () => {
    expect(avisoSinRubro([])).toBeNull()
  })
  it('nombra la cuenta y abre su ficha', () => {
    expect(avisoSinRubro([{ id: 4, nombre: 'MP José' }, { id: 4, nombre: 'MP José' }])).toEqual({
      titulo: 'Falta elegir el rubro de MP José.',
      href: '#/configuracion/cuentas-de-cobro/4',
    })
  })
  it('con varias, las nombra y abre la primera que nombra', () => {
    expect(avisoSinRubro([{ id: 9, nombre: 'MP José' }, { id: 2, nombre: 'MP Ana' }, { id: 5, nombre: 'Banco' }])).toEqual({
      titulo: 'Falta elegir el rubro de MP José, MP Ana y Banco.',
      href: '#/configuracion/cuentas-de-cobro/9',
    })
  })
})
