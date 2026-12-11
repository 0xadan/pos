// T-PC2-02 tanda 4. RF-07, RNF-04, RN-21: cliente y textos de la conexión con
// Mercado Pago. Contrato HTTP: pagos/adaptadores/http/mercadopago_test.go.
//
// Contrato (lib/cuentasMP.ts):
//
//   export interface ResultadoMP { cuenta: CuentaCobro; avisos: string[] }
//   export interface SucursalMP { id: string; nombre: string }
//   export interface CajaMP { externalId: string; nombre: string; sucursalId: string; modo: string }
//   export interface TerminalMP { id: string; sucursalId: string; modo: string } // T-PC2-06
//   export function crearClienteMP(api: Api): {
//     conectar(id: number, token: string, pin: string): Promise<ResultadoMP>
//     verificar(id: number): Promise<ResultadoMP>
//     sucursales(id: number): Promise<SucursalMP[]>
//     cajas(id: number): Promise<CajaMP[]>
//     elegirCaja(id: number, sucursalId: string, externalPosId: string, pin: string): Promise<ResultadoMP>
//     listarTerminalesMP(id: number): Promise<TerminalMP[]>                // T-PC2-06
//     guardarTerminalMP(id: number, terminalId: string, pin: string): Promise<CuentaCobro> // T-PC2-06
//     quitar(id: number, pin: string): Promise<CuentaCobro>
//   }
//   export function estadoMP(c: CuentaCobro): { conectada: boolean; texto: string }
//   export function textosAvisos(avisos: string[]): string[]
//   export function cajasDeSucursal(cajas: CajaMP[], sucursalId: string): CajaMP[]
//
// CuentaCobro (cuentasApi.ts) suma mpUserId, mpStoreId, mpExternalPosId y tieneToken.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteCuentas, type CuentaCobro } from './cuentasApi'
import { cajasDeSucursal, crearClienteMP, estadoMP, textosAvisos } from './cuentasMP'

const TOKEN = 'TEST-centinela-vitest-4b1a'
const PIN = '7391'

const CUENTA_JSON = {
  id: 7, cuit: '20123456786', tipo: 'MP', nombre: 'MP Mostrador', alias: null, cvu: null, terminal_id: null,
  admite_transferencia: true, admite_qr: true, admite_tarjeta: false, activo: true,
  created_at: '2026-12-08T12:00:00Z', updated_at: '2026-12-08T12:00:00Z',
  mp_user_id: '100001', mp_store_id: 'S1', mp_external_pos_id: 'CAJA1', tiene_token: true,
}
const CUENTA_MP = { id: 7, tipo: 'MP', mpUserId: '100001', mpStoreId: 'S1', mpExternalPosId: 'CAJA1', tieneToken: true }

function armar(estado: number, cuerpo: unknown) {
  const f = vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) =>
    new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } }),
  )
  const api = crearApi({ fetch: f as unknown as typeof fetch })
  const llamada = () => {
    const [url, init] = f.mock.calls[0]
    return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
  }
  return { api, mp: crearClienteMP(api), llamada }
}

describe('cliente de Mercado Pago (RF-07, RN-21)', () => {
  it('el listado de cuentas trae los datos de MP', async () => {
    const { api } = armar(200, { cuentas: [CUENTA_JSON] })
    expect((await crearClienteCuentas(api).listar())[0]).toMatchObject(CUENTA_MP)
  })

  it('conecta con token y PIN, y el resultado no retiene ninguno (RNF-04)', async () => {
    const { mp, llamada } = armar(200, { cuenta: CUENTA_JSON, avisos: ['sin_caja'] })
    const r = await mp.conectar(7, TOKEN, PIN)
    expect(llamada()).toEqual({ url: '/api/cuentas-cobro/7/mp', metodo: 'POST', cuerpo: { token: TOKEN, pin: PIN } })
    expect(r.cuenta).toMatchObject(CUENTA_MP)
    expect(r.avisos).toEqual(['sin_caja'])
    expect(JSON.stringify([r, mp])).not.toContain(TOKEN)
  })

  it('un rechazo llega con el mensaje del backend y sin el token (RNF-04)', async () => {
    const { mp } = armar(409, { error: { codigo: 'mp_token_rechazado', mensaje: 'Mercado Pago rechazó el token.' } })
    const e = await mp.conectar(7, TOKEN, PIN).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).message).toBe('Mercado Pago rechazó el token.')
    expect(JSON.stringify(e)).not.toContain(TOKEN)
  })

  it('verifica sin PIN', async () => {
    const { mp, llamada } = armar(200, { cuenta: CUENTA_JSON, avisos: [] })
    await mp.verificar(7)
    expect(llamada()).toEqual({ url: '/api/cuentas-cobro/7/mp/verificar', metodo: 'POST', cuerpo: {} })
  })

  it('lista sucursales y cajas', async () => {
    const s = armar(200, { sucursales: [{ id: 'S1', nombre: 'Almacén' }] })
    expect(await s.mp.sucursales(7)).toEqual([{ id: 'S1', nombre: 'Almacén' }])
    expect(s.llamada()).toMatchObject({ url: '/api/cuentas-cobro/7/mp/sucursales', metodo: 'GET' })

    const c = armar(200, { cajas: [{ external_id: 'CAJA1', nombre: 'Caja 1', sucursal_id: 'S1', modo: 'pdv' }] })
    expect(await c.mp.cajas(7)).toEqual([{ externalId: 'CAJA1', nombre: 'Caja 1', sucursalId: 'S1', modo: 'pdv' }])
    expect(c.llamada()).toMatchObject({ url: '/api/cuentas-cobro/7/mp/cajas', metodo: 'GET' })
  })

  it('elige la caja y quita la conexión con PIN', async () => {
    const a = armar(200, { cuenta: CUENTA_JSON, avisos: ['caja_sin_pdv'] })
    expect((await a.mp.elegirCaja(7, 'S1', 'CAJA1', PIN)).avisos).toEqual(['caja_sin_pdv'])
    expect(a.llamada()).toEqual({
      url: '/api/cuentas-cobro/7/mp/caja', metodo: 'PUT',
      cuerpo: { sucursal_id: 'S1', external_pos_id: 'CAJA1', pin: PIN },
    })

    const q = armar(200, { cuenta: { ...CUENTA_JSON, tipo: 'MANUAL', mp_store_id: null, mp_external_pos_id: null, tiene_token: false } })
    expect(await q.mp.quitar(7, PIN)).toMatchObject({ tipo: 'MANUAL', tieneToken: false, mpExternalPosId: null })
    expect(q.llamada()).toEqual({ url: '/api/cuentas-cobro/7/mp/quitar', metodo: 'POST', cuerpo: { pin: PIN } })
  })
})

