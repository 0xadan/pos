// T-AND1-04 tanda 4, RF-99 (lámina 04f §1 y §2): el inicio de la vista simple, la confirmación y «Más».
import { describe, expect, it } from 'vitest'
import { createRawSnippet } from 'svelte'
import { render } from 'svelte/server'
import type { Rol } from '../lib/apiCelular'
import Confirmar from '../componentes/Confirmar.svelte'
import InicioSimple from './InicioSimple.svelte'
import Mas from './Mas.svelte'

const nada = () => {}
const inicio = (rol: Rol) =>
  render(InicioSimple, { props: { operador: { usuarioId: 2, nombre: 'Marta', rol, vistaSimple: true }, franja: 'conectado', cambiar: nada, avisar: nada } }).body

describe('inicio simple', () => {
  it('Encargado: cinco botones, quién está y sin plata', () => {
    const h = inicio('ENCARGADO')
    for (const t of ['El Molino', 'Ver un precio', 'Producto nuevo', 'Etiquetas', 'Ofertas', 'Pedidos', 'Marta', 'Encargado', 'Cambiar de persona']) expect(h).toContain(t)
    expect(h).not.toContain('>Más<')
    expect(h).not.toContain('$')
    // En el inicio no hay «Volver» ni «Inicio».
    expect(h).not.toContain('Volver')
  })
  it('Cajero: tres botones y «Más»', () => {
    const h = inicio('CAJERO')
    expect(h).not.toContain('Ofertas')
    expect(h).not.toContain('Pedidos')
    expect(h).toContain('Más')
    expect(h).toContain('Cajero')
  })
  it('Dueño: los cinco y «Más»', () => {
    const h = inicio('DUENO')
    expect(h).toContain('Pedidos')
    expect(h).toContain('Más')
  })
})

describe('confirmar', () => {
  it('dice qué va a pasar, con el botón y el pie fijo', () => {
    const h = render(Confirmar, {
      props: {
        titulo: 'Se acabó',
        franja: 'conectado',
        pregunta: '¿Anotar que se acabó?',
        sobre: 'Yerba Playadito 1 kg',
        boton: { texto: 'Sí, anotar', icono: 'tilde' },
        confirmar: nada,
        children: createRawSnippet(() => ({ render: () => '<p>Queda en la lista de faltantes.</p>' })),
      },
    }).body
    for (const t of ['¿Anotar que se acabó?', 'Yerba Playadito 1 kg', 'Queda en la lista de faltantes.', 'Sí, anotar', 'Volver', 'Inicio']) expect(h).toContain(t)
  })
})

describe('Más del Encargado', () => {
  const mas = (rol: Rol, simple = false) =>
    render(Mas, { props: { operador: { usuarioId: 1, nombre: 'Marta', rol, vistaSimple: simple }, nombre: 'Celular de Marta', vinculado: null, instalada: true, cambiar: nada, instalar: nada, simple } }).body
  it('solo quién está, cambiar de persona y este celular', () => {
    const h = mas('ENCARGADO')
    for (const t of ['Quién está', 'Encargado', 'Cambiar de persona', 'Este celular']) expect(h).toContain(t)
    for (const t of ['Vender', 'Clientes y fiado', 'Cobros recibidos', 'Avisos']) expect(h).not.toContain(t)
  })
  it('vista simple del Cajero: solo los renglones', () => {
    const h = mas('CAJERO', true)
    for (const t of ['Vender', 'Clientes y fiado', 'Cobros recibidos']) expect(h).toContain(t)
    expect(h).not.toContain('Cambiar de persona')
  })
})
