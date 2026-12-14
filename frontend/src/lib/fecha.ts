import { fechaEnAR } from './periodo'

/** Hoy en Buenos Aires, como AAAA-MM-DD (nunca el día de la máquina). `ahora` se inyecta en pruebas. */
export function hoyLocal(ahora: Date = new Date()): string {
  return fechaEnAR(ahora)
}

/** Las dos fechas completas: al tipear el año, el campo pasa por 0002, 0020… */
export function periodoCompleto(desde: string, hasta: string): boolean {
  return [desde, hasta].every((f) => Number(f.slice(0, 4)) >= 2000)
}

/** Fecha y hora para pantalla, en Buenos Aires (dd/mm/aaaa hh:mm). */
export const fechaHoraAR = new Intl.DateTimeFormat('es-AR', {
  timeZone: 'America/Argentina/Buenos_Aires',
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
  hour12: false,
})
