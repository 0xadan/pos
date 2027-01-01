// T-DIS-04 carril B: «Nuevo total» del modal de Ajuste desde POST /api/caja/ticket/ajustes/previa (RN-08:
// el backend calcula; el frontend nunca). RF-27.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, type Api } from './api'
import { crearClientePreviaAjuste } from './ajustePrevia'

function apiFalsa(respuesta: unknown): { api: Api; pedir: ReturnType<typeof vi.fn> } {
  const pedir = vi.fn(async () => respuesta)
  return { api: { pedir } as unknown as Api, pedir }
}

describe('crearClientePreviaAjuste', () => {
  it('manda el mismo cuerpo que /ajustes, sin PIN ni descripción', async () => {
    const { api, pedir } = apiFalsa({ total_actual_centavos: 2_320_000, ajuste_centavos: -232_000, total_nuevo_centavos: 2_088_000 })
    const r = await crearClientePreviaAjuste(api).previa({ tipo: 'DESCUENTO', alcance: 'TOTAL', modo: 'PORCENTAJE', valor: 1000, pin: '1234', descripcion: 'x' })
    expect(pedir).toHaveBeenCalledWith('POST', '/api/caja/ticket/ajustes/previa', { tipo: 'DESCUENTO', alcance: 'TOTAL', modo: 'PORCENTAJE', valor: 1000 })
    expect(r).toEqual({ totalActualCentavos: 2_320_000, ajusteCentavos: -232_000, totalNuevoCentavos: 2_088_000, ofertaBajoMargen: [] })
  })

  it('por ítem manda item_id', async () => {
    const { api, pedir } = apiFalsa({ total_actual_centavos: 1, ajuste_centavos: 1, total_nuevo_centavos: 2 })
    await crearClientePreviaAjuste(api).previa({ tipo: 'RECARGO', alcance: 'ITEM', itemId: 7, modo: 'IMPORTE', valor: 50_000 })
    expect(pedir).toHaveBeenCalledWith('POST', '/api/caja/ticket/ajustes/previa', { tipo: 'RECARGO', alcance: 'ITEM', item_id: 7, modo: 'IMPORTE', valor: 50_000 })
  })

  it('una respuesta con importes que no son enteros es un error', async () => {
    const { api } = apiFalsa({ total_actual_centavos: 1.5, ajuste_centavos: 0, total_nuevo_centavos: 1 })
    await expect(crearClientePreviaAjuste(api).previa({ tipo: 'RECARGO', alcance: 'TOTAL', modo: 'IMPORTE', valor: 1 })).rejects.toBeInstanceOf(ErrorApi)
  })
})
