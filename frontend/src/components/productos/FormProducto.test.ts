// T-DIS-23 (RF-93, RN-21, CP-77; revisión F4 P8): la ficha de producto y el grupo de precio. HTML del servidor
// (svelte/server): la fila «Grupo de precio» no está en pesables ni en precio libre, el Cajero (o la ficha sin
// operador cargado) ve la ficha de solo lectura sin «Guardar» ni costo, y la variante modal (alta desde Compras) no
// tiene grupo. Los flujos de guardar y confirmar van en e2e/productos-grupos.spec.ts.
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import { CAMPOS_VACIOS } from '../../lib/formProducto'
import CamposPanelProducto from './CamposPanelProducto.svelte'
import FormProducto from './FormProducto.svelte'

// `stores/ruta.svelte` lee `location` al importarse; en el entorno de Node no existe.
vi.hoisted(() => {
  Object.assign(globalThis, { location: { hash: '#/productos/1' } })
})

// El rol del operador se cambia por prueba (sin operador cargado, `null`, la ficha es de solo lectura).
const sesion = vi.hoisted(() => ({ rol: null as 'DUENO' | 'CAJERO' | null }))
vi.mock('../../stores/operador.svelte', () => ({
  operador: {
    get estado() {
      return { usuarioId: 1, nombre: 'Prueba', rol: sesion.rol, duenoVerificado: sesion.rol === 'DUENO', carga: 'listo', bloqueoPinHasta: null, sinPermiso: false }
    },
    get duenoVerificado() {
      return sesion.rol === 'DUENO'
    },
  },
}))

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const productosApi = { precioSugerido: async () => ({ precioCentavos: 0, margenPb: 0, multiploCentavos: 0 }) } as never
const gruposApi = {} as never
const coca = {
  id: 1,
  nombre: 'Coca-Cola 1,5 L Original',
  tipo: 'NORMAL',
  precioVentaCentavos: 250_000,
  costoCentavos: 180_000,
  grupoPrecio: { id: 7, nombre: 'Coca-Cola 1,5 L', cantidadProductos: 3 },
}

