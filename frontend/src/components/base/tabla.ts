// Tipos de la Tabla del sistema (base/Tabla.svelte).
export interface ColumnaTabla {
  id: string
  titulo: string
  /** Ancho en px de lámina; sin ancho, la columna se reparte lo que sobra. */
  ancho?: number
  /** Números e importes a la derecha. */
  derecha?: boolean
  /** El encabezado ordena al tocarlo (hace falta `onOrdenar`). */
  ordenable?: boolean
  /** El título queda solo para lectores de pantalla (columna de botones). */
  tituloOculto?: boolean
}

export interface OrdenTabla {
  columna: string
  descendente: boolean
}
