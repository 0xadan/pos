// RF-53, CP-85 (T-NUE-131, lámina 0127-2): «Ver la venta» en el aviso de cuotas distintas. HTML de svelte/server; el clic va en e2e.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { CobroIntegradoCC } from '../../lib/cobroIntegradoCC'
import CajaAvisos from './CajaAvisos.svelte'

const nada = () => {}
function html(ventaAbiertaId: number | null): string {
  return render(CajaAvisos, {
    props: {
      modalAbierto: false, codigoInexistente: null, avisosImpresora: { ticket: null, cajon: null, caja: null },
      qrPagados: [], qrSinVenta: [], qrNoCobrado: null, resumenTope: null, turnoId: 1, mensajeReimpresion: null, avisoCaja: null,
      avisosCuotas: [{ intentoId: 8, ventaId: 12, mensaje: 'Ticket 12: se eligieron 3 cuotas y se pagó en 1.', detalle: 'Se cobró un recargo de $600.' }],
      ventaAbiertaId,
      onCrearProducto: nada, onDescartarCodigo: nada, onCerrarImpresora: nada, onEntendidoQR: nada, onCerrarNoCobrado: nada, onCerrarAvisoCaja: nada,
    },
  }).body
}

describe('CajaAvisos: cuotas distintas', () => {
  it('ofrece «Ver la venta» si esa venta ya no es el ticket en pantalla', () => {
    for (const abierta of [null, 13]) expect(html(abierta)).toContain('aviso-cuotas-ver')
  })
  it('mientras falta cobrar una parte, el aviso se ve sin el botón', () => {
    const h = html(12)
    expect(h).toContain('Ticket 12: se eligieron 3 cuotas y se pagó en 1.')
    expect(h).toContain('Cerrar aviso')
    expect(h).not.toContain('aviso-cuotas-ver')
  })
})

// CP-91, RN-03 (T-NUE-124, lámina 0131-6): el pago tardío de una deuda queda fijo, con sus dos botones y sin ✕.
describe('CajaAvisos: pago QR de una cuenta', () => {
  const COBRO: CobroIntegradoCC = {
    id: 7, clienteId: 3, clienteNombre: 'Marta Giménez', saldoCentavos: 1_840_000, medio: 'QR', estado: 'Aprobado', cuentaCobroId: 2, montoCentavos: 1_000_000,
    imprimir: false, venceEn: '', mensaje: 'Entró un pago QR de $10.000 de Marta Giménez sin anotar.', sinConexion: false, limitado: false, reintentoEn: null,
    revisarPago: false, pasadoManual: true, tardio: 'PENDIENTE', montoPagadoCentavos: 1_000_000, resultado: null,
  }
  const conAviso = (c: CobroIntegradoCC, avisoCaja: string | null = null) =>
    render(CajaAvisos, {
      props: {
        modalAbierto: false, codigoInexistente: '123', avisosImpresora: { ticket: null, cajon: null, caja: null }, qrPagados: [], qrSinVenta: [], qrNoCobrado: null,
        resumenTope: null, turnoId: 1, mensajeReimpresion: null, avisoCaja, avisosCuentaQR: [c],
        onCrearProducto: nada, onDescartarCodigo: nada, onCerrarImpresora: nada, onEntendidoQR: nada, onCerrarNoCobrado: nada, onCerrarAvisoCaja: nada,
      },
    }).body

  it('gana a los demás avisos y no se puede cerrar', () => {
    const h = conAviso(COBRO)
    expect(h).toContain('Entró un pago QR de $10.000 de Marta Giménez sin anotar.')
    expect(h).toContain('Anotarlo en su cuenta')
    expect(h).toContain('Lo devolví en Mercado Pago')
    expect(h).not.toContain('Cerrar aviso')
    expect(h).toContain('Ver 1 aviso más')
  })

  it('el que no se pudo confirmar dice de quién era y sale con «Entendido»', () => {
    const h = conAviso({ ...COBRO, estado: 'Cancelado', tardio: '', mensaje: 'No pudimos confirmar el cobro QR de $10.000: revisá en Mercado Pago.' })
    expect(h).toContain('Era de la cuenta de Marta Giménez.')
    expect(h).toContain('Entendido')
    expect(h).not.toContain('Anotarlo en su cuenta')
  })
})
