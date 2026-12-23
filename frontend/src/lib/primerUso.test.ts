// Primer arranque (ADR 0087): los cuatro pasos, y el primer PIN del Dueño.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, type Api } from './api'
import { AVISO_NOMBRE, crearPinDueno, faltaPinDueno, pasoDe, pasosPrimerUso, pendienteDeAvisar } from './primerUso'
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
  it('falta solo si el backend llega a mirar el formato', async () => {
    expect(await faltaPinDueno(apiCon(() => Promise.reject(new ErrorApi('pin_formato', '', 400))))).toBe(true)
    expect(await faltaPinDueno(apiCon(() => Promise.reject(new ErrorApi('pin_ya_configurado', '', 409))))).toBe(false)
  })

  it('si el backend no acepta el nombre, crea el PIN igual y lo avisa', async () => {
    const enviados: unknown[] = []
    const api = apiCon((_m, _r, cuerpo) => {
      enviados.push(cuerpo)
      return enviados.length === 1 ? Promise.reject(new ErrorApi('datos_invalidos', '', 400)) : Promise.resolve(undefined)
    })
    await crearPinDueno(api, '1234', 'Carlos')
    expect(enviados).toEqual([{ pin: '1234', nombre: 'Carlos' }, { pin: '1234' }])
    expect(pendienteDeAvisar.texto).toBe(AVISO_NOMBRE)
  })
})

describe('lo que no tiene backend está apagado', () => {
  it('ninguna bandera de PENDIENTE está prendida', () => {
    expect(Object.entries(PENDIENTE).filter(([, v]) => v)).toEqual([])
  })
})
