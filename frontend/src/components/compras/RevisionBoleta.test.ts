// U-049 (T-PC3-06): los textos de «Revisá lo que se leyó» dicen lo que pasa en cada caso. Sin DOM.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { estadoInicial, type EstadoBoleta } from '../../lib/boleta'
import { mapearLectura } from '../../lib/boletaApi'
import fixture from '../../lib/fixtures/boletaLectura.json'
import RevisionBoleta from './RevisionBoleta.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const nueva = (): EstadoBoleta => estadoInicial(mapearLectura(fixture.lectura), '2026-12-18', 'clave')
const dibujar = (estado: EstadoBoleta) =>
  texto(render(RevisionBoleta, { props: { estado, proveedores: [], descartadas: 0, yaCargada: null, alElegir: () => {}, alEditar: () => {}, alReintentar: () => {} } }).body)

const dudosa = (l: EstadoBoleta['lineas'][number]) => ({ ...l, leida: { ...l.leida, motivos: ['sin_cruce'], tildable: true }, producto: null, propuesta: null, revision: null, tildada: false })

describe('RevisionBoleta: textos según el caso (U-049)', () => {
  it('si todos los renglones piden revisión, no habla de «los demás»', () => {
    const e = nueva()
    e.lineas = e.lineas.slice(0, 3).map(dudosa)
    const t = dibujar(e)
    expect(t).toContain('Revisá 3 renglones antes de guardar.')
    expect(t).not.toContain('se leyeron bien')
    expect(t).not.toContain('se leyó bien')
  })

  it('con un solo renglón sin revisar dice «El otro se leyó bien.»', () => {
    const e = nueva()
    e.lineas = [e.lineas[0], dudosa(e.lineas[1])]
    const t = dibujar(e)
    expect(t).toContain('El otro se leyó bien.')
    expect(t).not.toContain('Los demás')
  })

  it('una cantidad por peso sin producto no dice «kg u.»', () => {
    const e = nueva()
    e.lineas = [dudosa(e.lineas[0])]
    e.lineas[0].leida = { ...e.lineas[0].leida, cantidadMilesimas: 2350 }
    const t = dibujar(e)
    expect(t).toContain('2,350 kg')
    expect(t).not.toContain('kg u.')
  })

  it('sin ningún producto elegido, la suma no dice $0: dice que falta elegirlos', () => {
    const e = nueva()
    e.lineas = e.lineas.slice(0, 2).map(dudosa)
    const t = dibujar(e)
    expect(t).toContain('Suma de los renglones Falta elegir los productos')
    expect(t).not.toContain('Suma de los renglones $0')
  })
})
