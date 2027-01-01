// T-NUE-161, ronda 1 de arreglos de pantalla: la página vacía de cupones, el filtro «En marcha» y el PIN errado.
// RF-100, RN-21, RN-32.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import { CUPONES_WIRE, LISTA_WIRE } from './fixtures/sorteo'
import { mapearCupones, mapearFilas, type Situacion } from './sorteosApi'
import { resultadoDialogo } from './sorteosDialogos'
import { filtrarSorteos, sumarPagina } from './sorteosVista'

describe('las páginas de cupones', () => {
  const { cupones } = mapearCupones({ cupones: CUPONES_WIRE })

  it('una página vacía dice que no hay más, aunque el total haya crecido', () => {
    const r = sumarPagina(cupones, { cupones: [], total: cupones.length + 1 }, 50)
    expect(r).toEqual({ cupones, total: cupones.length, paginaLlena: false })
  })

  it('con cupones, los suma al final y guarda el total', () => {
    const r = sumarPagina(cupones, { cupones, total: 99 }, cupones.length)
    expect(r.cupones).toHaveLength(cupones.length * 2)
    expect(r.total).toBe(99)
    expect(r.paginaLlena).toBe(true)
  })
})

describe('el filtro «En marcha»', () => {
  const base = mapearFilas(LISTA_WIRE)[0]
  const situaciones: Situacion[] = ['BORRADOR', 'PROGRAMADO', 'EN_MARCHA', 'LISTO_PARA_SORTEAR', 'SUSPENDIDO', 'SORTEADO', 'RETIRADO']

  it('incluye lo programado y lo listo para sortear', () => {
    const filas = situaciones.map((situacion, id) => ({ ...base, id, situacion }))
    expect(filtrarSorteos(filas, 'En marcha', '').map((f) => f.situacion)).toEqual(['PROGRAMADO', 'EN_MARCHA', 'LISTO_PARA_SORTEAR'])
  })
})

describe('PIN errado', () => {
  const error = (detalle: Record<string, unknown>) => new ErrorApi('pin_incorrecto', 'PIN incorrecto.', 403, detalle)

  it('con intentos_restantes dice cuántos quedan', () => {
    expect(resultadoDialogo(error({ intentos_restantes: 3 }))).toEqual({ tipo: 'pin', mensaje: 'Ese PIN no es el del Dueño. Te quedan 3 intentos.' })
  })

  it('sin el campo queda el mensaje del servidor', () => {
    expect(resultadoDialogo(error({}))).toEqual({ tipo: 'pin', mensaje: 'PIN incorrecto.' })
  })
})
