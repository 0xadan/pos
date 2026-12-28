import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import { textoRespuestaPerdida } from './aumento'
import { diferenciaPorPack } from './compra'
import { textoMargenFicha } from './grupoPrecio'
import { seguirNombre } from './productosVista'
import { conDemora } from './conDemora'
import { CAMPOS_VACIOS } from './formProducto'
import BloquePrecioProducto from '../components/productos/BloquePrecioProducto.svelte'
import fichaGrupo from '../components/productos/FichaGrupoPrecio.svelte?raw'
import grupoNuevo from '../components/productos/ModalGrupoNuevo.svelte?raw'
import productos from '../views/Productos.svelte?raw'
import lista from '../components/productos/ListaProductos.svelte?raw'
import compra from '../components/compras/FormCompra.svelte?raw'
import panel from '../components/carteles/PanelCartel.svelte?raw'
import carteles from '../components/etiquetas/PestanaCarteles.svelte?raw'
import oferta from '../components/ofertas/FichaOferta.svelte?raw'

describe('margen de un grupo (F-031)', () => {
  it('la ficha redondea como la lista, y sin repetir el signo al lado de «Perdés»', () => {
    expect(textoMargenFicha(-125)).toBe(' (1,3 %)')
    expect(textoMargenFicha(1250)).toBe(' (12,5 %)')
    expect(textoMargenFicha(null)).toBe('')
    expect(fichaGrupo).toContain('textoMargenFicha(margenPb)')
    expect(grupoNuevo).toContain('textoMargenFicha(')
  })
  // RF-40: el porcentaje ya está en el campo «Ganancia» de al lado: la línea dice solo la plata.
  it('en un producto suelto, «Perdés $50»', () => {
    const props = { campos: { ...CAMPOS_VACIOS, tipo: 'NORMAL', costo: '500', precio: '450', categoriaId: 1 }, categorias: [], productosApi: {}, verCosto: true, existente: false }
    const h = render(BloquePrecioProducto, { props: props as never }).body
    const t = h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/&nbsp;/g, ' ').replace(/\s+/g, ' ')
    expect(t).toMatch(/Perdés \$50(?! \()/)
  })
})

describe('título del historial de precios (F-032)', () => {
  it('la respuesta del producto anterior se descarta', async () => {
    const soltar: ((p: { nombre: string }) => void)[] = []
    const ver = () => new Promise<{ nombre: string }>((r) => soltar.push(r))
    const poner = vi.fn()
    seguirNombre(ver, 1, poner)()
    seguirNombre(ver, 2, poner)
    soltar[1]({ nombre: 'Yerba' })
    soltar[0]({ nombre: 'Azúcar' })
    await Promise.resolve()
    expect(poner.mock.calls.map((c) => c[0])).toEqual(['', '', 'Yerba'])
    expect(productos).toContain('seguirNombre(')
  })
})

describe('aumento con respuesta perdida (F-033)', () => {
  it('dice que pudo haber entrado; los demás errores, como siempre', () => {
    expect(textoRespuestaPerdida(new ErrorApi('sin_conexion', 'Sin conexión.', 0))).toBe('No llegó la respuesta: el aumento pudo haber entrado. Mirá los precios antes de repetirlo.')
    expect(textoRespuestaPerdida(new ErrorApi('nada_para_aumentar', 'x', 400))).toBeNull()
  })
})

describe('ficha de oferta que se dejó (F-034)', () => {
  it('lo que contesta tarde no toca la ficha', () => {
    expect(oferta).toContain('if (mia !== cargaSeq) return alCambiar?.()')
    expect(oferta).toMatch(/onDestroy\(\(\) => \{\s*cargaSeq\+\+/)
  })
})

describe('carteles cortados (F-035)', () => {
  it('los que salieron se destildan sin borrar el aviso', () => {
    expect(panel).toContain('destildarSalidos()')
    expect(carteles).toContain('alSalir={')
  })
})

describe('compra por pack (F-042)', () => {
  const linea = (packs: number, costoPack: number, unidades: number, unitario: number) =>
    ({ modo: 'PACK', packs, costoPackCentavos: costoPack, unidadesPorPack: unidades, costoUnitarioCentavos: unitario, cantidadMilesimas: packs * unidades * 1000 }) as never
  it('3 packs de 12 a $1.000 suman $2.999,88 y no $3.000', () => {
    expect(diferenciaPorPack({ lineas: [linea(3, 100_000, 12, 8_333)] } as never)).toEqual({ sumanCentavos: 299_988, porPackCentavos: 300_000 })
    expect(diferenciaPorPack({ lineas: [linea(3, 120_000, 12, 10_000)] } as never)).toBeNull()
    expect(compra).toContain('data-testid="compra-diferencia-pack"')
  })
})

describe('buscador de Productos (F-049)', () => {
  it('pide una sola vez, 250 ms después de la última letra', () => {
    vi.useFakeTimers()
    const f = vi.fn()
    const d = conDemora(f, 250)
    d.pedir()
    vi.advanceTimersByTime(200)
    d.pedir()
    vi.advanceTimersByTime(249)
    expect(f).not.toHaveBeenCalled()
    vi.advanceTimersByTime(1)
    expect(f).toHaveBeenCalledTimes(1)
    d.pedir()
    d.ya()
    expect(f).toHaveBeenCalledTimes(2)
    d.ya() // sin nada pendiente no repite
    d.pedir()
    d.cancelar()
    vi.advanceTimersByTime(500)
    expect(f).toHaveBeenCalledTimes(2)
    vi.useRealTimers()
    expect(lista).toContain('conDemora(')
  })
})
