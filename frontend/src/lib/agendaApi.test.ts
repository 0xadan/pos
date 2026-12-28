// RF-43, RF-90, HU-14, CP-71: cliente de la agenda de proveedores. Contrato: docs/tareas/T-PC6-03/02-plan.md.
// Plan de pantalla T-PC6-03, tanda 1.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteAgenda } from './agendaApi'

function json(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function clienteCon(...respuestas: Response[]) {
  const fetch = vi.fn(async (_ruta: string, _init?: RequestInit) => respuestas.shift() ?? json(500, {}))
  return { fetch, cliente: crearClienteAgenda(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch })) }
}

const pago = {
  id: 3,
  proveedor_id: 4,
  proveedor_nombre: 'Distribuidora Sur',
  concepto: 'Factura A-0001-123',
  monto_centavos: 15000000,
  vence: '2026-12-15',
  estado: 'PENDIENTE',
  situacion: 'VENCIDO',
  dias_para_vencer: -3,
  usuario_id: 1,
  usuario_nombre: 'Dueño',
  cerrado_por_usuario_id: null,
  cerrado_en: null,
  created_at: '2026-12-10T12:00:00Z',
}

const pedido = {
  id: 9, proveedor_id: 4, proveedor_nombre: 'Distribuidora Sur', proveedor_telefono: null, telefono_normalizado: null,
  telefono_valido: false, usuario_id: 1, usuario_nombre: 'Dueño', estado: 'RECIBIDO', incluye_costos: false,
  texto_vista_previa: 'x', texto_enviado: 'x', url_whatsapp: null, total_costo_estimado_centavos: null,
  enviado_en: '2026-12-16T12:00:00Z', cerrado_en: '2026-12-18T19:20:00Z', created_at: '2026-12-16T11:00:00Z',
  updated_at: '2026-12-18T19:20:00Z', items: [],
}

