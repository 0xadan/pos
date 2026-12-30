// La calculadora de pack (RF-42, HU-10, CP-18; láminas 04b y 04k). Los porcentajes, como la alerta de costo de la PC:
// en puntos básicos truncados, que se muestran con un decimal.
import { costoUnitarioDePack, decimasDePb, multiplicarDividirHaciaCero, porcentajeSinCeros } from '../../lib/dinero'
import { crearSolicitud } from './solicitud'
import type { ApiCelular, Rol } from './apiCelular'
import { leerMonto } from './montoCampo'

export interface Cuenta {
  unidades: number
  packCentavos: number
  cadaUnoCentavos: number
}

/** null mientras falte algo. `cadaUnoCentavos` puede dar 0: los números están mal. */
export function calcular(unidadesTexto: string, packTexto: string, pesable: boolean): Cuenta | null {
  const u = unidadesTexto.trim()
  const unidades = pesable ? 1 : /^\d{1,4}$/.test(u) ? Number(u) : 0
  const packCentavos = leerMonto(packTexto)
  if (unidades < 1 || packCentavos === null || packCentavos <= 0) return null
  return { unidades, packCentavos, cadaUnoCentavos: costoUnitarioDePack(packCentavos, unidades) }
}

export interface Comparacion {
  tono: 'listo' | 'aten'
  icono: 'ok' | 'alerta'
  texto: string
}

/** Contra el último costo cargado. */
export function comparar(cadaUnoCentavos: number, costoCentavos: number): Comparacion {
  const dif = cadaUnoCentavos - costoCentavos
  if (dif === 0) return { tono: 'listo', icono: 'ok', texto: 'Igual que la última vez' }
  const decimas = decimasDePb(multiplicarDividirHaciaCero(dif, 10_000, costoCentavos))
  const cuanto = decimas === 0 ? 'Apenas' : `${porcentajeSinCeros(decimas * 10)} %`
  return dif < 0
    ? { tono: 'listo', icono: 'ok', texto: `${cuanto} más barato que la última vez` }
    : { tono: 'aten', icono: 'alerta', texto: `${cuanto} más caro que la última vez` }
}

export interface CostoVisto {
  productoId: number
  proveedorId: number
  unidades: number
  packCentavos: number
}

/** «Guardar este costo»: una cotización con la fecha de hoy. Repetirlo tras un corte no lo guarda dos veces. */
export function crearCostosVistos(api: Pick<ApiCelular, 'pedir'>, nuevaClave: () => string) {
  const solicitud = crearSolicitud(nuevaClave)
  return async (c: CostoVisto): Promise<void> => {
    const datos = { producto_id: c.productoId, proveedor_id: c.proveedorId, unidades_por_pack: c.unidades, precio_pack_centavos: c.packCentavos }
    await api.pedir('POST', '/api/celular/costos-vistos', { ...datos, clave_solicitud: solicitud.clave(datos) })
    solicitud.cerrar()
  }
}

/** «no»: esa persona no guarda costos (RN-30). Sin nadie adentro, el modo está solo con la copia del Dueño. */
export type Guardar = 'si' | 'sin_red' | 'no'
export function quienGuarda(rol: Rol, sinNadie: boolean, sinRed: boolean): Guardar {
  if (rol !== 'DUENO' && !sinNadie) return 'no'
  return sinRed || sinNadie ? 'sin_red' : 'si'
}

/** Lo que el modo Mayorista del escáner necesita de la app. */
export interface Mayorista {
  /** null: no se sabe la ganancia, o esa persona no la ve. */
  sugerido(costoCentavos: number, categoriaId: number): number | null
  proveedores(): Promise<{ id: number; nombre: string }[]>
  guardar(c: CostoVisto): Promise<void>
}
