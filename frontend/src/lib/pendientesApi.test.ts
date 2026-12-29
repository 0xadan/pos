// T-PC3-08: cliente de facturación pendiente. 7.4, RN-21, CU-02.
// Contrato HTTP: docs/tareas/T-PC3-08/02-plan.md (sección API).
//
// Contrato (lib/pendientesApi.ts):
//   crearClientePendientes(api): {
//     listar(): Promise<Pendientes>                                   // GET /api/fiscal/pendientes
//     leerReceptor(id, pin): Promise<ReceptorCompleto>                // POST /api/fiscal/comprobantes/{id}/receptor {pin}
//     reenviar(id, pin, receptor|null): Promise<void>                 // POST .../reenviar {pin, receptor}
//     descartar(id, pin, motivo): Promise<void>                       // POST .../descartar {pin, motivo}
//     destrabar(id, pin, motivo, confirmarConflicto?): Promise<ResultadoDestrabe>  // POST .../destrabar
//   }
//   409 conflicto_arca: rechaza con ErrorConflictoArca (ErrorApi + .conflicto = {arca, propio}).
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { ErrorConflictoArca, crearClientePendientes } from './pendientesApi'

const COMPROBANTE = {
  id: 7, venta_id: 40, pago_id: 91, cuit: '20300000011', punto_venta: 3, tipo_cbte: 11, numero: null, fecha_cbte: null,
  limite_fecha: null, monto_centavos: 125_050, estado: 'RechazadaARCA', intentos: 1, creado: '2026-12-12T10:00:00Z',
  motivo: 'RECHAZADO', codigo: '10015', receptor: { doc_tipo: 96, doc_nro_enmascarado: '*****111', condicion_iva: 5 },
  rechazo: [{ codigo: '10015', mensaje: 'Documento inválido' }], acciones: ['reenviar', 'descartar'], alerta: true,
}

function armar(estado: number, cuerpo: unknown) {
  const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) =>
    new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } }),
  )
  const api = crearApi({ fetch: f as unknown as typeof fetch })
  const llamada = () => {
    const [url, init] = f.mock.calls[0]
    return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
  }
  return { cliente: crearClientePendientes(api), f, llamada }
}

describe('listar', () => {
  // B-015 (auditoría 2026-12-26)
  it('lee el cobro recibido de un pedido de factura sin venta', async () => {
    const { cliente } = armar(200, {
      alertas: 1,
      comprobantes: [],
      eventos: [{ id: 6, evento: 'CobroRecibidoFacturacionPedida', estado: 'PENDIENTE', motivo: 'SIN_PUNTO_VENTA', codigo: null, venta_id: null, pago_id: null, cobro_recibido_id: 12, intentos: 0, creado: '2026-12-12T09:00:00Z', alerta: true, medio: 'Transferencia', cuenta_nombre: 'Verdulería', monto_centavos: 1_300_000, numero_ticket: null }],
      omitidos: [],
    })
    const r = await cliente.listar()
    expect(r.eventos[0]).toMatchObject({ id: 6, ventaId: null, pagoId: null, cobroRecibidoId: 12, medio: 'Transferencia', cuentaNombre: 'Verdulería', montoCentavos: 1_300_000 })
  })

  it('pide el listado y pasa a camelCase con nulos explícitos', async () => {
    const { cliente, llamada } = armar(200, {
      alertas: 3,
      comprobantes: [COMPROBANTE],
      eventos: [{ id: 5, evento: 'VentaFacturacionPedida', estado: 'ERROR', motivo: 'SIN_PUNTO_VENTA', codigo: null, venta_id: 40, pago_id: null, intentos: 2, creado: '2026-12-12T09:00:00Z', alerta: true }],
      omitidos: [{ evento_id: 9, venta_id: 41, pago_id: null, creado: '2026-12-12T08:00:00Z', alerta: false }],
    })
    const r = await cliente.listar()
    expect(llamada()).toMatchObject({ url: '/api/fiscal/pendientes', metodo: 'GET' })
    expect(r.alertas).toBe(3)
    expect(r.comprobantes[0]).toMatchObject({
      id: 7, ventaId: 40, pagoId: 91, puntoVenta: 3, tipoCbte: 11, numero: null, fechaCbte: null, limiteFecha: null,
      montoCentavos: 125_050, estado: 'RechazadaARCA', motivo: 'RECHAZADO', codigo: '10015', acciones: ['reenviar', 'descartar'],
      receptor: { docTipo: 96, docNroEnmascarado: '*****111', condicionIva: 5 },
      rechazo: [{ codigo: '10015', mensaje: 'Documento inválido' }],
    })
    expect(r.eventos[0]).toMatchObject({ id: 5, motivo: 'SIN_PUNTO_VENTA', ventaId: 40, pagoId: null, cobroRecibidoId: null, estado: 'ERROR' })
    expect(r.omitidos[0]).toEqual({ eventoId: 9, ventaId: 41, pagoId: null, creado: '2026-12-12T08:00:00Z', alerta: false })
  })

  it('tolera listas ausentes (null) como vacías', async () => {
    const { cliente } = armar(200, { alertas: 0, comprobantes: null, eventos: null, omitidos: null })
    expect(await cliente.listar()).toEqual({ alertas: 0, comprobantes: [], eventos: [], omitidos: [] })
  })
})