describe('pagos pendientes', () => {
  it('RF-43: «se repite», el del mes siguiente y deshacer un pagado', async () => {
    const { fetch, cliente } = clienteCon(
      json(201, { ...pago, repite: 'mensual' }),
      json(200, { ...pago, estado: 'PAGADO', repite: 'mensual', siguiente: { id: 12, vence: '2027-01-31' } }),
      json(200, { ...pago, id: 14, reabre_pago_id: 3 }),
    )
    await cliente.crearPago({ claveSolicitud: 'k', proveedorId: 4, concepto: 'Alquiler', montoCentavos: 1, vence: '2026-12-31', repite: 'mensual' })
    expect(JSON.parse(fetch.mock.calls[0][1]!.body as string).repite).toBe('mensual')
    expect((await cliente.pagado(3)).siguiente).toEqual({ id: 12, vence: '2027-01-31' })
    const r = await cliente.reabrir(3)
    expect(fetch.mock.calls[2][0]).toBe('/api/pagos-pendientes/3/reabrir')
    expect(r).toMatchObject({ id: 14, reabrePagoId: 3 })
  })

  it('lista con estado, proveedor y límite en la query y mapea a camelCase', async () => {
    const { fetch, cliente } = clienteCon(json(200, [pago]))
    const r = await cliente.pagos({ estado: 'PENDIENTE', proveedorId: 4, limite: 500 })
    expect(fetch.mock.calls[0][0]).toBe('/api/pagos-pendientes?estado=PENDIENTE&proveedor_id=4&limite=500')
    expect(r).toEqual([
      {
        id: 3, proveedorId: 4, proveedorNombre: 'Distribuidora Sur', concepto: 'Factura A-0001-123', montoCentavos: 15000000,
        vence: '2026-12-15', estado: 'PENDIENTE', situacion: 'VENCIDO', diasParaVencer: -3, usuarioId: 1, usuarioNombre: 'Dueño',
        cerradoPorUsuarioId: null, cerradoEn: null, createdAt: '2026-12-10T12:00:00Z',
        repite: null, compraId: null, reabrePagoId: null, reabiertoComoId: null,
      },
    ])
  })

  it('sin filtros no manda query; un pago cerrado trae situación null', async () => {
    const { fetch, cliente } = clienteCon(json(200, [{ ...pago, estado: 'PAGADO', situacion: null, dias_para_vencer: null, cerrado_por_usuario_id: 1, cerrado_en: '2026-12-16T10:00:00Z' }]))
    const r = await cliente.pagos()
    expect(fetch.mock.calls[0][0]).toBe('/api/pagos-pendientes')
    expect(r[0]).toMatchObject({ estado: 'PAGADO', situacion: null, diasParaVencer: null, cerradoPorUsuarioId: 1 })
  })

  it('rechaza situación, estado o importes inválidos (sin decimales)', async () => {
    for (const malo of [{ situacion: 'RARO' }, { estado: 'X' }, { monto_centavos: 1.5 }, { monto_centavos: '100' }, { proveedor_id: null }]) {
      const { cliente } = clienteCon(json(200, [{ ...pago, ...malo }]))
      await expect(cliente.pagos()).rejects.toBeInstanceOf(ErrorApi)
    }
    const { cliente } = clienteCon(json(200, { no: 'lista' }))
    await expect(cliente.pagos()).rejects.toBeInstanceOf(ErrorApi)
  })

  it('crearPago manda el cuerpo con la clave y sin aceptar_repetido; 201 = creado, 200 = ya estaba', async () => {
    const { fetch, cliente } = clienteCon(json(201, pago), json(200, pago))
    const cuerpo = { claveSolicitud: 'k-1', proveedorId: 4, concepto: 'Factura', montoCentavos: 15000000, vence: '2026-12-31' }
    const a = await cliente.crearPago(cuerpo)
    expect(a.creado).toBe(true)
    expect(JSON.parse(fetch.mock.calls[0][1]!.body as string)).toEqual({
      clave_solicitud: 'k-1', proveedor_id: 4, concepto: 'Factura', monto_centavos: 15000000, vence: '2026-12-31',
    })
    const b = await cliente.crearPago({ ...cuerpo, aceptarRepetido: true })
    expect(b.creado).toBe(false)
    expect(JSON.parse(fetch.mock.calls[1][1]!.body as string)).toMatchObject({ clave_solicitud: 'k-1', aceptar_repetido: true })
  })

  it('un 409 trae el código y el mensaje del backend', async () => {
    const { cliente } = clienteCon(json(409, { error: { codigo: 'pago_repetido', mensaje: 'Ya hay un pago igual anotado para el 22/12. ¿Anotarlo de nuevo?' } }))
    await expect(cliente.crearPago({ claveSolicitud: 'k', proveedorId: 4, concepto: 'c', montoCentavos: 1, vence: '2026-12-31' })).rejects.toMatchObject({
      codigo: 'pago_repetido',
      estado: 409,
    })
  })

  it('pagado y anular van por POST con cuerpo {} y devuelven el pago', async () => {
    const { fetch, cliente } = clienteCon(json(200, { ...pago, estado: 'PAGADO', situacion: null, dias_para_vencer: null }), json(200, { ...pago, estado: 'ANULADO', situacion: null, dias_para_vencer: null }))
    expect((await cliente.pagado(3)).estado).toBe('PAGADO')
    expect((await cliente.anularPago(3)).estado).toBe('ANULADO')
    expect(fetch.mock.calls.map((c) => [c[0], c[1]!.method, c[1]!.body])).toEqual([
      ['/api/pagos-pendientes/3/pagado', 'POST', '{}'],
      ['/api/pagos-pendientes/3/anular', 'POST', '{}'],
    ])
  })

  it('pago(id) pide el pago', async () => {
    const { fetch, cliente } = clienteCon(json(200, pago))
    expect((await cliente.pago(3)).id).toBe(3)
    expect(fetch.mock.calls[0][0]).toBe('/api/pagos-pendientes/3')
  })
})

describe('avisos', () => {
  const aviso = {
    codigo: 'PAGO_PROVEEDOR_VENCIDO',
    nivel: 'grave',
    texto: 'Venció el pago a Distribuidora Sur: $ 150.000,00 (Factura)',
    datos: { pago_pendiente_id: 3, proveedor_id: 4, proveedor_nombre: 'Distribuidora Sur', concepto: 'Factura', monto_centavos: 15000000, vence: '2026-12-15', dias_para_vencer: -3 },
  }

  it('mapea la lista de avisos y la vacía', async () => {
    const { fetch, cliente } = clienteCon(json(200, { avisos: [aviso] }), json(200, { avisos: [] }))
    const r = await cliente.avisos()
    expect(fetch.mock.calls[0][0]).toBe('/api/pagos-pendientes/avisos')
    expect(r[0]).toMatchObject({ codigo: 'PAGO_PROVEEDOR_VENCIDO', nivel: 'grave', texto: aviso.texto })
    expect(r[0].datos).toEqual({ pagoPendienteId: 3, proveedorId: 4, proveedorNombre: 'Distribuidora Sur', concepto: 'Factura', montoCentavos: 15000000, vence: '2026-12-15', diasParaVencer: -3 })
    expect(await cliente.avisos()).toEqual([])
  })

  it('un nivel inválido rechaza', async () => {
    const { cliente } = clienteCon(json(200, { avisos: [{ ...aviso, nivel: 'medio' }] }))
    await expect(cliente.avisos()).rejects.toBeInstanceOf(ErrorApi)
  })
})

