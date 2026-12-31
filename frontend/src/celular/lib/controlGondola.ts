// Control de góndola (RF-96, láminas 04b y 04r): contestar si el cartel dice el precio del sistema.
// Lo contestado va siempre por la cola de anotaciones: así no se repite y anda sin conexión (RN-29).
import type { Api } from '../../lib/api'
import type { Anotaciones } from '../stores/anotaciones.svelte'
import type { Recorrida } from '../stores/recorrida.svelte'
import { anotarProducto, seCorto } from './anotarProducto'
import { imprimirYa, SIN_IMPRIMIR, textoFallo } from './avisos'
import { cuando, precioVisible, type Ficha } from './fichaCelular'
import { fechaEnAR } from '../../lib/fechaAR'
import type { ProductosCelular } from './productosCelular'

export const PEDIDA = 'Etiqueta pedida. Sube sola al volver la conexión'

/** Lo que no tiene precio fijo no lleva cartel. */
export const llevaCartel = (f: Pick<Ficha, 'sinPrecioFijo' | 'precio'>): boolean => !f.sinPrecioFijo && f.precio !== null && f.precio > 0

/** Lo que ayuda a comparar: si cambió después de la última etiqueta, el cartel está mal. */
export function detalleControl(f: Ficha, ahora: Date = new Date()): string[] {
  const partes = [
    f.cambioEn === undefined ? null : `Cambió ${cuando(f.cambioEn, ahora)}`,
    f.etiqueta === null ? null : f.etiqueta.pendiente ? 'etiqueta sin imprimir' : `etiqueta impresa ${cuando(f.etiqueta.impresaEn, ahora)}`,
  ].filter((x) => x !== null)
  const linea = partes.join(' · ')
  return [linea.charAt(0).toUpperCase() + linea.slice(1), f.oferta === null || f.oferta === 'Ninguna vigente' ? '' : `En oferta: ${f.oferta}`].filter((x) => x !== '')
}

export function haceCuanto(iso: string | null, ahora: Date = new Date()): string {
  if (iso === null) return 'Nunca se miró'
  const dias = Math.round((Date.parse(fechaEnAR(ahora)) - Date.parse(fechaEnAR(new Date(iso)))) / 86_400_000)
  return dias <= 0 ? 'Se miró hoy' : dias === 1 ? 'Se miró ayer' : `Hace ${dias} días`
}

export interface PorMirar {
  id: number
  nombre: string
  precio: string
  cuando: string
}

/** Primero lo que hace más tiempo no se mira; hasta 100. */
export async function pedirPorMirar(api: Pick<Api, 'pedir'>, rubroId: number | null): Promise<PorMirar[]> {
  const { productos } = await api.pedir<{ productos: Array<{ producto_id: number; nombre: string; pesable: boolean; precio_centavos: number; controlado_en: string | null }> }>(
    'GET',
    `/api/celular/control-gondola${rubroId === null ? '' : `?rubro_id=${rubroId}`}`,
  )
  return productos.map((p) => ({ id: p.producto_id, nombre: p.nombre, precio: precioVisible({ pesable: p.pesable, precio: p.precio_centavos }), cuando: haceCuanto(p.controlado_en) }))
}

export function crearControl(op: {
  cola: Pick<Anotaciones, 'anotar' | 'deshacer' | 'tiene' | 'nivelAnotado'>
  productos: ProductosCelular
  recorrida: Recorrida
  sinRed: () => boolean
}) {
  async function pedirEtiqueta(f: Ficha): Promise<string> {
    if (!op.cola.tiene('ETIQUETA', f.id)) await anotarProducto(op.cola, 'ETIQUETA', f)
    return PEDIDA
  }
  return {
    get cuenta(): string {
      return op.recorrida.texto
    },
    /** Ya se contestó en esta recorrida. */
    contestado: (id: number): boolean => op.recorrida.tiene(id),
    /** Devuelve qué pasó, para avisar. Falla solo si el celular no lo pudo guardar: ahí no quedó nada. */
    async responder(f: Ficha, coincide: boolean): Promise<string> {
      await op.cola.anotar({ tipo: 'CONTROL', nombre: f.nombre, datos: { producto_id: f.id, coincide, precio_centavos: f.precio ?? 0 } })
      op.recorrida.sumar(f.id, coincide)
      if (coincide) return 'Anotado'
      try {
        if (op.sinRed()) return await pedirEtiqueta(f)
        const et = await op.productos.encolarEtiqueta(f.id)
        const salida = await imprimirYa(op.productos, [et.id])
        return salida === null ? SIN_IMPRIMIR : salida || 'Etiqueta impresa'
      } catch (e) {
        if (!seCorto(e)) return textoFallo(e)
        return await pedirEtiqueta(f).catch(textoFallo)
      }
    },
  }
}

export type Control = ReturnType<typeof crearControl>
