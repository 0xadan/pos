// T-AND2-01, RF-24: cuándo contestan los datos guardados y cuándo la PC.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { catalogoConCopia, type ConsultaCopia } from './catalogoConCopia'
import type { Catalogo, Ficha } from './fichaCelular'

const corte = () => new ErrorApi('sin_conexion', 'Sin conexión con el local.', 0)
const guardada = { id: 1, nombre: 'De la copia' } as Ficha

function armar(op: { sinRed?: boolean; hay?: boolean; falla?: Error } = {}) {
  const ficha = vi.fn(async () => {
    if (op.falla) throw op.falla
    return { id: 1, nombre: 'De la PC' } as Ficha
  })
  const copia: ConsultaCopia = { hay: op.hay ?? true, listar: () => [], porCodigo: () => null, ficha: (id) => (id === 1 ? guardada : null) }
  const alCortar = vi.fn()
  const c = catalogoConCopia({ ficha } as unknown as Catalogo, copia, () => op.sinRed ?? false, alCortar)
  return { c, ficha, alCortar }
}

describe('catálogo con copia', () => {
  it('con conexión pregunta a la PC', async () => {
    expect((await armar().c.ficha(1)).nombre).toBe('De la PC')
  })
  it('sin conexión contesta la copia, sin esperar a la PC', async () => {
    const { c, ficha } = armar({ sinRed: true })
    expect(await c.ficha(1)).toBe(guardada)
    expect(ficha).not.toHaveBeenCalled()
  })
  it('si se corta en el momento contesta la copia y avisa', async () => {
    const { c, alCortar } = armar({ falla: corte() })
    expect(await c.ficha(1)).toBe(guardada)
    expect(alCortar).toHaveBeenCalledOnce()
  })
  it('otro error no se tapa con datos viejos', async () => {
    const e = new ErrorApi('error_interno', 'Algo falló.', 500)
    await expect(armar({ falla: e }).c.ficha(1)).rejects.toBe(e)
  })
  it('sin copia, el corte llega a la pantalla', async () => {
    await expect(armar({ falla: corte(), hay: false }).c.ficha(1)).rejects.toMatchObject({ codigo: 'sin_conexion' })
  })
  it('uno que no está guardado lo dice', async () => {
    await expect(armar({ sinRed: true }).c.ficha(2)).rejects.toThrow('Este producto no está en los datos de este celular.')
  })
})
