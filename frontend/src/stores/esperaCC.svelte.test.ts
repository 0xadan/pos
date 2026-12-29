// SIM-20261228 M1 (RF-08, RF-21, RF-77, ADR 0102): al retomar la espera después de recargar se devuelven sus datos, para que
// «Ya pagó: cargar a mano» siga con ese importe y esa cuenta. El recorrido está en e2e/conectar-pantallas.spec.ts.
import { describe, expect, it } from 'vitest'
import type { EsperaCC } from '../lib/clientesApi'
import { crearEsperaCC, type ApiEsperaCC } from './esperaCC.svelte'

const ESPERA: EsperaCC = {
  id: 4, estado: 'EsperandoPago', cuentaCobroId: 3, montoCentavos: 150_000, desde: '', venceEn: '', buscando: false, aviso: null, pagoId: null, candidatas: [],
}
const armar = (ver: ApiEsperaCC['verEsperaCC']) => crearEsperaCC({ verEsperaCC: ver } as ApiEsperaCC, () => {})

describe('reanudar', () => {
  it('devuelve la espera abierta', async () => {
    const t = armar(async () => ESPERA)
    expect(await t.reanudar(7)).toEqual(ESPERA)
    expect(t.espera).toEqual(ESPERA)
  })
  it.each([
    ['no hay', async () => null],
    ['ya terminó', async () => ({ ...ESPERA, estado: 'Cancelado' as const })],
    ['sin red', async () => { throw new Error('sin red') }],
  ])('%s: null', async (_n, ver) => {
    const t = armar(ver)
    expect(await t.reanudar(7)).toBeNull()
    expect(t.espera).toBeNull()
  })
  it('si mientras tanto se eligió otro cliente, la respuesta vieja no vale', async () => {
    const t = armar(async (id) => (id === 7 ? ESPERA : null))
    const vieja = t.reanudar(7)
    await t.reanudar(8)
    expect(await vieja).toBeNull()
    expect(t.espera).toBeNull()
  })
})
