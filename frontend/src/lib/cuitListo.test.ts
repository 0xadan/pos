// RF-10 (U-090): se sabe que no hay CUIT listo solo si el backend manda la lista vacía.
import { describe, expect, it } from 'vitest'
import type { Api } from './api'
import { sinCuitListo } from './cuitListo'

const api = (r: unknown) => ({ pedir: async () => { if (r instanceof Error) throw r; return r } }) as unknown as Api

describe('sinCuitListo', () => {
  it('lista vacía: no hay', async () => expect(await sinCuitListo(api({ cuits: [] }))).toBe(true))
  it('con un CUIT: hay', async () => expect(await sinCuitListo(api({ cuits: [{ cuit: '20111111112' }] }))).toBe(false))
  it('sin lista o con error no apaga nada', async () => {
    expect(await sinCuitListo(api({}))).toBe(false)
    expect(await sinCuitListo(api(new Error('x')))).toBe(false)
  })
})
