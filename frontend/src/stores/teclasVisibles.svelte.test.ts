// T-DIS-02 Tanda 1 (decisión 6 del Dueño): los atajos viven ocultos dentro de los botones y se ven
// solo con Alt mantenido o con el botón «Teclas». RN-15 (el atajo sigue funcionando igual), RF-27.
// Lógica pura, sin DOM (vitest corre en node): el componente de la caja engancha keydown/keyup/blur
// de la ventana y le pasa al store lo mínimo.
//
// Contrato que asumen estas pruebas (frontend/src/stores/teclasVisibles.svelte.ts):
//
//   export interface EventoTeclaVisible { key: string; repeat?: boolean; altKey?: boolean; preventDefault?: () => void }
//   export interface TeclasVisibles {
//     readonly estado: { visible: boolean; mantenido: boolean; fijo: boolean }   // $state
//       // mantenido = Alt apretado; fijo = alternado con el botón; visible = mantenido || fijo
//     alPresionar(ev: EventoTeclaVisible): void   // keydown (en captura, antes de los atajos)
//     alSoltar(ev: EventoTeclaVisible): void      // keyup
//     alPerderFoco(): void                        // blur de la ventana: apaga todo
//     modalAbierto(abierto: boolean): void        // al abrir un modal apaga todo; con modal abierto Alt no muestra
//     alternar(): void                            // botón «Teclas»
//   }
//   export function crearTeclasVisibles(): TeclasVisibles   // fábrica, sin singleton
//   // y la instancia de la app: export const teclasVisibles = crearTeclasVisibles()
//
// El store NUNCA llama preventDefault ni consume el evento: Alt+1…5, Alt+W, Alt+T siguen llegando a
// los atajos (T-DIS-02, plan, «Pruebas»).
import { describe, expect, it, vi } from 'vitest'
import { crearTeclasVisibles } from './teclasVisibles.svelte'

describe('teclasVisibles: Alt mantenido', () => {
  it('arranca oculto', () => {
    const s = crearTeclasVisibles()
    expect(s.estado.visible).toBe(false)
    expect(s.estado.mantenido).toBe(false)
    expect(s.estado.fijo).toBe(false)
  })

  it('Alt presionado muestra y soltarlo oculta', () => {
    const s = crearTeclasVisibles()
    s.alPresionar({ key: 'Alt', altKey: true })
    expect(s.estado.visible).toBe(true)
    s.alSoltar({ key: 'Alt', altKey: false })
    expect(s.estado.visible).toBe(false)
  })

  it('el repeat de Alt (tecla sostenida) no alterna ni apaga', () => {
    const s = crearTeclasVisibles()
    s.alPresionar({ key: 'Alt', altKey: true })
    s.alPresionar({ key: 'Alt', altKey: true, repeat: true })
    s.alPresionar({ key: 'Alt', altKey: true, repeat: true })
    expect(s.estado.visible).toBe(true)
    s.alSoltar({ key: 'Alt' })
    expect(s.estado.visible).toBe(false)
  })

  it('una tecla que no es Alt no muestra', () => {
    const s = crearTeclasVisibles()
    s.alPresionar({ key: 'w' })
    s.alPresionar({ key: '1', altKey: false })
    expect(s.estado.visible).toBe(false)
  })
})

describe('teclasVisibles: Alt+atajo no se interpone ni deja teclas pegadas', () => {
  it.each(['1', '2', '3', '4', '5', 'w', 't'])('Alt+%s: sigue visible mientras Alt está abajo y se apaga al soltar Alt', (k) => {
    const s = crearTeclasVisibles()
    const preventDefault = vi.fn()
    s.alPresionar({ key: 'Alt', altKey: true })
    s.alPresionar({ key: k, altKey: true, preventDefault })
    expect(s.estado.visible).toBe(true)
    s.alSoltar({ key: k, altKey: true, preventDefault })
    s.alSoltar({ key: 'Alt', altKey: false, preventDefault })
    expect(s.estado.visible).toBe(false)
    expect(preventDefault).not.toHaveBeenCalled()
  })

  it('Alt+Alt repetido y soltar dejan todo apagado (sin estado pegado)', () => {
    const s = crearTeclasVisibles()
    for (let i = 0; i < 3; i++) {
      s.alPresionar({ key: 'Alt', altKey: true })
      s.alPresionar({ key: '1', altKey: true })
      s.alSoltar({ key: '1', altKey: true })
      s.alSoltar({ key: 'Alt' })
    }
    expect(s.estado.visible).toBe(false)
  })

  it('si se perdió el keyup de Alt (lo tragó el sistema), la próxima tecla sin Alt apaga', () => {
    const s = crearTeclasVisibles()
    s.alPresionar({ key: 'Alt', altKey: true })
    s.alPresionar({ key: 'a', altKey: false })
    expect(s.estado.visible).toBe(false)
  })
})

