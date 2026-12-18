// RF-16 (ADR 0068): tabla de letras y @font-face del cartel. Plan T-PC5-03, Tanda 1.
import { existsSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { LETRAS, buscarLetra, fontFaceCss, fontFaceDataUrl, fontFacesParaSvg, letrasUsadas, normalizarPeso } from './cartelesLetras'

describe('LETRAS', () => {
  it('cada par tiene su .ttf en components/carteles/letras', () => {
    expect(LETRAS).toHaveLength(5)
    for (const l of LETRAS) expect(existsSync(join(__dirname, '../components/carteles/letras', l.archivo)), l.archivo).toBe(true)
  })
  it('no hay pares repetidos', () => {
    expect(new Set(LETRAS.map((l) => `${l.familia}/${l.peso}/${l.estilo}`)).size).toBe(LETRAS.length)
  })
  it('800 y 900 son 700', () => {
    expect([normalizarPeso('800'), normalizarPeso('900'), normalizarPeso('bold'), normalizarPeso('400'), normalizarPeso('normal')]).toEqual([700, 700, 700, 400, 400])
  })
})

describe('@font-face', () => {
  it('con data URL y los descriptores de la letra', () => {
    const css = fontFaceDataUrl(buscarLetra('CartelSerif', 400, 'italic')!, 'QUJD')
    expect(css).toContain("font-family:'CartelSerif'")
    expect(css).toContain('font-style:italic')
    expect(css).toContain('font-weight:400')
    expect(css).toContain('url("data:font/ttf;base64,QUJD")')
    expect(fontFaceCss(LETRAS[0], '/assets/x.ttf')).toContain('url("/assets/x.ttf")')
  })
})

describe('letrasUsadas', () => {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg">
    <g font-family="CartelSans">
      <text font-weight="900">2.500</text>
      <text>Antes</text>
    </g>
    <text style="font-family:'CartelSerif', serif; font-style: italic">Fiambre</text>
    <text font-family="Arial">otra</text>
    <rect fill="#000"/>
  </svg>`
  it('toma las de text, con lo heredado, y solo las propias', () => {
    const u = letrasUsadas(svg).map((l) => l.archivo).sort()
    expect(u).toEqual(['LiberationSans-Bold.ttf', 'LiberationSans-Regular.ttf', 'LiberationSerif-Italic.ttf'])
  })
  it('fontFacesParaSvg incrusta solo las usadas', async () => {
    const css = await fontFacesParaSvg(svg, async (l) => `B64-${l.archivo}`)
    expect(css.split('@font-face').length - 1).toBe(3)
    expect(css).toContain('B64-LiberationSans-Bold.ttf')
    expect(css).not.toContain('LiberationSerif-Regular')
  })
  it('un SVG sin letras propias no incrusta nada', async () => {
    expect(await fontFacesParaSvg('<svg><text>x</text></svg>', async () => 'x')).toBe('')
  })
})

describe('instalarLetrasPagina', () => {
  // RF-16: la vista previa espera a que las cinco letras carguen y, tras un fallo, vuelve a intentar.
  async function conFalsos(falla: boolean) {
    const { vi } = await import('vitest')
    vi.resetModules()
    const agregadas: unknown[] = []
    const cargadas: string[] = []
    let fallos = falla ? 1 : 0
    class CaraFalsa {
      constructor(
        public familia: string,
        public fuente: string,
        public opts: Record<string, string>,
      ) {}
      async load() {
        if (fallos > 0) {
          fallos--
          throw new Error('no cargó')
        }
        cargadas.push(this.familia)
      }
    }
    const buscadas: string[] = []
    vi.stubGlobal('FontFace', CaraFalsa)
    vi.stubGlobal('document', { fonts: { add: (c: unknown) => agregadas.push(c), load: async (q: string) => void buscadas.push(q) } })
    const m = await import('./cartelesLetras')
    return { m, agregadas, cargadas, buscadas, vi }
  }

  it('agrega las cinco caras, espera a que carguen y las pide por familia', async () => {
    const { m, agregadas, cargadas, buscadas, vi } = await conFalsos(false)
    await m.instalarLetrasPagina()
    await m.instalarLetrasPagina()
    expect(agregadas).toHaveLength(5)
    expect(cargadas).toHaveLength(5)
    expect(buscadas).toHaveLength(5)
    vi.unstubAllGlobals()
  })

  it('si una letra no carga, falla y el próximo intento vuelve a empezar', async () => {
    const { m, agregadas, vi } = await conFalsos(true)
    await expect(m.instalarLetrasPagina()).rejects.toThrow('no cargó')
    await m.instalarLetrasPagina()
    expect(agregadas.length).toBeGreaterThanOrEqual(5)
    vi.unstubAllGlobals()
  })
})
