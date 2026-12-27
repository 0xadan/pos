// Cambios de uso de la caja aprobados en las propuestas 0159 y 0161. HTML de svelte/server; los clics van en e2e.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import ModalProductoRapido from '../ModalProductoRapido.svelte'
import ModalMovimientoCaja from '../ModalMovimientoCaja.svelte'
import IndicadorModo from '../IndicadorModo.svelte'
import CajaCabecera from './CajaCabecera.svelte'
import { precioDesdeMargen } from '../../lib/productoRapidoCuenta'
import { validarAltaRapida } from '../../lib/entradaCajaPuro'

const nada = (): void => {}

// CP-13, RF-01, RF-40 (0159-6): Nombre → Precio → Costo y Margen; el precio es un campo común.
describe('alta rápida en la caja', () => {
  const rapido = (props: Record<string, unknown> = {}): string =>
    render(ModalProductoRapido, {
      props: {
        codigo: '7790000000001', nombre: '', precioTexto: '', categoriaId: 1, marca: '', costoTexto: '', conCosto: true,
        categorias: [{ id: 1, nombre: 'General' }], error: null, enviando: false, onConfirmar: nada, onCancelar: nada, onEditar: nada, ...props,
      } as never,
    }).body

  it('con el Dueño, después del nombre viene el precio y recién después el costo y el margen', () => {
    const h = rapido()
    const orden = ['rapido-nombre', 'rapido-precio', 'rapido-costo', 'rapido-margen'].map((id) => h.indexOf(`id="${id}"`))
    expect(orden.every((i) => i >= 0)).toBe(true)
    expect(orden).toEqual([...orden].sort((a, b) => a - b))
    // Entre el nombre y el precio no hay otro campo: es adonde cae Tab.
    expect(h.slice(orden[0], orden[1]).match(/<input/g)?.length).toBe(1)
    expect(h).not.toContain('bg-amarillo')
  })

  it('el precio escrito después del nombre se guarda tal cual, sin costo', () => {
    const v = validarAltaRapida({ codigo: '7790000000001', nombre: 'Galletitas', precio: '1850', categoriaId: 1, marca: '', costo: '' }, true)
    expect(v).toMatchObject({ ok: true, pedido: { precioVentaCentavos: 185_000, costoCentavos: 0 } })
    expect(rapido({ precioTexto: '1850' })).toContain('value="1.850"')
  })

  it('con costo y margen, el precio calculado y el guardado no cambian', () => {
    expect(precioDesdeMargen(90_000, 1250)).toBe(101_300)
    expect(precioDesdeMargen(100_000, 3500)).toBe(135_000)
    const v = validarAltaRapida({ codigo: '1', nombre: 'x', precio: '1013', categoriaId: 1, marca: '', costo: '900' }, true)
    expect(v).toMatchObject({ ok: true, pedido: { precioVentaCentavos: 101_300, costoCentavos: 90_000 } })
  })
})

// 0161-1
describe('retiro', () => {
  it('el motivo dice solo «(opcional)»', () => {
    const h = render(ModalMovimientoCaja, { props: { tipoInicial: 'RETIRO', onCerrar: nada, onListo: nada, onAnotado: nada } as never }).body
    expect(h).toContain('Motivo (opcional)')
    expect(h).not.toContain('no viene ninguno marcado')
  })
})

// RN-15 (0161-2, opción A): todas las ventanas dicen lo mismo.
describe('cartel del modo', () => {
  it.each([{ modo: 'modal' }, { modo: 'escaneo', enPausa: true }])('%o: «Ventana abierta»', (props) => {
    const h = render(IndicadorModo, { props: props as never }).body
    expect(h).toContain('Ventana abierta')
    expect(h).not.toContain('Lector en pausa')
  })
})

// 0161-5
describe('encabezado de la caja cerrada', () => {
  it('queda «Caja», sin la etiqueta', () => {
    const h = render(CajaCabecera, {
      props: { nombre: '', modo: 'escaneo', turno: null, sinTurno: true, conexion: 'conectada', gruposCaja: [], onAbrirAyuda: nada, onMenuCerrado: nada } as never,
    }).body
    expect(h).toContain('>Caja</h1>')
    expect(h).not.toContain('Caja cerrada')
  })
})
