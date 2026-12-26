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
