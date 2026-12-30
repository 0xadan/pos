// RN-29 RF-24 (T-AND2-05): qué dicen la franja y la lista de lo que falta subir (láminas 04l).
import { describe, expect, it } from 'vitest'
import { anotarProducto, type ColaDeProductos } from './anotarProducto'
import { aQuienEspera, detalle, titulo, type Anotacion } from './anotaciones'
import { franjaConCambios, textoFranja } from './textoCopia'

const AHORA = new Date('2026-12-30T13:24:00.000Z')
const COPIA = new Date('2026-12-30T11:10:00.000Z')
const franja = (estado: 'conectado' | 'sin_red', porSubir: number, rechazados = 0, enviando = 0, copia = COPIA) =>
  franjaConCambios(textoFranja(estado, copia, AHORA), { porSubir, rechazados, enviando }, copia, AHORA, estado === 'sin_red')

describe('la franja', () => {
  it.each([
    ['sin_red', 0, 0, 0, 'sin_red', 'Sin conexión · datos de hoy 08:10'],
    ['sin_red', 3, 0, 0, 'sin_red', 'Sin conexión · datos de hoy 08:10 · 3 por subir'],
    ['sin_red', 3, 1, 0, 'sin_red', 'Sin conexión · datos de hoy 08:10 · 3 por subir'],
    ['conectado', 1, 0, 0, 'bien', 'Conectado · datos de hoy 08:10 · 1 por subir'],
    ['conectado', 0, 1, 0, 'aten', '1 cambio no se pudo subir · datos de hoy 08:10'],
    ['conectado', 2, 3, 0, 'aten', '3 cambios no se pudieron subir · datos de hoy 08:10 · 2 por subir'],
    ['conectado', 4, 0, 4, 'bien', 'Subiendo 4 cambios… · datos de hoy 08:10'],
  ] as const)('%s, %i por subir, %i rechazados, %i subiendo', (estado, p, r, e, tono, texto) => {
    expect(franja(estado, p, r, e)).toMatchObject({ tono, texto })
  })
  it('con datos viejos también dice lo que no se pudo subir', () => {
    const vieja = new Date('2026-12-28T11:10:00.000Z')
    expect(franja('conectado', 0, 1, 0, vieja).texto).toMatch(/^Conectado\. Los datos guardados son .+\. 1 cambio no se pudo subir$/)
    expect(franja('conectado', 2, 1, 0, vieja).texto).toMatch(/\. 2 por subir · 1 cambio no se pudo subir$/)
  })
  it('con datos viejos sigue avisando que los precios pueden haber cambiado', () => {
    expect(franja('sin_red', 2, 0, 0, new Date('2026-12-28T11:10:00.000Z')).texto).toMatch(/los precios pueden haber cambiado\. 2 por subir$/)
  })
})

it('la lista dice qué, quién y cuándo, sin importes', () => {
  const a: Anotacion = { clave: 'k', tipo: 'COSTO_VISTO', hora: '2026-12-30T12:52:00.000Z', quien: { id: 1, nombre: 'Adán' }, nombre: 'Aceite', datos: { precio_pack_centavos: 2_640_000 } }
  expect([titulo(a, null), detalle(a, AHORA), detalle({ ...a, quien: null }, AHORA)]).toEqual(['Costo visto de Aceite', 'Adán · hoy 09:52', 'hoy 09:52'])
  const nota: Anotacion = { ...a, tipo: 'NOTA', nombre: 'Hola' }
  // El texto lo ve solo quien ve las notas del turno (RN-30).
  expect((['DUENO', 'CAJERO', 'ENCARGADO', null] as const).map((r) => titulo(nota, r))).toEqual(['Nota: Hola', 'Nota: Hola', 'Nota del turno', 'Nota del turno'])
  expect((['COSTO_VISTO', 'NOTA', 'ETIQUETA'] as const).map((tipo) => aQuienEspera({ tipo, quien: null }))).toEqual(['Sube cuando entre el Dueño', 'Sube cuando entre el Dueño o un Cajero', 'Sube cuando entre alguien'])
})

it('el nivel viaja solo con un faltante: una etiqueta no lo lleva', async () => {
  const datos: unknown[] = []
  const cola = { anotar: async (n: { datos: unknown }) => (datos.push(n.datos), 'k'), deshacer: async () => true } as unknown as ColaDeProductos
  for (const tipo of ['FALTANTE', 'ETIQUETA'] as const) await anotarProducto(cola, tipo, { id: 7, nombre: 'Yerba' }, 'POCO')
  expect(datos).toEqual([{ producto_id: 7, nivel: 'POCO' }, { producto_id: 7 }])
})
