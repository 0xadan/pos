// T-DIS-06 carril D: vista de Cobros recibidos (RF-80, RF-81, RN-23, RNF-03, RNF-04, CP-51, ADR 0047).
import { describe, expect, it } from 'vitest'
import type { CobroRecibido } from './cobrosRecibidos'
import {
  accionFacturacionGlobal,
  cobroPedido,
  contarARevisar,
  fechaCortaBA,
  filtrarCobrosVista,
  insigniaCobro,
  lineaOperacion,
  opcionesFiltroEstado,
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
  it('Para revisar, Para facturar, Facturado, No es venta; Todos va al final', () => {
    expect(opcionesFiltroEstado().map((o) => o.texto)).toEqual(['Para revisar', 'Para facturar', 'Facturado', 'No es venta', 'Todos'])
    expect(opcionesFiltroEstado().map((o) => o.id)).toEqual(['ARevisar', 'AFacturar', 'Recibido', 'NoEsVenta', 'todos'])
  })
})

describe('filtrarCobrosVista y contarARevisar', () => {
  const lista = [
    cobro({ id: 1, estado: 'ARevisar' }),
    cobro({ id: 2, estado: 'AFacturar' }),
    cobro({ id: 3, estado: 'ARevisar', cuentaCobroId: 8 }),
    cobro({ id: 4, estado: 'Recibido', cuentaCobroId: 9 }),
  ]
  it('solo las cuentas que se consultan, por cuenta y por estado', () => {
    expect(filtrarCobrosVista(lista, { cuentas: [7, 8], cuenta: null, estado: 'todos' }).map((c) => c.id)).toEqual([1, 2, 3])
    expect(filtrarCobrosVista(lista, { cuentas: [7, 8], cuenta: 7, estado: 'todos' }).map((c) => c.id)).toEqual([1, 2])
    expect(filtrarCobrosVista(lista, { cuentas: [7, 8], cuenta: null, estado: 'ARevisar' }).map((c) => c.id)).toEqual([1, 3])
  })
  it('el contador de A revisar respeta la cuenta elegida', () => {
    expect(contarARevisar(lista, { cuentas: [7, 8], cuenta: null })).toBe(2)
    expect(contarARevisar(lista, { cuentas: [7, 8], cuenta: 8 })).toBe(1)
  })
})

describe('fechaCortaBA', () => {
  const ahora = new Date('2026-12-14T20:00:00Z')
  it('día/mes y hora de Buenos Aires', () => {
    expect(fechaCortaBA('2026-12-14T16:52:00Z', ahora)).toEqual({ dia: '14/12', hora: '13:52' })
    // 01:30 UTC del 15 es 22:30 del 14 en Buenos Aires.
    expect(fechaCortaBA('2026-12-15T01:30:00Z', ahora)).toEqual({ dia: '14/12', hora: '22:30' })
  })
  it('de otro año suma el año corto', () => {
    expect(fechaCortaBA('2025-12-31T15:00:00Z', ahora)).toEqual({ dia: '31/12/25', hora: '12:00' })
  })
  it('una fecha rota se muestra tal cual', () => {
    expect(fechaCortaBA('cualquiera', ahora)).toEqual({ dia: 'cualquiera', hora: '' })
  })
})

describe('lineaOperacion (RNF-03, CP-51: nunca el nombre de quien paga)', () => {
  it('número de operación y final de COELSA si viene', () => {
    expect(lineaOperacion(cobro())).toBe('Op. 89887700009004')
    expect(lineaOperacion(cobro({ e2eFin: '4821' }))).toBe('Op. 89887700009004 · COELSA ···4821')
  })
})

describe('insigniaCobro', () => {
  const cbte = { id: 5, numero: 46, montoCentavos: 1_500_000, cobroRecibidoId: 1 }
  it('colores del lienzo, siempre con palabra', () => {
    expect(insigniaCobro(cobro({ estado: 'ARevisar' }))).toEqual({ tono: 'info', texto: 'Para revisar' })
    expect(insigniaCobro(cobro({ estado: 'Recibido' }))).toEqual({ tono: 'info', texto: 'Para facturar' })
    expect(insigniaCobro(cobro({ estado: 'NoEsVenta' }))).toEqual({ tono: 'neutra', texto: 'No es venta' })
  })
  it('A facturar: con CAE ✓ verde, en trámite azul, rechazada ✕ rojo', () => {
    expect(insigniaCobro(cobro({ estado: 'AFacturar', comprobante: { ...cbte, estado: 'FacturadaCAE' } }))).toEqual({
      tono: 'exito',
      texto: '✓ Facturado',
    })
    expect(insigniaCobro(cobro({ estado: 'AFacturar', comprobante: { ...cbte, estado: 'PendienteCAE' } }))).toEqual({
      tono: 'info',
      texto: '… En trámite',
    })
    expect(insigniaCobro(cobro({ estado: 'AFacturar', comprobante: { ...cbte, estado: 'RechazadaARCA' } }))).toEqual({
      tono: 'error',
      texto: '✕ Rechazada',
    })
    expect(insigniaCobro(cobro({ estado: 'AFacturar' }))).toEqual({ tono: 'info', texto: 'Para facturar' })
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
