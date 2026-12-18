// Lista de corredor en curso (RF-17, CU-03, RN-24). Vive en el módulo, como `boletaEnCurso`: es dueña del pedido en
// vuelo, así que si la persona sale de la pantalla y vuelve ve el resultado (la lectura ya contó para el tope de
// lecturas). La `claveSolicitud` nace con cada lectura y no se regenera nunca: con otra clave, confirmar daría
// `lista_ya_cargada` (el token es de un solo uso). Plan T-PC6-01, tanda 1.
import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
import {
  aceptarListaRepetida,
  elegirProducto,
  estadoInicial,
  listoLinea,
  pedidoConfirmarLista,
  type CamposLineaLista,
  type EstadoLista,
  type ProductoLinea,
} from '../lib/lista'
import type { CargaLista, ClienteListas, LecturaLista } from '../lib/listasApi'
import { claseErrorLeerLista } from '../lib/listaVista'
import { hoyAR } from '../components/compras/fecha'

export interface ArchivoLista {
  blob: Blob
  nombre: string
}

export interface ErrorLeerLista {
  codigo: string
  mensaje: string
}

/** Lo que se ve cuando guardar no salió bien. Cada tipo tiene su aviso o su modal. */
export type AvisoGuardarLista =
  /** 409 `lista_repetida`: el mismo archivo ya se cargó; pide «Guardar igual». */
  | { tipo: 'lista_repetida'; mensaje: string }
  /** 410 `lista_vencida` o 404 `lista_no_existe`: hay que leerla de nuevo. */
  | { tipo: 'vencida'; mensaje: string }
  /** 409 `lista_ya_cargada`: el token es de un solo uso y ya se usó. */
  | { tipo: 'ya_cargada'; mensaje: string }
  /** Cualquier otro error (con el texto de la API) o una validación local. */
  | { tipo: 'error'; mensaje: string }

export interface ListaEnCurso {
  proveedorId: number | null
  archivo: ArchivoLista | null
  leyendo: boolean
  lectura: LecturaLista | null
  /** La revisión de las líneas; nace con la lectura y se descarta con ella. */
  estado: EstadoLista | null
  /** UUID de la lectura vigente; se reusa en todo reintento de confirmar. */
  claveSolicitud: string | null
  error: ErrorLeerLista | null
  /** Hay un `confirmar` en vuelo: bloquea el botón y la descarga de la lista. */
  guardando: boolean
  avisoGuardar: AvisoGuardarLista | null
  /** La carga ya se guardó y falta mostrarla en la comparación (aviso con `avisoArchivo`). */
  guardada: CargaLista | null
}

function vacia(): ListaEnCurso {
  return { proveedorId: null, archivo: null, leyendo: false, lectura: null, estado: null, claveSolicitud: null, error: null, guardando: false, avisoGuardar: null, guardada: null }
}

export const listaEnCurso = $state<ListaEnCurso>(vacia())

/** Descarta todo (leer otra, salir sin guardar). No toca un pedido en vuelo: ese termina y se ve al volver. */
export function descartarLista(): void {
  if (listaEnCurso.leyendo || listaEnCurso.guardando) return
  Object.assign(listaEnCurso, vacia())
}

/** Un error del archivo detectado en el cliente (mismos textos que el backend). No manda nada. */
export function errorDeArchivoLocal(codigo: 'lista_invalida' | 'lista_muy_grande', mensaje: string): void {
  listaEnCurso.archivo = null
  listaEnCurso.error = { codigo, mensaje }
}

/** Al entrar a la pantalla un error viejo no se arrastra (el bloqueo dura «hasta salir de la pantalla»). */
export function limpiarErrorDeLectura(): void {
  if (!listaEnCurso.leyendo) listaEnCurso.error = null
}

/**
 * Pide la lectura. Un solo pedido en vuelo y nunca se repite solo: cada lectura cuenta para el tope diario.
 * Con otra lectura nace una clave de confirmar nueva.
 */
