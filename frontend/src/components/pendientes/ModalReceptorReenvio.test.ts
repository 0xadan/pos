// SIM-20261228 G2: la factura que salió sin documento abre con el número vacío, no con el «0» de ARCA. RF-38, RN-09.
// El recorrido con clics está en e2e/gestion-diseno-d.spec.ts.
import { render } from 'svelte/server'
import { expect, it } from 'vitest'
import ModalReceptorReenvio from './ModalReceptorReenvio.svelte'

const pintar = (docTipo: number, docNro: string) =>
  render(ModalReceptorReenvio, {
    props: { inicial: { docTipo, docNro, condicionIva: 5 }, editable: true, tipo: 'Factura C', monto: '$1', contexto: '', enviar: async () => {}, alTerminar() {}, alCancelar() {} },
  }).body
const numero = (h: string) => /<input[^>]*Número de documento[^>]*>/.exec(h)?.[0] ?? ''

it('sin documento: número vacío y un tipo de documento elegido', () => {
  const h = pintar(99, '0')
  expect(numero(h)).not.toContain('value="0"')
  expect(h).toMatch(/<option[^>]*value="96"[^>]*selected/)
})

it('con DNI, lo trae con puntos', () => {
  expect(numero(pintar(96, '11111111'))).toContain('value="11.111.111"')
})
