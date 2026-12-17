// Períodos rápidos del Informe y de Ventas (T-DIS-04 tanda 0, decisión 8 del Dueño): Hoy / Ayer / Esta semana
// y «Otro rango». Fechas AAAA-MM-DD en hora de Buenos Aires (las mismas que reciben `desde` y `hasta` de la
// API). La semana arranca el lunes. Puro: la cuenta de días se hace sobre el calendario en UTC, sin horas.

export type PeriodoRapido = 'hoy' | 'ayer' | 'semana' | 'mes'
export type Periodo = PeriodoRapido | 'otro'

export const PERIODOS_RAPIDOS: readonly { id: PeriodoRapido; nombre: string }[] = [
  { id: 'hoy', nombre: 'Hoy' },
  { id: 'ayer', nombre: 'Ayer' },
  { id: 'semana', nombre: 'Esta semana' },
]

/** Con «Este mes» al final (solo Rentabilidad, T-PC5-06; el Informe, Ventas y Control no la tienen). */
export const PERIODOS_CON_MES: readonly { id: PeriodoRapido; nombre: string }[] = [
  ...PERIODOS_RAPIDOS,
  { id: 'mes', nombre: 'Este mes' },
]

const FORMATO_AR = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' })

/** Fecha AAAA-MM-DD de `instante` en Buenos Aires. */
export function fechaEnAR(instante: Date): string {
  return FORMATO_AR.format(instante)
}

function aUTC(fecha: string): Date {
  const [a, m, d] = fecha.split('-').map(Number)
  return new Date(Date.UTC(a, m - 1, d))
}

function deUTC(f: Date): string {
  return f.toISOString().slice(0, 10)
}

/** `fecha` menos `dias` días de calendario. */
export function restarDias(fecha: string, dias: number): string {
  const f = aUTC(fecha)
  f.setUTCDate(f.getUTCDate() - dias)
  return deUTC(f)
}

/** Rango de una píldora, con `hoy` en AAAA-MM-DD (Buenos Aires). */
export function rangoDe(p: PeriodoRapido, hoy: string): { desde: string; hasta: string } {
  if (p === 'hoy') return { desde: hoy, hasta: hoy }
  if (p === 'ayer') {
    const ayer = restarDias(hoy, 1)
    return { desde: ayer, hasta: ayer }
  }
  if (p === 'mes') return { desde: `${hoy.slice(0, 8)}01`, hasta: hoy }
  // Lunes = 1 … domingo = 0: días desde el lunes.
  const desdeLunes = (aUTC(hoy).getUTCDay() + 6) % 7
  return { desde: restarDias(hoy, desdeLunes), hasta: hoy }
}

/** Qué píldora corresponde a `desde`–`hasta` (la primera que coincide); 'otro' si ninguna. */
export function periodoElegido(
  desde: string,
  hasta: string,
  hoy: string,
  opciones: readonly { id: PeriodoRapido }[] = PERIODOS_RAPIDOS,
): Periodo {
  for (const { id } of opciones) {
    const r = rangoDe(id, hoy)
    if (r.desde === desde && r.hasta === hasta) return id
  }
  return 'otro'
}

/** Complemento para rótulos como «Vendido hoy» / «Vendido esta semana». */
export function rotuloPeriodo(p: Periodo): string {
  if (p === 'hoy') return 'hoy'
  if (p === 'ayer') return 'ayer'
  if (p === 'semana') return 'esta semana'
  if (p === 'mes') return 'este mes'
  return 'en el período'
}
