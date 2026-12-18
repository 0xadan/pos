// Flujo del ajuste de stock (RF-19, RN-05, T-PC6-04): un solo POST por doble clic, `stock_cambio` con clave nueva
// y stock releído, `solicitud_repetida` sin reintento.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { AjusteStock, PedidoAjusteStock } from '../lib/stockApi'
import { crearFlujoAjuste } from './ajusteStock.svelte'

const OK: AjusteStock = { movimientoId: 1, productoId: 7, stockAnteriorMilesimas: 10000, stockNuevoMilesimas: 24000, deltaMilesimas: 14000, motivo: 'Conteo', createdAt: 'x', repetido: false }

function armar(ajustar: (id: number, p: PedidoAjusteStock) => Promise<AjusteStock>, releer = async () => 5000) {
  let n = 0
  const cliente = { ajustar: vi.fn(ajustar) }
  const f = crearFlujoAjuste({ productoId: 7, pesable: false, stockActualMilesimas: 10000, cliente, releerStock: vi.fn(releer), claveNueva: () => `clave-${++n}` })
  f.entrada = '24'
  f.motivo = ' Conteo '
  return { f, cliente }
}

describe('flujo de ajuste de stock', () => {
  it('manda stock anterior, nuevo en milésimas, motivo recortado y la clave', async () => {
    const { f, cliente } = armar(async () => OK)
    expect(await f.confirmar()).toEqual(OK)
    expect(cliente.ajustar).toHaveBeenCalledWith(7, { claveSolicitud: 'clave-1', stockAnteriorMilesimas: 10000, stockNuevoMilesimas: 24000, motivo: 'Conteo' })
  })

  it('doble clic = un solo pedido', async () => {
    let soltar: (a: AjusteStock) => void = () => {}
    const { f, cliente } = armar(() => new Promise((r) => (soltar = r)))
    const a = f.confirmar()
    const b = f.confirmar()
    expect(await b).toBeNull()
    soltar(OK)
    expect(await a).toEqual(OK)
    expect(cliente.ajustar).toHaveBeenCalledTimes(1)
  })

  it('valida antes de enviar: sin stock ni motivo, errores bajo su campo y ningún pedido', async () => {
    const { f, cliente } = armar(async () => OK)
    f.entrada = ''
    f.motivo = ''
    expect(await f.confirmar()).toBeNull()
    expect(f.errorStock).toBe('Escribí el stock nuevo.')
    expect(f.errorMotivo).toBe('Escribí el motivo del ajuste.')
    f.entrada = '10'
    expect(await f.confirmar()).toBeNull()
    expect(f.errorStock).toBe('El stock nuevo es igual al actual.')
    expect(cliente.ajustar).not.toHaveBeenCalled()
  })

  it('stock_cambio: aviso rojo, relee el stock, no reintenta solo y el próximo pedido lleva clave nueva y anterior releído', async () => {
    const { f, cliente } = armar(async (_i, p) => {
      if (p.claveSolicitud === 'clave-1') throw new ErrorApi('stock_cambio', 'x', 409)
      return OK
    })
    expect(await f.confirmar()).toBeNull()
    expect(f.aviso).toBe('El stock cambió mientras lo editabas. Revisalo y probá de nuevo.')
    expect(f.stockActual).toBe(5000)
    expect(cliente.ajustar).toHaveBeenCalledTimes(1)
    expect(await f.confirmar()).toEqual(OK)
    expect(cliente.ajustar).toHaveBeenLastCalledWith(7, { claveSolicitud: 'clave-2', stockAnteriorMilesimas: 5000, stockNuevoMilesimas: 24000, motivo: 'Conteo' })
  })

  it('solicitud_repetida: aviso rojo, sin reintento automático y el nuevo intento lleva clave nueva', async () => {
    const { f, cliente } = armar(async () => {
      throw new ErrorApi('solicitud_repetida', 'x', 409)
    })
    expect(await f.confirmar()).toBeNull()
    expect(f.aviso).toBe('Esa carga ya se hizo con otros datos. Actualizá la pantalla.')
    expect(cliente.ajustar).toHaveBeenCalledTimes(1)
    await f.confirmar()
    expect(cliente.ajustar).toHaveBeenLastCalledWith(7, expect.objectContaining({ claveSolicitud: 'clave-2' }))
  })

  it('editar stock o motivo después de un error renueva la clave; sin editar se repite la misma', async () => {
    const { f, cliente } = armar(async () => {
      throw new ErrorApi('sin_conexion', 'x', 0)
    })
    await f.confirmar()
    await f.confirmar()
    expect(cliente.ajustar).toHaveBeenLastCalledWith(7, expect.objectContaining({ claveSolicitud: 'clave-1' }))
    f.entrada = '25'
    await f.confirmar()
    expect(cliente.ajustar).toHaveBeenLastCalledWith(7, expect.objectContaining({ claveSolicitud: 'clave-2', stockNuevoMilesimas: 25000 }))
    f.motivo = 'Otro'
    await f.confirmar()
    expect(cliente.ajustar).toHaveBeenLastCalledWith(7, expect.objectContaining({ claveSolicitud: 'clave-3', motivo: 'Otro' }))
  })

  it('stock_cambio y falla la relectura: el aviso dice que no se pudo actualizar el stock', async () => {
    const { f } = armar(
      async () => {
        throw new ErrorApi('stock_cambio', 'x', 409)
      },
      async () => {
        throw new Error('sin red')
      },
    )
    await f.confirmar()
    expect(f.aviso).toBe('No pude actualizar el stock. Revisá la conexión y probá de nuevo.')
    expect(f.stockActual).toBe(10000)
  })

  it('errores de campo del backend van bajo su campo; el resto, al aviso', async () => {
    const { f } = armar(async () => {
      throw new ErrorApi('padre_inactivo', 'x', 409)
    })
    await f.confirmar()
    expect(f.aviso).toBe('El producto está dado de baja.')
    expect(f.errorStock).toBeNull()
    expect(f.enviando).toBe(false)
  })

  it('sin ajustar a negativo: el stock nuevo solo admite dígitos', async () => {
    const { f, cliente } = armar(async () => OK)
    f.entrada = '-5'
    expect(await f.confirmar()).toBeNull()
    expect(f.errorStock).toBe('Ese stock no es válido.')
    expect(cliente.ajustar).not.toHaveBeenCalled()
  })
})
