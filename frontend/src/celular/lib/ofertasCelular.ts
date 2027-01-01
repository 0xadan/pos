// Las ofertas en borrador del celular (RF-99, RN-25; lámina 04f §6). El precio normal y si queda bajo el mínimo los
// calcula el servidor; activarlas es del Dueño, en la PC.
import { ErrorApi } from '../../lib/api'
import { diaMesDeFecha } from '../../lib/fechaAR'
import { finDiaBA, inicioDiaBA } from '../../lib/ofertasVista'
import { fechaEnAR, restarDias } from '../../lib/periodo'
import type { ApiCelular } from './apiCelular'
import { plata } from './fichaCelular'
import { crearSolicitud } from './solicitud'

export type TipoBorrador = 'PRECIO' | 'CANTIDAD'

export interface OfertaCelular {
  id: number
  titulo: string
  tipo: string
  productoId: number | null
  producto: string
  pesable: boolean
  precio: number
  cantidadMinima: number | null
  desde: string
  hasta: string
  dias: number[]
  armadaPor: string | null
  editable: boolean
  precioNormal: number
  costoTotal: number
  bajoMinimo: boolean
}

export interface DatosOferta {
  titulo: string
  tipo: TipoBorrador
  productoId: number
  precio: number
  cantidadMinima?: number
  desde: string
  hasta: string
  dias?: number[]
}

interface Cruda {
  id: number
  titulo: string
  tipo: string
  producto_id: number | null
  producto_nombre: string
  pesable: boolean
  precio_centavos: number
  cantidad_minima: number | null
  vigencia_desde: string
  vigencia_hasta: string
  dias_semana: number[] | null
  armada_por: string | null
  editable: boolean
  precio_normal_centavos: number
  costo_total_centavos: number
  bajo_minimo: boolean
}

const leer = (o: Cruda): OfertaCelular => ({
  id: o.id,
  titulo: o.titulo,
  tipo: o.tipo,
  productoId: o.producto_id,
  producto: o.producto_nombre,
  pesable: o.pesable,
  precio: o.precio_centavos,
  cantidadMinima: o.cantidad_minima,
  desde: o.vigencia_desde,
  hasta: o.vigencia_hasta,
  dias: o.dias_semana ?? [],
  armadaPor: o.armada_por,
  editable: o.editable,
  precioNormal: o.precio_normal_centavos,
  costoTotal: o.costo_total_centavos,
  bajoMinimo: o.bajo_minimo,
})

const cuerpo = (d: DatosOferta) => ({
  titulo: d.titulo,
  tipo: d.tipo,
  producto_id: d.productoId,
  precio_centavos: d.precio,
  ...(d.cantidadMinima === undefined ? {} : { cantidad_minima: d.cantidadMinima }),
  vigencia_desde: d.desde,
  vigencia_hasta: d.hasta,
  ...(d.dias === undefined || d.dias.length === 0 ? {} : { dias_semana: d.dias }),
})

export function nombreOferta(o: Pick<OfertaCelular, 'titulo' | 'tipo' | 'producto' | 'pesable' | 'precio' | 'cantidadMinima'>): string {
  // Un título puesto en la PC se respeta.
  if (o.producto === '' || (o.titulo !== '' && o.titulo !== o.producto)) return o.titulo
  // Ni la escalera (RN-30) ni la de una categoría (RN-31) tienen un precio solo.
  if (o.tipo === 'ESCALERA' || o.tipo === 'CATEGORIA') return o.titulo || o.producto
  if (o.tipo === 'CANTIDAD') return `${o.cantidadMinima} ${o.producto} por ${plata(o.precio)}`
  return `${o.producto} a ${plata(o.precio)}${o.pesable ? ' el kilo' : ''}`
}

export const diaDe = (instante: string): string => fechaEnAR(new Date(instante))

export const fechasOferta = (o: Pick<OfertaCelular, 'desde' | 'hasta'>): string =>
  `Del ${diaMesDeFecha(diaDe(o.desde))} al ${diaMesDeFecha(diaDe(o.hasta))}`

/** Desde hoy, por 7 días. */
export const porDefecto = (hoy: string): { desde: string; hasta: string } => ({ desde: hoy, hasta: restarDias(hoy, -6) })

/** Los instantes de los dos días elegidos; el que no se tocó queda como estaba. */
export function vigencia(dias: { desde: string; hasta: string }, previa: OfertaCelular | null): { desde: string; hasta: string } {
  return {
    desde: previa !== null && diaDe(previa.desde) === dias.desde ? previa.desde : inicioDiaBA(dias.desde),
    hasta: previa !== null && diaDe(previa.hasta) === dias.hasta ? previa.hasta : finDiaBA(dias.hasta),
  }
}

export function crearClienteOfertas(api: Pick<ApiCelular, 'pedir'>, nuevaClave: () => string) {
  const delAlta = crearSolicitud(nuevaClave)
  return {
    async listar(): Promise<OfertaCelular[]> {
      return (await api.pedir<{ ofertas: Cruda[] }>('GET', '/api/celular/ofertas')).ofertas.map(leer)
    },
    async ver(id: number): Promise<OfertaCelular> {
      return leer((await api.pedir<{ oferta: Cruda }>('GET', `/api/celular/ofertas/${id}`)).oferta)
    },
    async simular(d: DatosOferta, ofertaId: number | null = null): Promise<{ precioNormal: number; bajoMinimo: boolean }> {
      const r = await api.pedir<{ precio_normal_centavos: number; bajo_minimo: boolean }>('POST', '/api/celular/ofertas/simular', {
        ...cuerpo(d),
        ...(ofertaId === null ? {} : { oferta_id: ofertaId }),
      })
      return { precioNormal: r.precio_normal_centavos, bajoMinimo: r.bajo_minimo }
    },
    /** Sin `id`, crea: la clave es la misma mientras no se sepa si entró. */
    async guardar(d: DatosOferta, id: number | null): Promise<void> {
      if (id !== null) {
        await api.pedir('PUT', `/api/celular/ofertas/${id}`, cuerpo(d))
        return
      }
      const datos = cuerpo(d)
      await api.pedir('POST', '/api/celular/ofertas', { ...datos, clave_solicitud: delAlta.clave(datos) })
      delAlta.cerrar()
    },
    async descartar(id: number): Promise<void> {
      try {
        await api.pedir('POST', `/api/celular/ofertas/${id}/descartar`)
      } catch (e) {
        if (!(e instanceof ErrorApi) || e.estado !== 404) throw e
      }
    },
  }
}

export type ClienteOfertas = ReturnType<typeof crearClienteOfertas>

/** Lo que el servidor dijo de un precio vale solo para ese producto, tipo y cantidad. */
export const huellaPrecio = (productoId: number | null, tipo: TipoBorrador, precio: number | null, llevando: number | null): string =>
  JSON.stringify([productoId, tipo, precio, llevando])

/** El precio escrito es de un producto: con otro se empieza de cero. */
export const precioTrasElegir = (antes: number | null, ahora: number, texto: string): string => (antes === ahora ? texto : '')
