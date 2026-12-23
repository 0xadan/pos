// Primer arranque (ADR 0087): los cuatro pasos, y el primer PIN del Dueño.
import { describe, expect, it, vi } from 'vitest'
import type { Api } from './api'
import { crearClientePrimerUso, crearPinDueno, pasoDe, pasosPrimerUso } from './primerUso'
import { PENDIENTE } from './pendientesGestion'

const apiCon = (pedir: (metodo: string, ruta: string, cuerpo?: unknown) => Promise<unknown>) => ({ pedir: vi.fn(pedir) }) as unknown as Api

describe('pasos del primer uso', () => {
  it('son cuatro, en orden', () => {
    expect(pasosPrimerUso().map((p) => p.clave)).toEqual(['local', 'cobros', 'usuarios', 'productos'])
  })

  it('pasoDe acota al total de pasos', () => {
    expect(pasoDe(['4'])).toBe(4)
    expect(pasoDe(['5'])).toBe(1)
    expect(pasoDe([])).toBe(1)
    expect(pasoDe(['x'])).toBe(1)
  })
})

describe('primer PIN del Dueño', () => {
  it('manda el nombre; vacío, solo el PIN', async () => {
    const enviados: unknown[] = []
    const api = apiCon((_m, _r, cuerpo) => Promise.resolve(void enviados.push(cuerpo)))
    await crearPinDueno(api, '1234', 'Carlos')
    await crearPinDueno(api, '1234', '')
    expect(enviados).toEqual([{ pin: '1234', nombre: 'Carlos' }, { pin: '1234' }])
  })
})

describe('primeros pasos: StarPOS y pasos saltados', () => {
  it('lee lo importado y los saltados, y los manda al terminar', async () => {
    const api = apiCon((metodo) => Promise.resolve(metodo === 'GET' ? { terminado: false, starpos: { importados: 12, para_revisar: 1 }, saltados: ['cobros', 'otro'] } : undefined))
    const cliente = crearClientePrimerUso(api)
    await expect(cliente.estado()).resolves.toEqual({ terminado: false, starpos: { importados: 12, paraRevisar: 1 }, saltados: ['cobros'] })
    await cliente.terminar(['cobros'])
    expect(api.pedir).toHaveBeenLastCalledWith('POST', '/api/primer-uso/terminado', { saltados: ['cobros'] })
  })
})

describe('lo que no tiene backend está apagado', () => {
  it('ninguna bandera de PENDIENTE está prendida', () => {
    expect(Object.entries(PENDIENTE).filter(([, v]) => v)).toEqual([])
  })
})
