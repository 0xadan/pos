// RF-80, RN-23, RNF-03, RNF-04, CP-51, T-DIS-12: la fila de cobros recibidos es una sola para la caja y la pantalla.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { accionesCobro } from '../../lib/cobrosFacturacion'
import { cobroComoFactura, type CobroRecibido } from '../../lib/cobrosRecibidos'
import FilaCobroRecibido from './FilaCobroRecibido.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const cobro: CobroRecibido = {
  id: 7,
  cuentaCobroId: 1,
  cuentaNombre: 'Cuenta Mostrador',
  operacionId: '123456',
  montoCentavos: 125050,
  fechaPago: '2026-12-18T15:30:00Z',
  tipo: 'TRANSFERENCIA_CVU',
  estado: 'Recibido',
  pagoId: null,
  ventaNumeroTicket: null,
  e2eFin: null,
}
const acciones = accionesCobro(cobroComoFactura(cobro), { rubroId: 1 }, null)

describe('FilaCobroRecibido', () => {
  it('caja: tarjeta con monto en centavos formateado, cuenta, «Facturar» y «No es venta» sin tomar foco', () => {
    const h = render(FilaCobroRecibido, { props: { variante: 'caja', cobro, acciones } }).body
    expect(h).toContain('data-testid="cobro-recibido-item"')
    expect(texto(h)).toContain('$1.250,50')
    expect(texto(h)).toContain('Cuenta Mostrador')
    expect(h).toContain('data-testid="boton-facturar-cobro"')
    expect(h).toContain('data-testid="boton-no-es-venta"')
    expect(h).toContain('tabindex="-1"')
  })

  it('pantalla: fila de la tabla con los mismos datos y la línea de operación', () => {
    const h = render(FilaCobroRecibido, { props: { variante: 'pantalla', cobro, acciones, columnas: 'grid-cols-[1fr_1fr_1fr_1fr_1fr_1fr]' } }).body
    expect(h).toContain('data-testid="fila-cobro-recibido"')
    // Lienzo 00f4: la operación se ve al tocar la fila (no al renderizar).
    expect(h).not.toContain('data-testid="cobro-operacion"')
    expect(texto(h)).toContain('$1.250,50')
    expect(texto(h)).toContain('Cuenta Mostrador')
  })

  it('RNF-03: ninguna variante muestra el nombre de quien paga', () => {
    const conPagador = { ...cobro, pagador: 'Juan Pérez', nombrePagador: 'Juan Pérez' } as unknown as CobroRecibido
    for (const variante of ['caja', 'pantalla'] as const) {
      expect(render(FilaCobroRecibido, { props: { variante, cobro: conPagador, acciones } }).body).not.toContain('Juan')
    }
  })

  it('RF-81: con la factura rechazada, «Resolver» lleva a esa factura; en trámite no aparece', () => {
    const con = (estado: 'RechazadaARCA' | 'PendienteCAE'): CobroRecibido => ({
      ...cobro,
      estado: 'AFacturar',
      comprobante: { id: 45, estado, numero: null, montoCentavos: 125050, cobroRecibidoId: 7 },
    })
    for (const variante of ['caja', 'pantalla'] as const) {
      const h = render(FilaCobroRecibido, { props: { variante, cobro: con('RechazadaARCA'), acciones } }).body
      expect(h).toContain('href="#/facturacion-pendiente/45"')
      expect(texto(h)).toContain('Resolver')
      expect(texto(h)).toContain('Rechazada')
      expect(render(FilaCobroRecibido, { props: { variante, cobro: con('PendienteCAE'), acciones } }).body).not.toContain('resolver-factura-cobro')
    }
  })
})
