// T-DIS-23 (RF-93, CP-77, CP-79, RN-21; revisión F4 P6): textos de los modales 08 y 09 (HTML del servidor).
// Contrato asumido: ModalPrecioDistinto {nombreGrupo, productoPrecioCentavos, grupoPrecioCentavos, productoCostoCentavos,
// grupoCostoCentavos, alConfirmar, alCancelar}; ModalConfirmarGrupo {nombreGrupo, nuevoPrecioCentavos, filas:
// {nombre, codigo, antesCentavos}[], alConfirmar, alCancelar}.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import ModalConfirmarGrupo from './ModalConfirmarGrupo.svelte'
import ModalPrecioDistinto from './ModalPrecioDistinto.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replaceAll('&nbsp;', ' ').replace(/\s+/g, ' ').trim()
const cb = { alConfirmar: () => {}, alCancelar: () => {} }

describe('ModalPrecioDistinto (08)', () => {
  it('CP-79: $2.400 contra $2.500, costo del grupo, y «Sumar con el precio del grupo»', () => {
    const t = texto(
      render(ModalPrecioDistinto, {
        props: { ...cb, nombreGrupo: 'Coca-Cola 1,5 L', productoPrecioCentavos: 240_000, grupoPrecioCentavos: 250_000, productoCostoCentavos: 178_000, grupoCostoCentavos: 185_000 },
      }).body,
    )
    expect(t).toContain('El precio es distinto')
    expect(t).toContain('$2.400')
    expect(t).toContain('$2.500')
    expect(t).toContain('$1.850')
    expect(t).toContain('$1.780')
    expect(t).toContain('Sumar con el precio del grupo')
    expect(t).toContain('No sumarlo')
  })
})

describe('ModalConfirmarGrupo (09)', () => {
  it('CP-77: «3 productos», $2.800, una fila por producto y «Cambiar los 3»', () => {
    const t = texto(
      render(ModalConfirmarGrupo, {
        props: {
          ...cb,
          nombreGrupo: 'Coca-Cola 1,5 L',
          nuevoPrecioCentavos: 280_000,
          filas: [
            { nombre: 'Coca-Cola Original 1,5 L', codigo: '7790895000430', antesCentavos: 250_000 },
            { nombre: 'Coca-Cola Zero 1,5 L', codigo: '7790895001291', antesCentavos: 250_000 },
            { nombre: 'Coca-Cola Light 1,5 L', codigo: '7790895001307', antesCentavos: 250_000 },
          ],
        },
      }).body,
    )
    expect(t).toContain('¿Cambiar el precio del grupo?')
    expect(t).toContain('«Coca-Cola 1,5 L»')
    expect(t).toContain('3 productos')
    expect(t).toContain('$2.800')
    expect(t).toContain('3 etiquetas')
    expect(t).toContain('Coca-Cola Light 1,5 L')
    expect(t).toContain('Cambiar los 3')
  })
})

// Revisión F4 P6. Sin DOM en Vitest (environment node): los clics de salir y de confirmar se verifican en
// e2e/productos-grupos.spec.ts; acá se prueba que cada botón existe, es type=button y confirmar queda último.
const columna = (h: string, testid: string): string => {
  const m = new RegExp(`data-testid="${testid}"[^>]*>([\\s\\S]*?)</`).exec(h)
  return m ? m[1].replace(/<!--[^>]*-->/g, '').trim() : ''
}
const fila = (nombre: string, id: number, antes = 250_000, codigo: string | null = null) => ({ id, nombre, codigo, antesCentavos: antes })

describe('ModalPrecioDistinto (08): columnas', () => {
  const props = { ...cb, nombreGrupo: 'Coca-Cola 1,5 L', productoPrecioCentavos: 240_000, grupoPrecioCentavos: 250_000, productoCostoCentavos: 178_000, grupoCostoCentavos: 185_000 }

  it('CP-79: «Este producto» muestra $2.400 y el grupo $2.500 (no intercambiadas)', () => {
    const h = render(ModalPrecioDistinto, { props }).body
    expect(columna(h, 'precio-producto')).toBe('$2.400')
    expect(columna(h, 'precio-grupo')).toBe('$2.500')
  })

  it('CP-79: con el mismo precio y otro costo, las columnas muestran el costo de cada lado', () => {
    const h = render(ModalPrecioDistinto, { props: { ...props, productoPrecioCentavos: 250_000 } }).body
    expect(texto(h)).toContain('El costo es distinto')
    expect(columna(h, 'precio-producto')).toBe('$1.780')
    expect(columna(h, 'precio-grupo')).toBe('$1.850')
  })

  it('los dos botones existen: «No sumarlo» primero y «Sumar con el precio del grupo» último', () => {
    const h = render(ModalPrecioDistinto, { props }).body
    expect(h.match(/<button[^>]*type="button"/g)?.length ?? 0).toBeGreaterThanOrEqual(2)
    expect(h.indexOf('No sumarlo')).toBeLessThan(h.indexOf('data-testid="sumar-al-grupo"'))
  })
})

