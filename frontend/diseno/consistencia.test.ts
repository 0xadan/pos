// Auditoría estática de consistencia del sistema de diseño «POS desde cero» (ADR 0028; SISTEMA.md del lienzo y
// src/components/base/LEEME.md).
//
// Corre en `make test` y `make test-frontend` en menos de 1 s. Usa un trinquete (DEUDA_CONOCIDA)
// para los hallazgos preexistentes:
//   - Si aparece cualquier violación nueva → FALLA con archivo y línea.
//   - Si se corrige una deuda conocida → FALLA avisando que hay que sacarla de DEUDA_CONOCIDA.
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join, relative, resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const RAIZ_FRONTEND = resolve(import.meta.dirname, '..')
const SRC = join(RAIZ_FRONTEND, 'src')

function listarSvelte(dir: string): string[] {
  const salida: string[] = []
  for (const entrada of readdirSync(dir)) {
    const ruta = join(dir, entrada)
    if (statSync(ruta).isDirectory()) salida.push(...listarSvelte(ruta))
    else if (entrada.endsWith('.svelte')) salida.push(ruta)
  }
  return salida.sort()
}

// Pantallas de prueba de desarrollo (medición de RAM y teclas): no son interfaz del comercio.
const IGNORAR_ARNES = new Set(['src/views/PruebaRam.svelte', 'src/views/PruebaTeclas.svelte'])

const ARCHIVOS = listarSvelte(SRC)
  .map((ruta) => ({ ruta, rel: relative(RAIZ_FRONTEND, ruta).replace(/\\/g, '/'), texto: readFileSync(ruta, 'utf8') }))
  .filter((a) => !IGNORAR_ARNES.has(a.rel))

function lineasDe(texto: string): string[] {
  return texto.split(/\r?\n/)
}

/** Itera etiquetas HTML de apertura respetando llaves `{...}` de Svelte 5 (incluidas flechas `=>`). */
function iterarEtiquetas(texto: string, etiqueta: string): Array<{ linea: number; attrs: string; inicio: number }> {
  const res: Array<{ linea: number; attrs: string; inicio: number }> = []
  const re = new RegExp(`<${etiqueta}\\b`, 'g')
  let m: RegExpExecArray | null
  while ((m = re.exec(texto)) !== null) {
    let j = m.index + m[0].length
    let prof = 0
    let comilla: string | null = null
    while (j < texto.length) {
      const ch = texto[j]
      if (comilla) {
        if (ch === '\\') {
          j += 2
          continue
        }
        if (ch === comilla) comilla = null
      } else {
        if (ch === '"' || ch === "'") comilla = ch
        else if (ch === '{') prof++
        else if (ch === '}') prof = Math.max(0, prof - 1)
        else if (ch === '>' && prof === 0) {
          const linea = texto.slice(0, m.index).split('\n').length
          res.push({ linea, attrs: texto.slice(m.index + m[0].length, j), inicio: m.index })
          break
        }
      }
      j++
    }
    re.lastIndex = j + 1
  }
  return res
}

function esLineaComentario(linea: string): boolean {
  const s = linea.trim()
  return s.startsWith('//') || s.startsWith('/*') || s.startsWith('*') || s.startsWith('<!--')
}

