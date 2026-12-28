// «Ver los tickets» desde el Cierre Z (RF-20, CP-45; auditoría U-083): al cerrar la lista sin haber retomado ninguno,
// vuelve el Cierre Z. El conteo y la nota ya los guarda stores/conteoCierre.
export function pasoVolverAlCierre(e: { esperaAbierta: boolean; productosEnTicket: number; turnoAbierto: boolean }): 'seguir' | 'reabrir' | 'olvidar' {
  if (e.esperaAbierta) return 'seguir'
  return e.productosEnTicket === 0 && e.turnoAbierto ? 'reabrir' : 'olvidar'
}
