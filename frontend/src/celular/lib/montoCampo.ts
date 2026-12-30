// Importes que se escriben en el celular, con punto de miles. La lectura es la de la ficha de la PC (lib/formProducto):
// acá no hay otro lector. Fuera del foco se ve con miles; al editar, sin ellos, así un punto puesto por la app nunca
// queda a medio borrar y leído como decimal.
import { centavosDeCampo, entradaCanonica, importeVisible } from '../../lib/formProducto'

export const leerMonto = centavosDeCampo

export function montoVisible(texto: string): string {
  const e = entradaCanonica(texto)
  return e === null ? texto : importeVisible(e)
}

export const montoEditable = (texto: string): string => entradaCanonica(texto) ?? texto
