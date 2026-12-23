// Funciones que el lienzo 00f4 dibuja en Productos y Ofertas y que el backend todavía no tiene (decisión del Dueño,
// 2026-12-20): el frontend está completo y cada llamada devuelve el error «Todavía no está disponible.» sin tocar la red.
// Cada una está explicada (artboard, endpoint propuesto) en docs/tareas/BACKEND-PENDIENTE.md.
import { ErrorApi } from './api'

export const MENSAJE_NO_DISPONIBLE = 'Todavía no está disponible.'

function noDisponible(): never {
  throw new ErrorApi('no_disponible', MENSAJE_NO_DISPONIBLE, 501)
}

/** Texto de un error de estas llamadas (el aviso ámbar de la pantalla). */
export function mensajePendiente(e: unknown): string {
  return e instanceof ErrorApi ? e.message : MENSAJE_NO_DISPONIBLE
}

export interface GrupoSugerido {
  nombre: string
  /** «Original, Golden y Chocolate · de $1.200 a $1.250». */
  detalle: string
  productoIds: number[]
}

export interface ParaRevisar {
  cantidad: number
  texto: string
  /** Qué filtro de la lista abre. */
  filtro: 'por_vencer' | 'sin_costo' | 'precio_viejo' | 'sin_foto'
}

export interface CostoNuevoGrupo {
  costoAnteriorCentavos: number
  costoNuevoCentavos: number
  /** Fecha de la compra, ISO. */
  fechaCompra: string
  precioSugeridoCentavos: number
}

export interface ResumenRubro {
  id: number
  /** Color de la guía («#4A6FA5») o null. */
  color: string | null
  botonEnCaja: boolean
  productos: number
}

export interface ClienteGestionPaneles {
  /** ProdListaJuntar: crea un grupo con varios productos; los de otro precio pasan al `precioCentavos` elegido. */
  juntarEnGrupo(p: { nombre: string; productoIds: number[]; precioCentavos: number }): Promise<{ id: number }>
  /** ProdGrupos (panel vacío): grupos que se pueden armar con productos parecidos. */
  gruposSugeridos(): Promise<GrupoSugerido[]>
  /** ProdLista (panel vacío): lo que conviene revisar. */
  paraRevisar(): Promise<ParaRevisar[]>
  /** ProdGrupos y ProdGrupoFicha: grupos cuyo costo subió con una compra y el precio que sugiere. */
  gruposConCostoNuevo(): Promise<Record<number, CostoNuevoGrupo>>
  /** ProdCategorias: color, «Botón en la caja» y cantidad de productos de cada rubro. */
  resumenRubros(): Promise<ResumenRubro[]>
  /** ProdCategorias: guarda el color y el «Botón en la caja» del rubro. */
  modificarRubroAjustes(id: number, a: { color: string | null; botonEnCaja: boolean }): Promise<void>
  /** ProdCategorias: borra un rubro vacío. */
  borrarRubro(id: number): Promise<void>
  /** ProdAltaVacia: stock con el que arranca un producto nuevo. */
  fijarStockInicial(productoId: number, cantidadMilesimas: number): Promise<void>
  /** ProdFichaPanel (64be): «Avisar con», el stock mínimo en unidades; aparece en Reposición y en Hoy. null lo borra. */
  fijarStockMinimo(productoId: number, unidades: number | null): Promise<void>
  /** ProdFichaPanel (64be): «Vendiste 42 este mes · última compra 12/12», junto a «Datos del producto». */
  ventasYUltimaCompra(productoId: number): Promise<string>
}

export function crearClienteGestionPaneles(): ClienteGestionPaneles {
  return {
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async juntarEnGrupo() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async gruposSugeridos() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async paraRevisar() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async gruposConCostoNuevo() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async resumenRubros() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async modificarRubroAjustes() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async borrarRubro() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async fijarStockInicial() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async fijarStockMinimo() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async ventasYUltimaCompra() {
      return noDisponible()
    },
  }
}
