// RF-87, T-PC5-11: cliente de sinónimos (rutas, métodos, cuerpo, mapeo y errores).
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, type Api } from './api'
import { crearClienteSinonimos } from './sinonimosApi'

const CRUDO = { id: 3, termino: 'cloro', tipo: 'PALABRA', equivalente: 'lavandina', categoria_id: null, categoria_nombre: null, ambos_sentidos: true, activo: true, created_at: 'x', updated_at: 'y' }
const CAMEL = { id: 3, termino: 'cloro', tipo: 'PALABRA', equivalente: 'lavandina', categoriaId: null, categoriaNombre: null, ambosSentidos: true, activo: true }

function falsa(respuesta: unknown): { api: Api; pedir: ReturnType<typeof vi.fn> } {
  const pedir = vi.fn().mockResolvedValue(respuesta)
  return { api: { pedir } as unknown as Api, pedir }
}

describe('sinonimosApi', () => {
  it('listar sin filtro y con solo_activos, en camelCase', async () => {
    const { api, pedir } = falsa([CRUDO, { ...CRUDO, id: 4, tipo: 'CATEGORIA', equivalente: null, categoria_id: 9, categoria_nombre: 'Fiambrería', ambos_sentidos: false, activo: false }])
    const c = crearClienteSinonimos(api)
    const l = await c.listar()
    expect(pedir).toHaveBeenCalledWith('GET', '/api/sinonimos')
    expect(l[0]).toEqual(CAMEL)
    expect(l[1]).toMatchObject({ categoriaId: 9, categoriaNombre: 'Fiambrería', activo: false, equivalente: null })
    await c.listar(true)
    expect(pedir).toHaveBeenLastCalledWith('GET', '/api/sinonimos?solo_activos=true')
    await c.listar(false)
    expect(pedir).toHaveBeenLastCalledWith('GET', '/api/sinonimos?solo_activos=false')
  })

  it('crear manda el cuerpo completo por POST', async () => {
    const { api, pedir } = falsa(CRUDO)
    const cuerpo = { termino: 'cloro', tipo: 'PALABRA' as const, equivalente: 'lavandina', categoria_id: null, ambos_sentidos: true }
    expect(await crearClienteSinonimos(api).crear(cuerpo)).toEqual(CAMEL)
    expect(pedir).toHaveBeenCalledWith('POST', '/api/sinonimos', cuerpo)
  })

  it('activar y desactivar van por POST a su ruta', async () => {
    const { api, pedir } = falsa(CRUDO)
    const c = crearClienteSinonimos(api)
    await c.activar(3)
    expect(pedir).toHaveBeenLastCalledWith('POST', '/api/sinonimos/3/activar')
    await c.desactivar(3)
    expect(pedir).toHaveBeenLastCalledWith('POST', '/api/sinonimos/3/desactivar')
    await c.quitar(3)
    expect(pedir).toHaveBeenLastCalledWith('DELETE', '/api/sinonimos/3')
  })

  it('rechaza un id inválido sin pedir nada', async () => {
    const { api, pedir } = falsa(CRUDO)
    await expect(crearClienteSinonimos(api).activar(0)).rejects.toBeInstanceOf(ErrorApi)
    expect(pedir).not.toHaveBeenCalled()
  })

  it('una respuesta con forma rara es error, y los errores del servidor pasan tal cual', async () => {
    await expect(crearClienteSinonimos(falsa({ x: 1 }).api).listar()).rejects.toBeInstanceOf(ErrorApi)
    await expect(crearClienteSinonimos(falsa([{ id: 1 }]).api).listar()).rejects.toBeInstanceOf(ErrorApi)
    const pedir = vi.fn().mockRejectedValue(new ErrorApi('sinonimo_repetido', 'Ese sinónimo ya está cargado.', 409))
    await expect(crearClienteSinonimos({ pedir } as unknown as Api).crear({ termino: 'a', tipo: 'PALABRA', equivalente: 'b', categoria_id: null, ambos_sentidos: true })).rejects.toMatchObject({ codigo: 'sinonimo_repetido' })
  })
})
