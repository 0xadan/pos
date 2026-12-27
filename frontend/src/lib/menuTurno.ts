// «Abrir turno» dentro de «Caja y turno» (auditoría U-089): solo con la caja cerrada.
import type { GrupoMenuCaja } from '../components/caja/MenuCaja.svelte'

export function itemsAbrirTurno(carga: string, tecla: string, onElegir: () => void): GrupoMenuCaja['items'] {
  return carga === 'sin_turno' ? [{ id: 'abrir-turno', texto: 'Abrir turno', icono: 'efectivo', tecla, onElegir }] : []
}

/** «Ventas hechas» del menú «Más»: ver y devolver son la misma ventana, una sola entrada (propuesta 0161-6). */
export function itemsVentasHechas(onVerVentas: () => void, onReimprimirUltimo: () => void): GrupoMenuCaja['items'] {
  return [
    { id: 'consultar-ventas', texto: 'Ventas y devoluciones', icono: 'buscar', onElegir: onVerVentas },
    { id: 'reimprimir-ultimo', texto: 'Reimprimir el último ticket', icono: 'impresora', onElegir: onReimprimirUltimo },
  ]
}
