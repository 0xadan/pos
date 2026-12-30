// «Comparar costos» (lámina 04f): solo lectura, con el nombre del proveedor y el costo por unidad.
import type { Api } from '../../lib/api'
import { diaMesDeFecha } from '../../lib/fechaAR'
import { fechaEnAR } from '../../lib/periodo'

export interface Cotizacion {
  proveedorId: number
  proveedor: string
  costo: number
  /** Visto con la calculadora de pack (RF-42): no sale de una lista. */
  visto: boolean
  /** «22/12». */
  lista: string
  mejor: boolean
  vieja: boolean
  estimado: boolean
}

export interface Costos {
  /** null: sin cargar. */
  costo: number | null
  cotizaciones: Cotizacion[]
  ultima: { proveedor: string; fecha: string; costo: number } | null
}

interface Crudo {
  costo_actual_centavos: number | null
  cotizaciones: Array<{
    proveedor_id: number
    proveedor_nombre: string
    costo_unitario_centavos: number
    vigencia_desde: string
    es_mejor: boolean
    estimado: boolean
    vieja?: boolean
    costo_visto?: boolean
  }>
  ultima_compra?: { proveedor_nombre: string; fecha: string; costo_unitario_centavos: number } | null
}

const diaMes = (f: string): string => diaMesDeFecha(f.includes('T') ? fechaEnAR(new Date(f)) : f)

export async function cargarCostos(api: Pick<Api, 'pedir'>, productoId: number): Promise<Costos> {
  const r = await api.pedir<Crudo>('GET', `/api/celular/productos/${productoId}/costos`)
  const u = r.ultima_compra
  return {
    costo: r.costo_actual_centavos ? r.costo_actual_centavos : null,
    cotizaciones: r.cotizaciones.map((c) => ({
      proveedorId: c.proveedor_id,
      proveedor: c.proveedor_nombre,
      costo: c.costo_unitario_centavos,
      visto: c.costo_visto === true,
      lista: diaMes(c.vigencia_desde),
      mejor: c.es_mejor,
      vieja: c.vieja === true,
      estimado: c.estimado,
    })),
    ultima: u ? { proveedor: u.proveedor_nombre, fecha: diaMes(u.fecha), costo: u.costo_unitario_centavos } : null,
  }
}
