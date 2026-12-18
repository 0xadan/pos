// RF-83: la revisión de una compra que armó el asistente dice cuánto falta para que venza y muestra lo leído como texto (CP-54).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { estadoInicial } from '../../lib/boleta'
import { mapearLectura } from '../../lib/boletaApi'
import fixture from '../../lib/fixtures/boletaLectura.json'
import RevisionBoleta from './RevisionBoleta.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const lectura = mapearLectura(fixture.lectura)
const base = { estado: estadoInicial(lectura, '2026-12-18', 'clave'), reposicionApi: { pedidos: async () => [] }, proveedores: [], descartadas: 0, yaCargada: null, lecturasRestantes: 12, alElegir: () => {}, alEditar: () => {}, alReintentar: () => {} }

describe('RevisionBoleta con vencimiento', () => {
  it('sin venceEn sigue diciendo cuántas lecturas quedan', () => {
    expect(texto(render(RevisionBoleta, { props: base }).body)).toContain('Quedan 12 lecturas hoy.')
  })
  it('con venceEn, «Vence en …» reemplaza a las lecturas que quedan', () => {
    const t = texto(render(RevisionBoleta, { props: { ...base, venceEn: new Date(Date.now() + (23 * 60 + 58) * 60000 + 30000).toISOString() } }).body)
    expect(t).toMatch(/Vence en 23 h 5[78] min\./)
    expect(t).not.toContain('lecturas hoy')
  })
})