describe('teclasVisibles: blur y modal', () => {
  it('el blur de la ventana apaga lo mantenido', () => {
    const s = crearTeclasVisibles()
    s.alPresionar({ key: 'Alt', altKey: true })
    s.alPerderFoco()
    expect(s.estado.visible).toBe(false)
    s.alSoltar({ key: 'Alt' })
    expect(s.estado.visible).toBe(false)
  })

  it('el blur de la ventana apaga también lo fijado con el botón', () => {
    const s = crearTeclasVisibles()
    s.alternar()
    s.alPerderFoco()
    expect(s.estado.visible).toBe(false)
    expect(s.estado.fijo).toBe(false)
  })

  it('abrir un modal apaga (Alt mantenido y botón)', () => {
    const s = crearTeclasVisibles()
    s.alPresionar({ key: 'Alt', altKey: true })
    s.alternar()
    expect(s.estado.visible).toBe(true)
    s.modalAbierto(true)
    expect(s.estado.visible).toBe(false)
    expect(s.estado.mantenido).toBe(false)
    expect(s.estado.fijo).toBe(false)
  })

  it('Alt+W: el modal se abre con Alt abajo; soltar Alt después no lo vuelve a mostrar', () => {
    const s = crearTeclasVisibles()
    s.alPresionar({ key: 'Alt', altKey: true })
    s.alPresionar({ key: 'w', altKey: true })
    s.modalAbierto(true)
    s.alSoltar({ key: 'w', altKey: true })
    s.alSoltar({ key: 'Alt' })
    expect(s.estado.visible).toBe(false)
    s.modalAbierto(false)
    expect(s.estado.visible).toBe(false)
  })

  it('con un modal abierto, Alt y el botón no muestran nada', () => {
    const s = crearTeclasVisibles()
    s.modalAbierto(true)
    s.alPresionar({ key: 'Alt', altKey: true })
    s.alternar()
    expect(s.estado.visible).toBe(false)
    s.alSoltar({ key: 'Alt' })
    s.modalAbierto(false)
    expect(s.estado.visible).toBe(false)
  })
})

describe('teclasVisibles: botón «Teclas»', () => {
  it('alterna: una vez muestra, otra oculta', () => {
    const s = crearTeclasVisibles()
    s.alternar()
    expect(s.estado.visible).toBe(true)
    expect(s.estado.fijo).toBe(true)
    s.alternar()
    expect(s.estado.visible).toBe(false)
  })

  it('soltar Alt no apaga lo fijado con el botón', () => {
    const s = crearTeclasVisibles()
    s.alternar()
    s.alPresionar({ key: 'Alt', altKey: true })
    s.alSoltar({ key: 'Alt' })
    expect(s.estado.fijo).toBe(true)
    expect(s.estado.visible).toBe(true)
  })

  it('el repeat de Alt no alterna el botón', () => {
    const s = crearTeclasVisibles()
    s.alternar()
    s.alPresionar({ key: 'Alt', altKey: true })
    s.alPresionar({ key: 'Alt', altKey: true, repeat: true })
    expect(s.estado.fijo).toBe(true)
    expect(s.estado.visible).toBe(true)
  })
})

describe('teclasVisibles: fábrica sin singleton', () => {
  it('dos instancias no comparten estado', () => {
    const a = crearTeclasVisibles()
    const b = crearTeclasVisibles()
    a.alternar()
    expect(a.estado.visible).toBe(true)
    expect(b.estado.visible).toBe(false)
  })
})
