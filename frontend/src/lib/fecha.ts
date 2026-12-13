/** Hoy en Buenos Aires, como AAAA-MM-DD. */
export function hoyLocal(): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())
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
