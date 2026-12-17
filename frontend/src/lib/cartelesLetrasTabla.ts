// Tabla pura de las letras de los carteles (sin Vite: la usa también Playwright). Ver cartelesLetras.ts.
// Letras de los carteles (RF-16, ADR 0068, plan T-PC5-03 decisión 1): Liberation 2.1.5 (OFL 1.1,
// docs/licencias/liberation-OFL.txt), copiadas a components/carteles/letras/. Los moldes usan solo las
// familias propias `CartelSans` y `CartelSerif`, nunca una letra del sistema. Se cargan al abrir el modal
// (import perezoso con `?url`), así no pesan en la caja.

export type FamiliaCartel = 'CartelSans' | 'CartelSerif'
export type PesoCartel = 400 | 700
export type EstiloCartel = 'normal' | 'italic'

export interface Letra {
  familia: FamiliaCartel
  peso: PesoCartel
  estilo: EstiloCartel
  /** Nombre del .ttf en components/carteles/letras/. */
  archivo: string
}

export const LETRAS: Letra[] = [
  { familia: 'CartelSans', peso: 400, estilo: 'normal', archivo: 'LiberationSans-Regular.ttf' },
  { familia: 'CartelSans', peso: 700, estilo: 'normal', archivo: 'LiberationSans-Bold.ttf' },
  { familia: 'CartelSerif', peso: 400, estilo: 'normal', archivo: 'LiberationSerif-Regular.ttf' },
  { familia: 'CartelSerif', peso: 700, estilo: 'normal', archivo: 'LiberationSerif-Bold.ttf' },
  { familia: 'CartelSerif', peso: 400, estilo: 'italic', archivo: 'LiberationSerif-Italic.ttf' },
]

export function buscarLetra(familia: string, peso: number, estilo: string): Letra | undefined {
  return LETRAS.find((l) => l.familia === familia && l.peso === peso && l.estilo === estilo)
}

/** 800/900/bold → 700; el resto → 400. */
export function normalizarPeso(v: string): PesoCartel {
  const t = v.trim().toLowerCase()
  if (t === 'bold' || t === 'bolder') return 700
  const n = Number(t)
  return Number.isFinite(n) && n >= 600 ? 700 : 400
}

/** Un `@font-face` con la fuente en la `url` dada (texto CSS). */
export function fontFaceCss(l: Letra, url: string): string {
  return `@font-face{font-family:'${l.familia}';font-style:${l.estilo};font-weight:${l.peso};font-display:block;src:url("${url}") format("truetype")}`
}

/** Un `@font-face` con la letra incrustada en base64 (para el SVG que se dibuja como imagen). */
export function fontFaceDataUrl(l: Letra, base64: string): string {
  return fontFaceCss(l, `data:font/ttf;base64,${base64}`)
}

interface Propiedades {
  familia?: string
  peso?: string
  estilo?: string
}

function leerPropiedades(atributos: string): Propiedades {
  const p: Propiedades = {}
  const atr = (nombre: string): string | undefined => new RegExp(`(?:^|\\s)${nombre}\\s*=\\s*(?:"([^"]*)"|'([^']*)')`).exec(atributos)?.slice(1).find((x) => x !== undefined)
  const f = atr('font-family')
  const w = atr('font-weight')
  const s = atr('font-style')
  if (f !== undefined) p.familia = f
  if (w !== undefined) p.peso = w
  if (s !== undefined) p.estilo = s
  const estilo = atr('style')
  if (estilo !== undefined) {
    for (const d of estilo.split(';')) {
      const i = d.indexOf(':')
      if (i < 0) continue
      const k = d.slice(0, i).trim()
      const v = d.slice(i + 1).trim()
      if (k === 'font-family') p.familia = v
      else if (k === 'font-weight') p.peso = v
      else if (k === 'font-style') p.estilo = v
    }
  }
  return p
}

function primeraFamilia(v: string): string {
  return v.split(',')[0].trim().replace(/^['"]|['"]$/g, '')
}

/**
 * Las letras de la tabla que usa el SVG: las de cada `<text>` y `<tspan>` (con lo heredado de sus
 * ancestros por atributo o `style` en línea). Una familia que no es propia no cuenta.
 */
export function letrasUsadas(svg: string): Letra[] {
  const usadas = new Map<string, Letra>()
  const pila: Propiedades[] = [{}]
  const re = /<(\/?)([a-zA-Z][\w:-]*)([^>]*?)(\/?)>/g
  let m: RegExpExecArray | null
  while ((m = re.exec(svg)) !== null) {
    const [, cierra, tag, atributos, autocierra] = m
    if (cierra) {
      if (pila.length > 1) pila.pop()
      continue
    }
    const propias = leerPropiedades(atributos)
    const padre = pila[pila.length - 1]
    const efectivas: Propiedades = { ...padre, ...propias }
    if (tag === 'text' || tag === 'tspan') {
      if (efectivas.familia !== undefined) {
        const fam = primeraFamilia(efectivas.familia)
        const peso = normalizarPeso(efectivas.peso ?? '400')
        const estilo = efectivas.estilo === 'italic' || efectivas.estilo === 'oblique' ? 'italic' : 'normal'
        const l = buscarLetra(fam, peso, estilo)
        if (l) usadas.set(l.archivo, l)
      }
    }
    if (!autocierra) pila.push(efectivas)
  }
  return [...usadas.values()]
}

