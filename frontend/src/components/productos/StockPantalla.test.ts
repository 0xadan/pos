// Pantalla de stock (RF-19, RN-05, RN-15, RN-21, T-PC6-04). Vitest corre en node: HTML del servidor (render) y
// la lógica pura; los clics y el lector con el modal abierto van en e2e/stock.spec.ts.
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import type { Categoria, ClienteProductos, Rubro } from '../../lib/productosApi'
import { controlaStockAEnviar, vistaFilaStock } from '../../lib/stockFicha'
import { CAMPOS_VACIOS } from '../../lib/formProducto'
import CamposPanelProducto from './CamposPanelProducto.svelte'
import ModalAjustarStock from './ModalAjustarStock.svelte'
import ModalControlStock from './ModalControlStock.svelte'
import RubrosCategorias from './RubrosCategorias.svelte'

// `stores/ruta.svelte` lee `location` al importarse; en el entorno de Node no existe.
vi.hoisted(() => {
  Object.assign(globalThis, { location: { hash: '#/productos/1' } })
})

const noop = () => {}
const txt = (h: string) => h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()

const rubros: Rubro[] = [{ id: 1, nombre: 'Almacén', activo: true }]
const categorias: Categoria[] = [
  { id: 1, rubroId: 1, nombre: 'General', margenObjetivoPb: 3000, activo: true, controlaStock: false },
  { id: 2, rubroId: 1, nombre: 'Fiambrería', margenObjetivoPb: 3000, activo: true, controlaStock: true },
]
function cats(p: { stockActivo: boolean; duenoVerificado: boolean }): string {
  return render(RubrosCategorias, { props: { productosApi: {} as ClienteProductos, rubros, categorias, elegido: 1, alCambiar: async () => {}, ...p } }).body
}

const columna = (h: string): string[] => [...h.matchAll(/<td[^>]*data-testid="cat-stock"[^>]*>([\s\S]*?)<\/td>/g)].map((m) => txt(m[1]))

describe('Categorías: columna y casilla de stock (RF-19, RN-21)', () => {
  it('Dueño verificado con control global: columna Sí/No y la casilla en el formulario', () => {
    const h = cats({ stockActivo: true, duenoVerificado: true })
    expect(h).toContain('data-testid="cat-col-stock"')
    expect([...h.matchAll(/data-testid="cat-controlar"/g)]).toHaveLength(1)
    expect(columna(h)).toEqual(['No', 'Sí'])
    expect(h).toContain('Controla stock')
  })
  it('control global apagado con Dueño verificado: sin columna ni casilla', () => {
    const h = cats({ stockActivo: false, duenoVerificado: true })
    expect(h).not.toContain('cat-stock')
    expect(h).not.toContain('cat-controlar')
    expect(h).not.toContain('cat-col-stock')
  })
  it('Cajero o Dueño sin verificar: columna sí, casilla no', () => {
    const h = cats({ stockActivo: true, duenoVerificado: false })
    expect(h).toContain('data-testid="cat-col-stock"')
    expect(columna(h)).toEqual(['No', 'Sí'])
    expect(h).not.toContain('cat-controlar')
  })
  it('el cuerpo del POST/PUT de categoría solo lleva controla_stock si puede y cambió', () => {
    // Mismos argumentos que arma guardarCategoria: puedeMarcar = control global y Dueño verificado.
    expect(controlaStockAEnviar(false, true, false)).toBeUndefined() // Cajero o Dueño sin verificar
    expect(controlaStockAEnviar(true, true, true)).toBeUndefined() // verificado sin cambiar la casilla
    expect(controlaStockAEnviar(true, true, false)).toBe(true) // verificado que la cambió
    expect({ nombre: 'x', ...(controlaStockAEnviar(false, true, false) === undefined ? {} : { controlaStock: true }) }).not.toHaveProperty('controlaStock')
  })
})

