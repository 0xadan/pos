// T-AND1-01 tanda 4. RF-23 RF-26 CP-103 CP-104: textos y controles de las láminas 04b y 04c.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import { ErrorApi } from '../../lib/api'
import { textoPin } from '../lib/textoPin'
import { seccionDe } from '../secciones'
import Instalar from './Instalar.svelte'
import Mas from './Mas.svelte'
import PinDeNuevo from './PinDeNuevo.svelte'
import QuienSos from './QuienSos.svelte'
import Vincular from './Vincular.svelte'

const nada = () => {}
const promesa = vi.fn(async () => {})
const DUENO = { usuarioId: 1, nombre: 'Adán', rol: 'DUENO' as const }

describe('vincular', () => {
  it('código del enlace ya escrito, teclado numérico y «Vincular» apagado sin nombre', () => {
    const h = render(Vincular, { props: { codigoInicial: '482913', vincular: promesa } }).body
    expect(h).toContain('value="482 913"')
    expect(h).toContain('inputmode="numeric"')
    expect(h).toContain('Nombre de este celular')
    expect(h).toMatch(/type="submit"[^>]*disabled/)
  })
})

describe('instalar', () => {
  it('con botón del navegador, o los tres pasos a mano', () => {
    const conBoton = render(Instalar, { props: { conBoton: true, reciente: true, instalar: nada, seguir: nada } }).body
    expect(conBoton).toContain('Listo, quedó vinculado')
    expect(conBoton).toContain('Ahora no')
    const aMano = render(Instalar, { props: { conBoton: false, reciente: false, instalar: nada, seguir: nada } }).body
    expect(aMano).toContain('Seguir sin instalar')
    expect(aMano).not.toContain('Listo, quedó vinculado')
  })
})

describe('quién sos y PIN de nuevo', () => {
  it('lista las personas con su rol; sin elegir no hay campo de PIN', () => {
    const personas = [{ id: 1, nombre: 'Adán', rol: 'DUENO' as const }, { id: 2, nombre: 'Marta', rol: 'CAJERO' as const }]
    const h = render(QuienSos, { props: { personas, errorPersonas: null, sinRed: false, cargar: promesa, entrar: promesa } }).body
    expect(h).toContain('Marta')
    expect(h).toContain('Cajero')
    expect(h).not.toContain('type="password"')
  })

  it('si la lista no cargó, «Sin conexión» se dice una sola vez; con la lista a la vista va en la franja', () => {
    const veces = (personas: [] | null, errorPersonas: string | null) =>
      render(QuienSos, { props: { personas, errorPersonas, sinRed: true, cargar: promesa, entrar: promesa } }).body.split('Sin conexión con el local').length - 1
    expect(veces(null, 'Sin conexión con el local.')).toBe(1)
    expect(veces([], null)).toBe(1)
  })

  it('«Pasaron 15 minutos» solo si venció', () => {
    const props = { persona: DUENO, sinRed: false, entrar: promesa, cambiar: nada }
    expect(render(PinDeNuevo, { props: { ...props, vencido: true } }).body).toContain('Pasaron 15 minutos sin usar la app.')
    const h = render(PinDeNuevo, { props: { ...props, vencido: false } }).body
    expect(h).not.toContain('Pasaron 15 minutos')
    expect(h).toContain('PIN de Adán')
  })

  it('el PIN equivocado dice cuántos intentos quedan', () => {
    const e = (quedan: number) => new ErrorApi('pin_incorrecto', 'x', 403, { intentos_restantes: quedan })
    expect(textoPin(e(3))).toBe('Ese PIN no es. Te quedan 3 intentos.')
    expect(textoPin(e(1))).toBe('Ese PIN no es. Te queda 1 intento.')
    expect(textoPin(new ErrorApi('pin_bloqueado', 'Esperá.', 429))).toBe('Esperá.')
  })
})

describe('Más y secciones', () => {
  const props = { operador: DUENO, nombre: 'Celular de Marta', vinculado: '2026-12-29T15:00:00Z', cambiar: nada, instalar: nada }

  it('quién está, este celular y «Instalar la app» solo si falta', () => {
    const h = render(Mas, { props: { ...props, instalada: false } }).body
    expect(h).toContain('29/12/2026')
    expect(h).toContain('Cambiar de persona')
    expect(h).toContain('Instalar la app')
    expect(render(Mas, { props: { ...props, instalada: true } }).body).not.toContain('Instalar la app')
  })

  it('una dirección desconocida va a Inicio', () => {
    expect(seccionDe('#/mas')).toBe('mas')
    expect(seccionDe('#/otra')).toBe('inicio')
  })
})
