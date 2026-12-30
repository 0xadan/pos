// RF-18, RF-90, HU-14, CP-70: cliente de Reposición y pedidos a proveedor. Contrato: docs/tareas/T-PC6-02/02-plan.md.
// Plan T-PC6-02, tanda 1.
//
// Contrato que asumen estas pruebas (frontend/src/lib/reposicionApi.ts):
//   export function crearClienteReposicion(api: Api): ClienteReposicion
//   reposicion({dias?, proveedorId?}) · pedidos({estado?, proveedorId?, limite?}) · crear(cuerpo) · pedido(id)
//   guardar(id, cuerpo) · descartar(id) · enviar(id)
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, crearApi } from './api'
import { crearClienteReposicion } from './reposicionApi'

function json(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function clienteCon(responder: () => Response) {
  const fetch = vi.fn(async (_ruta: string, _init?: RequestInit) => responder())
  return { fetch, cliente: crearClienteReposicion(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch })) }
}

const itemRepo = {
  producto_id: 7,
  nombre: 'Yerba 1kg',
  marca: 'Playadito',
  tipo: 'NORMAL',
  rubro_id: 2,
  rubro_nombre: 'Almacén',
  categoria_id: 3,
  categoria_nombre: 'Yerbas',
  vendido_milesimas: 24000,
  cantidad_sugerida_milesimas: 24000,
  tickets: 9,
  unidades_por_pack: 12,
  ultimo_costo_centavos: 125050,
  costo_real: true,
}

const repo = {
  dias: 7,
  desde_fecha: '2026-12-10',
  hasta_fecha: '2026-12-16',
  grupos: [
    {
      proveedor_id: 4,
      proveedor_nombre: 'Distribuidora Sur',
      proveedor_activo: true,
      telefono: '011 1234-5678',
      telefono_normalizado: '5491112345678',
      telefono_valido: true,
      items: [itemRepo],
    },
    {
      proveedor_id: 5,
      proveedor_nombre: 'Sin tel',
      proveedor_activo: true,
      telefono: null,
      telefono_normalizado: null,
      telefono_valido: false,
      items: [{ ...itemRepo, producto_id: 8, marca: null, ultimo_costo_centavos: null, costo_real: false }],
    },
  ],
  sin_proveedor: [{ ...itemRepo, producto_id: 9 }],
}

const pedido = {
  id: 11,
  proveedor_id: 4,
  proveedor_nombre: 'Distribuidora Sur',
  proveedor_telefono: '011 1234-5678',
  telefono_normalizado: '5491112345678',
  telefono_valido: true,
  usuario_id: 1,
  usuario_nombre: 'Dueño',
  estado: 'BORRADOR',
  incluye_costos: false,
  texto_vista_previa: 'Yerba 1kg x 36',
  texto_enviado: null,
  url_whatsapp: null,
  total_costo_estimado_centavos: 0,
  enviado_en: null,
  cerrado_en: null,
  created_at: '2026-12-16T13:42:00Z',
  updated_at: '2026-12-16T13:42:00Z',
  items: [
    {
      id: 1,
      producto_id: 7,
      tipo: 'NORMAL',
      descripcion: 'Yerba 1kg',
      cantidad_milesimas: 36000,
      unidades_por_pack: 12,
      cantidad_sugerida_milesimas: 24000,
      ultimo_costo_centavos: 125050,
    },
    {
      id: 2,
      producto_id: 8,
      tipo: 'PESABLE',
      descripcion: 'Queso',
      cantidad_milesimas: 4200,
      unidades_por_pack: 1,
      cantidad_sugerida_milesimas: null,
      ultimo_costo_centavos: null,
    },
  ],
}

