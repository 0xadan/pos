// RF-12, CP-02, RN-21, T-PC4-02 tanda 3: el alta rápida de la caja con un Cajero no tiene campo de costo y manda
// `costo_centavos: 0`; si por un estado viejo trajera un costo escrito, se ignora (el backend lo vedaría con 403
// `sin_permiso_costos`). Con el Dueño no cambia nada.
//
// Contrato (lib/entradaCajaPuro.ts): validarAltaRapida(f, conCosto = true).
import { describe, expect, it } from 'vitest'
import { validarAltaRapida } from './entradaCajaPuro'

const FORM = { codigo: '7790001000011', nombre: 'Yerba nueva', precio: '3500', categoriaId: 4, marca: 'Playadito', costo: '1800,50' }

describe('validarAltaRapida con y sin costo', () => {
  it('Dueño (por defecto): el costo escrito viaja en centavos', () => {
    const r = validarAltaRapida(FORM)
    expect(r).toMatchObject({ ok: true, pedido: { costoCentavos: 180_050 } })
  })
  it('Cajero: costo 0 aunque haya texto, y un costo inválido no lo frena', () => {
    expect(validarAltaRapida(FORM, false)).toMatchObject({ ok: true, pedido: { costoCentavos: 0, precioVentaCentavos: 350_000 } })
    expect(validarAltaRapida({ ...FORM, costo: 'abc' }, false)).toMatchObject({ ok: true, pedido: { costoCentavos: 0 } })
  })
  it('Dueño con costo inválido sigue dando el error de siempre', () => {
    expect(validarAltaRapida({ ...FORM, costo: 'abc' })).toEqual({ ok: false, mensaje: 'Ingresá un costo válido.' })
  })
})
