// Lo que salió bien en la caja («Cajón abierto.», «Ticket cancelado.», «Retiro de $5.000 anotado.») se va solo con lo
// próximo que entra al ticket: no hay que cerrarlo (auditoría 2026-12-26, U-003). Lógica pura; la usa CajaPC.

/** Cuánto hay en el ticket: renglones y cantidad total. Sirve solo para saber si entró algo. */
export interface TamanoTicket {
  renglones: number
  cantidad: number
}

export function tamanoDelTicket(v: { items: readonly { cantidadMilesimas: number }[] } | null): TamanoTicket {
  if (v === null) return { renglones: 0, cantidad: 0 }
  return { renglones: v.items.length, cantidad: v.items.reduce((s, i) => s + i.cantidadMilesimas, 0) }
}

/** Qué aviso se está siguiendo y cuánto había en el ticket la última vez que se miró. */
export interface SeguimientoAviso {
  aviso: object | null
  tamano: TamanoTicket
}

export const SIN_AVISO_HECHO: SeguimientoAviso = { aviso: null, tamano: { renglones: 0, cantidad: 0 } }

/**
 * Un paso del seguimiento. `cerrar` dice que entró algo al ticket desde que salió el aviso. Que el ticket se achique
 * (se canceló, se quitó un renglón) no lo cierra: baja la referencia y espera la próxima lectura.
 */
export function seguirAvisoHecho(
  previo: SeguimientoAviso,
  aviso: { hecho?: boolean } | null,
  tamano: TamanoTicket,
): { sigue: SeguimientoAviso; cerrar: boolean } {
  if (aviso === null || !aviso.hecho) return { sigue: SIN_AVISO_HECHO, cerrar: false }
  if (aviso !== previo.aviso) return { sigue: { aviso, tamano }, cerrar: false }
  const entro = tamano.renglones > previo.tamano.renglones || tamano.cantidad > previo.tamano.cantidad
  return entro ? { sigue: SIN_AVISO_HECHO, cerrar: true } : { sigue: { aviso, tamano }, cerrar: false }
}
