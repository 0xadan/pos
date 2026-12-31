// RF-96 (T-AND3-04): cuántos se controlaron y cuántos estaban mal.
import { expect, it } from 'vitest'
import { crearRecorrida } from './recorrida.svelte'

it('cuenta productos, no respuestas: vale la última', () => {
  const r = crearRecorrida(() => new Date('2026-12-30T15:00:00Z'))
  expect(r.texto).toBe('')
  r.sumar(1, true)
  expect(r.texto).toBe('1 controlado')
  r.sumar(2, false)
  r.sumar(1, false)
  expect(r.texto).toBe('2 controlados · 2 mal')
  r.sumar(1, true)
  expect(r.texto).toBe('2 controlados · 1 mal')
  expect([r.tiene(1), r.tiene(3)]).toEqual([true, false])
  r.olvidar()
  expect([r.texto, r.tiene(1)]).toEqual(['', false])
})
it('otro día empieza de nuevo', () => {
  let ahora = new Date('2026-12-30T15:00:00Z')
  const r = crearRecorrida(() => ahora)
  r.sumar(1, false)
  ahora = new Date('2026-12-31T15:00:00Z')
  expect(r.tiene(1)).toBe(false)
  r.sumar(2, true)
  expect(r.texto).toBe('1 controlado')
})
