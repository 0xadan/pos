const HOY_AR = new Intl.DateTimeFormat('en-CA', {
  timeZone: 'America/Argentina/Buenos_Aires',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
})

/** Fecha de hoy en Argentina, "AAAA-MM-DD". */
export function hoyAR(): string {
  return HOY_AR.format(new Date())
}

/** "2026-12-07" → "07/12/2026". */
export function fechaCorta(fecha: string): string {
  return fecha.split('-').reverse().join('/')
}