type Vista = ReturnType<typeof vistaFilaStock>
const huevos = { id: 7, nombre: 'Huevos maple x 30', tipo: 'NORMAL', precioVentaCentavos: 100_000, stockMilesimas: 12_000, controlaStock: true }
function fila(vistaStock: Vista, o: { controla?: boolean; esDueno?: boolean; stock?: number } = {}): string {
  const props = {
    campos: { ...CAMPOS_VACIOS, tipo: 'NORMAL' as const, nombre: huevos.nombre, categoriaId: 2 },
    codigo: '', id: 7, producto: { ...huevos, stockMilesimas: o.stock ?? huevos.stockMilesimas, controlaStockEfectivo: o.controla ?? false } as never, categorias, proveedores: [], productosApi: {} as never, gruposApi: {} as never,
    verCosto: false, soloLectura: !vistaStock.casilla, esDueno: o.esDueno ?? false, guardando: false, errorContenido: null, hayEstadoEAN: false,
    estadoEAN: (() => {}) as never, consultarEAN: noop, grupoAlta: null, alElegirGrupoAlta: noop,
    hermanos: null, alGuardarVence: noop, alBorrarErrorContenido: noop, vistaStock, onControlStock: noop,
    onAjustar: noop, altaConStock: false, stockInicial: '', stockMinimo: '', imprimirEtiqueta: false, notaPrecio: '',
    foto: (() => {}) as never, onBaja: noop,
  }
  return render(CamposPanelProducto, { props }).body
}

describe('Ficha: fila de stock', () => {
  const vista = { visible: true, casilla: true, ajustar: true, stock: '12 unidades', porCategoria: false }
  it('stock, aviso y vencimiento en un renglón; abajo, los botones (propuesta 0149)', () => {
    const h = fila(vista, { controla: true })
    expect(txt(h)).toMatch(/Stock y vencimiento Stock 12 .*Avisar en .*Vence el .*Ajustar stock .*Control de stock/)
    expect(txt(h)).not.toContain('entra en Reposición')
    expect(h).toMatch(/data-testid="stock-valor"[^>]*>12</)
    expect(h).toContain('data-testid="stock-ajustar"')
    const m = render(ModalControlStock, { props: { nombre: huevos.nombre, control: 'siempre' as const, categoria: categorias[1], onGuardar: noop, onCerrar: noop } }).body
    expect(m).toContain('stock-controlar-no_controlar')
    expect(m).toContain('stock-controlar-siempre')
    expect(m).toContain('stock-controlar-categoria')
    expect(m).toMatch(/data-testid="stock-controlar-siempre"[^>]*(checked|aria-checked="true")|(checked|aria-checked="true")[^>]*data-testid="stock-controlar-siempre"/)
  })
  const vence = (h: string) => h.match(/<input[^>]*data-testid="prod-vence"[^>]*>/)![0]
  it('sin stock, la fecha de vencimiento queda deshabilitada; con stock o sin control, no (propuesta 0149)', () => {
    expect(vence(fila(vista, { controla: true, stock: 0 }))).toContain(' disabled=""')
    expect(vence(fila(vista, { controla: true, stock: -2000 }))).toContain(' disabled=""')
    expect(vence(fila(vista, { controla: true }))).not.toContain(' disabled=""')
    expect(vence(fila({ ...vista, ajustar: false, stock: null }, { stock: 0 }))).not.toContain(' disabled=""')
  })
  it('RF-19 (T-NUE-137): «Movimientos» solo para el Dueño y si el producto controla stock', () => {
    const h = fila(vista, { controla: true, esDueno: true })
    expect(h).toMatch(/href="#\/productos\/7\/movimientos"[^>]*data-testid="stock-movimientos"|data-testid="stock-movimientos"[^>]*href="#\/productos\/7\/movimientos"/)
    expect(fila(vista, { controla: true })).not.toContain('stock-movimientos')
    expect(fila({ ...vista, ajustar: false, stock: null }, { esDueno: true })).not.toContain('stock-movimientos')
  })
  it('Cajero: el stock con «Cambiar» y «Ajustar» apagados (lámina); sin vista: nada', () => {
    const c = fila({ ...vista, casilla: false, ajustar: false })
    expect(c).toMatch(/\sdisabled=""[^>]*data-testid="stock-ajustar"|data-testid="stock-ajustar"[^>]*\sdisabled=""/)
    expect(c).toMatch(/data-testid="stock-valor"[^>]*>12</)
    expect(fila({ visible: false, casilla: false, ajustar: false, stock: null, porCategoria: false })).not.toContain('fila-stock')
  })
  it('el cuerpo del POST/PUT de producto: sin casilla (Cajero, sin verificar, alta) no lleva controla_stock; el Dueño verificado que cambió la casilla, sí', () => {
    // FormProducto: controlaStockAEnviar(vistaStock.casilla && id !== null && producto !== null, marca, inicial)
    const puede = (casilla: boolean, id: number | null, hayProducto: boolean) => casilla && id !== null && hayProducto
    expect(controlaStockAEnviar(puede(false, 5, true), true, false)).toBeUndefined() // Cajero / Dueño sin verificar
    expect(controlaStockAEnviar(puede(true, null, false), true, false)).toBeUndefined() // alta
    expect(controlaStockAEnviar(puede(true, 5, true), false, false)).toBeUndefined() // sin cambio
    expect(controlaStockAEnviar(puede(true, 5, true), true, false)).toBe(true)
  })
  it('alta de producto (sin id): sin fila de stock ni «Ajustar»', () => {
    const sinVista = vistaFilaStock({ global: true, producto: null, categorias: [], duenoVerificado: true })
    expect(sinVista.visible).toBe(false)
    const h = fila(sinVista)
    expect(h).not.toContain('fila-stock')
    expect(h).not.toContain('stock-ajustar')
    expect(h).not.toContain('stock-cambiar')
  })
})

