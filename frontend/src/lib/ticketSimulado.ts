// Ticket simulado de la pantalla #/prueba-ram: 50 ítems fijos para medir la
// RAM "con la caja abierta y un ticket de 50 ítems" (RNF-02, hueco 1a; se
// vuelve a medir con la caja real en T-PC1-26). Textos ya formateados: no
// hay aritmética de dinero en el cliente (el formato con los vectores
// compartidos llega en T-PC1-10). El total es un texto fijo, calculado a mano
// para los 50 ítems iniciales; al agregar con + no se recalcula (la pantalla
// solo mide memoria y tiempo de pintado). T-PC1-08 (b).

export const ITEMS_INICIALES = 50

export interface ItemSimulado {
  n: number
  descripcion: string
  cantidad: string
  importe: string
}

export interface TicketSimulado {
  items: readonly ItemSimulado[]
  total: string
  destacado: number
}

type Producto = Omit<ItemSimulado, 'n'>

const PRODUCTOS: readonly Producto[] = [
  { descripcion: 'Coca-Cola 2,25 L', cantidad: '1', importe: '$ 1.250,50' },
  { descripcion: 'Pan francés', cantidad: '0,500 kg', importe: '$ 899,00' },
  { descripcion: 'Queso cremoso', cantidad: '0,350 kg', importe: '$ 2.340,00' },
  { descripcion: 'Banana', cantidad: '1,000 kg', importe: '$ 450,00' },
  { descripcion: 'Yerba mate 1 kg', cantidad: '1', importe: '$ 3.100,75' },
  { descripcion: 'Leche entera 1 L', cantidad: '1', importe: '$ 999,00' },
  { descripcion: 'Jamón cocido', cantidad: '0,150 kg', importe: '$ 1.785,00' },
  { descripcion: 'Tomate redondo', cantidad: '0,800 kg', importe: '$ 520,00' },
  { descripcion: 'Aceite de girasol 1,5 L', cantidad: '2', importe: '$ 6.400,00' },
  { descripcion: 'Fideos tirabuzón 500 g', cantidad: '1', importe: '$ 275,50' },
  { descripcion: 'Galletitas de agua', cantidad: '3', importe: '$ 1.150,00' },
  { descripcion: 'Desodorante Rexona', cantidad: '1', importe: '$ 1.980,00' },
]

/** Suma de los 50 ítems iniciales (calculada a mano en centavos: 8.674.850). */
const TOTAL_INICIAL = '$ 86.748,50'

function item(n: number): ItemSimulado {
  return { n, ...PRODUCTOS[(n - 1) % PRODUCTOS.length] }
}

export function ticketInicial(): TicketSimulado {
  return {
    items: Array.from({ length: ITEMS_INICIALES }, (_, i) => item(i + 1)),
    total: TOTAL_INICIAL,
    destacado: ITEMS_INICIALES,
  }
}

/** Devuelve un ticket nuevo con un ítem más (destacado); no toca t. */
export function agregarItem(t: TicketSimulado): TicketSimulado {
  const n = (t.items.at(-1)?.n ?? 0) + 1
  return { items: [...t.items, item(n)], total: t.total, destacado: n }
}
