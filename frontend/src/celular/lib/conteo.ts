// Contar stock (RF-97, CP-116; láminas 04b y 04s). El conteo vive en la PC: acá se manda cada producto y se muestra lo que
// contesta. Nada cambia el stock hasta aplicarlo.
import { ErrorApi, type Api } from '../../lib/api'
import { formatearKg, parsearCantidadMilesimas } from '../../lib/dinero'
import { cuandoVisible, diaVisible } from '../../lib/fechaAR'
import type { Cobro } from '../stores/venta.svelte'
import { textoFallo } from './avisos'
import { crearSolicitud } from './solicitud'
import { textoPinDueno } from './textoPin'

export type EstadoRenglon = 'BIEN' | 'CONTAR_DE_NUEVO' | 'NO_CONTROLA'
export type Modo = 'CONTAR' | 'SUMAR' | 'SACAR'

export interface RenglonConteo {
  productoId: number
  nombre: string
  pesable: boolean
  /** Milésimas. */
  contado: number
  /** Lo que decía el sistema al contarlo. */
  sistema: number
  estado: EstadoRenglon
}

export interface VistaConteo {
  stockPrendido: boolean
  ultimo: Date | null
  conteo: { id: number; empezo: string; empezadoEn: Date; hasta: number; renglones: RenglonConteo[] } | null
}

export interface ProductoAContar {
  id: number
  nombre: string
  pesable: boolean
  sistema: number
  contado: number | null
  deNuevo: boolean
}

interface VistaApi {
  stock_prendido: boolean
  ultimo_aplicado_en: string | null
  conteo: {
    id: number
    empezo: string
    empezado_en: string
    hasta: number
    renglones: Array<{ producto_id: number; nombre: string; pesable: boolean; contado_milesimas: number; sistema_milesimas: number; estado: EstadoRenglon }>
  } | null
}

function leer(v: VistaApi): VistaConteo {
  return {
    stockPrendido: v.stock_prendido,
    ultimo: v.ultimo_aplicado_en === null ? null : new Date(v.ultimo_aplicado_en),
    conteo: v.conteo && {
      id: v.conteo.id,
      empezo: v.conteo.empezo,
      empezadoEn: new Date(v.conteo.empezado_en),
      hasta: v.conteo.hasta,
      renglones: v.conteo.renglones.map((r) => ({
        productoId: r.producto_id,
        nombre: r.nombre,
        pesable: r.pesable,
        contado: r.contado_milesimas,
        sistema: r.sistema_milesimas,
        estado: r.estado,
      })),
    },
  }
}

const RUTA = '/api/celular/conteo'

export function crearConteo(api: Pick<Api, 'pedir'>, nuevaClave: () => string = () => crypto.randomUUID()) {
  // La misma clave mientras no se sepa si entró: repetir un «+» no suma dos veces.
  const solicitud = crearSolicitud(nuevaClave)
  return {
    async ver(): Promise<VistaConteo> {
      return leer(await api.pedir<VistaApi>('GET', RUTA))
    },
    /** Quien toca ya ve qué entró: lo próximo es otro pedido, aunque sea igual. */
    olvidar: (): void => solicitud.cerrar(),
    async producto(id: number): Promise<ProductoAContar> {
      const p = await api.pedir<{ producto_id: number; nombre: string; pesable: boolean; sistema_milesimas: number; contado_milesimas: number | null; contar_de_nuevo: boolean }>(
        'GET',
        `${RUTA}/productos/${id}`,
      )
      return { id: p.producto_id, nombre: p.nombre, pesable: p.pesable, sistema: p.sistema_milesimas, contado: p.contado_milesimas, deNuevo: p.contar_de_nuevo }
    },
    /** Devuelve el conteo como quedó. */
    async anotar(conteoId: number, productoId: number, modo: Modo, cantidad: number): Promise<VistaConteo> {
      const datos = { conteo_id: conteoId, producto_id: productoId, modo, cantidad_milesimas: cantidad }
      const v = leer(await api.pedir<VistaApi>('POST', `${RUTA}/renglones`, { ...datos, clave_solicitud: solicitud.clave(datos) }))
      solicitud.cerrar()
      return v
    },
    /** Cuántos productos se corrigieron. Repetirlo no corrige de nuevo. */
    async aplicar(conteoId: number, hasta: number, pin?: string): Promise<number> {
      return (await api.pedir<{ ajustes: number }>('POST', `${RUTA}/${conteoId}/aplicar`, { hasta, ...(pin === undefined ? {} : { pin }) })).ajustes
    },
    async descartar(conteoId: number, hasta: number): Promise<void> {
      await api.pedir('POST', `${RUTA}/${conteoId}/descartar`, { hasta })
    },
  }
}

