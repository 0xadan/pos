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

  it('la columna de la cantidad es angosta', () => {
    expect(fila).not.toContain('w-37.5')
  })
})
