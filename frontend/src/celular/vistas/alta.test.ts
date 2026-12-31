// T-AND1-02 (lámina 04 «Producto nuevo»): el nombre propuesto por el código se avisa y se puede cambiar.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { Rol } from '../lib/apiCelular'
import type { Catalogo } from '../lib/fichaCelular'
import type { ProductosCelular } from '../lib/productosCelular'
import Alta from './Alta.svelte'

const alta = (previo: object, rol: Rol = 'CAJERO') =>
  render(Alta, { props: { api: { pedir: async () => null as never }, rol, previo, catalogo: {} as Catalogo, productos: {} as ProductosCelular, franja: 'conectado', avisar: () => {} } }).body

describe('alta rápida', () => {
  it('con nombre sugerido lo trae escrito y lo dice', () => {
    const h = alta({ codigo: '7790040133402', fijo: true, nombre: 'Galletitas Oreo 118 g', sugerido: true })
    expect(h).toContain('value="Galletitas Oreo 118 g"')
    expect(h).toContain('Sugerido por el código. Cambialo si no es.')
  })

  it('sin sugerencia no dice nada', () => {
    expect(alta({ codigo: '7790040133402', fijo: true })).not.toContain('Sugerido por el código')
  })
  it('RF-36: el vencimiento es opcional y lo pone cualquiera', () => {
    for (const rol of ['CAJERO', 'ENCARGADO', 'DUENO'] as const) expect(alta({}, rol)).toContain('Vence el (opcional)')
  })
  it('RF-92: el costo lo cargan el Dueño y el Encargado, no el Cajero', () => {
    expect(alta({}, 'ENCARGADO')).toContain('Costo (opcional)')
    expect(alta({}, 'DUENO')).toContain('Costo (opcional)')
    expect(alta({})).not.toContain('Costo')
  })
})
