// Ejecutor fino de la pieza: pinta las operaciones de `piezaVarias.ts` en un canvas 2D (T-PC5-02). Sin lógica de negocio:
// se prueba en Playwright. Espera la letra Inter (incluida, ADR 0076), carga las fotos del mismo origen y, si una
// no carga, redibuja esa sin foto (el nombre va en el disco).
import type { Operacion, Pieza } from './piezaVarias'
import type { Medir } from './ajuste'

const FAMILIA = "Inter, system-ui, sans-serif"

function fuente(peso: number, tam: number): string {
  return `${peso} ${tam}px ${FAMILIA}`
}

/** Medidor sobre un canvas fuera de pantalla (mismas fuentes que el dibujo). */
export function crearMedidor(): Medir {
  const ctx = document.createElement('canvas').getContext('2d')
  return (t, tam, peso = 800) => {
    if (!ctx) return t.length * tam * 0.55
    ctx.font = fuente(peso, tam)
    return ctx.measureText(t).width
  }
}

export async function esperarLetra(): Promise<void> {
  try {
    await Promise.all([400, 600, 700, 800, 900].map((p) => document.fonts.load(fuente(p, 40))))
  } catch {
    // sin letra propia se usa la del sistema
  }
}

function cargarFoto(url: string): Promise<HTMLImageElement | null> {
  return new Promise((resolver) => {
    const img = new Image()
    img.onload = () => resolver(img)
    img.onerror = () => resolver(null)
    img.src = url
  })
}

function pintar(ctx: CanvasRenderingContext2D, ops: Operacion[], fotos: Map<string, HTMLImageElement>): void {
  for (const o of ops) {
    switch (o.tipo) {
      case 'rect':
        ctx.fillStyle = o.color
        ctx.beginPath()
        if (o.radio) ctx.roundRect(o.x, o.y, o.ancho, o.alto, o.radio)
        else ctx.rect(o.x, o.y, o.ancho, o.alto)
        ctx.fill()
        break
      case 'texto':
        ctx.font = fuente(o.peso, o.tam)
        ctx.fillStyle = o.color
        ctx.textAlign = o.alinear === 'middle' ? 'center' : o.alinear
        ctx.textBaseline = 'alphabetic'
        ctx.fillText(o.texto, o.x, o.y)
        break
      case 'tachado':
        ctx.strokeStyle = o.color
        ctx.lineWidth = 4
        ctx.beginPath()
        ctx.moveTo(o.x, o.y)
        ctx.lineTo(o.x + o.ancho, o.y)
        ctx.stroke()
        break
      case 'foto': {
        const img = fotos.get(o.url)
        if (!img) break
        // «contain»: la foto entera dentro del recuadro, centrada.
        const k = Math.min(o.ancho / img.naturalWidth, o.alto / img.naturalHeight)
        const w = img.naturalWidth * k
        const h = img.naturalHeight * k
        ctx.drawImage(img, o.x + (o.ancho - w) / 2, o.y + (o.alto - h) / 2, w, h)
        break
      }
    }
  }
}

/**
 * Pinta en `canvas` la pieza que arme `armar` (le pone 1080×N; `sigue` dice si este dibujo todavía importa). Una foto
 * que no carga se vuelve a armar sin ella (`omitidas`; una vuelta más).
 */
export async function pintarArmada(
  canvas: HTMLCanvasElement,
  armar: (omitidas: ReadonlySet<string>, medir: Medir) => Pieza,
  sigue: () => boolean = () => true,
): Promise<Pieza> {
  await esperarLetra()
  const medir = crearMedidor()
  let omitidas = new Set<string>()
  for (let vuelta = 0; vuelta < 2; vuelta++) {
    const pieza = armar(omitidas, medir)
    const urls = [...new Set(pieza.operaciones.flatMap((o) => (o.tipo === 'foto' ? [o.url] : [])))]
    const cargadas = await Promise.all(urls.map(async (u) => [u, await cargarFoto(u)] as const))
    const fotos = new Map<string, HTMLImageElement>()
    const falladas = new Set<string>()
    for (const [u, img] of cargadas) {
      if (img) fotos.set(u, img)
      else falladas.add(u)
    }
    if (falladas.size > 0 && vuelta === 0) {
      omitidas = falladas
      continue
    }
    if (!sigue()) return pieza // llegó tarde: otro dibujo más nuevo ya manda en este canvas
    canvas.width = pieza.ancho
    canvas.height = pieza.alto
    const ctx = canvas.getContext('2d')
    if (ctx) pintar(ctx, pieza.operaciones, fotos)
    return pieza
  }
  throw new Error('inalcanzable')
}

const ESPERA_PNG_MS = 1_500

/** El PNG en el momento: frena la pantalla un instante, pero siempre contesta. */
function pngYa(canvas: HTMLCanvasElement): Blob | null {
  try {
    const crudo = atob(canvas.toDataURL('image/png').split(',')[1])
    return new Blob([Uint8Array.from(crudo, (c) => c.charCodeAt(0))], { type: 'image/png' })
  } catch {
    return null
  }
}

/** `toBlob` trabaja en los ratos libres del navegador y puede tardar varios segundos: si no llega, se saca en el momento. */
export function aPng(canvas: HTMLCanvasElement): Promise<Blob | null> {
  return new Promise((resolver) => {
    const reloj = setTimeout(() => resolver(pngYa(canvas)), ESPERA_PNG_MS)
    canvas.toBlob((b) => {
      clearTimeout(reloj)
      resolver(b)
    }, 'image/png')
  })
}
