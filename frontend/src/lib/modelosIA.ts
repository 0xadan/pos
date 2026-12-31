// Elegir el modelo de la IA (T-NUE-156, RF-82): lo puro de la pantalla. La prueba del modelo, el PIN y la
// auditoría son del backend, y sus mensajes se muestran tal cual.
import { ErrorApi } from './api'
import type { CambioModelos, ModeloDisponible } from './iaApi'

export const MODELO_GUARDADO = 'Guardado. Ya se usa el modelo nuevo.'
export const MODELO_ORIGINAL = 'Listo. Volvió el modelo original.'

export interface ParModelos {
  texto: string
  imagen: string
}

export type CampoModelo = keyof ParModelos

export function filtrarModelos(lista: readonly ModeloDisponible[], escrito: string): ModeloDisponible[] {
  const q = escrito.trim().toLowerCase()
  return lista.filter((m) => m.id.toLowerCase().includes(q) || m.nombre.toLowerCase().includes(q))
}

/** Lo que hay que mandar, o null: sin cambios o con un campo cambiado que quedó vacío (volver es otro botón). */
export function cambioModelos(vigentes: ParModelos, campos: ParModelos): CambioModelos | null {
  const c: CambioModelos = {}
  const texto = campos.texto.trim()
  const imagen = campos.imagen.trim()
  if (texto !== vigentes.texto) c.modelo_texto = texto
  if (imagen !== vigentes.imagen) c.modelo_imagen = imagen
  if (c.modelo_texto === '' || c.modelo_imagen === '') return null
  return Object.keys(c).length > 0 ? c : null
}

export interface FallaLista {
  texto: string
  icono: 'candado' | 'sin-internet' | 'atencion'
  reintentar: boolean
}

export function fallaDeLista(e: unknown): FallaLista {
  const codigo = e instanceof ErrorApi ? e.codigo : ''
  if (codigo === 'ia_sin_clave') return { texto: 'Falta cargar la clave. Escribí el nombre.', icono: 'candado', reintentar: false }
  if (codigo === 'ia_no_disponible' || codigo === 'sin_conexion') return { texto: 'Sin internet. Escribí el nombre.', icono: 'sin-internet', reintentar: true }
  return { texto: 'No se pudo ver la lista. Escribí el nombre.', icono: 'atencion', reintentar: true }
}

/** Qué campo lleva el borde rojo tras un intento fallido. */
export function campoConError(e: unknown, cambio: CambioModelos): CampoModelo | 'ambos' | null {
  if (!(e instanceof ErrorApi) || !['modelo_invalido', 'modelo_no_existe', 'modelo_no_sirve'].includes(e.codigo)) return null
  if (cambio.modelo_imagen === undefined) return 'texto'
  if (cambio.modelo_texto === undefined) return 'imagen'
  // Con los dos cambiados, el mensaje dice cuál fue; el de formato no lo dice.
  if (e.codigo === 'modelo_invalido') return 'ambos'
  return e.message.includes('de imágenes') ? 'imagen' : 'texto'
}