// Props de CamposPanelProducto: alta (id null) o ficha de un producto agrupado.
function camposProps(o: { tipo: 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'; soloLectura: boolean; producto?: unknown; id?: number | null }) {
  return {
    campos: { ...CAMPOS_VACIOS, tipo: o.tipo, nombre: 'Coca-Cola 1,5 L Original', costo: '1800', precio: '2500', precioKg: '2500', categoriaId: 1 },
    codigo: '',
    id: o.id === undefined ? null : o.id,
    producto: (o.producto ?? null) as never,
    categorias: [],
    proveedores: [],
    productosApi,
    gruposApi,
    verCosto: !o.soloLectura,
    soloLectura: o.soloLectura,
    esDueno: !o.soloLectura,
    guardando: false,
    errorContenido: null,
    hayEstadoEAN: false,
    estadoEAN: (() => {}) as never,
    consultarEAN: () => {},
    grupoAlta: null,
    alElegirGrupoAlta: () => {},
    hermanos: null,
    alGuardarVence: () => {},
    alBorrarErrorContenido: () => {},
    vistaStock: { visible: false, casilla: false, ajustar: false, stock: null, porCategoria: false },
    onControlStock: () => {},
    onAjustar: () => {},
    altaConStock: false,
    stockInicial: '',
    notaInicial: '',
    stockMinimo: '',
    imprimirEtiqueta: false,
    notaPrecio: '',
    foto: (() => {}) as never,
    onBaja: () => {},
  }
}

const ficha = (o: Parameters<typeof camposProps>[0]) => render(CamposPanelProducto, { props: camposProps(o) }).body
const entera = (productoId: number | null, variante: 'panel' | 'modal') =>
  render(FormProducto, { props: { productoId, categorias: [], proveedores: [], productosApi, eanApi: {} as never, alAbrir: () => {}, alCerrar: () => {}, variante } }).body

describe('FormProducto: fila de grupo de precio (RF-93)', () => {
  it('alta de un producto por unidad: ofrece buscar o crear el grupo (Dueño)', () => {
    const h = ficha({ tipo: 'NORMAL', soloLectura: false })
    expect(texto(h)).toContain('Grupo de precio')
    expect(h).toContain('grupo-buscar')
  })

  it('pesable: sin fila de grupo', () => {
    const h = ficha({ tipo: 'PESABLE', soloLectura: false })
    expect(texto(h)).not.toContain('Grupo de precio')
    expect(h).not.toContain('grupo-buscar')
  })

  it('precio libre: sin fila de grupo', () => {
    const h = ficha({ tipo: 'PRECIO_LIBRE', soloLectura: false })
    expect(texto(h)).not.toContain('Grupo de precio')
    expect(h).not.toContain('grupo-buscar')
  })

  it('un agrupado de la ficha (Dueño) muestra el nombre del grupo y «Ver grupo» (se saca desde la ficha del grupo)', () => {
    const t = texto(ficha({ tipo: 'NORMAL', soloLectura: false, producto: coca, id: 1 }))
    expect(t).toContain('Coca-Cola 1,5 L')
    expect(t).toContain('3 productos')
    expect(t).toContain('Ver grupo')
    expect(t).not.toContain('Sacar del grupo')
  })
})

/** La única mención de «Costo» que ve el Cajero es la pestaña apagada del historial (RN-24); se saca para mirar el resto. */
function sinPestanaCosto(h: string): string {
  const apagada = /<button(?=[^>]*\sdisabled="")[^>]*>(?:(?!<\/button>)[\s\S])*?Costo(?:(?!<\/button>)[\s\S])*?<\/button>/g
  expect(h.match(apagada)).not.toBeNull()
  return texto(h.replace(apagada, ''))
}

describe('FormProducto: Cajero, solo lectura (RN-21)', () => {
  it('RN-21: el Cajero ve el grupo (nombre y cantidad) con «Ver grupo» apagado y sin costo', () => {
    const h = ficha({ tipo: 'NORMAL', soloLectura: true, producto: { ...coca, costoCentavos: undefined }, id: 1 })
    const t = texto(h)
    expect(t).toContain('Coca-Cola 1,5 L')
    expect(t).toContain('3 productos')
    expect(t).not.toContain('Sacar del grupo')
    expect(sinPestanaCosto(h)).not.toContain('Costo')
  })

  it('RN-21: la cabecera del Cajero no trae «Guardar» de la ficha; la del Dueño sí', () => {
    sesion.rol = 'CAJERO'
    const cajero = entera(1, 'panel')
    expect(cajero).not.toContain('type="submit"')
    // Propuesta 0143: el vencimiento es una fecha; el Cajero la guarda con su propio botón.
    expect(texto(cajero)).toContain('Guardar la fecha')
    sesion.rol = 'DUENO'
    const dueno = entera(1, 'panel')
    expect(dueno).toContain('type="submit"')
    expect(texto(dueno)).not.toContain('Guardar la fecha')
    sesion.rol = null
  })

  it('RN-21: la ficha entera sin operador cargado (rol sin definir) es de solo lectura: sin guardar la ficha, sin costo', () => {
    const h = entera(1, 'panel')
    expect(h).not.toContain('type="submit"')
    expect(h).not.toContain('grupo-buscar')
    expect(sinPestanaCosto(h)).not.toContain('Costo')
  })
})

describe('FormProducto: variante modal (alta desde Compras)', () => {
  it('RF-93: sin fila ni selector de grupo de precio, y con su «Guardar»', () => {
    const t = texto(entera(null, 'modal'))
    expect(t).not.toContain('Grupo de precio')
    expect(t).not.toContain('Sumar a un grupo')
    expect(t).toContain('Guardar')
  })
})

// U-094: «Falta la categoría.» salía arriba de la ficha, sin marcar el campo.
describe('el campo que falta se marca ahí (U-094)', () => {
  const conFalta = (campo: 'nombre' | 'categoria' | 'precio', texto: string) =>
    render(CamposPanelProducto, { props: { ...camposProps({ tipo: 'NORMAL', soloLectura: false }), falta: { campo, texto } } }).body

  it.each([
    ['nombre', 'Falta el nombre.', 'prod-nombre'],
    ['categoria', 'Falta la categoría.', 'prod-categoria'],
    ['precio', 'Ingresá el precio.', 'prod-precio'],
  ] as const)('%s: el texto va debajo de su campo', (campo, mensaje, id) => {
    const h = conFalta(campo, mensaje)
    expect(h).toContain(`id="${id}-error"`)
    expect(texto(h)).toContain(mensaje)
  })

  it('sin nada que falte no hay errores', () => {
    expect(ficha({ tipo: 'NORMAL', soloLectura: false })).not.toMatch(/id="prod-(nombre|categoria|precio)-error"/)
  })
})

// 0159 punto 5 (U-094) y 0161 puntos 16 y 17 (U-130, U-103).
describe('Alta y ficha: textos y orden', () => {
  it('el alta dice que también falta la categoría', () => {
    sesion.rol = 'DUENO'
    const h = render(FormProducto, { props: { productoId: null, categorias: [], proveedores: [], productosApi, eanApi: {} as never, alAbrir: () => {}, alCerrar: () => {}, variante: 'panel' as const } as never }).body
    expect(texto(h)).toContain('Completá el nombre, el precio y la categoría para guardarlo.')
  })
  const orden = (h: string, ...marcas: string[]): number[] => marcas.map((m) => h.indexOf(m))
  const creciente = (p: number[]): boolean => p.every((x, i) => x >= 0 && (i === 0 || x > p[i - 1]))
  it('en la ficha, Datos, Stock y vencimiento y Códigos; el grupo de precio después del costo, como en el alta', () => {
    const h = render(CamposPanelProducto, { props: camposProps({ tipo: 'NORMAL', soloLectura: false, producto: coca, id: 1 }) as never }).body
    expect(creciente(orden(h, '>Datos<', '>Vencimiento<', '>Códigos de barras<'))).toBe(true)
    expect(creciente(orden(h, 'id="prod-costo"', 'data-testid="grupo-precio-bloque"'))).toBe(true)
  })
  it('el alta deja los códigos antes del stock (ahí se escanea primero)', () => {
    const h = render(CamposPanelProducto, { props: camposProps({ tipo: 'NORMAL', soloLectura: false }) as never }).body
    expect(creciente(orden(h, '>Datos<', '>Códigos de barras<', '>Vencimiento<'))).toBe(true)
  })
})