describe('ModalConfirmarGrupo (09): cantidades y filas', () => {
  const dos = [fila('Coca-Cola Original 1,5 L', 1, 250_000, '7790895000430'), fila('Coca-Cola Zero 1,5 L', 2, 240_000, '7790895001291')]
  const cinco = [...dos, fila('Coca-Cola Light 1,5 L', 3), fila('Coca-Cola Vainilla 1,5 L', 4), fila('Coca-Cola Cherry 1,5 L', 5)]
  const props = { ...cb, nombreGrupo: 'Coca-Cola 1,5 L', nuevoPrecioCentavos: 280_000 }
  const filasDe = (h: string) => h.match(/data-testid="confirmar-grupo-fila"/g)?.length ?? 0

  it('CP-77: con 2 productos dice «2 productos», «2 etiquetas» y «Cambiar los 2»', () => {
    const h = render(ModalConfirmarGrupo, { props: { ...props, filas: dos } }).body
    const t = texto(h)
    expect(t).toContain('2 productos')
    expect(t).toContain('2 etiquetas')
    expect(t).toContain('Cambiar los 2')
    expect(t).not.toContain('3 productos')
    expect(filasDe(h)).toBe(2)
  })

  it('CP-77: con 5 productos dice «5 productos», «5 etiquetas», «Cambiar los 5» y 5 filas', () => {
    const h = render(ModalConfirmarGrupo, { props: { ...props, filas: cinco } }).body
    const t = texto(h)
    expect(t).toContain('5 productos')
    expect(t).toContain('5 etiquetas')
    expect(t).toContain('Cambiar los 5')
    expect(filasDe(h)).toBe(5)
  })

  it('cada fila muestra su precio de hoy y el precio nuevo', () => {
    const t = texto(render(ModalConfirmarGrupo, { props: { ...props, filas: dos } }).body)
    expect(t).toContain('Coca-Cola Original 1,5 L · 7790895000430 $2.500 $2.800')
    expect(t).toContain('Coca-Cola Zero 1,5 L · 7790895001291 $2.400 $2.800')
  })

  it('cambio solo de costo: habla del costo y no manda etiquetas', () => {
    const t = texto(
      render(ModalConfirmarGrupo, {
        props: { ...cb, nombreGrupo: 'Coca-Cola 1,5 L', nuevoPrecioCentavos: null, nuevoCostoCentavos: 190_000, filas: dos.map((f) => ({ ...f, antesCostoCentavos: 180_000 })) },
      }).body,
    )
    expect(t).toContain('¿Cambiar el costo del grupo?')
    expect(t).toContain('$1.800 $1.900')
    expect(t).not.toContain('etiquetas')
  })

  it('C1: filas sin código y con el mismo nombre no se pierden ni rompen (la clave es el id)', () => {
    const iguales = [fila('Coca-Cola 1,5 L', 11), fila('Coca-Cola 1,5 L', 12), fila('Coca-Cola 1,5 L', 13)]
    const h = render(ModalConfirmarGrupo, { props: { ...props, filas: iguales } }).body
    expect(filasDe(h)).toBe(3)
    expect(texto(h)).toContain('Cambiar los 3')
  })

  it('C1: sin id (compatibilidad) y repetidas tampoco rompen', () => {
    const sinId = [{ nombre: 'Yogur', codigo: null, antesCentavos: 120_000 }, { nombre: 'Yogur', codigo: null, antesCentavos: 120_000 }]
    expect(filasDe(render(ModalConfirmarGrupo, { props: { ...props, filas: sinId } }).body)).toBe(2)
  })

  it('los botones existen: «Volver» antes de confirmar (C5: el foco inicial va a Volver)', () => {
    const h = render(ModalConfirmarGrupo, { props: { ...props, filas: dos } }).body
    expect(h.indexOf('Volver')).toBeGreaterThan(-1)
    expect(h.indexOf('Volver')).toBeLessThan(h.indexOf('data-testid="cambiar-grupo"'))
  })
})
