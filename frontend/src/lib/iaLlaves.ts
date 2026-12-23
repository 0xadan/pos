// Llaves de la IA (RF-82). `ia_module_enabled` es el módulo entero (boletas, listas, quitar fondo) y `asistente_enabled` solo el
// asistente de consultas, que necesita las dos. El interruptor del asistente nunca apaga el módulo.

/** El interruptor se ve prendido si el asistente y el módulo están prendidos. */
export function asistenteActivo(valores: Record<string, unknown>): boolean {
  return valores.asistente_enabled === true && valores.ia_module_enabled === true
}

/**
 * Qué llaves escribir al guardar el interruptor del asistente: siempre `asistente_enabled`; al prenderlo, también el módulo si
 * estaba apagado (y la llave es editable). Apagarlo no toca `ia_module_enabled`.
 */
export function cambiosAsistente(activo: boolean, valores: Record<string, unknown>, editables: ReadonlySet<string>): Record<string, unknown> {
  const cambios: Record<string, unknown> = {}
  if (editables.has('asistente_enabled')) cambios.asistente_enabled = activo
  if (activo && valores.ia_module_enabled !== true && editables.has('ia_module_enabled')) cambios.ia_module_enabled = true
  return cambios
}
