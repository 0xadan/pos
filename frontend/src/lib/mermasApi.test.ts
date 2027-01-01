// Cliente HTTP de Mermas y consumo interno (RF-51, CP-15, T-PC5-07). Rutas y cuerpo exactos; enteros estrictos
// (los importes son centavos y las cantidades, milésimas); los ErrorApi del backend pasan tal cual.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, type Api } from './api'
import fixture from './fixtures/mermas.json'
import { crearClienteMermas } from './mermasApi'

function falsa(respuesta: unknown) {
  const pedir = vi.fn().mockResolvedValue(respuesta)
  return { pedir, api: { pedir } as unknown as Api }
}

function clonar<T>(v: T): T {
  return JSON.parse(JSON.stringify(v)) as T
}

describe('mermasApi: listar (RF-51, CP-15)', () => {
  it('pide GET /api/mermas con desde y hasta siempre explícitos', async () => {
    const { pedir, api } = falsa(fixture)
    await crearClienteMermas(api).listar({ desde: '2026-12-01', hasta: '2026-12-17' })
    expect(pedir.mock.calls[0].slice(0, 2)).toEqual(['GET', '/api/mermas?desde=2026-12-01&hasta=2026-12-17'])
    expect(pedir.mock.calls[0]).toHaveLength(2)
  })

  it('pasa a camelCase sin recalcular nada y conserva el orden de la API', async () => {
    const { api } = falsa(fixture)
    const r = await crearClienteMermas(api).listar({ desde: '2026-12-01', hasta: '2026-12-17' })
    expect(r.desde).toBe('2026-12-01')
    expect(r.hasta).toBe('2026-12-17')
    expect(r.costoMermaCentavos).toBe(294_000)
    expect(r.costoConsumoCentavos).toBe(255_000)
    expect(r.costoTotalCentavos).toBe(549_000)
    expect(r.costoEstimado).toBe(true)
    expect(r.mermas.map((m) => m.id)).toEqual([2, 1])
    expect(r.mermas[0]).toEqual({
      id: 2,
      productoId: 11,
      producto: 'Jamón cocido',
      pesable: true,
      tipo: 'MERMA',
      cantidadMilesimas: 350,
      costoUnitarioCentavos: 840_000,
      costoCentavos: 294_000,
      costoReal: false,
      motivo: 'En mal estado',
      usuario: 'Dueño',
      fechaHora: '2026-12-15T21:05:00Z',
    })
    expect(r.porProducto[1]).toEqual({
      productoId: 10,
      producto: 'Yogur La Serenísima frutilla 190 g',
      pesable: false,
      tipo: 'CONSUMO_INTERNO',
      cantidadMilesimas: 3000,
      costoCentavos: 255_000,
    })
  })

  it('vacío sin null: listas vacías', async () => {
    const vacio = { desde: '2026-12-01', hasta: '2026-12-17', mermas: [], costo_merma_centavos: 0, costo_consumo_centavos: 0, costo_total_centavos: 0, costo_estimado: false, por_producto: [] }
    const r = await crearClienteMermas(falsa(vacio).api).listar({ desde: '2026-12-01', hasta: '2026-12-17' })
    expect(r.mermas).toEqual([])
    expect(r.porProducto).toEqual([])
    expect(r.costoEstimado).toBe(false)
  })

  it('un importe o cantidad que no es entero es un error', async () => {
    for (const cambio of [
      (d: typeof fixture) => ((d as { costo_total_centavos: number }).costo_total_centavos = 10.5),
      (d: typeof fixture) => ((d.mermas[0] as { costo_centavos: unknown }).costo_centavos = '2940'),
      (d: typeof fixture) => ((d.mermas[0] as { cantidad_milesimas: number }).cantidad_milesimas = 0.35),
      (d: typeof fixture) => ((d.por_producto[0] as { costo_centavos: number }).costo_centavos = 1.5),
    ]) {
      const malo = clonar(fixture)
      cambio(malo)
      await expect(crearClienteMermas(falsa(malo).api).listar({ desde: '2026-12-01', hasta: '2026-12-17' })).rejects.toThrow()
    }
  })

  it('deja pasar el ErrorApi del backend', async () => {
    const e = new ErrorApi('datos_invalidos', 'El período tiene que ser fechas AAAA-MM-DD, con «desde» no posterior a «hasta».', 400)
    const pedir = vi.fn().mockRejectedValue(e)
    await expect(crearClienteMermas({ pedir } as unknown as Api).listar({ desde: '2026-12-02', hasta: '2026-12-01' })).rejects.toBe(e)
  })
})

