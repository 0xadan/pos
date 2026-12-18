// T-PC6-06 tanda 1: cliente de la auditoría (RF-46, HU-15).
import { describe, expect, it } from 'vitest'
import { ErrorApi, type Api } from './api'
import { consultaAQuery, crearClienteAuditoria } from './auditoriaApi'

function apiCon(respuesta: unknown | Error) {
  const pedidos: Array<{ metodo: string; ruta: string; cuerpo?: unknown }> = []
  const api: Api = {
    async pedir<T>(metodo: string, ruta: string, cuerpo?: unknown): Promise<T> {
      pedidos.push({ metodo, ruta, cuerpo })
      if (respuesta instanceof Error) throw respuesta
      return respuesta as T
    },
  }
  return { api, pedidos }
}

const ENTRADA = {
  id: 4512,
  fecha_hora: '2026-12-16T10:05:03-03:00',
  accion: 'DEVOLUCION_REGISTRADA',
  usuario: { id: 2, nombre: 'Ana' },
  autorizante: { id: 1, nombre: 'Dueño' },
  dispositivo: { id: 1, nombre: 'Caja PC' },
  entidad: 'venta',
  entidad_id: 845,
  detalle: { motivo: 'Vencido', monto_centavos: 120000 },
}

describe('consultaAQuery', () => {
  it('solo manda lo que tiene valor, con los nombres del contrato', () => {
    expect(consultaAQuery({ desde: '2026-12-16', hasta: '2026-12-16' })).toBe('desde=2026-12-16&hasta=2026-12-16')
    expect(consultaAQuery({ desde: '2026-12-01', hasta: '2026-12-16', accion: 'CIERRE_Z', usuarioId: 2, limite: 100, antesDe: 4512 })).toBe(
      'desde=2026-12-01&hasta=2026-12-16&accion=CIERRE_Z&usuario_id=2&limite=100&antes_de=4512',
    )
  })
  it('accion vacía no viaja', () => {
    expect(consultaAQuery({ desde: 'a', hasta: 'b', accion: '' })).toBe('desde=a&hasta=b')
  })
})

describe('crearClienteAuditoria.listar', () => {
  it('pide GET /api/auditoria con la query y pasa a camelCase', async () => {
    const { api, pedidos } = apiCon({ entradas: [ENTRADA], siguiente_antes_de: 4400 })
    const r = await crearClienteAuditoria(api).listar({ desde: '2026-12-16', hasta: '2026-12-16', limite: 100 })
    expect(pedidos).toEqual([{ metodo: 'GET', ruta: '/api/auditoria?desde=2026-12-16&hasta=2026-12-16&limite=100', cuerpo: undefined }])
    expect(r.siguienteAntesDe).toBe(4400)
    expect(r.entradas[0]).toEqual({
      id: 4512,
      fechaHora: '2026-12-16T10:05:03-03:00',
      accion: 'DEVOLUCION_REGISTRADA',
      usuario: { id: 2, nombre: 'Ana' },
      autorizante: { id: 1, nombre: 'Dueño' },
      dispositivo: { id: 1, nombre: 'Caja PC' },
      entidad: 'venta',
      entidadId: 845,
      detalle: { motivo: 'Vencido', monto_centavos: 120000 },
    })
  })
  it('autorizante null, entidad_id null, entradas null o [] y última página', async () => {
    const { api } = apiCon({ entradas: [{ ...ENTRADA, autorizante: null, entidad_id: null, detalle: null }], siguiente_antes_de: null })
    const r = await crearClienteAuditoria(api).listar({ desde: 'a', hasta: 'b' })
    expect(r.entradas[0].autorizante).toBeNull()
    expect(r.entradas[0].entidadId).toBeNull()
    expect(r.entradas[0].detalle).toEqual({})
    expect(r.siguienteAntesDe).toBeNull()
    const v = await crearClienteAuditoria(apiCon({ entradas: null, siguiente_antes_de: null }).api).listar({ desde: 'a', hasta: 'b' })
    expect(v.entradas).toEqual([])
  })
  it('el error del servidor sale como ErrorApi con su mensaje', async () => {
    const e = new ErrorApi('datos_invalidos', 'La fecha desde no puede ser posterior a la fecha hasta.', 400)
    await expect(crearClienteAuditoria(apiCon(e).api).listar({ desde: 'b', hasta: 'a' })).rejects.toMatchObject({
      estado: 400,
      message: 'La fecha desde no puede ser posterior a la fecha hasta.',
    })
  })
})

describe('crearClienteAuditoria.filtros', () => {
  it('GET /api/auditoria/filtros con acciones y usuarios (incluye bajas)', async () => {
    const usuarios = [{ id: 2, nombre: 'Ana', rol: 'CAJERO', activo: false }]
    const { api, pedidos } = apiCon({ acciones: ['CAJON_ABIERTO'], usuarios })
    const r = await crearClienteAuditoria(api).filtros()
    expect(pedidos[0].ruta).toBe('/api/auditoria/filtros')
    expect(r).toEqual({ acciones: ['CAJON_ABIERTO'], usuarios })
  })
  it('null → arreglos vacíos', async () => {
    expect(await crearClienteAuditoria(apiCon({ acciones: null, usuarios: null }).api).filtros()).toEqual({ acciones: [], usuarios: [] })
  })
})
