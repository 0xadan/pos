// RF-07, RF-08, RF-53, ADR 0029 (I15): conectar una cuenta no prende el cobro con Mercado Pago. La ficha tiene que
// avisar que la caja todavía cobra a mano y ofrecer prenderlo. El clic con PIN va en e2e/cuentas-mp.spec.ts.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import CuentaFicha from './CuentaFicha.svelte'
import type { CuentaCobro } from '../../lib/cuentasApi'
import { llavesPorPrender } from '../../lib/cobroQR'

const CUENTA: CuentaCobro = {
  id: 3,
  cuit: '20123456786',
  tipo: 'MP',
  nombre: 'MP mostrador',
  admiteTransferencia: true,
  admiteQr: true,
  admiteTarjeta: true,
  admitePoint: true,
  activo: true,
  tieneToken: true,
  mpExternalPosId: 'CAJA1',
  terminalId: 'TERM-1',
}
const APAGADAS = { mp_integracion_enabled: false, terminales: ['manual'] }

describe('llavesPorPrender (RF-07, RF-08, RF-53)', () => {
  it.each<[string, Record<string, unknown>, Partial<CuentaCobro>, ReturnType<typeof llavesPorPrender>]>([
    ['todo apagado, con terminal', APAGADAS, {}, { falta: 'todo', cambios: { mp_integracion_enabled: true, terminales: ['manual', 'mp_point'] } }],
    ['todo apagado, sin terminal: no prende el Point', APAGADAS, { terminalId: null }, { falta: 'todo', cambios: { mp_integracion_enabled: true } }],
    ['falta solo el Point', { mp_integracion_enabled: true, terminales: ['manual'] }, {}, { falta: 'point', cambios: { terminales: ['manual', 'mp_point'] } }],
    ['Point prendido, falta la integración', { mp_integracion_enabled: false, terminales: ['manual', 'mp_point'] }, {}, { falta: 'todo', cambios: { mp_integracion_enabled: true } }],
    ['todo prendido', { mp_integracion_enabled: true, terminales: ['manual', 'mp_point'] }, {}, null],
    ['sin conectar', APAGADAS, { tieneToken: false }, null],
    ['solo QR y sin caja: primero hay que elegirla', APAGADAS, { admiteTransferencia: false, admiteTarjeta: false, admitePoint: false, mpExternalPosId: null }, null],
  ])('%s', (_n, valores, cambio, quiero) => {
    expect(llavesPorPrender(valores, { ...CUENTA, ...cambio })).toEqual(quiero)
  })
})

describe('CuentaFicha: aviso de que la caja cobra a mano (I15)', () => {
  it('T-NUE-132: sin comisión cargada dice «Sin cargar», conectada o no', () => {
    for (const tieneToken of [true, false]) expect(html(APAGADAS, { tieneToken })).toMatch(/cuenta-comision-qr"[^>]*>Sin cargar</)
  })
  const html = (valores: Record<string, unknown>, cambio: Partial<CuentaCobro> = {}, esCajero = false) =>
    render(CuentaFicha, {
      props: {
        cuenta: { ...CUENTA, ...cambio },
        cuits: [],
        llaves: valores,
        guardarLlaves: vi.fn(),
        esCajero,
        // Los clientes no se usan en el HTML inicial.
        admin: {},
        mp: {},
        cobrosApi: {},
        facturacionApi: {},
        comisionesApi: {},
        rubros: vi.fn(),
        pedirPin: vi.fn(),
        recargar: vi.fn(),
        abrirComisiones: vi.fn(),
        onPrueba: vi.fn(),
        onResultado: vi.fn(),
      } as never,
    }).body

  it('conectada con las llaves apagadas: avisa y ofrece prenderlo', () => {
    const h = html(APAGADAS)
    expect(h).toContain('La caja todavía cobra a mano.')
    expect(h).toContain('data-testid="mp-prender"')
  })

  it('con la integración prendida y el Point apagado, avisa solo por el Point', () => {
    const h = html({ mp_integracion_enabled: true, terminales: ['manual'] })
    expect(h).toContain('El Point todavía se cobra a mano.')
    expect(h).not.toContain('La caja todavía cobra a mano.')
  })

  it('con todo prendido, sin conectar, dada de baja o para revisar, no avisa', () => {
    const aviso = 'data-testid="mp-apagado"'
    expect(html({ mp_integracion_enabled: true, terminales: ['manual', 'mp_point'] })).not.toContain(aviso)
    expect(html(APAGADAS, { tieneToken: false })).not.toContain(aviso)
    expect(html(APAGADAS, { activo: false })).not.toContain(aviso)
    expect(html(APAGADAS, { mpEstado: 'rechazada' })).not.toContain(aviso)
  })

  it('el Cajero ve el aviso, sin el botón (RN-21)', () => {
    const h = html(APAGADAS, {}, true)
    expect(h).toContain('La caja todavía cobra a mano.')
    expect(h).not.toContain('data-testid="mp-prender"')
  })
})

// RF-81 RN-23.2 (auditoría 2026-12-26, U-081 y N-14): el backend exige el rubro también para facturar a mano, así que
// se ve siempre, con la facturación automática prendida o apagada y esté o no elegido.
describe('CuentaFicha: el rubro de la factura está siempre a la vista (U-081)', () => {
  const html = (cambio: Partial<CuentaCobro>) =>
    render(CuentaFicha, {
      props: {
        cuenta: { ...CUENTA, verCobros: true, ...cambio },
        cuits: [],
        llaves: APAGADAS,
        admin: {},
        mp: {},
        cobrosApi: {},
        facturacionApi: {},
        comisionesApi: {},
        rubros: vi.fn(),
        pedirPin: vi.fn(),
        recargar: vi.fn(),
        guardarLlaves: vi.fn(),
        abrirComisiones: vi.fn(),
        onPrueba: vi.fn(),
        onResultado: vi.fn(),
      } as never,
    }).body

  it.each<[string, Partial<CuentaCobro>]>([
    ['apagada y sin rubro', { facturarAutomatico: false, rubroId: null }],
    ['apagada y con rubro', { facturarAutomatico: false, rubroId: 7 }],
    ['prendida y con rubro', { facturarAutomatico: true, rubroId: 7 }],
  ])('%s', (_n, cambio) => {
    const h = html(cambio)
    expect(h).toContain('Rubro de la factura')
    expect(h).toContain('Elegí…')
    expect(h).not.toContain('data-testid="cuenta-cambiar-rubro"')
  })
})