describe('consistencia del sistema de diseño (auditoría estática)', () => {
  it('app.css define los tokens @theme y carga Inter en forma local (sin CDNs)', () => {
    const css = readFileSync(join(SRC, 'app.css'), 'utf8')
    expect(css).toContain('@theme')
    expect(css).toContain('--color-azul: #13315c')
    expect(css).toContain('--color-fondo: #eef1f5')
    expect(css).toContain('@fontsource-variable/inter')
    // Sin fuentes/hojas remotas (ignora el namespace XML estándar de data:image/svg+xml).
    expect(css).not.toMatch(/(?:@import|url\()\s*['"]?https?:\/\//i)
  })

  it('sin paleta cruda de Tailwind (slate, gray, blue, red, green…): solo tokens de @theme', () => {
    const re =
      /\b(?:bg|text|border|ring|fill|stroke|from|to|via|divide|outline|placeholder|accent)-(?:slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose)-\d{2,3}\b/g
    const hallados: string[] = []
    for (const a of ARCHIVOS) {
      for (const linea of lineasDe(a.texto)) {
        if (esLineaComentario(linea)) continue
        for (const m of linea.matchAll(re)) {
          hallados.push(`${a.rel} [${m[0]}]`)
        }
      }
    }
    const DEUDA_CONOCIDA: string[] = []
    expect(hallados).toEqual(DEUDA_CONOCIDA)
  })

  it('sin colores hexadecimales ni rgba() arbitrarios en clases (fuera de carteles/publicar/íconos)', () => {
    const reColorArb = /\b(?:bg|text|border|ring|fill|stroke)-\[(?:#[0-9a-fA-F]{3,8}|rgba?\([^\]]+\))\]/g
    const hallados: string[] = []
    for (const a of ARCHIVOS) {
      if (a.rel.includes('/carteles/') || a.rel.includes('/publicar/') || a.rel.includes('Icono') || a.rel.includes('MiniEtiqueta')) continue
      for (const linea of lineasDe(a.texto)) {
        if (esLineaComentario(linea)) continue
        for (const m of linea.matchAll(reColorArb)) {
          hallados.push(`${a.rel} [${m[0]}]`)
        }
      }
    }
    // El azul claro de las barras de los gráficos no tiene token en app.css.
    const DEUDA_CONOCIDA = [
      'src/components/ModalInformeVentas.svelte [bg-[#A9BBD6]]',
      'src/components/productos/HistorialPrecio.svelte [fill-[#A9BBD6]]',
      'src/views/Hoy.svelte [bg-[#A9BBD6]]',
    ]
    expect(hallados).toEqual(DEUDA_CONOCIDA)
  })

  it('sin tamaños de letra fijos en px (text-[Npx]) que rompen la escala por --caja-base', () => {
    const re = /\btext-\[\d+(?:\.\d+)?px\]/g
    const hallados: string[] = []
    for (const a of ARCHIVOS) {
      for (const linea of lineasDe(a.texto)) {
        if (esLineaComentario(linea)) continue
        for (const m of linea.matchAll(re)) {
          hallados.push(`${a.rel} [${m[0]}]`)
        }
      }
    }
    const DEUDA_CONOCIDA: string[] = []
    expect(hallados).toEqual(DEUDA_CONOCIDA)
  })

  it('sin backdrop-blur ni transiciones mayores a 150 ms (rendimiento en la PC del local)', () => {
    const hallados: string[] = []
    for (const a of ARCHIVOS) {
      for (const [idx, linea] of lineasDe(a.texto).entries()) {
        if (esLineaComentario(linea)) continue
        if (/backdrop-blur|backdrop-filter/.test(linea)) {
          hallados.push(`${a.rel}:${idx + 1} [backdrop-blur]`)
        }
        for (const m of linea.matchAll(/\bduration-(\d+)\b|transition[^;]*?(\d{3,4})ms/g)) {
          const ms = Number(m[1] ?? m[2])
          if (ms > 150) hallados.push(`${a.rel}:${idx + 1} [transition ${ms}ms]`)
        }
      }
    }
    expect(hallados).toEqual([])
  })

  it('offline primero: sin recursos remotos (src, url, @import con http/https)', () => {
    const hallados: string[] = []
    for (const a of ARCHIVOS) {
      for (const [idx, linea] of lineasDe(a.texto).entries()) {
        if (esLineaComentario(linea)) continue
        if (/(?:src|url)\s*[=(]\s*["']?https?:\/\//i.test(linea)) {
          hallados.push(`${a.rel}:${idx + 1}`)
        }
      }
    }
    expect(hallados).toEqual([])
  })

  it('sin window.alert / confirm / prompt ni <img> sin atributo alt', () => {
    const hallados: string[] = []
    for (const a of ARCHIVOS) {
      for (const [idx, linea] of lineasDe(a.texto).entries()) {
        if (esLineaComentario(linea)) continue
        if (/\b(?:window\.)?(?:alert|confirm|prompt)\(/.test(linea)) {
          hallados.push(`${a.rel}:${idx + 1} [dialog nativo]`)
        }
      }
      const lineas = lineasDe(a.texto)
      for (const tag of iterarEtiquetas(a.texto, 'img')) {
        if (esLineaComentario(lineas[tag.linea - 1] ?? '')) continue
        if (!/\balt\s*=|\{alt\}/.test(tag.attrs)) {
          hallados.push(`${a.rel}:${tag.linea} [img sin alt]`)
        }
      }
    }
    expect(hallados).toEqual([])
  })

  it('contenedores no interactivos con tabindex="-1" y outline-none deben llevar sin-aro (evita aro azul en toda la pantalla)', () => {
    const hallados: string[] = []
    for (const a of ARCHIVOS) {
      for (const tag of iterarEtiquetas(a.texto, 'div')) {
        const tieneTabindexNeg = /tabindex\s*=\s*["']-1["']/.test(tag.attrs)
        const tieneOutlineNone = /\boutline-none\b/.test(tag.attrs)
        const tieneSinAro = /\bsin-aro\b/.test(tag.attrs)
        const esRaizAro = /\baro-foco\b/.test(tag.attrs)
        const esRadiogroup = /role\s*=\s*["']radiogroup["']/.test(tag.attrs)
        if (tieneTabindexNeg && tieneOutlineNone && !tieneSinAro && !esRaizAro && !esRadiogroup) {
          hallados.push(`${a.rel} [div tabindex=-1 outline-none sin sin-aro]`)
        }
      }
    }
    const DEUDA_CONOCIDA = [
      'src/components/ModalCobro.svelte [div tabindex=-1 outline-none sin sin-aro]',
    ]
    expect(hallados).toEqual(DEUDA_CONOCIDA)
  })

  it('campos de cuotas, lote, cupón, PIN y teléfono llevan inputmode adecuado (SISTEMA.md, «Para programar»)', () => {
    const reglas: Array<{ esperado: string; re: RegExp }> = [
      { esperado: 'numeric', re: /\b(?:cuotas|lote|cupon|cupón)\b/i },
      { esperado: 'tel', re: /\bfactura-telefono\b|\bcliente-nuevo-telefono\b/i },
    ]
    const hallados: string[] = []
    for (const a of ARCHIVOS) {
      for (const tag of iterarEtiquetas(a.texto, 'input')) {
        if (/\btype\s*=\s*["'](?:checkbox|radio|hidden|file|date|range|color|submit|button)["']/.test(tag.attrs)) continue
        if (/\binputmode\s*=/.test(tag.attrs)) continue
        for (const r of reglas) {
          if (r.re.test(tag.attrs)) {
            hallados.push(`${a.rel} [esperado inputmode="${r.esperado}"]`)
            break
          }
        }
      }
    }
    const DEUDA_CONOCIDA: string[] = []
    expect(hallados).toEqual(DEUDA_CONOCIDA)
  })

  it('semántica HTML (§7): sin <div role="link"> en vez de <a href> o <button>', () => {
    const hallados: string[] = []
    for (const a of ARCHIVOS) {
      for (const tag of iterarEtiquetas(a.texto, 'div')) {
        if (/role\s*=\s*["']link["']/.test(tag.attrs)) {
          hallados.push(`${a.rel} [div role="link"]`)
        }
      }
    }
    const DEUDA_CONOCIDA: string[] = []
    expect(hallados).toEqual(DEUDA_CONOCIDA)
  })
})
