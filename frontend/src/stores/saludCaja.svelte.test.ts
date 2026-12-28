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
  it('el turno sin cerrar se avisa aunque ese turno ya haya descartado otro aviso, y tiene su propia ✕ (auditoría I45)', async () => {
    let lista = [av('A')]
    const { s, cliente, mem } = armar(async () => lista)
    s.alCambiarTurno(1)
    await asentar()
    s.descartar()
    // Al otro día se vuelve a prender la PC, con el mismo turno abierto.
    lista = [av('A'), av('TURNO_SIN_CERRAR')]
    const s2 = crearEstadoSaludCaja(cliente, { almacen: () => ({ getItem: (k) => mem.get(k) ?? null, setItem: (k, v) => void mem.set(k, v) }) })
    s2.alCambiarTurno(1)
    await asentar()
    expect(s2.avisos.map((a) => a.codigo)).toEqual(['TURNO_SIN_CERRAR'])
    s2.descartar()
    expect(s2.avisos).toEqual([])
  })
  it('la hora sin confirmar tiene su propia ✕, que vale hasta volver a prender la PC (auditoría M122)', async () => {
    let lista = [av('A')]
    const { s, cliente, mem } = armar(async () => lista)
    s.alCambiarTurno(1)
    await asentar()
    s.descartar()
    // Vuelve la luz con el mismo turno abierto.
    lista = [av('A'), av('RELOJ_SIN_CONFIRMAR')]
    for (let arranque = 0; arranque < 2; arranque++) {
      const s2 = crearEstadoSaludCaja(cliente, { almacen: () => ({ getItem: (k) => mem.get(k) ?? null, setItem: (k, v) => void mem.set(k, v) }) })
      s2.alCambiarTurno(1)
      await asentar()
      expect(s2.avisos.map((a) => a.codigo)).toEqual(['RELOJ_SIN_CONFIRMAR'])
      s2.descartar()
      expect(s2.avisos).toEqual([])
    }
  })
  it.each(['RELOJ_SIN_CONFIRMAR', 'TURNO_SIN_CERRAR'])('cerrar solo %s no tapa otro aviso que aparezca en el mismo turno', async (codigo) => {
    let lista = [av(codigo)]
    const { s, cliente, mem } = armar(async () => lista)
    s.alCambiarTurno(1)
    await asentar()
    s.descartar()
    expect(s.avisos).toEqual([])
    // Se reinicia la PC con el mismo turno y ahora hay otro problema.
    lista = [av('DISCO_CASI_LLENO')]
    const s2 = crearEstadoSaludCaja(cliente, { almacen: () => ({ getItem: (k) => mem.get(k) ?? null, setItem: (k, v) => void mem.set(k, v) }) })
    s2.alCambiarTurno(1)
    await asentar()
    expect(s2.avisos.map((a) => a.codigo)).toEqual(['DISCO_CASI_LLENO'])
  })
  it('la hora sin confirmar se vuelve a mirar cada minuto y se va sola al confirmarse (auditoría M122)', async () => {
    vi.useFakeTimers()
    try {
      const respuestas = [async () => [av('RELOJ_SIN_CONFIRMAR')], async () => { throw new Error('x') }, async () => []]
      let n = 0
      const { s, cliente } = armar(() => respuestas[n++]())
      s.alCambiarTurno(1)
      await vi.advanceTimersByTimeAsync(0)
      expect(s.avisos).toHaveLength(1)
      await vi.advanceTimersByTimeAsync(60_000)
      expect(s.avisos).toHaveLength(1) // un fallo no lo saca
      await vi.advanceTimersByTimeAsync(60_000)
      expect(s.avisos).toEqual([])
      await vi.advanceTimersByTimeAsync(300_000)
      expect(cliente.avisos).toHaveBeenCalledTimes(3)
    } finally {
      vi.useRealTimers()
    }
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