describe('Modal «Ajustar stock» (RF-19, RN-15)', () => {
  const props = { productoId: 7, nombre: 'Huevos maple x 30', pesable: false, stockActualMilesimas: 10000, releerStock: async () => 0, onCerrar: noop, onHecho: noop }
  it('unidades: título, stock actual, lo contado, sin motivo y botón apagado hasta escribir', () => {
    const h = render(ModalAjustarStock, { props }).body
    const t = txt(h)
    expect(t).toContain('Ajustar el stock')
    expect(t).toContain('Hay ahora')
    expect(h).toMatch(/data-testid="ajustar-stock-actual"[^>]*><span>10</)
    expect(t).toContain('Contaste')
    expect(t).not.toContain('Motivo')
    expect(h).toMatch(/<button[^>]*data-testid="ajustar-stock-confirmar"[^>]*\sdisabled=""|<button[^>]*\sdisabled=""[^>]*data-testid="ajustar-stock-confirmar"/)
    expect(h).not.toContain('ajustar-stock-aviso')
  })
  it('pesable: gramos y stock actual negativo en kg', () => {
    const t = txt(render(ModalAjustarStock, { props: { ...props, pesable: true, stockActualMilesimas: -450 } }).body)
    expect(t).toContain('Contaste (en gramos)')
    expect(t).toContain('−0,450')
    expect(t).toContain('kg')
  })
  it('RN-15: es un diálogo (role="dialog"), que la vista de Productos detecta para ignorar la lectura con error', () => {
    expect(render(ModalAjustarStock, { props }).body).toContain('role="dialog"')
    // Limitación: vitest corre en node (sin DOM) y no se puede disparar la ráfaga con el modal montado; el sonido
    // de error con diálogo abierto lo cubre e2e/stock.spec.ts (si no, queda anotado en 03-implementacion.md).
  })
})
