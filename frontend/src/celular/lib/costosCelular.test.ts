// T-AND1-04, contrato «Celular»: GET /api/celular/productos/{id}/costos.
// RF-99 RN-30 CP-124: el costo lo ven el Dueño y el Encargado.
import { describe, expect, it } from 'vitest'
import type { Api } from '../../lib/api'
import { cargarCostos } from './costosCelular'

const api = (r: unknown): Api => ({ pedir: async () => r }) as unknown as Api

describe('comparar costos', () => {
  it('cotizaciones y última compra, con la fecha de cada lista', async () => {
    const r = await cargarCostos(
      api({
        producto_id: 7,
        costo_actual_centavos: 362_000,
        costo_actual_real: true,
        cotizaciones: [
          { proveedor_id: 1, proveedor_nombre: 'Maxiconsumo', costo_unitario_centavos: 348_000, vigencia_desde: '2026-12-22', es_mejor: true, estimado: false, precios_con_iva: true, vieja: false, costo_visto: true },
          { proveedor_id: 2, proveedor_nombre: 'Diarco', costo_unitario_centavos: 370_000, vigencia_desde: '2026-11-10', es_mejor: false, estimado: true, precios_con_iva: false, vieja: true },
        ],
        ultima_compra: { proveedor_nombre: 'Maxiconsumo', fecha: '2026-12-18', costo_unitario_centavos: 362_000 },
      }),
      7,
    )
    expect(r.costo).toBe(362_000)
    expect(r.cotizaciones).toEqual([
      { proveedorId: 1, proveedor: 'Maxiconsumo', costo: 348_000, lista: '22/12', mejor: true, vieja: false, estimado: false, visto: true },
      { proveedorId: 2, proveedor: 'Diarco', costo: 370_000, lista: '10/11', mejor: false, vieja: true, estimado: true, visto: false },
    ])
    expect(r.ultima).toEqual({ proveedor: 'Maxiconsumo', fecha: '18/12', costo: 362_000 })
  })
  it('sin listas, sin compra y sin costo cargado', async () => {
    const r = await cargarCostos(api({ producto_id: 7, costo_actual_centavos: 0, costo_actual_real: false, cotizaciones: [], ultima_compra: null }), 7)
    expect(r).toEqual({ costo: null, cotizaciones: [], ultima: null })
  })
})