describe('mermasApi: darDeBaja (RF-51, CP-15)', () => {
  const creada = {
    id: 3,
    producto_id: 11,
    producto: 'Jamón cocido',
    pesable: true,
    tipo: 'CONSUMO_INTERNO',
    cantidad_milesimas: 350,
    costo_unitario_centavos: 840_000,
    costo_centavos: 294_000,
    costo_real: true,
    motivo: 'Uso del local',
    usuario: 'Dueño',
    fecha_hora: '2026-12-17T13:00:00Z',
  }

  it('POST /api/mermas con el cuerpo exacto y devuelve la baja creada', async () => {
    const { pedir, api } = falsa(creada)
    const r = await crearClienteMermas(api).darDeBaja({ productoId: 11, tipo: 'CONSUMO_INTERNO', cantidadMilesimas: 350, motivo: 'Uso del local' }, 'b-1')
    expect(pedir.mock.calls[0].slice(0, 3)).toEqual([
      'POST',
      '/api/mermas',
      { producto_id: 11, tipo: 'CONSUMO_INTERNO', cantidad_milesimas: 350, motivo: 'Uso del local', clave_solicitud: 'b-1' },
    ])
    expect(r).toMatchObject({ id: 3, productoId: 11, pesable: true, tipo: 'CONSUMO_INTERNO', cantidadMilesimas: 350, costoCentavos: 294_000, costoReal: true })
  })

  it('un 201 con importes no enteros es un error', async () => {
    const malo = { ...creada, costo_centavos: 2940.5 }
    await expect(crearClienteMermas(falsa(malo).api).darDeBaja({ productoId: 11, tipo: 'MERMA', cantidadMilesimas: 1, motivo: 'Roto' }, 'b-1')).rejects.toThrow()
  })

  it('deja pasar el 409 producto_inactivo', async () => {
    const e = new ErrorApi('producto_inactivo', 'Ese producto está dado de baja.', 409)
    const pedir = vi.fn().mockRejectedValue(e)
    await expect(crearClienteMermas({ pedir } as unknown as Api).darDeBaja({ productoId: 1, tipo: 'MERMA', cantidadMilesimas: 1, motivo: 'Roto' }, 'b-1')).rejects.toBe(e)
  })
})

describe('mermasApi: consultarCodigo (RF-51, RN-15)', () => {
  it('pide el consultor con origen=lector y trae los gramos de la etiqueta', async () => {
    const { pedir, api } = falsa({ producto: { producto_id: 11, nombre: 'Jamón cocido', tipo: 'PESABLE', codigo: '2000011012503', gramos_etiqueta_milesimas: 1250 } })
    const r = await crearClienteMermas(api).consultarCodigo(' 2000011012503 ')
    expect(pedir.mock.calls[0].slice(0, 2)).toEqual(['GET', '/api/caja/consultor/2000011012503?origen=lector'])
    expect(r).toEqual({ productoId: 11, nombre: 'Jamón cocido', tipo: 'PESABLE', codigo: '2000011012503', gramosEtiquetaMilesimas: 1250 })
  })

  it('un EAN común no trae gramos', async () => {
    const { api } = falsa({ producto: { producto_id: 10, nombre: 'Yogur', tipo: 'NORMAL', codigo: '7790742345127' } })
    expect((await crearClienteMermas(api).consultarCodigo('7790742345127')).gramosEtiquetaMilesimas).toBeNull()
  })

  it('los gramos tienen que ser enteros; el código inexistente pasa como ErrorApi', async () => {
    const mal = falsa({ producto: { producto_id: 11, nombre: 'J', tipo: 'PESABLE', gramos_etiqueta_milesimas: 12.5 } })
    await expect(crearClienteMermas(mal.api).consultarCodigo('1')).rejects.toThrow()
    const e = new ErrorApi('codigo_inexistente', 'No encontramos ese código.', 404)
    await expect(crearClienteMermas({ pedir: vi.fn().mockRejectedValue(e) } as unknown as Api).consultarCodigo('1')).rejects.toBe(e)
  })
})
