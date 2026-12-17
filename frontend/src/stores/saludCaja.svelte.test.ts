// RF-75, CP-19 @PC-4 HU-19 (T-PC4-04, tanda 3): store de la banda de salud con cliente falso y almacén en memoria.
import { describe, expect, it, vi } from 'vitest'
import type { Aviso, ClienteSalud } from '../lib/saludApi'
import { crearEstadoSaludCaja } from './saludCaja.svelte'

const av = (codigo: string, nivel: Aviso['nivel'] = 'advertencia'): Aviso => ({ codigo, nivel, texto: `t ${codigo}`, datos: {} })

function armar(avisos: () => Promise<Aviso[]>) {
  const mem = new Map<string, string>()
  const cliente: ClienteSalud = { avisos: vi.fn(avisos), resumenDiario: vi.fn() }
  const s = crearEstadoSaludCaja(cliente, { almacen: () => ({ getItem: (k) => mem.get(k) ?? null, setItem: (k, v) => void mem.set(k, v) }) })
  return { s, cliente, mem }
}
const asentar = () => new Promise((r) => setTimeout(r, 0))

describe('saludCaja (RF-75)', () => {
  it('pide al pasar a un turno, no repite en el mismo y pide de nuevo en otro', async () => {
    const { s, cliente } = armar(async () => [av('BACKUP_FALLIDO', 'grave')])
    s.alCambiarTurno(5)
    s.alCambiarTurno(5)
    await asentar()
    expect(cliente.avisos).toHaveBeenCalledTimes(1)
    expect(s.avisos.map((a) => a.codigo)).toEqual(['BACKUP_FALLIDO'])
    s.alCambiarTurno(6)
    await asentar()
    expect(cliente.avisos).toHaveBeenCalledTimes(2)
  })
  it('sin turno no pide y no muestra nada', async () => {
    const { s, cliente } = armar(async () => [av('X')])
    s.alCambiarTurno(null)
    await asentar()
    expect(cliente.avisos).not.toHaveBeenCalled()
    expect(s.avisos).toEqual([])
  })
  it('saca PENDIENTE_CAE y conserva el orden', async () => {
    const { s } = armar(async () => [av('A', 'grave'), av('PENDIENTE_CAE'), av('B')])
    s.alCambiarTurno(1)
    await asentar()
    expect(s.avisos.map((a) => a.codigo)).toEqual(['A', 'B'])
  })
  it('si falla no muestra nada', async () => {
    const { s } = armar(async () => { throw new Error('x') })
    s.alCambiarTurno(1)
    await asentar()
    expect(s.avisos).toEqual([])
  })
  it('descartar oculta en este turno, persiste y vuelve en el próximo', async () => {
    const { s, mem } = armar(async () => [av('A')])
    s.alCambiarTurno(1)
    await asentar()
    s.descartar()
    expect(s.avisos).toEqual([])
    expect(mem.size).toBe(1)
    s.alCambiarTurno(2)
    await asentar()
    expect(s.avisos.map((a) => a.codigo)).toEqual(['A'])
  })
  it('la respuesta de un turno viejo no pisa la del nuevo', async () => {
    let n = 0
    const { s } = armar(() => {
      n++
      return n === 1 ? new Promise<Aviso[]>((r) => setTimeout(() => r([av('VIEJO')]), 20)) : Promise.resolve([av('NUEVO')])
    })
    s.alCambiarTurno(1)
    s.alCambiarTurno(2)
    await new Promise((r) => setTimeout(r, 40))
    expect(s.avisos.map((a) => a.codigo)).toEqual(['NUEVO'])
  })
})