export type ClienteConteo = ReturnType<typeof crearConteo>

/** Para la hoja del PIN: lo que se arregla ahí (el PIN, la conexión) se dice ahí; lo demás obliga a mirar el conteo. */
export function falloAlAplicar(e: unknown): { enHoja: Cobro } | { afuera: string } {
  if (e instanceof ErrorApi && e.codigo.startsWith('pin_')) {
    return { enHoja: { ok: false, codigo: e.codigo, mensaje: textoPinDueno(e), ...(e.reintentarEnSeg === undefined ? {} : { esperaSeg: e.reintentarEnSeg }) } }
  }
  if (cambioElConteo(e)) return { afuera: (e as ErrorApi).message }
  return { enHoja: { ok: false, codigo: e instanceof ErrorApi ? e.codigo : '', mensaje: textoFallo(e) } }
}

/** Otro celular lo aplicó, lo descartó o sacó el producto: hay que releer antes de seguir. */
export const cambioElConteo = (e: unknown): boolean => e instanceof ErrorApi && e.codigo.startsWith('conteo_')

/** «14» o «2,350 kg»; el stock puede estar en menos. */
export function cantidadVisible(milesimas: number, pesable: boolean): string {
  const signo = milesimas < 0 ? '-' : ''
  const n = Math.abs(milesimas)
  if (pesable) return signo + formatearKg(n)
  return signo + (n % 1000 === 0 ? String(n / 1000) : formatearKg(n).replace(' kg', ''))
}

export function leerCantidad(texto: string, pesable: boolean): number | null {
  return texto.trim() === '' ? null : parsearCantidadMilesimas(texto, pesable)
}

const cuantos = (n: number, uno: string, varios: string): string => (n === 1 ? `1 ${uno}` : `${n} ${varios}`)

export function textoDiferencia(r: Pick<RenglonConteo, 'contado' | 'sistema' | 'pesable'>): string {
  const d = r.contado - r.sistema
  const n = cantidadVisible(Math.abs(d), r.pesable)
  if (d === 0) return ''
  const una = n === '1'
  return d < 0 ? `${una ? 'Falta' : 'Faltan'} ${n}` : `${una ? 'Sobra' : 'Sobran'} ${n}`
}

export const contados = (n: number): string => cuantos(n, 'contado', 'contados')
export const productos = (n: number): string => cuantos(n, 'producto', 'productos')
export const conDiferencia = (rs: readonly RenglonConteo[]): number => rs.filter((r) => r.estado === 'BIEN' && r.contado !== r.sistema).length
export const deNuevo = (rs: readonly RenglonConteo[]): number => rs.filter((r) => r.estado === 'CONTAR_DE_NUEVO').length

export const textoAplicar = (n: number): string => (n === 0 ? 'No hay diferencias: el stock queda igual.' : `Se corrige el stock de ${productos(n)}.`)
export const textoAplicado = (n: number): string => `Conteo aplicado · ${n === 0 ? 'sin diferencias' : cuantos(n, 'producto corregido', 'productos corregidos')}`

export const textoEmpezo = (c: { empezo: string; empezadoEn: Date }, ahora: Date = new Date()): string => `Lo empezó ${c.empezo}, ${cuandoVisible(c.empezadoEn, ahora).toLowerCase()}`

export function detalleEnMas(v: VistaConteo, ahora: Date = new Date()): string | undefined {
  const n = v.conteo?.renglones.length ?? 0
  if (n > 0) return `${n} sin aplicar`
  return v.ultimo === null ? undefined : `Último conteo: ${diaVisible(v.ultimo, ahora).toLowerCase()}`
}
