/** Hoy en Buenos Aires, como AAAA-MM-DD. */
export function hoyLocal(): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())
}

/** Las dos fechas completas: al tipear el año, el campo pasa por 0002, 0020… */
export function periodoCompleto(desde: string, hasta: string): boolean {
  return [desde, hasta].every((f) => Number(f.slice(0, 4)) >= 2000)
}
