// RF-92, CP-75 (T-PC6-20, tanda 4b): HTML inicial de la franja «Impuestos de la boleta», el modal que la cambia, «Editar
// línea» con el IVA del producto y «Cómo pasa los precios» del proveedor, con `render` de svelte/server. Los flujos
// (aplicar, recordar, boleta leída, Cajero) van en Playwright (e2e/costo-impuestos.spec.ts).
import { readFileSync } from 'node:fs'
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import type { ClienteCostoImpuestos } from '../../lib/costoImpuestos'
import type { ImpuestosBoleta } from '../../lib/impuestosBoleta'
import type { ClienteProveedoresABM } from '../../lib/proveedores'
import ModalEditarLineaBoleta from '../compras/ModalEditarLineaBoleta.svelte'
import ModalProveedor from '../compras/ModalProveedor.svelte'
import FranjaImpuestos from './FranjaImpuestos.svelte'
import ModalImpuestosBoleta from './ModalImpuestosBoleta.svelte'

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
  const franja = (impuestos: ImpuestosBoleta, calculo: Calculo = inactivo, preferencia: { costoSinImpuestos: boolean; ivaPb: number; otrosImpuestosPb: number } | null = null) =>
    texto(render(FranjaImpuestos, { props: { impuestos, preferencia, proveedor: 'Distribuidora Sur', calculo, alCambiar: () => {}, alReintentar: () => {} } }).body)

  it('por defecto: «Ya es el precio final» y «Cambiar»', () => {
    const t = franja(FINAL)
    expect(t).toContain('Impuestos de la boleta')
    expect(t).toContain('Ya es el precio final. No se suma nada.')
    expect(t).toContain('Cambiar')
  })

  it('sumando y recordado para el proveedor', () => {
    expect(franja(SUMAR, inactivo, { costoSinImpuestos: true, ivaPb: 2100, otrosImpuestosPb: 300 })).toContain(
      'Falta sumar impuestos: IVA 21 % y otros impuestos 3 %. Recordado para Distribuidora Sur.',
    )
  })

  it('con el cálculo en error lo dice con palabras y ofrece «Reintentar»', () => {
    const t = franja(SUMAR, { fase: 'error', mensaje: 'El costo con impuestos es demasiado alto.' })
    expect(t).toContain('✕ El costo con impuestos es demasiado alto.')
    expect(t).toContain('Reintentar')
    expect(franja(SUMAR, { fase: 'calculando', mensaje: null })).toContain('Calculando…')
  })
})

describe('ModalImpuestosBoleta (RF-92)', () => {
  const modal = (inicial: ImpuestosBoleta, proveedor: string | null, n = 7) =>
    render(ModalImpuestosBoleta, {
      props: {
        inicial,
        proveedor,
        productos: Array.from({ length: n }, (_, i) => ({ nombre: `Producto ${i + 1}`, netoCentavos: 120_000, ivaPropioPb: null })),
        cliente,
        alAplicar: () => {},
        alCerrar: () => {},
      },
    }).body

  it('sumando: alcance, tarjetas, IVA, otros, «Recordarlo para …» y «Aplicar a la boleta»', () => {
    const h = modal(SUMAR, 'Distribuidora Sur')
    const t = texto(h)
    expect(t).toContain('Impuestos de la boleta')
    expect(t).toContain('Vale para los 7 productos. El IVA se puede cambiar en cada uno.')
    expect(t).toContain('Falta sumar impuestos')
    expect(t).toContain('Ya es el precio final')
    expect(t).toContain('Otros impuestos')
    expect(t).toContain('Recordarlo para Distribuidora Sur')
    expect(t).toContain('Aplicar a la boleta')
    expect(t).toContain('y 4 productos más')
    expect(h).not.toMatch(/data-testid="impuestos-aplicar"[^>]*disabled/)
  })

  it('«Ya es el precio final»: sin IVA ni adelanto, y la leyenda de los costos como están', () => {
    const t = texto(modal(FINAL, 'Distribuidora Sur'))
    expect(t).toContain('Los costos se guardan como están en la boleta.')
    expect(t).not.toContain('Otros impuestos')
  })

  it('sin proveedor no hay casilla de recordar', () => {
    expect(texto(modal(SUMAR, null))).not.toContain('Recordarlo para')
  })

  it('otros impuestos de 120 %: mensaje y «Aplicar» apagado', () => {
    const h = modal({ ...SUMAR, otros: '120' }, 'Sur')
    expect(texto(h)).toContain('✕ Los otros impuestos van de 0 a 100 %.')
    expect(h).toMatch(/data-testid="impuestos-aplicar"[^>]*disabled|disabled[^>]*data-testid="impuestos-aplicar"/)
  })
})

describe('ModalEditarLineaBoleta con impuestos (RF-92)', () => {
  const editar = (impuestos: ImpuestosBoleta | null) =>
    texto(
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
      }).body,
    )

  it('con «Falta sumar»: IVA de este producto (el propio marcado) y «La boleta va con 21 %.»', () => {
    const t = editar(SUMAR)
    expect(t).toContain('IVA de este producto')
    expect(t).toContain('✓ 10,5 %')
    expect(t).toContain('La boleta va con 21 %.')
  })

  it('sin impuestos por sumar (o sin ser el Dueño) no hay IVA de este producto', () => {
    expect(editar(null)).not.toContain('IVA de este producto')
    expect(editar(FINAL)).not.toContain('IVA de este producto')
  })
})

describe('ModalProveedor: «Cómo pasa los precios» (RF-92)', () => {
  const api = {} as ClienteProveedoresABM
  const proveedor = (impuestos?: { costoSinImpuestos: boolean; ivaPb: number; otrosImpuestosPb: number }) =>
    render(ModalProveedor, {
      props: { id: 3, datos: { nombre: 'Distribuidora Sur', cuit: null, telefono: null, contacto: null, diasVisita: null, notas: null, impuestos }, proveedoresApi: api, alGuardar: () => {}, alCerrar: () => {} },
    }).body

  it('sin dato guardado: «Ya es el precio final», con la nota y «Guardar» activo', () => {
    const h = proveedor()
    const t = texto(h)
    expect(t).toContain('Cómo pasa los precios')
    expect(t).toContain('Se usa al cargar sus compras.')
    expect(t).toContain('✓ Ya es el precio final')
    expect(h).not.toMatch(/<button[^>]*type="submit"[^>]*disabled/)
  })

  it('con lo guardado (falta sumar, 10,5 % y 3 %) arranca así', () => {
    const t = texto(proveedor({ costoSinImpuestos: true, ivaPb: 1050, otrosImpuestosPb: 300 }))
    expect(t).toContain('✓ Falta sumar impuestos')
    expect(t).toContain('✓ 10,5 %')
  })
})

// Sin DOM en Vitest: se comprueba que Esc de este modal va en captura y corta la propagación, como ModalCostoImpuestos
// (si no, también cerraría la compra o la revisión de abajo); el cierre real va en e2e.
describe('Esc de los modales de impuestos (RF-92)', () => {
  it.each(['ModalImpuestosBoleta', 'ModalCostoImpuestos'])('%s escucha Esc en captura y frena la propagación', (nombre) => {
    const src = readFileSync(`src/components/costo/${nombre}.svelte`, 'utf8')
    expect(src).toContain('onkeydowncapture={alTeclear}')
    expect(src).toContain('ev.stopImmediatePropagation()')
  })
})