describe('reposicion (RF-18)', () => {
  it('CP-87: trae quién anotó «Se acabó» y cuántos le faltan al borrador', async () => {
    const anotado = { anotado_en: '2026-12-25T12:00:00.000Z', usuario_id: 2, usuario_nombre: 'Marta' }
    const g = { ...repo.grupos[0], items: [{ ...itemRepo, anotado }, itemRepo], anotados: 1, anotados_fuera_del_borrador: 1 }
    const r = await clienteCon(() => json(200, { ...repo, grupos: [g, repo.grupos[1]] })).cliente.reposicion()
    expect(r.grupos[0].items.map((i) => i.anotado)).toEqual([{ anotadoEn: anotado.anotado_en, usuarioNombre: 'Marta', nivel: 'ACABADO' }, null])
    expect(r.grupos.map((x) => x.anotadosFueraDelBorrador)).toEqual([1, 0])
  })

  it('RF-18, RF-78: trae el motivo, el nivel y si mira desde la última compra', async () => {
    const poco = { ...itemRepo, motivo: 'QUEDA_POCO', anotado: { anotado_en: '2026-12-25T12:00:00.000Z', usuario_id: 2, usuario_nombre: 'Marta', nivel: 'POCO' } }
    const r = await clienteCon(() => json(200, { ...repo, desde_ultima_compra: true, grupos: [{ ...repo.grupos[0], items: [poco, itemRepo] }] })).cliente.reposicion()
    expect(r.desdeUltimaCompra).toBe(true)
    expect(r.grupos[0].items.map((i) => [i.motivo, i.anotado?.nivel])).toEqual([['QUEDA_POCO', 'POCO'], [null, undefined]])
  })

  it('mapea los grupos, el sin proveedor y los ítems a camelCase', async () => {
    const { cliente, fetch } = clienteCon(() => json(200, repo))
    const r = await cliente.reposicion({ dias: 7 })
    expect(fetch.mock.calls[0][0]).toBe('/api/reposicion?dias=7')
    expect(r.dias).toBe(7)
    expect(r.desdeFecha).toBe('2026-12-10')
    expect(r.hastaFecha).toBe('2026-12-16')
    expect(r.grupos).toHaveLength(2)
    const g = r.grupos[0]
    expect(g.proveedorId).toBe(4)
    expect(g.proveedorNombre).toBe('Distribuidora Sur')
    expect(g.proveedorActivo).toBe(true)
    expect(g.telefonoNormalizado).toBe('5491112345678')
    expect(g.telefonoValido).toBe(true)
    expect(g.items[0]).toMatchObject({
      productoId: 7,
      nombre: 'Yerba 1kg',
      marca: 'Playadito',
      tipo: 'NORMAL',
      rubroNombre: 'Almacén',
      vendidoMilesimas: 24000,
      cantidadSugeridaMilesimas: 24000,
      unidadesPorPack: 12,
      ultimoCostoCentavos: 125050,
      costoReal: true,
    })
    expect(r.grupos[1].telefono).toBeNull()
    expect(r.grupos[1].items[0].marca).toBeNull()
    expect(r.grupos[1].items[0].ultimoCostoCentavos).toBeNull()
    expect(r.sinProveedor[0].productoId).toBe(9)
  })

  it('arma la query con días y proveedor; sin filtros no manda nada', async () => {
    const a = clienteCon(() => json(200, repo))
    await a.cliente.reposicion({ dias: 30, proveedorId: 4 })
    expect(a.fetch.mock.calls[0][0]).toBe('/api/reposicion?dias=30&proveedor_id=4')
    const b = clienteCon(() => json(200, repo))
    await b.cliente.reposicion({ proveedorId: null })
    expect(b.fetch.mock.calls[0][0]).toBe('/api/reposicion')
  })

  it('RF-18: desde la última compra va como desde=ultima_compra', async () => {
    const a = clienteCon(() => json(200, repo))
    await a.cliente.reposicion({ desdeUltimaCompra: true })
    expect(a.fetch.mock.calls[0][0]).toBe('/api/reposicion?desde=ultima_compra')
  })

  it('RF-78: el motivo de cada renglón viaja al crear el pedido', async () => {
    const { cliente, fetch } = clienteCon(() => json(201, { id: 1, items: [] }))
    await cliente.crear({ proveedorId: 4, incluyeCostos: false, items: [{ productoId: 7, cantidadMilesimas: 1000, unidadesPorPack: 1, cantidadSugeridaMilesimas: null, motivo: 'SE_ACABO' }] }).catch(() => undefined)
    expect(JSON.parse(String(fetch.mock.calls[0][1]?.body)).items[0].motivo).toBe('SE_ACABO')
  })

  it('un 400 trae el código y el mensaje del backend', async () => {
    const { cliente } = clienteCon(() => json(400, { error: { codigo: 'datos_invalidos', mensaje: 'Elegí entre 1 y 90 días.' } }))
    await expect(cliente.reposicion({ dias: 91 })).rejects.toMatchObject({ codigo: 'datos_invalidos', message: 'Elegí entre 1 y 90 días.', estado: 400 })
  })

  it('un tipo inválido da ErrorApi genérico', async () => {
    const { cliente } = clienteCon(() => json(200, { ...repo, dias: 'siete' }))
    const e = await cliente.reposicion({}).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).message).toBe(MENSAJE_GENERICO)
  })

  it('un ítem con tipo PRECIO_LIBRE o importe fraccionario es inválido', async () => {
    const mal = { ...repo, sin_proveedor: [{ ...itemRepo, tipo: 'PRECIO_LIBRE' }] }
    await expect(clienteCon(() => json(200, mal)).cliente.reposicion({})).rejects.toBeInstanceOf(ErrorApi)
    const mal2 = { ...repo, sin_proveedor: [{ ...itemRepo, ultimo_costo_centavos: 12.5 }] }
    await expect(clienteCon(() => json(200, mal2)).cliente.reposicion({})).rejects.toBeInstanceOf(ErrorApi)
  })
})

