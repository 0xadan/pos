// RF-91 CP-72 @PC-4 HU-06 (T-PC4-08, tanda 1): store de notas del turno con cliente falso y almacén en memoria.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import { unaLinea } from '../lib/notasTurno'
import type { ClienteNotasTurno, NotaTurno } from '../lib/notasTurnoApi'
import type { Turno } from '../lib/turno'
import { crearEstadoNotasTurno } from './notasTurno.svelte'

const nota = (id: number, creadaEn = '2026-12-16T22:00:00Z'): NotaTurno => ({
  id, texto: `n${id}`, creadaPor: 'Dueño', creadaEn, hecha: false, hechaPor: null, hechaEn: null,
})
const TURNO: Turno = {
  id: 5, estado: 'ABIERTO', fondoFijoCentavos: 0, apertura: '2026-12-17T11:00:00Z',
  usuario: { id: 1, nombre: 'Ana' }, dispositivo: { id: 1, nombre: 'Caja PC' },
}

function armar(op: Partial<ClienteNotasTurno> = {}) {
  const mem = new Map<string, string>()
  const cliente: ClienteNotasTurno = {
    listarNotas: vi.fn(async () => []),
    crearNota: vi.fn(async () => nota(99)),
    marcarHecha: vi.fn(async (id: number) => ({ ...nota(id), hecha: true })),
    ...op,
  }
  const s = crearEstadoNotasTurno(cliente, {
    turno: () => TURNO,
    almacen: () => ({ getItem: (k) => mem.get(k) ?? null, setItem: (k, v) => void mem.set(k, v) }),
  })
  return { s, cliente, mem }
}

describe('notas del turno: store (RF-91)', () => {
  it('alAbrirTurno carga las pendientes y la banda solo muestra las anteriores a la apertura', () => {
    const { s } = armar()
    s.alAbrirTurno([nota(1), nota(2, '2026-12-17T12:00:00Z')])
    expect(s.estado.pendientes.map((n) => n.id)).toEqual([1, 2])
    expect(s.notasDeLaBanda.map((n) => n.id)).toEqual([1])
  })

  it('cargar(hechas) y fallo → carga error', async () => {
    const { s } = armar({ listarNotas: vi.fn(async () => { throw new Error('x') }) })
    await s.cargar('hechas')
    expect(s.estado.carga).toBe('error')
  })

  it('marcar quita la nota y recarga las pendientes', async () => {
    const { s, cliente } = armar({ listarNotas: vi.fn(async () => [nota(2)]) })
    s.alAbrirTurno([nota(1), nota(2)])
    await s.marcar(1)
    expect(cliente.marcarHecha).toHaveBeenCalledWith(1)
    expect(s.estado.pendientes.map((n) => n.id)).toEqual([2])
    expect(s.estado.errorMarcar).toBeNull()
  })

  it.each(['nota_ya_hecha', 'no_existe'])('marcar con %s se toma como hecha', async (codigo) => {
    const { s } = armar({
      marcarHecha: vi.fn(async () => { throw new ErrorApi(codigo, 'x', 409) }),
      listarNotas: vi.fn(async () => []),
    })
    s.alAbrirTurno([nota(1)])
    await s.marcar(1)
    expect(s.estado.pendientes).toEqual([])
    expect(s.estado.errorMarcar).toBeNull()
  })

  it('marcar con otro error deja la nota y expone el aviso', async () => {
    const { s } = armar({ marcarHecha: vi.fn(async () => { throw new ErrorApi('error_interno', 'x', 500) }) })
    s.alAbrirTurno([nota(1)])
    await s.marcar(1)
    expect(s.estado.pendientes.map((n) => n.id)).toEqual([1])
    expect(s.estado.errorMarcar).toBe('No se pudo marcar la nota.')
  })

  it('crear: éxito recarga; error deja el aviso y devuelve false', async () => {
    const ok = armar({ listarNotas: vi.fn(async () => [nota(99)]) })
    expect(await ok.s.crear('hola')).toBe(true)
    expect(ok.s.estado.pendientes.map((n) => n.id)).toEqual([99])
    const mal = armar({ crearNota: vi.fn(async () => { throw new ErrorApi('error_interno', 'x', 500) }) })
    expect(await mal.s.crear('hola')).toBe(false)
    expect(mal.s.estado.errorCrear).toBe('No se pudo guardar la nota.')
    expect(mal.s.estado.guardando).toBe(false)
  })

  it('la ✕ se guarda por turno en el almacén', () => {
    const { s, mem } = armar()
    expect(s.cerradaConX).toBe(false)
    s.cerrarBanda()
    expect(mem.get('pos.notas.cerradas.turno=5')).toBe('1')
    expect(s.cerradaConX).toBe(true)
  })
})

describe('unaLinea (decisión c)', () => {
  it('pasa saltos de línea a espacios', () => {
    expect(unaLinea('a\nb\r\nc\rd')).toBe('a b c d')
  })
})
