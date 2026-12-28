// N-23 (RN-21, ADR 0133): con el Dueño ya verificado el botón no anuncia «· PIN».
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'

const op = vi.hoisted(() => ({ operador: { rol: 'DUENO', duenoVerificado: false } }))
vi.mock('../stores/operador.svelte', () => ({ operador: op }))

import ModalDevolucion from './ModalDevolucion.svelte'

const nada = () => {}
const html = (verificado: boolean): string => {
  op.operador.duenoVerificado = verificado
  return render(ModalDevolucion, {
    props: {
      detalle: {
        venta: { id: 1, numeroTicket: 1, items: [] } as never,
        pagos: [], devoluciones: [], remanenteCentavos: 1000, mediosRemanentes: { EFECTIVO: 1000 }, itemsDevolvibles: [],
      },
      comprobantes: [], estadoFacturas: 'listo', devolucionesApi: { registrarDevolucion: vi.fn() }, anular: true,
      onReintentarFacturas: nada, onRecargarFacturas: nada, onEnviandoChange: nada, onListo: nada, onVolver: nada,
    },
  }).body
}

describe('ModalDevolucion: nombre del botón', () => {
  it('sin verificar avisa que pide PIN; verificado, no', () => {
    expect(html(false)).toContain('Anular la venta · PIN')
    expect(html(true)).not.toContain('· PIN')
  })
})
