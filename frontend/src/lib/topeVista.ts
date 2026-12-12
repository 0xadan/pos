// Textos y colores del tope anual (RF-11, RF-70, HU-21). Puro: sin DOM, sin float.
export type NivelTope = 'sin_tope' | 'normal' | 'amarilla' | 'roja' | 'superado'
export type ProyeccionTope = { tipo: 'meses'; meses: number } | { tipo: 'sin_datos' | 'superado' | 'sin_tope' }

export function textoProyeccion(p: ProyeccionTope): string {
  switch (p.tipo) {
    case 'meses':
      return `A este ritmo llega al tope en ${p.meses} ${p.meses === 1 ? 'mes' : 'meses'}`
    case 'sin_datos':
      return 'Sin datos para proyectar'
    case 'superado':
      return 'Ya llegó al tope'
    case 'sin_tope':
      return 'Falta cargar el tope'
  }
}

const CLASES: Record<NivelTope, string> = {
  normal: 'bg-slate-100 text-slate-800',
  amarilla: 'bg-yellow-100 text-yellow-900',
  roja: 'bg-red-100 text-red-800',
  superado: 'bg-red-200 text-red-900',
  sin_tope: 'bg-amber-100 text-amber-900',
}

export function claseNivelTope(n: NivelTope): string {
  return CLASES[n]
}

/** pb enteros (10000 = 100%), truncado a 2 decimales y sin ceros de más. */
export function textoPorcentajePB(pb: number | null): string {
  if (pb === null) return '—'
  const v = pb < 0 ? 0 : Math.trunc(pb)
  const entero = (v - (v % 100)) / 100
  const dec = v % 100
  if (dec === 0) return `${entero}%`
  const d = String(dec).padStart(2, '0').replace(/0$/, '')
  return `${entero},${d}%`
}

const MESES = ['enero', 'febrero', 'marzo', 'abril', 'mayo', 'junio', 'julio', 'agosto', 'septiembre', 'octubre', 'noviembre', 'diciembre']

/** `vence` = AAAA-MM-DD. */
export function textoRecordatorio(vence: string): string {
  const [, m, d] = vence.split('-')
  return `Recategorización hasta el ${Number(d)} de ${MESES[Number(m) - 1]}`
}

export function claveDescarteRecordatorio(turnoId: number, vence: string): string {
  return `pos.tope.recordatorio.${turnoId}.${vence}`
}

/** Aviso corto del cobro para un CUIT en alerta; null si no hace falta. */
const cap = (t: string): string => t.charAt(0).toUpperCase() + t.slice(1)

export function avisoNivelCuit(cuit: string, nivel: NivelTope, pb: number | null, razonSocial?: string): string | null {
  const quien = razonSocial !== undefined && razonSocial.trim() !== '' ? razonSocial.trim() : `el CUIT ${cuit}`
  if (nivel === 'amarilla') return `${cap(quien)} va por el ${textoPorcentajePB(pb)} del tope anual.`
  if (nivel === 'roja') return `Ojo: ${quien} está cerca del tope anual (${textoPorcentajePB(pb)}).`
  if (nivel === 'superado') return `${cap(quien)} ya llegó al tope anual.`
  return null
}
