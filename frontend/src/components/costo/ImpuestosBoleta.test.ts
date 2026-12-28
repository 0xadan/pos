// RF-92, CP-75 (T-PC6-20, tanda 4b): HTML inicial de la franja «Impuestos de la boleta» (se elige en la misma franja), «Editar
// línea» con el IVA del producto y (el del proveedor, en compras/ProveedorFicha.test.ts), con `render` de svelte/server. Los flujos
// (aplicar, recordar, boleta leída, Cajero) van en Playwright (e2e/costo-impuestos.spec.ts).
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import type { ClienteCostoImpuestos } from '../../lib/costoImpuestos'
import type { ImpuestosBoleta } from '../../lib/impuestosBoleta'
import ModalEditarLineaBoleta from '../compras/ModalEditarLineaBoleta.svelte'
import FranjaImpuestos from './FranjaImpuestos.svelte'

vi.hoisted(() => {
  Object.assign(globalThis, { location: { hash: '#/compras/nueva' } })
})

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const cliente: ClienteCostoImpuestos = { calcular: vi.fn(async () => []) }
const SUMAR: ImpuestosBoleta = { modo: 'SUMAR', ivaPb: 2100, otros: '3', recordar: false }
const FINAL: ImpuestosBoleta = { modo: 'FINAL', ivaPb: 2100, otros: '0', recordar: false }
type Calculo = { fase: 'inactivo' | 'calculando' | 'error'; mensaje: string | null }
const inactivo: Calculo = { fase: 'inactivo', mensaje: null }

describe('FranjaImpuestos (RF-92)', () => {
  const html = (impuestos: ImpuestosBoleta, calculo: Calculo = inactivo, proveedor: string | null = 'Distribuidora Sur') =>
    render(FranjaImpuestos, { props: { impuestos, proveedor, calculo, alAplicar: () => {}, alReintentar: () => {} } }).body
  const franja = (impuestos: ImpuestosBoleta, calculo: Calculo = inactivo, proveedor: string | null = 'Distribuidora Sur') => texto(html(impuestos, calculo, proveedor))

  it('por defecto: las dos opciones en la lista, «Ya es el precio final» elegida, sin IVA ni otros y sin «Cambiar»', () => {
    const h = html(FINAL)
    const t = texto(h)
    expect(t).toContain('Impuestos de la boleta')
    expect(t).toContain('Ya es el precio final')
    expect(t).toContain('Falta sumar impuestos')
    expect(h).toContain('data-modo="FINAL"')
    expect(h).toMatch(/<option value="FINAL" selected/)
    expect(t).not.toContain('Otros')
    expect(t).not.toContain('Recordar para')
    // Se elige acá mismo: no hay botón que abra otra ventana.
    expect(t).not.toContain('Cambiar')
  })

  it('sumando: IVA, otros impuestos y «Recordar para …» en la misma franja', () => {
    const h = html(SUMAR)
    const t = texto(h)
    expect(h).toMatch(/<option value="SUMAR" selected/)
    expect(h).toMatch(/<option value="2100" selected/)
    expect(h).toMatch(/data-testid="costo-otros"[^>]*value="3"|value="3"[^>]*data-testid="costo-otros"/)
    expect(t).toContain('Recordar para Distribuidora Sur')
  })

  it('sin proveedor no hay casilla de recordar', () => {
    expect(franja(SUMAR, inactivo, null)).not.toContain('Recordar para')
  })

  it('otros impuestos de 120 %: lo dice con palabras', () => {
    expect(franja({ ...SUMAR, otros: '120' })).toContain('✕ Los otros impuestos van de 0 a 100 %.')
  })

  it('con el cálculo en error lo dice con palabras y ofrece «Reintentar»', () => {
    const t = franja(SUMAR, { fase: 'error', mensaje: 'El costo con impuestos es demasiado alto.' })
    expect(t).toContain('✕ El costo con impuestos es demasiado alto.')
    expect(t).toContain('Reintentar')
    expect(franja(SUMAR, { fase: 'calculando', mensaje: null })).toContain('Calculando…')
  })
})

describe('ModalEditarLineaBoleta con impuestos (RF-92)', () => {
  const html = (impuestos: ImpuestosBoleta | null): string =>
      render(ModalEditarLineaBoleta, {
        props: {
          descripcion: 'COCA COLA 2.25 X8',
          textosLeidos: [],
          producto: { id: 1, nombre: 'Coca-Cola 2,25 L', tipo: 'NORMAL' as const },
          camposIniciales: { modo: 'PACK' as const, cantidad: '2', costo: '9600', unidadesPorPack: '8' },
          cubierto: false,
          alCambiarProducto: () => {},
          alListo: () => null,
          alCerrar: () => {},
          impuestos,
          ivaInicial: 1050,
          cliente,
        },
      }).body
  const editar = (impuestos: ImpuestosBoleta | null) => texto(html(impuestos))
  /** El IVA elegido en la lista de «IVA de este producto». */
  const marcado = (impuestos: ImpuestosBoleta): string => {
    const lista = /<select[^>]*data-testid="editar-iva"[^>]*>([\s\S]*?)<\/select>/.exec(html(impuestos))![1]
    const elegidas = [...lista.matchAll(/<option[^>]*\sselected=""[^>]*>([\s\S]*?)<\/option>/g)]
    expect(elegidas).toHaveLength(1)
    return texto(elegidas[0][1]).trim()
  }

  it('con «Falta sumar»: IVA de este producto (el propio marcado) y «La boleta va con 21 %.»', () => {
    const t = editar(SUMAR)
    expect(t).toContain('IVA de este producto')
    expect(marcado(SUMAR)).toBe('10,5 %')
    expect(t).toContain('La boleta va con 21 %.')
  })

  it('sin impuestos por sumar (o sin ser el Dueño) no hay IVA de este producto', () => {
    expect(editar(null)).not.toContain('IVA de este producto')
    expect(editar(FINAL)).not.toContain('IVA de este producto')
  })
})
