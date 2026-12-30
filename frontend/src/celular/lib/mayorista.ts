// La calculadora de pack (RF-42, HU-10, CP-18; láminas 04b y 04k). Los porcentajes, como la alerta de costo de la PC:
// en puntos básicos truncados, que se muestran con un decimal.
import { costoUnitarioDePack, decimasDePb, multiplicarDividirHaciaCero, porcentajeSinCeros } from '../../lib/dinero'
import { ErrorApi } from '../../lib/api'
import type { Anotaciones } from '../stores/anotaciones.svelte'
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
  /** Para mostrarlo en «Por subir». */
  nombre: string
  proveedorId: number
  unidades: number
  packCentavos: number
}
/** «anotado»: quedó en el celular y sube solo (RN-29). */
export type Guardado = 'guardado' | 'anotado'

/**
 * «Guardar este costo»: una cotización con la fecha en que se vio. Sin conexión, o si se corta al mandarlo, queda en la
 * cola con la misma clave: si ya había entrado, la PC no lo guarda dos veces.
 */
export function crearCostosVistos(op: {
  api: Pick<ApiCelular, 'pedir'>
  nuevaClave: () => string
  sinRed: () => boolean
  anotar: Anotaciones['anotar']
}) {
  const solicitud = crearSolicitud(op.nuevaClave)
  return async (c: CostoVisto): Promise<Guardado> => {
    const datos = { producto_id: c.productoId, proveedor_id: c.proveedorId, unidades_por_pack: c.unidades, precio_pack_centavos: c.packCentavos }
    const clave = solicitud.clave(datos)
    let hecho: Guardado = 'guardado'
    try {
      if (op.sinRed()) throw new ErrorApi('sin_conexion', '', 0)
      await op.api.pedir('POST', '/api/celular/costos-vistos', { ...datos, clave_solicitud: clave })
    } catch (e) {
      if (!(e instanceof ErrorApi) || e.codigo !== 'sin_conexion') throw e
      await op.anotar({ tipo: 'COSTO_VISTO', nombre: c.nombre, datos, clave })
      hecho = 'anotado'
    }
    solicitud.cerrar()
    return hecho
  }
}

/** Solo el Dueño (RN-30). Sin nadie adentro, el modo está solo con la copia del Dueño. */
export const puedeGuardar = (rol: Rol, sinNadie: boolean): boolean => rol === 'DUENO' || sinNadie

/** Lo que el modo Mayorista del escáner necesita de la app. */
export interface Mayorista {
  /** null: no se sabe la ganancia, o esa persona no la ve. */
  sugerido(costoCentavos: number, categoriaId: number): number | null
  /** Sin conexión, los de la copia. */
  proveedores(): Promise<{ id: number; nombre: string }[]>
  guardar(c: CostoVisto): Promise<Guardado>
}
