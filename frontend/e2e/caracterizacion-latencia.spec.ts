// T-DIS-01 Tanda 0 (medición RNF-01): latencia del escaneo en CajaPC. 20 lecturas seguidas de
// EAN_COCA con escanearConLector; por cada una se mide, DENTRO de la página, desde el keydown del
// Enter (oyente de captura instalado antes que la app) hasta que la cantidad de la fila pasa de n a
// n+1 (mismo dato que caja-modos.spec.ts: «xN» de la primera fila). Calcula mediana y p95 (rango
// más cercano) y escribe latencia-<POS_LATENCIA_ETIQUETA>.json en POS_LATENCIA_DIR (por defecto
// test-results/, que Playwright vacía en cada corrida: para guardar una línea base usar otra carpeta).
// Falla si p95 >= 300 ms (RNF-01) y, con POS_LATENCIA_BASE=<ruta del JSON base>, si p95 > base * 1,15.
// Se saltea salvo con POS_LATENCIA=1: no depende de la velocidad de la PC en make test-e2e.
// RNF-01 CP-01 T-DIS-01.
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import { EAN_COCA, escanearConLector, limpiarTicketSiExiste } from './ayudas'
import { cajaLista, pausaHumana } from './caracterizacion-ayudas'

test.skip(!process.env.POS_LATENCIA, 'Medición manual: correr con POS_LATENCIA=1')

const LECTURAS = 20
const LIMITE_MS = 300
const MARGEN = 1.15

function mediana(v: number[]): number {
  const o = [...v].sort((a, b) => a - b)
  const m = Math.floor(o.length / 2)
  return o.length % 2 === 1 ? o[m] : (o[m - 1] + o[m]) / 2
}

/** Percentil por rango más cercano (p95 de 20 valores = el 19.º). */
function percentil(v: number[], p: number): number {
  const o = [...v].sort((a, b) => a - b)
  return o[Math.max(0, Math.ceil((p / 100) * o.length) - 1)]
}

test('latencia RNF-01: 20 lecturas seguidas, p95 menor a 300 ms y sin pasar la línea base + 15 %', async ({ page }) => {
  test.setTimeout(120_000)
  await page.addInitScript(() => {
    const w = window as unknown as { __t0: number }
    w.__t0 = 0
    window.addEventListener(
      'keydown',
      (ev) => {
        if (ev.key === 'Enter') w.__t0 = performance.now()
      },
      { capture: true },
    )
  })
  await cajaLista(page)

  const tiempos: number[] = []
  for (let n = 0; n < LECTURAS; n++) {
    // Espera, dentro de la página, a que la cantidad de la primera fila llegue a n+1.
    const medida = page.evaluate(
      (esperada) =>
        new Promise<number>((resolver) => {
          const w = window as unknown as { __t0: number }
          const cantidad = (): number => {
            const fila = document.querySelector('[data-testid="ticket-item"]')
            const m = fila === null ? null : /x(\d+)/.exec(fila.textContent ?? '')
            return m === null ? (fila === null ? 0 : 1) : Number(m[1])
          }
          const listo = (): boolean => {
            if (cantidad() < esperada) return false
            obs.disconnect()
            resolver(performance.now() - w.__t0)
            return true
          }
          const obs = new MutationObserver(() => void listo())
          obs.observe(document.body, { subtree: true, childList: true, characterData: true, attributes: true })
          void listo()
        }),
      n + 1,
    )
    await pausaHumana(page)
    await escanearConLector(page, EAN_COCA)
    tiempos.push(await medida)
  }
  await limpiarTicketSiExiste(page)

  const resultado = {
    etiqueta: process.env.POS_LATENCIA_ETIQUETA ?? 'sin-etiqueta',
    lecturas: LECTURAS,
    medianaMs: Math.round(mediana(tiempos) * 10) / 10,
    p95Ms: Math.round(percentil(tiempos, 95) * 10) / 10,
    maxMs: Math.round(Math.max(...tiempos) * 10) / 10,
    tiemposMs: tiempos.map((t) => Math.round(t * 10) / 10),
  }
  const dir = process.env.POS_LATENCIA_DIR ?? 'test-results'
  mkdirSync(dir, { recursive: true })
  writeFileSync(join(dir, `latencia-${resultado.etiqueta}.json`), `${JSON.stringify(resultado, null, 2)}\n`)
  console.log(`latencia ${resultado.etiqueta}: mediana ${resultado.medianaMs} ms, p95 ${resultado.p95Ms} ms, max ${resultado.maxMs} ms`)

  expect(resultado.p95Ms, 'RNF-01: p95 < 300 ms').toBeLessThan(LIMITE_MS)
  const ruta = process.env.POS_LATENCIA_BASE
  if (ruta) {
    const base = JSON.parse(readFileSync(ruta, 'utf8')) as { p95Ms: number }
    expect(resultado.p95Ms, `p95 <= base ${base.p95Ms} ms * ${MARGEN}`).toBeLessThanOrEqual(base.p95Ms * MARGEN)
  }
})
