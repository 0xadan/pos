// F-045 (RF-14, RNF-08): si se pierde la respuesta del alta de una oferta, el reintento no la repite ni pisa otra.
import { describe, expect, it, vi } from 'vitest'
import { crearOfertaSinRepetir, type AltaOfertaPendiente } from './altaOferta'
import { ErrorApi } from './api'
import type { CuerpoOferta } from './ofertasApi'

const ACTIVA: CuerpoOferta = { tipo: 'PRECIO', titulo: 'Yerba', precio_centavos: 100_000, estado: 'ACTIVA' }
const MAS_BARATA: CuerpoOferta = { ...ACTIVA, precio_centavos: 95_000 }

type Falla = 'antes' | 'despues' | ErrorApi | null

/** Servidor de mentira con la regla de la clave: repetida devuelve lo mismo; con otros datos, 409. */
function servidor(fallas: Falla[]) {
  const guardadas = new Map<string, { datos: string; id: number }>()
  const crear = vi.fn(async (cuerpo: CuerpoOferta, clave: string) => {
    const falla = fallas.shift() ?? null
    if (falla instanceof ErrorApi) throw falla
    if (falla === 'antes') throw new ErrorApi('sin_conexion', 'Sin conexión.', 0)
    // Como el servidor real: el PIN y el permiso para forzar no son datos de la oferta.
    const datos = JSON.stringify({ ...cuerpo, pin: undefined, forzar_bajo_piso: undefined })
    const g = guardadas.get(clave) ?? { datos, id: 7 + guardadas.size }
    if (g.datos !== datos) throw new ErrorApi('clave_repetida', 'Ese pedido ya se usó con otros datos. Probá de nuevo.', 409)
    guardadas.set(clave, g)
    if (falla === 'despues') throw new ErrorApi('sin_conexion', 'Sin conexión.', 0)
    return { id: g.id } as never
  })
  return { guardadas, crear, claves: () => crear.mock.calls.map((c) => c[1]) }
}

describe('alta de oferta con la respuesta perdida (F-045)', () => {
  it.each(['antes', 'despues'] as const)('perdida %s de guardar: el reintento deja una sola', async (cuando) => {
    const api = servidor([cuando])
    const p: AltaOfertaPendiente = { valor: null }
    await expect(crearOfertaSinRepetir(api, ACTIVA, p)).rejects.toThrow('Sin conexión.')
    expect(await crearOfertaSinRepetir(api, ACTIVA, p)).toEqual({ oferta: { id: 7 }, conOtrosDatos: false })
    expect(api.guardadas.size).toBe(1)
    const [a, b] = api.claves()
    expect(a).toMatch(/^[0-9a-f-]{36}$/)
    expect(b).toBe(a)
    expect(p.valor).toBeNull()
  })

  it('con los datos cambiados devuelve la que ya se creó, para corregirla', async () => {
    const api = servidor(['antes', 'despues'])
    const p: AltaOfertaPendiente = { valor: null }
    await expect(crearOfertaSinRepetir(api, ACTIVA, p)).rejects.toThrow()
    await expect(crearOfertaSinRepetir(api, MAS_BARATA, p)).rejects.toThrow()
    expect(await crearOfertaSinRepetir(api, { ...ACTIVA, estado: 'BORRADOR' }, p)).toEqual({ oferta: { id: 7 }, conOtrosDatos: true })
    expect(api.guardadas.size).toBe(1)
    expect(p.valor).toBeNull()
  })

  it('un error 500 también deja la duda; un rechazo, no', async () => {
    const api = servidor([new ErrorApi('error_interno', 'Algo falló.', 500), new ErrorApi('bajo_piso', 'Bajo el piso.', 409)])
    const p: AltaOfertaPendiente = { valor: null }
    await expect(crearOfertaSinRepetir(api, ACTIVA, p)).rejects.toThrow()
    await expect(crearOfertaSinRepetir(api, MAS_BARATA, p)).rejects.toThrow('Bajo el piso.')
    expect(p.valor?.enviados).toEqual([ACTIVA])
    const q: AltaOfertaPendiente = { valor: null }
    await expect(crearOfertaSinRepetir(servidor([new ErrorApi('bajo_piso', 'Bajo el piso.', 409)]), ACTIVA, q)).rejects.toThrow()
    expect(q.valor).toBeNull()
  })

  it('no guarda el PIN mientras espera el reintento', async () => {
    const api = servidor(['despues'])
    const p: AltaOfertaPendiente = { valor: null }
    await expect(crearOfertaSinRepetir(api, { ...ACTIVA, forzar_bajo_piso: true, pin: '7391' }, p)).rejects.toThrow()
    expect(p.valor?.enviados).toEqual([ACTIVA])
    expect((await crearOfertaSinRepetir(api, MAS_BARATA, p)).conOtrosDatos).toBe(true)
  })

  it('dos altas que salieron bien llevan claves distintas, aunque sean iguales', async () => {
    const api = servidor([])
    const p: AltaOfertaPendiente = { valor: null }
    await crearOfertaSinRepetir(api, ACTIVA, p)
    await crearOfertaSinRepetir(api, ACTIVA, p)
    expect(api.guardadas.size).toBe(2)
  })
})
