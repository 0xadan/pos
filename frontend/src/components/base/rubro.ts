// Cuadrado de rubro: color y letra (SISTEMA «Rubros»). Los que no están en la tabla usan gris y su inicial.
import { normalizarNombre } from '../../lib/rubros'

const RUBROS: Record<string, string> = {
  almacen: 'bg-rubro-almacen',
  verduleria: 'bg-rubro-verduleria',
  fiambreria: 'bg-rubro-fiambreria',
  panaderia: 'bg-rubro-panaderia',
}

export function etiquetaDeRubro(nombre: string): { letra: string; fondo: string } {
  return { letra: nombre.trim().charAt(0).toUpperCase() || '?', fondo: RUBROS[normalizarNombre(nombre)] ?? 'bg-tinta-suave' }
}
