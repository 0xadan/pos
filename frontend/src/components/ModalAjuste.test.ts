// RN-08 (auditoría 2026-12-26, U-107): el % sobre todo el ticket queda fijo en pesos; la ventana lo dice.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { PermisosCajero } from '../lib/configuracionPanelesApi'
import { operador } from '../stores/operador.svelte'
import ModalAjuste from './ModalAjuste.svelte'

const nada = () => {}

describe('ModalAjuste', () => {
  it.each(['DESCUENTO', 'RECARGO'] as const)('%s en %% a todo el ticket: avisa sobre qué se calcula', (tipoInicial) => {
    const h = render(ModalAjuste, { props: { tipoInicial, totalCentavos: 2_680_000, onConfirmar: nada, onCancelar: nada } }).body
    expect(h).toContain('No se aplica a lo que agregues después.')
    // El total del ticket no cambia con el aviso: $26.800.
    expect(h).toContain('$26.800')
  })

  // Auditoría 2026-12-26, U-108: sin renglón para elegir, se dice a qué se aplica.
  it('sin renglón para elegir dice que es a todo el ticket; con uno, muestra las dos opciones', () => {
    const props = { tipoInicial: 'DESCUENTO' as const, totalCentavos: 2_680_000, onConfirmar: nada, onCancelar: nada }
    expect(render(ModalAjuste, { props }).body).toContain('Se aplica a todo el ticket.')
    const con = render(ModalAjuste, { props: { ...props, itemSeleccionado: { id: 1, descripcion: 'Yerba', importeCentavos: 465_000 } } }).body
    expect(con).not.toContain('Se aplica a todo el ticket.')
    expect(con).toContain('Solo Yerba')
  })

  // RN-21, ADR 0087: el permiso de descuentos de un Cajero saca el campo del PIN; el del cajón no.
  it('un Cajero ve el campo del PIN salvo que tenga el permiso de descuentos', () => {
    const props = { tipoInicial: 'DESCUENTO' as const, totalCentavos: 2_680_000, onConfirmar: nada, onCancelar: nada }
    const con = (permisos: PermisosCajero | null): string => {
      Object.assign(operador.estado, { usuarioId: 2, nombre: 'Ana', rol: 'CAJERO', permisos })
      return render(ModalAjuste, { props }).body
    }
    expect(con(null)).toContain('El descuento pide el PIN del Dueño.')
    expect(con({ descuentos: false, abrirCajon: true, devoluciones: true, compras: true })).toContain('El descuento pide el PIN del Dueño.')
    expect(con({ descuentos: true, abrirCajon: false, devoluciones: false, compras: false })).not.toContain('El descuento pide el PIN del Dueño.')
  })
})