describe('estado y avisos (RF-07)', () => {
  const cuenta = (extra: Partial<CuentaCobro>): CuentaCobro => ({
    id: 7, cuit: '20123456786', tipo: 'MP', nombre: 'MP', admiteTransferencia: true, admiteQr: true,
    admiteTarjeta: false, activo: true, ...extra,
  })

  it.each<[string, Partial<CuentaCobro>, boolean, string]>([
    ['Manual', { tipo: 'MANUAL' }, false, ''],
    // Quitar conserva mp_user_id: no cuenta como conectada.
    ['quitada', { tipo: 'MANUAL', mpUserId: '100001', tieneToken: false }, false, ''],
    ['con caja', { tieneToken: true, mpExternalPosId: 'CAJA1' }, true, 'Mercado Pago conectado'],
    ['sin caja', { tieneToken: true, mpExternalPosId: null }, true, 'Mercado Pago conectado · sin caja: no sirve para QR'],
  ])('cuenta %s', (_, extra, conectada, texto) => {
    expect(estadoMP(cuenta(extra))).toEqual({ conectada, texto })
  })

  it('traduce los avisos y descarta los desconocidos', () => {
    expect(textosAvisos(['sin_caja', 'caja_sin_pdv', 'cuit_distinto', 'otro'])).toEqual([
      'Sin caja elegida: no sirve para cobrar con QR.',
      'Esa caja no está en modo PDV: revisala en Mercado Pago.',
      'El CUIT de Mercado Pago no coincide con el de la cuenta.',
    ])
  })

  it('ofrece solo las cajas de la sucursal elegida', () => {
    const cajas = [
      { externalId: 'CAJA1', nombre: 'Caja 1', sucursalId: 'S1', modo: 'pdv' },
      { externalId: 'CAJA2', nombre: 'Caja 2', sucursalId: 'S2', modo: 'standalone' },
    ]
    expect(cajasDeSucursal(cajas, 'S2')).toEqual([cajas[1]])
    expect(cajasDeSucursal(cajas, '')).toEqual([])
  })
})

// T-PC2-06 tanda 3: RF-07, RF-53, RN-21, RNF-04 — terminales Point de MP.
describe('terminales Point de Mercado Pago (RF-07, RF-53, RN-21)', () => {
  it('listarTerminalesMP consulta GET /mp/terminales y mapea sucursal_id', async () => {
    const t = armar(200, {
      terminales: [
        { id: 'TERM-1', sucursal_id: 'S1', modo: 'PDV' },
        { id: 'TERM-2', sucursal_id: 'S2', modo: 'STANDALONE' },
      ],
    })
    expect(await t.mp.listarTerminalesMP(7)).toEqual([
      { id: 'TERM-1', sucursalId: 'S1', modo: 'PDV' },
      { id: 'TERM-2', sucursalId: 'S2', modo: 'STANDALONE' },
    ])
    expect(t.llamada()).toEqual({ url: '/api/cuentas-cobro/7/mp/terminales', metodo: 'GET', cuerpo: undefined })

    const vacio = armar(200, { terminales: null })
    expect(await vacio.mp.listarTerminalesMP(7)).toEqual([])
  })

  it('guardarTerminalMP envía PUT /mp/terminal con terminal_id y pin sin retener el PIN (RN-21, RNF-04)', async () => {
    const a = armar(200, { cuenta: { ...CUENTA_JSON, terminal_id: 'TERM-1', admite_tarjeta: true } })
    const cuenta = await a.mp.guardarTerminalMP(7, 'TERM-1', PIN)
    expect(a.llamada()).toEqual({
      url: '/api/cuentas-cobro/7/mp/terminal',
      metodo: 'PUT',
      cuerpo: { terminal_id: 'TERM-1', pin: PIN },
    })
    expect(cuenta).toMatchObject({ id: 7, terminalId: 'TERM-1', admiteTarjeta: true })
    expect(JSON.stringify(cuenta)).not.toContain(PIN)
  })

  it('guardarTerminalMP propaga error de PIN incorrecto como ErrorApi', async () => {
    const a = armar(403, { error: { codigo: 'pin_incorrecto', mensaje: 'El PIN no es correcto.' } })
    const e = await a.mp.guardarTerminalMP(7, 'TERM-1', '0000').catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).message).toBe('El PIN no es correcto.')
  })
})