describe('acciones con PIN', () => {
  it('leerReceptor manda solo el PIN y devuelve el documento completo', async () => {
    const { cliente, llamada } = armar(200, { doc_tipo: 96, doc_nro: '11111111', condicion_iva: 5 })
    const r = await cliente.leerReceptor(7, '7391')
    expect(llamada()).toMatchObject({ url: '/api/fiscal/comprobantes/7/receptor', metodo: 'POST', cuerpo: { pin: '7391' } })
    expect(r).toEqual({ docTipo: 96, docNro: '11111111', condicionIva: 5 })
  })

  it('reenviar con receptor corregido', async () => {
    const { cliente, llamada } = armar(200, COMPROBANTE)
    await cliente.reenviar(7, '7391', { docTipo: 96, docNro: '22222222', condicionIva: 5 })
    expect(llamada()).toMatchObject({
      url: '/api/fiscal/comprobantes/7/reenviar', metodo: 'POST',
      cuerpo: { pin: '7391', receptor: { doc_tipo: 96, doc_nro: '22222222', condicion_iva: 5 } },
    })
  })

  it('reenviar sin receptor manda null (NC)', async () => {
    const { cliente, llamada } = armar(200, COMPROBANTE)
    await cliente.reenviar(7, '7391', null)
    expect(llamada().cuerpo).toEqual({ pin: '7391', receptor: null })
  })

  it('reenviar con motivo lo manda sin espacios; un 400 llega tal cual, sin reenviar solo', async () => {
    const { cliente, llamada } = armar(200, COMPROBANTE)
    await cliente.reenviar(7, '7391', null, ' Faltaba un dígito ')
    expect(llamada().cuerpo).toEqual({ pin: '7391', receptor: null, motivo: 'Faltaba un dígito' })
  })

  it('descartar manda el motivo sin espacios sobrantes', async () => {
    const { cliente, llamada } = armar(200, COMPROBANTE)
    await cliente.descartar(7, '7391', '  El cliente se fue  ')
    expect(llamada()).toMatchObject({ url: '/api/fiscal/comprobantes/7/descartar', cuerpo: { pin: '7391', motivo: 'El cliente se fue' } })
  })

  it('destrabar devuelve el resultado y no manda confirmar_conflicto si no se pide', async () => {
    const { cliente, llamada } = armar(200, { resultado: 'REENCOLADO', comprobante: COMPROBANTE })
    const r = await cliente.destrabar(7, '7391', 'Se cayó internet')
    expect(llamada()).toMatchObject({ url: '/api/fiscal/comprobantes/7/destrabar', cuerpo: { pin: '7391', motivo: 'Se cayó internet' } })
    expect(llamada().cuerpo).not.toHaveProperty('confirmar_conflicto')
    expect(r.resultado).toBe('REENCOLADO')
  })

  it('destrabar confirmando el conflicto lo manda', async () => {
    const { cliente, llamada } = armar(200, { resultado: 'LIBERADO', comprobante: COMPROBANTE })
    await cliente.destrabar(7, '7391', 'ARCA tiene otra', true)
    expect(llamada().cuerpo).toEqual({ pin: '7391', motivo: 'ARCA tiene otra', confirmar_conflicto: true })
  })

  // SIM-20261228 M3 (RN-21): la respuesta real no trae los datos del cliente (`comprobanteSalida` del backend).
  it('destrabar con la respuesta real del servidor devuelve el resultado, no un error', async () => {
    const { cliente } = armar(200, { resultado: 'LIBERADO', comprobante: { id: 7, estado: 'RechazadaARCA', tipo_cbte: 11, monto_centavos: 165_000 } })
    await expect(cliente.destrabar(7, '7391', 'ARCA no lo tiene')).resolves.toEqual({ resultado: 'LIBERADO' })
  })

  it('un id inválido no sale a la red', async () => {
    const { cliente, f } = armar(200, {})
    await expect(cliente.descartar(0, '1', 'x')).rejects.toMatchObject({ codigo: 'datos_invalidos' })
    expect(f).not.toHaveBeenCalled()
  })
})

describe('errores', () => {
  it('conflicto_arca rechaza con ErrorConflictoArca y los dos lados', async () => {
    const lado = { numero: 124, fecha_cbte: '2026-12-10', monto_centavos: 100_000, doc_tipo: 96, doc_nro_enmascarado: '*****678' }
    const { cliente } = armar(409, {
      error: { codigo: 'conflicto_arca', mensaje: 'ARCA tiene otro comprobante con ese número.', arca: lado, propio: { ...lado, monto_centavos: 125_050 } },
    })
    const e = await cliente.destrabar(7, '7391', 'motivo').catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorConflictoArca)
    expect(e).toBeInstanceOf(ErrorApi)
    const c = (e as ErrorConflictoArca).conflicto
    expect(c.arca).toEqual({ numero: 124, fechaCbte: '2026-12-10', montoCentavos: 100_000, docTipo: 96, docNroEnmascarado: '*****678' })
    expect(c.propio.montoCentavos).toBe(125_050)
  })

  it('conflicto_arca también se lee si arca/propio vienen al costado del error', async () => {
    const lado = { numero: 1, fecha_cbte: '2026-12-10', monto_centavos: 1, doc_tipo: 96, doc_nro_enmascarado: '*****678' }
    const { cliente } = armar(409, { error: { codigo: 'conflicto_arca', mensaje: 'x' }, arca: lado, propio: lado })
    await expect(cliente.destrabar(7, '1234', 'm')).rejects.toBeInstanceOf(ErrorConflictoArca)
  })

  it('otros errores pasan como ErrorApi con su código', async () => {
    const { cliente } = armar(409, { error: { codigo: 'no_trabado', mensaje: 'Ese comprobante no está trabado.' } })
    const e = await cliente.destrabar(7, '1234', 'm').catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect(e).not.toBeInstanceOf(ErrorConflictoArca)
    expect(e).toMatchObject({ codigo: 'no_trabado', estado: 409 })
  })
})