describe('pedidos (listado)', () => {
  const fila = {
    id: 11,
    proveedor_id: 4,
    proveedor_nombre: 'Distribuidora Sur',
    telefono_valido: true,
    usuario_id: 1,
    usuario_nombre: 'Dueño',
    estado: 'ENVIADO',
    incluye_costos: true,
    cantidad_items: 3,
    enviado_en: '2026-12-16T13:42:00Z',
    cerrado_en: null,
    created_at: '2026-12-16T13:00:00Z',
    updated_at: '2026-12-16T13:42:00Z',
  }

  it('mapea las filas y arma la query con estado, proveedor y límite', async () => {
    const { cliente, fetch } = clienteCon(() => json(200, [fila, { ...fila, id: 10, estado: 'BORRADOR', enviado_en: null }]))
    const r = await cliente.pedidos({ estado: 'ENVIADO', proveedorId: 4, limite: 500 })
    expect(fetch.mock.calls[0][0]).toBe('/api/pedidos?estado=ENVIADO&proveedor_id=4&limite=500')
    expect(r).toHaveLength(2)
    expect(r[0]).toMatchObject({ id: 11, proveedorNombre: 'Distribuidora Sur', usuarioNombre: 'Dueño', estado: 'ENVIADO', incluyeCostos: true, cantidadItems: 3, enviadoEn: '2026-12-16T13:42:00Z', cerradoEn: null, createdAt: '2026-12-16T13:00:00Z' })
    expect(r[1].enviadoEn).toBeNull()
  })

  it('sin filtros va a /api/pedidos', async () => {
    const { cliente, fetch } = clienteCon(() => json(200, []))
    expect(await cliente.pedidos()).toEqual([])
    expect(fetch.mock.calls[0][0]).toBe('/api/pedidos')
  })

  it('una respuesta que no es lista es inválida', async () => {
    await expect(clienteCon(() => json(200, { x: 1 })).cliente.pedidos()).rejects.toBeInstanceOf(ErrorApi)
  })
})

