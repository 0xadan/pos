// RF-20 (auditoría 2026-12-26, U-118): en el cierre el nombre de la cuenta se lee entero.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import ResumenCierre from './ResumenCierre.svelte'

const resumen = {
  ventasPorMedio: [{ medio: 'TRANSFERENCIA', montoCentavos: 14_890_000 }],
  ventasDetalle: [{ medio: 'TRANSFERENCIA', cuentaCobroId: 2, cuentaNombre: 'Banco Nación (a mano) del local', montoCentavos: 14_890_000, cantidadVentas: 11, lotes: ['042'] }],
  cantidadVentas: 11, fondoFijoCentavos: 0, cobrosCcEfectivoCentavos: 0, ingresosCentavos: 0, retirosCentavos: 0, pagosProveedorCentavos: 0,
  gastosCentavos: 0, devolucionesEfectivoCentavos: 0, movimientos: [],
}

describe('ventas por medio y por cuenta', () => {
  const html = render(ResumenCierre, { props: { resumen: resumen as never } }).body
  const fila = html.slice(html.indexOf('cierre-medio-Transferencia'), html.indexOf('$148.900'))

  it('ni el nombre ni la cantidad se cortan con «…»', () => {
    expect(fila).toContain('Banco Nación (a mano) del local')
    expect(fila).toContain('11 ventas · lote 042')
    expect(fila).not.toContain('truncate')
  })

  // RF-20, FIX-20261228 R-3: «1 venta · lote 10» no se parte.
  it('la cantidad va en un solo renglón', () => {
    const clases = /<span class="([^"]*)">(?:<!--[^>]*-->)*11 ventas · lote 042/.exec(fila)?.[1] ?? ''
    expect(clases).toMatch(/\b(whitespace-nowrap|text-nowrap)\b/)
  })

  it('la columna de la cantidad es angosta', () => {
    expect(fila).not.toContain('w-37.5')
  })
})

// RF-20 (M7, decisión del Dueño 2026-12-28): lo cobrado de deudas sin efectivo va en su bloque y no suma al total vendido.
describe('deudas cobradas', () => {
  const dibujar = (extra: object) => render(ResumenCierre, { props: { resumen: { ...resumen, ...extra } as never } }).body.replace(/<!--[^>]*-->/g, '')

  it('un renglón por medio y cuenta, sin tocar el total vendido', () => {
    const html = dibujar({
      cobrosCcDigitales: [
        { medio: 'TRANSFERENCIA', cuentaNombre: 'Banco Beto', montoCentavos: 50_000 },
        { medio: 'TARJETA', cuentaNombre: 'Posnet Banco', montoCentavos: 300_000 },
      ],
    })
    const bloque = html.slice(html.indexOf('cierre-deudas-cobradas'))
    expect(bloque).toMatch(/Transferencia · Banco Beto<\/span>\s*<b[^>]*>\$500</)
    expect(bloque).toMatch(/Tarjeta · Posnet Banco<\/span>\s*<b[^>]*>\$3\.000</)
    expect(html.slice(html.indexOf('cierre-total-vendido'), html.indexOf('cierre-deudas-cobradas'))).toContain('$148.900')
  })

  it.each([{}, { cobrosCcDigitales: [] }])('sin ninguna, no aparece (%j)', (extra) => {
    expect(dibujar(extra)).not.toContain('Deudas cobradas')
  })
})

// RN-28.1 y 28.9 (T-AND2-04, láminas propuestas-2026-12-30-sin-sistema): renglón aparte que no suma de nuevo.
describe('ventas sin sistema', () => {
  const dibujar = (sinSistema?: object) => render(ResumenCierre, { props: { resumen: { ...resumen, sinSistema } as never } }).body.replace(/<!--[^>]*-->/g, '')
  const con = { cantidad: 3, montoCentavos: 2_130_000, porMedio: [{ medio: 'EFECTIVO', montoCentavos: 1_380_000 }], efectivoYaContadoCentavos: 0 }

  it('dice cuántas y que ya están sumadas, sin cambiar el total vendido', () => {
    const html = dibujar(con)
    for (const t of ['Ventas sin sistema', '3 ventas, ya sumadas arriba', '$21.300', '$13.800']) expect(html).toContain(t)
    expect(html.slice(html.indexOf('cierre-total-vendido')).slice(0, 400)).toContain('$148.900')
    expect(html).not.toContain('ya se contó')
    expect(dibujar({ ...con, cantidad: 1 })).toContain('1 venta, ya sumada arriba')
  })
  it('el efectivo que ya se contó, solo si hay; sin ventas sin sistema, nada', () => {
    expect(dibujar({ ...con, efectivoYaContadoCentavos: 1_380_000 })).toContain('Efectivo que ya se contó en el cierre anterior')
    expect(dibujar()).not.toContain('sin sistema')
  })
})
