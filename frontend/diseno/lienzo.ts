// Renderiza artboards del lienzo de Claude Design (`<lienzo>/project/<Nombre>.dc.html`)
// a PNG, al tamaño de su vista previa, para compararlos lado a lado con las capturas
// de la app (skill diseno-mostrador). Reemplaza al render/shot.mjs del lienzo, que tenía
// rutas fijas de una sesión.
// Uso: node diseno/lienzo.ts <carpeta del lienzo> <carpeta de salida> [Nombre…]
//      (sin nombres: lista los artboards disponibles)
import { mkdirSync, readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import { chromium } from '@playwright/test'

export interface Artboard {
  html: string
  ancho: number
  alto: number
}

// Extrae el contenido y el tamaño de un .dc.html del lienzo.
export function leerArtboard(fuente: string): Artboard {
  const partes = fuente.split('<x-dc>')
  if (partes.length < 2) throw new Error('No es un artboard del lienzo (falta <x-dc>).')
  const interior = partes[1]
    .split('</x-dc>')[0]
    .replace(/<helmet>([\s\S]*?)<\/helmet>/, '$1')
  const m = fuente.match(/"\$preview":\{"width":(\d+),"height":(\d+)\}/)
  return {
    html: `<!doctype html><html><head><meta charset="utf-8"></head><body style="margin:0">${interior}</body></html>`,
    ancho: m ? Number(m[1]) : 1366,
    alto: m ? Number(m[2]) : 768,
  }
}

async function main(argv: string[]): Promise<number> {
  const [lienzo, salida, ...nombres] = argv
  if (!lienzo || !salida) {
    console.error('Uso: node diseno/lienzo.ts <carpeta del lienzo> <carpeta de salida> [Nombre…]')
    return 2
  }
  const proyecto = join(lienzo, 'project')
  if (nombres.length === 0) {
    const todos = readdirSync(proyecto)
      .filter((n) => n.endsWith('.dc.html'))
      .map((n) => n.replace(/\.dc\.html$/, ''))
    console.log(todos.join(' '))
    return 0
  }
  mkdirSync(salida, { recursive: true })
  const navegador = await chromium.launch()
  try {
    for (const n of nombres) {
      const a = leerArtboard(readFileSync(join(proyecto, `${n}.dc.html`), 'utf8'))
      const pagina = await navegador.newPage({ viewport: { width: a.ancho, height: a.alto } })
      await pagina.setContent(a.html)
      const destino = join(salida, `${n}.png`)
      await pagina.screenshot({ path: destino })
      await pagina.close()
      console.log(`${n}: ${a.ancho}×${a.alto} → ${destino}`)
    }
  } finally {
    await navegador.close()
  }
  return 0
}

if (import.meta.url === `file://${process.argv[1]}`) {
  process.exitCode = await main(process.argv.slice(2))
}
