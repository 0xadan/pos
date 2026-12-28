// Tipos del MenuLateral (base/MenuLateral.svelte).
export interface ItemMenuLateral {
  id: string
  texto: string
  href: string
  /** Los ítems seguidos del mismo grupo van juntos; entre grupos, una línea. */
  grupo: string
  testid?: string
}

/** Aviso de una sección: un número («2») o un ícono (hay algo para resolver; el número queda para lectores). */
export interface AvisoMenu {
  valor: number
  tipo: 'numero' | 'icono'
}
