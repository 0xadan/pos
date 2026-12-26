// CP-90, CP-91, RF-08, RF-21, RN-21 (T-NUE-124, propuesta 0131): contrato de la API y textos de las láminas 0131-2 y -5.
import { describe, expect, it, vi } from 'vitest'
import type { Api } from './api'
import {
  botonesCobroCC,
  cierreSinCobro,
  comoCobroCaja,
  crearClienteCobroIntegradoCC,
  notaEsperaCC,
  visualCobroCC,
  type CobroIntegradoCC,
} from './cobroIntegradoCC'

const JSON_COBRO = {
  id: 7, cliente_id: 3, cliente_nombre: 'Marta Giménez', saldo_centavos: 1_840_000, medio: 'QR', estado: 'EsperandoPago', cuenta_cobro_id: 2,
  monto_centavos: 1_000_000, imprimir: true, creado_en: '2026-12-25T15:00:00Z', vence_en: '2026-12-25T15:10:00Z', mensaje: '', sin_conexion: false,
  limitado: false, reintento_en: null, revisar_pago: false, pasado_manual: false, tardio: '', pago_id: null, resultado: null,
}
function cliente(respuesta: unknown) {
  const pedir = vi.fn(async () => respuesta)
  return { pedir, c: crearClienteCobroIntegradoCC({ pedir } as unknown as Api) }
}
async function cobro(p: Partial<CobroIntegradoCC> = {}): Promise<CobroIntegradoCC> {
  return { ...(await cliente({ cobro: JSON_COBRO }).c.ver(3))!, ...p }
}

describe('cliente de la API', () => {
  it('abre con la clave y sin campos vacíos', async () => {
    const { pedir, c } = cliente({ cobro: JSON_COBRO })
    const r = await c.iniciar(3, { claveSolicitud: 'k1', medio: 'QR', montoCentavos: 1_000_000, cuentaCobroId: 2, nota: null, imprimir: true, aFavor: false })
    expect(pedir).toHaveBeenCalledWith('POST', '/api/clientes/3/cobro-integrado', { clave_solicitud: 'k1', medio: 'QR', monto_centavos: 1_000_000, cuenta_cobro_id: 2, imprimir: true })
    expect(r).toMatchObject({ id: 7, clienteNombre: 'Marta Giménez', saldoCentavos: 1_840_000, estado: 'EsperandoPago', resultado: null })
  })

  it('ver sin cobros es null y las acciones van al cobro', async () => {
    expect(await cliente({ cobro: null }).c.ver(3)).toBeNull()
    const { pedir, c } = cliente({ cobro: JSON_COBRO })
    await c.verificar(3, 7)
    await c.cancelar(3, 7)
    await c.pasarAMano(3, 7)
    expect(pedir.mock.calls.map((x) => (x as unknown[])[1])).toEqual(['verificar', 'cancelar', 'manual'].map((a) => `/api/clientes/3/cobro-integrado/7/${a}`))
  })

  it('el pago tardío manda el PIN solo si hay', async () => {
    const { pedir, c } = cliente({ cobro: JSON_COBRO })
    await c.resolverTardio(3, 7, 'anotar')
    await c.resolverTardio(3, 7, 'devuelto', '1234')
    expect(pedir.mock.calls).toEqual([
      ['POST', '/api/clientes/3/cobro-integrado/7/anotar', {}],
      ['POST', '/api/clientes/3/cobro-integrado/7/devuelto', { pin: '1234' }],
    ])
  })
})

describe('lo que se ve', () => {
  it('esperando: el cobro se registra solo (no «la venta se cierra sola»)', async () => {
    const v = visualCobroCC(await cobro(), 0)
    expect(v.titulo).toBe('Que escanee el QR de la caja')
    expect(v.texto).toBe('Le aparece $10.000 en el celular. Cuando paga, el cobro se registra solo: no hace falta tocar nada.')
  })

  it('sin respuesta dice lo mismo que en una venta y aparece cargar a mano', async () => {
    const c = await cobro({ sinConexion: true })
    expect(visualCobroCC(c, 0).titulo).toBe('Mercado Pago no responde')
    expect(botonesCobroCC(c)).toEqual(['cancelar', 'verificar', 'manual'])
    expect(botonesCobroCC(await cobro())).toEqual(['cancelar', 'verificar'])
    expect(comoCobroCaja(c).montoCentavos).toBe(1_000_000)
  })

  it('la nota dice cuánto va a deber, o cuánto queda a favor', async () => {
    expect(notaEsperaCC(await cobro())).toBe('Mientras espera no se puede cambiar de medio ni de monto. Debe $18.400; al entrar el pago va a deber $8.400.')
    expect(notaEsperaCC(await cobro({ saldoCentavos: 800_000 }))).toContain('Debe $8.000; al entrar el pago quedan $2.000 a favor.')
  })

  it('sin cobro: el motivo y cuánto sigue debiendo; solo vencido o rechazado se cobra de nuevo', async () => {
    const vencido = await cobro({ estado: 'Vencido', mensaje: 'El QR venció. No se cobró nada.' })
    expect(cierreSinCobro(vencido)).toEqual({ titulo: 'El QR venció. No se cobró nada.', texto: 'Marta Giménez sigue debiendo $18.400.', deNuevo: true })
    expect(cierreSinCobro({ ...vencido, saldoCentavos: 0 }).texto).toBe('')
    expect(cierreSinCobro({ ...vencido, estado: 'Cancelado' }).deNuevo).toBe(false)
    const tardio = { ...vencido, estado: 'Aprobado' as const, tardio: 'PENDIENTE' as const, mensaje: 'Entró un pago QR de $10.000 de Marta Giménez sin anotar.' }
    expect(cierreSinCobro(tardio)).toEqual({ titulo: tardio.mensaje, texto: '', deNuevo: false })
  })
})
