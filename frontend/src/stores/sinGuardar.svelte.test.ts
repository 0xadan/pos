// Auditoría 2026-12-20 (guía §9): salir de una ficha con cambios sin guardar pregunta antes de perderlos.
import { beforeEach, describe, expect, it } from 'vitest'
import { alIntentarSalir, anotarSinGuardar, hayCambiosSinGuardar, permitirSalida, quedarse, salirSinGuardar, sinGuardar } from './sinGuardar.svelte'

let sacar: Array<() => void> = []
beforeEach(() => {
  for (const s of sacar) s()
  sacar = []
  quedarse()
})

describe('sinGuardar', () => {
  it('sin fichas anotadas o sin cambios, la navegación sigue', () => {
    expect(alIntentarSalir('#/compras/proveedores/3', '#/compras')).toBe(true)
    sacar.push(anotarSinGuardar(() => false))
    expect(hayCambiosSinGuardar()).toBe(false)
    expect(alIntentarSalir('#/compras/proveedores/3', '#/compras')).toBe(true)
    expect(sinGuardar.destino).toBeNull()
  })

  it('con cambios, frena y recuerda adónde se iba; «Seguir editando» se queda', () => {
    sacar.push(anotarSinGuardar(() => true))
    expect(alIntentarSalir('#/compras/proveedores/3', '#/compras/proveedores/4')).toBe(false)
    expect(sinGuardar.destino).toBe('#/compras/proveedores/4')
    // La vuelta al hash anterior no es otra navegación.
    expect(alIntentarSalir('#/compras/proveedores/4', '#/compras/proveedores/3')).toBe(true)
    quedarse()
    expect(sinGuardar.destino).toBeNull()
  })

  it('«Salir sin guardar» deja pasar ese destino una vez', () => {
    sacar.push(anotarSinGuardar(() => true))
    alIntentarSalir('#/a', '#/b')
    expect(salirSinGuardar()).toBe('#/b')
    expect(alIntentarSalir('#/a', '#/b')).toBe(true)
    expect(alIntentarSalir('#/b', '#/c')).toBe(false)
  })

  it('al desmontarse la ficha deja de frenar, y un destino permitido tras guardar tampoco frena', () => {
    const fuera = anotarSinGuardar(() => true)
    permitirSalida('#/lista')
    expect(alIntentarSalir('#/ficha', '#/lista')).toBe(true)
    fuera()
    expect(alIntentarSalir('#/ficha', '#/otra')).toBe(true)
  })
})
