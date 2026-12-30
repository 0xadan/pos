// RF-23: billetes sugeridos y límite de fiado, en centavos enteros.
import { expect, it } from 'vitest'
import { billetesPara, excesoDeLimite } from './cobroCelular'

it('los dos billetes que siguen al total', () => {
  expect(billetesPara(1_567_650)).toEqual([1_600_000, 2_000_000])
  expect(billetesPara(250_000)).toEqual([300_000, 400_000])
  expect(billetesPara(2_000_000)).toEqual([2_100_000, 2_200_000])
  expect(billetesPara(0)).toEqual([])
})

it('cuánto pasa del límite', () => {
  expect(excesoDeLimite(4_840_000, 1_567_650, 6_000_000)).toBe(407_650)
  expect(excesoDeLimite(0, 300_000, 500_000)).toBe(0)
})