describe('pedido, crear, guardar, descartar y enviar', () => {
  const cuerpo = {
    proveedorId: 4,
    incluyeCostos: false,
    items: [
      { productoId: 7, cantidadMilesimas: 36000, unidadesPorPack: 12, cantidadSugeridaMilesimas: 24000 },
      { productoId: 8, cantidadMilesimas: 4200, unidadesPorPack: 1, cantidadSugeridaMilesimas: null },
    ],
  }
  const esperado = {
    proveedor_id: 4,
    incluye_costos: false,
    items: [
      { producto_id: 7, cantidad_milesimas: 36000, unidades_por_pack: 12, cantidad_sugerida_milesimas: 24000 },
      { producto_id: 8, cantidad_milesimas: 4200, unidades_por_pack: 1, cantidad_sugerida_milesimas: null },
    ],
  }

  it('pedido(id) mapea el detalle completo', async () => {
    const { cliente, fetch } = clienteCon(() => json(200, pedido))
    const p = await cliente.pedido(11)
    expect(fetch.mock.calls[0][0]).toBe('/api/pedidos/11')
    expect(p).toMatchObject({
      id: 11,
      proveedorId: 4,
      proveedorNombre: 'Distribuidora Sur',
      proveedorTelefono: '011 1234-5678',
      telefonoNormalizado: '5491112345678',
      telefonoValido: true,
      usuarioNombre: 'Dueño',
      estado: 'BORRADOR',
      incluyeCostos: false,
      textoVistaPrevia: 'Yerba 1kg x 36',
      textoEnviado: null,
      urlWhatsapp: null,
      totalCostoEstimadoCentavos: 0,
      enviadoEn: null,
    })
    expect(p.items[0]).toEqual({ id: 1, productoId: 7, tipo: 'NORMAL', descripcion: 'Yerba 1kg', cantidadMilesimas: 36000, unidadesPorPack: 12, cantidadSugeridaMilesimas: 24000, ultimoCostoCentavos: 125050 })
    expect(p.items[1]).toMatchObject({ tipo: 'PESABLE', cantidadSugeridaMilesimas: null, ultimoCostoCentavos: null })
  })

  it('pedido(id) sin costos trae el total en null', async () => {
    const { cliente } = clienteCon(() => json(200, { ...pedido, total_costo_estimado_centavos: null }))
    expect((await cliente.pedido(11)).totalCostoEstimadoCentavos).toBeNull()
  })

  it('crear manda POST con el cuerpo en snake_case y devuelve el pedido', async () => {
    const { cliente, fetch } = clienteCon(() => json(201, pedido))
    const p = await cliente.crear(cuerpo)
    const [ruta, init] = fetch.mock.calls[0]
    expect(ruta).toBe('/api/pedidos')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual(esperado)
    expect(p.id).toBe(11)
  })

  it('guardar manda PUT con el reemplazo completo', async () => {
    const { cliente, fetch } = clienteCon(() => json(200, pedido))
    await cliente.guardar(11, cuerpo)
    const [ruta, init] = fetch.mock.calls[0]
    expect(ruta).toBe('/api/pedidos/11')
    expect(init?.method).toBe('PUT')
    expect(JSON.parse(String(init?.body))).toEqual(esperado)
  })

  it('descartar acepta el 204 sin cuerpo', async () => {
    const { cliente, fetch } = clienteCon(() => new Response(null, { status: 204 }))
    await expect(cliente.descartar(11)).resolves.toBeUndefined()
    const [ruta, init] = fetch.mock.calls[0]
    expect(ruta).toBe('/api/pedidos/11/descartar')
    expect(init?.method).toBe('POST')
  })

  it('enviar manda POST con cuerpo {} y mapea el enviado con su enlace', async () => {
    const enviado = { ...pedido, estado: 'ENVIADO', texto_enviado: 'Yerba 1kg x 36', url_whatsapp: 'https://wa.me/5491112345678?text=Yerba%201kg%20x%2036', enviado_en: '2026-12-16T13:42:00Z' }
    const { cliente, fetch } = clienteCon(() => json(200, enviado))
    const p = await cliente.enviar(11)
    const [ruta, init] = fetch.mock.calls[0]
    expect(ruta).toBe('/api/pedidos/11/enviar')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({})
    expect(p.estado).toBe('ENVIADO')
    expect(p.urlWhatsapp).toBe('https://wa.me/5491112345678?text=Yerba%201kg%20x%2036')
    expect(p.textoEnviado).toBe('Yerba 1kg x 36')
  })

  it('los 409 conservan código y mensaje del backend', async () => {
    const { cliente } = clienteCon(() => json(409, { error: { codigo: 'pedido_ya_enviado', mensaje: 'Ese pedido ya fue enviado.' } }))
    const e = await cliente.enviar(11).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect(e).toMatchObject({ codigo: 'pedido_ya_enviado', message: 'Ese pedido ya fue enviado.', estado: 409 })
  })

  it('sin red: sin_conexion', async () => {
    const fetch = vi.fn(async () => {
      throw new TypeError('red')
    })
    const cliente = crearClienteReposicion(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch }))
    await expect(cliente.pedido(1)).rejects.toMatchObject({ codigo: 'sin_conexion', estado: 0 })
  })

  it('un pedido con estado raro o ítems que no son lista es inválido', async () => {
    await expect(clienteCon(() => json(200, { ...pedido, estado: 'RARO' })).cliente.pedido(1)).rejects.toBeInstanceOf(ErrorApi)
    await expect(clienteCon(() => json(200, { ...pedido, items: 'x' })).cliente.pedido(1)).rejects.toBeInstanceOf(ErrorApi)
  })
})
