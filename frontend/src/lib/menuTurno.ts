// «Abrir turno» dentro de «Caja y turno» (auditoría U-089): solo con la caja cerrada.
export interface ItemMenu<I extends string = string> {
  id: string
  texto: string
  icono?: I
  /** Pide el PIN del Dueño: « · PIN» en el nombre accesible (la ventana que sigue lo pide). */
  candado?: boolean
  /** Atajo; se ve solo con Alt o con el botón «Teclas». */
  tecla?: string
  deshabilitado?: boolean
  /** Opción destructiva (Cancelar ticket): fondo rojo suave, separada del resto. */
  peligro?: boolean
  onElegir?: () => void
}
export interface GrupoMenu<I extends string = string> {
  titulo: string
  items: ItemMenu<I>[]
}

export function itemsAbrirTurno(carga: string, tecla: string, onElegir: () => void): ItemMenu<'efectivo'>[] {
  return carga === 'sin_turno' ? [{ id: 'abrir-turno', texto: 'Abrir turno', icono: 'efectivo', tecla, onElegir }] : []
}

/** «Ventas hechas» del menú «Más»: ver y devolver son la misma ventana, una sola entrada (propuesta 0161-6). */
export function itemsVentasHechas(onVerVentas: () => void, onReimprimirUltimo: () => void): ItemMenu<'buscar' | 'impresora'>[] {
  return [
    { id: 'consultar-ventas', texto: 'Ventas y devoluciones', icono: 'buscar', onElegir: onVerVentas },
    { id: 'reimprimir-ultimo', texto: 'Reimprimir el último ticket', icono: 'impresora', onElegir: onReimprimirUltimo },
  ]
}
