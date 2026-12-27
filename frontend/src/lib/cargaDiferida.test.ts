// F-050 (auditoría 2026-12-26): la caja no carga de entrada las pantallas que no usa.
import { describe, expect, it } from 'vitest'
import app from '../App.svelte?raw'

describe('App: pantallas que la caja no usa', () => {
  it.each(['components/primeruso/PrimerUso.svelte', 'views/PruebaRam.svelte', 'views/PruebaTeclas.svelte'])('%s se baja al abrirla', (ruta) => {
    expect(app).toContain(`() => import('./${ruta}')`)
    expect(app).not.toContain(`from './${ruta}'`)
  })
})
