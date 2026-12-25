// RF-53, CP-85 (T-NUE-131, lámina 0127-2): «Ver la venta» en el aviso de cuotas distintas. HTML de svelte/server; el clic va en e2e.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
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
