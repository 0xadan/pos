// Letras de los carteles (RF-16, ADR 0068, plan T-PC5-03 decisión 1): carga perezosa de las cinco Liberation
// 2.1.5 (OFL 1.1, docs/licencias/liberation-OFL.txt) de components/carteles/letras/ con import `?url`, así no
// pesan en la caja. La tabla y los @font-face puros viven en cartelesLetrasTabla.ts.
import { LETRAS, fontFaceCss, fontFaceDataUrl, letrasUsadas, type Letra } from './cartelesLetrasTabla'

export * from './cartelesLetrasTabla'

const urls = import.meta.glob('../components/carteles/letras/*.ttf', { query: '?url', import: 'default' }) as Record<string, () => Promise<string>>

async function urlDe(l: Letra): Promise<string> {
  const carga = urls[`../components/carteles/letras/${l.archivo}`]
  if (!carga) throw new Error(`Falta la letra ${l.archivo}.`)
  return carga()
}

/** El CSS `@font-face` de las cinco letras, con la url de cada archivo (se pide recién al llamarla). */
export async function cssLetrasPagina(): Promise<string> {
  const partes = await Promise.all(LETRAS.map(async (l) => fontFaceCss(l, await urlDe(l))))
  return partes.join('\n')
}

let instaladas: Promise<void> | null = null

/**
 * Pone las letras en la página (una sola vez) para la vista previa en el DOM y espera a que carguen.
 * Usa `FontFace` + `document.fonts.add()` y no un `<style>` en línea: la CSP (`default-src 'self'`) bloquea
 * el estilo en línea, y la letra por `url` entra en `font-src 'self'`.
 */
export function instalarLetrasPagina(): Promise<void> {
  if (instaladas === null) {
    instaladas = (async () => {
      const caras = await Promise.all(
        LETRAS.map(async (l) => {
          const cara = new FontFace(l.familia, `url("${await urlDe(l)}") format("truetype")`, { weight: String(l.peso), style: l.estilo, display: 'block' })
          document.fonts.add(cara)
          await cara.load()
          return cara
        }),
      )
      await Promise.all(LETRAS.map((l) => document.fonts.load(`${l.estilo} ${l.peso} 16px ${l.familia}`)))
      return void caras
    })().catch((e) => {
      instaladas = null
      throw e
    })
  }
  return instaladas
}

function aBase64(bytes: Uint8Array): string {
  let s = ''
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return btoa(s)
}

const cacheBase64 = new Map<string, string>()

async function leerBase64(l: Letra): Promise<string> {
  const hecho = cacheBase64.get(l.archivo)
  if (hecho !== undefined) return hecho
  const r = await fetch(await urlDe(l))
  if (!r.ok) throw new Error(`No se pudo leer la letra ${l.archivo}.`)
  const b64 = aBase64(new Uint8Array(await r.arrayBuffer()))
  cacheBase64.set(l.archivo, b64)
  return b64
}

/**
 * Los `@font-face` en data URL de las letras que usa este SVG, para meter en su `<defs><style>`. Un SVG
 * cargado como imagen no ve las letras de la página. `base64` reemplaza la lectura (pruebas).
 */
export async function fontFacesParaSvg(svg: string, base64: (l: Letra) => Promise<string> = leerBase64): Promise<string> {
  const css = await Promise.all(letrasUsadas(svg).map(async (l) => fontFaceDataUrl(l, await base64(l))))
  return css.join('\n')
}
