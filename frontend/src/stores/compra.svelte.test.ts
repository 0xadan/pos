// RF-65, RF-72, HU-20: la compra recién guardada (con sus alertas de costo) se conserva mientras el id coincida,
// aunque la persona pase por otra ruta («Cambiar precio» → ficha → volver). Se limpia con «Volver a la lista» y al
// guardar otra (AdD 1). Plan T-PC5-09, tanda 3.
import { beforeEach, describe, expect, it } from 'vitest'
import type { RevisionCosto } from '../lib/comprasApi'
import { compraGuardadaDe, olvidarCompraGuardada, recordarCompraGuardada, type CompraGuardadaInfo } from './compra.svelte'

const alerta: RevisionCosto = {
  productoId: 13, costoAnteriorCentavos: 100000, costoNuevoCentavos: 115000, subaPb: 1500, variacionPb: 1500, variacionGrande: true,
  factorSospechoso: false, alertaCosto: true, margenActualPb: 1500, margenObjetivoPb: 3000, margenBajo: false,
  precioVigenteCentavos: 130000, precioSugeridoCentavos: 150000,
}
const info = (id: number, o: Partial<CompraGuardadaInfo> = {}): CompraGuardadaInfo => ({
  id, origen: 'boleta', alertasCosto: [alerta], avisoFoto: null, pesables: [], alertasNoDisponibles: false, ...o,
})

beforeEach(() => olvidarCompraGuardada())

describe('compraGuardada', () => {
  it('no hay nada hasta que se guarda una compra', () => {
    expect(compraGuardadaDe(5)).toBeNull()
  })
  it('se conserva mientras el id coincida, también después de mirar otra compra', () => {
    recordarCompraGuardada(info(5))
    expect(compraGuardadaDe(9)).toBeNull() // otra compra: sin alertas, pero no se pierde la de la 5
    expect(compraGuardadaDe(5)?.alertasCosto).toHaveLength(1)
    expect(compraGuardadaDe(5)?.alertasCosto[0].productoId).toBe(13)
  })
  it('guardar otra reemplaza a la anterior', () => {
    recordarCompraGuardada(info(5))
    recordarCompraGuardada(info(6, { origen: 'mano', alertasCosto: [] }))
    expect(compraGuardadaDe(5)).toBeNull()
    expect(compraGuardadaDe(6)?.origen).toBe('mano')
  })
  it('«Volver a la lista» la limpia', () => {
    recordarCompraGuardada(info(5))
    olvidarCompraGuardada()
    expect(compraGuardadaDe(5)).toBeNull()
  })
})

// Auditoría 2026-12-20: al volver a la compra recién guardada, los precios ya aplicados no se ofrecen de nuevo.
describe('anotarPreciosAplicados', () => {
  it('los anota en la compra guardada, sin repetir, y solo si sigue siendo esa compra', async () => {
    const { anotarPreciosAplicados } = await import('./compra.svelte')
    recordarCompraGuardada({ id: 5, origen: 'mano', alertasCosto: [], avisoFoto: null, pesables: [], alertasNoDisponibles: false })
    anotarPreciosAplicados(5, [13, 14])
    anotarPreciosAplicados(5, [14, 15])
    anotarPreciosAplicados(9, [99])
    expect(compraGuardadaDe(5)?.preciosAplicados).toEqual([13, 14, 15])
  })
})
