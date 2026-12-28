// RF-54 (auditoría 2026-12-26, N-01): la aptitud del cobro trae los negocios que pueden facturar ya (con certificado y
// punto de venta); la pantalla los usa para no prometer «Se factura sola» con uno que no está listo.
import { describe, expect, it } from 'vitest'
import type { Api } from './api'
import { crearClienteAptitud } from './aptitudApi'

function apiCon(aptitud: Record<string, unknown>): Api {
  return {
    pedir: async (_metodo: string, ruta: string) => (ruta === '/api/rubros' ? { rubros: [] } : aptitud),
  } as unknown as Api
}

const BASE = { tope_centavos: 0, rubros_ticket: [], cuentas: [], condiciones: [], receptor_precargado: null, receptor_fijado: null }

describe('crearClienteAptitud', () => {
  it('pasa los negocios listos para facturar', async () => {
    const a = await crearClienteAptitud(apiCon({ ...BASE, cuits: [{ cuit: '20111111112', razon_social: 'Verdulería' }] })).cargar()
    expect(a.cuitsListos).toEqual([{ cuit: '20111111112', razonSocial: 'Verdulería' }])
  })

  it('una lista vacía dice que ninguno está listo', async () => {
    expect((await crearClienteAptitud(apiCon({ ...BASE, cuits: [] })).cargar()).cuitsListos).toEqual([])
  })

  it('sin la lista no dice nada', async () => {
    expect((await crearClienteAptitud(apiCon(BASE)).cargar()).cuitsListos).toBeUndefined()
    expect((await crearClienteAptitud(apiCon({ ...BASE, cuits: null })).cargar()).cuitsListos).toBeUndefined()
  })
})
