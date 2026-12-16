// Color por rubro (T-DIS-07 D2, GUIA-ALMACEN §1 «Rubros»). Tabla fija por nombre normalizado
// (sin acentos ni mayúsculas); un rubro sin color propio usa el neutro. Las clases son literales
// completos para que Tailwind las emita (CSP: nada de style=).

export type ClaveRubro = 'fiambreria' | 'panaderia' | 'verduleria' | 'almacen' | 'bebidas' | 'lacteos' | 'perfumeria' | 'neutro'

export interface ClasesRubro {
  tinte: string
  borde: string
  punto: string
  icono: string
}

const CLASES: Record<ClaveRubro, ClasesRubro> = {
  fiambreria: { tinte: 'bg-rubro-fiambreria-tinte', borde: 'border-rubro-fiambreria/40', punto: 'bg-rubro-fiambreria', icono: 'text-rubro-fiambreria' },
  panaderia: { tinte: 'bg-rubro-panaderia-tinte', borde: 'border-rubro-panaderia/40', punto: 'bg-rubro-panaderia', icono: 'text-rubro-panaderia' },
  verduleria: { tinte: 'bg-rubro-verduleria-tinte', borde: 'border-rubro-verduleria/40', punto: 'bg-rubro-verduleria', icono: 'text-rubro-verduleria' },
  almacen: { tinte: 'bg-rubro-almacen-tinte', borde: 'border-rubro-almacen/40', punto: 'bg-rubro-almacen', icono: 'text-rubro-almacen' },
  bebidas: { tinte: 'bg-rubro-bebidas-tinte', borde: 'border-rubro-bebidas/40', punto: 'bg-rubro-bebidas', icono: 'text-rubro-bebidas' },
  lacteos: { tinte: 'bg-rubro-lacteos-tinte', borde: 'border-rubro-lacteos/40', punto: 'bg-rubro-lacteos', icono: 'text-rubro-lacteos' },
  perfumeria: { tinte: 'bg-rubro-perfumeria-tinte', borde: 'border-rubro-perfumeria/40', punto: 'bg-rubro-perfumeria', icono: 'text-rubro-perfumeria' },
  neutro: { tinte: 'bg-superficie-2', borde: 'border-borde', punto: 'bg-tinta-2', icono: 'text-tinta-2' },
}

export function normalizarNombre(texto: string): string {
  return texto
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .trim()
    .toLowerCase()
}

export function claveRubro(nombre: string): ClaveRubro {
  const k = normalizarNombre(nombre)
  return k !== 'neutro' && Object.hasOwn(CLASES, k) ? (k as ClaveRubro) : 'neutro'
}

export function clasesRubro(nombre: string): ClasesRubro {
  return CLASES[claveRubro(nombre)]
}