export async function leerLista(cliente: ClienteListas): Promise<void> {
  const b = listaEnCurso
  if (b.leyendo || b.guardando || b.proveedorId === null || b.archivo === null) return
  b.leyendo = true
  b.error = null
  b.lectura = null
  b.estado = null
  b.claveSolicitud = null
  b.avisoGuardar = null
  try {
    const l = await cliente.leer(b.proveedorId, b.archivo.blob)
    const clave = crypto.randomUUID()
    b.lectura = l
    b.claveSolicitud = clave
    b.estado = estadoInicial(l, hoyAR(), clave)
  } catch (e) {
    const err = e instanceof ErrorApi ? { codigo: e.codigo, mensaje: e.message } : { codigo: 'error_interno', mensaje: MENSAJE_GENERICO }
    b.error = err
    if (claseErrorLeerLista(err.codigo).limpiaArchivo) b.archivo = null
  } finally {
    b.leyendo = false
  }
}

export function elegirProductoLista(i: number, p: ProductoLinea): void {
  const e = listaEnCurso.estado
  if (e !== null) elegirProducto(e, i, p)
}

/** «Listo» de «Editar línea»: valida de inmediato (sin pedidos: la lista no revisa costos en el servidor). */
export function listoLista(i: number, campos: CamposLineaLista): { ok: true } | { ok: false; error: string } {
  const e = listaEnCurso.estado
  if (e === null) return { ok: false, error: 'No hay lista para editar.' }
  return listoLinea(e, i, campos)
}

/**
 * Guarda la lista (RF-17, CU-03). Un solo pedido en vuelo (`guardando`) y nunca se repite solo: el reintento es manual
 * y lleva la misma clave. `aceptar: 'repetida'` marca la confirmación de «Guardar igual» y se conserva entre reintentos.
 */
export async function confirmarLista(cliente: ClienteListas, aceptar?: 'repetida'): Promise<void> {
  const b = listaEnCurso
  const e = b.estado
  if (b.guardando || e === null || b.leyendo) return
  if (aceptar === 'repetida') aceptarListaRepetida(e)
  const p = pedidoConfirmarLista(e, hoyAR())
  if (!p.ok) {
    b.avisoGuardar = { tipo: 'error', mensaje: p.error }
    return
  }
  b.guardando = true
  b.avisoGuardar = null
  try {
    const r = await cliente.confirmar(p.pedido)
    b.guardando = false
    descartarLista()
    b.guardada = r
  } catch (err) {
    b.avisoGuardar = err instanceof ErrorApi ? avisoDeError(err) : { tipo: 'error', mensaje: MENSAJE_GENERICO }
  } finally {
    b.guardando = false
  }
}

function avisoDeError(e: ErrorApi): AvisoGuardarLista {
  switch (e.codigo) {
    case 'lista_repetida':
      return { tipo: 'lista_repetida', mensaje: e.message }
    case 'lista_vencida':
    case 'lista_no_existe':
      return { tipo: 'vencida', mensaje: e.message }
    case 'lista_ya_cargada':
      return { tipo: 'ya_cargada', mensaje: e.message }
    default:
      // datos_invalidos (fecha, costo menor a un centavo, otro proveedor…), clave_repetida, padre_inactivo,
      // ia_desactivada, sin_conexion y lo inesperado: el texto de la API en el aviso rojo.
      return { tipo: 'error', mensaje: e.message }
  }
}

/** Una vuelta de «Volver» del modal: la aceptación no se manda y el aviso se cierra. */
export function cerrarAvisoGuardarLista(): void {
  listaEnCurso.avisoGuardar = null
}

/** Devuelve la carga guardada que falta mostrar (una sola vez) o null. */
export function consumirGuardadaLista(): CargaLista | null {
  const g = listaEnCurso.guardada
  listaEnCurso.guardada = null
  return g
}
