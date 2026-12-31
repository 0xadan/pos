// Qué ve cada persona en el celular (RF-99, RN-30). Es comodidad de pantalla: los permisos los hace cumplir el backend.
import type { NombreIcono } from '../iconos'
import type { Rol } from './apiCelular'

const ROTULOS: Record<Rol, string> = { DUENO: 'Dueño', CAJERO: 'Cajero', ENCARGADO: 'Encargado' }
export const rotuloRol = (rol: Rol): string => ROTULOS[rol]

export interface BotonInicio {
  texto: string
  icono: NombreIcono
  ruta: string
}

const BOTONES: readonly BotonInicio[] = [
  { texto: 'Ver un precio', icono: 'buscar', ruta: '#/precio' },
  { texto: 'Producto nuevo', icono: 'sumar', ruta: '#/productos/nuevo' },
  { texto: 'Etiquetas', icono: 'etiqueta', ruta: '#/imprimir' },
  { texto: 'Ofertas', icono: 'oferta', ruta: '#/ofertas' },
  { texto: 'Pedidos', icono: 'camion', ruta: '#/pedidos' },
]

/** Ofertas, pedidos y carteles: el Dueño y el Encargado. */
export const arma = (rol: Rol): boolean => rol !== 'CAJERO'
/** Vender, clientes, cobros y avisos: el Encargado no tiene. */
export const conMas = (rol: Rol): boolean => rol !== 'ENCARGADO'

export const botonesDe = (rol: Rol): readonly BotonInicio[] => (arma(rol) ? BOTONES : BOTONES.slice(0, 3))

/** `partes`: la dirección sin «#/», separada por «/». Lo que no se puede ver vuelve a Inicio. */
export function puedeVer(rol: Rol, partes: readonly string[]): boolean {
  const [a, b] = partes
  if (a === 'ofertas' || a === 'pedidos') return arma(rol)
  if (a === 'compras' && (b === 'ofertas' || b === 'pedidos')) return arma(rol)
  if (a === 'imprimir' && b === 'carteles') return arma(rol)
  // El permiso «Hace las compras» lo mira quien arma la lista (RF-94).
  if (a === 'compra') return conMas(rol)
  // El tablero del Dueño y lo que vence (RF-79).
  if (b === 'hoy' && (a === 'inicio' || a === 'mas')) return rol === 'DUENO'
  if (a === 'productos' && b === 'vencen') return conMas(rol)
  if (a === 'asistente' || a === 'publicar') return rol === 'DUENO'
  if (a === 'mas' && b === 'avisos') return rol === 'DUENO'
  if (a === 'mas' && b === 'datos') return true
  if (a === 'mas' && b !== undefined && b !== '') return conMas(rol)
  return true
}