describe('comparación y cierre de pedidos', () => {
  const comparacion = {
    pedido_id: 9, proveedor_id: 4, proveedor_nombre: 'Distribuidora Sur', estado: 'ENVIADO', enviado_en: '2026-12-16T12:00:00Z', cerrado_en: null,
    compras: [{ id: 5, fecha: '2026-12-18', numero_comprobante: null, origen: 'manual', total_centavos: 9900000 }],
    renglones: [
      { producto_id: 1, descripcion: 'Yerba 1kg', pedido_milesimas: 36000, recibido_milesimas: 30000, faltante_milesimas: 6000, sobrante_milesimas: 0, situacion: 'DE_MENOS' },
      { producto_id: 2, descripcion: 'Azúcar 1kg', pedido_milesimas: 12000, recibido_milesimas: 0, faltante_milesimas: 12000, sobrante_milesimas: 0, situacion: 'FALTA' },
    ],
    resumen: { completos: 0, faltan: 1, de_menos: 1, de_mas: 0, no_pedidos: 0 },
  }

  it('mapea la comparación (enteros en milésimas)', async () => {
    const { fetch, cliente } = clienteCon(json(200, comparacion))
    const r = await cliente.comparacion(9)
    expect(fetch.mock.calls[0][0]).toBe('/api/pedidos/9/comparacion')
    expect(r.renglones[0]).toEqual({ productoId: 1, descripcion: 'Yerba 1kg', pedidoMilesimas: 36000, recibidoMilesimas: 30000, faltanteMilesimas: 6000, sobranteMilesimas: 0, situacion: 'DE_MENOS' })
    expect(r.compras).toEqual([{ id: 5, fecha: '2026-12-18', numeroComprobante: null, origen: 'manual', totalCentavos: 9900000 }])
    expect(r.resumen).toEqual({ completos: 0, faltan: 1, deMenos: 1, deMas: 0, noPedidos: 0 })
    expect(r).toMatchObject({ pedidoId: 9, estado: 'ENVIADO', cerradoEn: null })
  })

  it('una situación o una cantidad inválida rechaza', async () => {
    for (const r0 of [{ situacion: 'RARA' }, { faltante_milesimas: 0.5 }]) {
      const { cliente } = clienteCon(json(200, { ...comparacion, renglones: [{ ...comparacion.renglones[0], ...r0 }] }))
      await expect(cliente.comparacion(9)).rejects.toBeInstanceOf(ErrorApi)
    }
  })

  it('pedido anulado: 409 con su código', async () => {
    const { cliente } = clienteCon(json(409, { error: { codigo: 'pedido_anulado', mensaje: 'Ese pedido está anulado.' } }))
    await expect(cliente.comparacion(9)).rejects.toMatchObject({ codigo: 'pedido_anulado', estado: 409 })
  })

  it('recibido y anular devuelven el Pedido con el mapeo de reposición', async () => {
    const { fetch, cliente } = clienteCon(json(200, pedido), json(200, { ...pedido, estado: 'ANULADO' }))
    const a = await cliente.recibido(9)
    expect(a).toMatchObject({ id: 9, estado: 'RECIBIDO', cerradoEn: '2026-12-18T19:20:00Z', proveedorNombre: 'Distribuidora Sur' })
    expect((await cliente.anularPedido(9)).estado).toBe('ANULADO')
    expect(fetch.mock.calls.map((c) => [c[0], c[1]!.method, c[1]!.body])).toEqual([
      ['/api/pedidos/9/recibido', 'POST', '{}'],
      ['/api/pedidos/9/anular', 'POST', '{}'],
    ])
  })

  it('409 pedido_con_compras al anular', async () => {
    const { cliente } = clienteCon(json(409, { error: { codigo: 'pedido_con_compras', mensaje: 'Ese pedido ya tiene compras: marcalo como recibido.' } }))
    await expect(cliente.anularPedido(9)).rejects.toMatchObject({ codigo: 'pedido_con_compras', message: 'Ese pedido ya tiene compras: marcalo como recibido.' })
  })
})
