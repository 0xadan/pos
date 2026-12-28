// I25 (ADR 0099): con «No» elegido, el número en ARCA no se puede escribir (se perdería sin avisar y, al reenviar,
// saldría una segunda factura). El recorrido con clics está en e2e/gestion-diseno-d.spec.ts. RN-21.
import { render } from 'svelte/server'
import { expect, it } from 'vitest'
import ModalConflictoArca from './ModalConflictoArca.svelte'

it('al abrir está elegido «No» y el número en ARCA está apagado', () => {
  const lado = { numero: 1, fechaCbte: '2026-12-11', montoCentavos: 100, docTipo: 96, docNroEnmascarado: '**1' }
  const h = render(ModalConflictoArca, {
    props: { conflicto: { arca: lado, propio: lado }, puntoVenta: 2, negocio: 'X', enviar: async () => {}, alCopiar() {}, alTerminar() {}, alCancelar() {} },
  }).body
  const campo = /<input[^>]*campo-numero-arca[^>]*>/.exec(h)?.[0]
  expect(campo).toMatch(/\sdisabled/)
})
