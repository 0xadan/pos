// RF-18, RF-30, CP-87 (T-NUE-136): marcas «Se acabó» que ven la búsqueda y la consulta de precio.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { ClienteFaltantes, Faltante } from '../lib/faltantesApi'
import { crearEstadoFaltantes } from './faltantes.svelte'

const marca = (productoId: number): Faltante => ({ productoId, anotadoEn: '2026-12-25T12:00:00Z', usuarioNombre: 'Marta' })

function armar(extra: Partial<ClienteFaltantes> = {}) {
  const cliente = {
    listar: vi.fn(async () => [marca(1)]),
    anotar: vi.fn(async (id: number) => marca(id)),
    quitar: vi.fn(async () => {}),
    ...extra,
  }
  return { cliente, f: crearEstadoFaltantes(cliente) }
}

describe('faltantes (CP-87)', () => {
  it('carga las vigentes, anota y quita', async () => {
    const { f, cliente } = armar()
    await f.cargar()
    expect(f.de(1)?.usuarioNombre).toBe('Marta')
    expect(f.de(2)).toBeNull()
    await f.anotar(2, 'Yerba')
    expect(f.de(2)).not.toBeNull()
    await f.quitar(1, 'Yerba')
    expect(f.de(1)).toBeNull()
    expect(cliente.quitar).toHaveBeenCalledWith(1)
  })

  it('dos toques seguidos hacen un solo pedido', async () => {
    const { f, cliente } = armar()
    await Promise.all([f.anotar(2, 'Yerba'), f.anotar(2, 'Yerba')])
    expect(cliente.anotar).toHaveBeenCalledTimes(1)
  })

  it('una lista pedida antes de anotar no pisa la marca nueva', async () => {
    let soltar: (v: Faltante[]) => void = () => {}
    const { f } = armar({ listar: () => new Promise<Faltante[]>((r) => (soltar = r)) })
    const carga = f.cargar()
    await f.anotar(2, 'Yerba')
    soltar([])
    await carga
    expect(f.de(2)).not.toBeNull()
  })

  it('si falla lo dice y no cambia la marca; al reintentar se borra el error', async () => {
    let falla = true
    const { f } = armar({
      anotar: async (id) => {
        if (falla) throw new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0)
        return marca(id)
      },
    })
    await f.anotar(2, 'Yerba')
    expect(f.errorDe(2)).toBe('No se anotó Yerba. Sin conexión con el sistema.')
    expect(f.errorDe(1)).toBeNull() // es de ese producto, no del que se mire después
    expect(f.de(2)).toBeNull()
    falla = false
    await f.anotar(2, 'Yerba')
    expect(f.errorDe(2)).toBeNull()
    expect(f.de(2)).not.toBeNull()
  })

  it('si no se pudo quitar, dice cuál y la marca queda', async () => {
    const { f } = armar({ quitar: async () => Promise.reject(new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0)) })
    await f.cargar()
    await f.quitar(1, 'Yerba')
    expect(f.errorDe(1)).toBe('No se quitó Yerba. Sin conexión con el sistema.')
    expect(f.de(1)).not.toBeNull()
  })

  it('si no se pudo traer la lista, no molesta: el botón queda en «Se acabó»', async () => {
    const { f } = armar({ listar: async () => Promise.reject(new ErrorApi('sin_conexion', 'x', 0)) })
    await f.cargar()
    expect(f.errorDe(1)).toBeNull()
    expect(f.de(1)).toBeNull()
  })
})
