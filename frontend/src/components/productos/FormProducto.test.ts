// T-DIS-23 (RF-93, RN-21, CP-77; revisión F4 P8): la ficha de producto y el grupo de precio. HTML del servidor
// (svelte/server): la fila «Grupo de precio» no está en pesables ni en precio libre, el Cajero (o la ficha sin
// operador cargado) ve la ficha de solo lectura sin «Guardar» ni costo, y la variante modal (alta desde Compras) no
// tiene grupo. Los flujos de guardar y confirmar van en e2e/productos-grupos.spec.ts.
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import { CAMPOS_VACIOS } from '../../lib/formProducto'
import CabeceraFichaProducto from './CabeceraFichaProducto.svelte'
import CamposFichaProducto from './CamposFichaProducto.svelte'
import FormProducto from './FormProducto.svelte'

// `stores/ruta.svelte` lee `location` al importarse; en el entorno de Node no existe.
vi.hoisted(() => {
  Object.assign(globalThis, { location: { hash: '#/productos/1' } })
})

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const productosApi = { precioSugerido: async () => ({ precioCentavos: 0, margenPb: 0, multiploCentavos: 0 }) } as never
const gruposApi = {} as never
const TIPOS = [
  { id: 'NORMAL', nombre: 'Por unidad' },
  { id: 'PESABLE', nombre: 'Pesable (por kg)' },
  { id: 'PRECIO_LIBRE', nombre: 'Precio libre' },
] as const

const coca = {
  id: 1,
  nombre: 'Coca-Cola 1,5 L Original',
  tipo: 'NORMAL',
  precioVentaCentavos: 250_000,
  costoCentavos: 180_000,
  grupoPrecio: { id: 7, nombre: 'Coca-Cola 1,5 L', cantidadProductos: 3 },
}

// Props de CamposFichaProducto: alta (id null) o ficha de un producto agrupado.
function camposProps(o: { tipo: 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'; soloLectura: boolean; producto?: unknown; id?: number | null }) {
  return {
    campos: { ...CAMPOS_VACIOS, tipo: o.tipo, nombre: 'Coca-Cola 1,5 L Original', costo: '1800', precio: '2500', precioKg: '2500', categoriaId: 1 },
    codigo: '',
    id: o.id === undefined ? null : o.id,
    producto: (o.producto ?? null) as never,
    categorias: [],
    proveedores: [],
    rubro: '',
    productosApi,
    gruposApi,
    tipos: TIPOS,
    verCosto: !o.soloLectura,
    soloLectura: o.soloLectura,
    guardando: false,
    errorContenido: null,
    hayEstadoEAN: false,
    estadoEAN: (() => {}) as never,
    consultarEAN: () => {},
    grupoAlta: null,
    alElegirGrupoAlta: () => {},
    alCambiarGrupo: () => {},
    alErrorGrupo: () => {},
    hermanos: null,
    alGuardarNota: () => {},
    alCambiarActivo: () => {},
    alBorrarErrorContenido: () => {},
  }
}

describe('FormProducto: fila de grupo de precio (RF-93)', () => {
  it('alta de un producto por unidad: ofrece «Sumar a un grupo» (Dueño)', () => {
    const t = texto(render(CamposFichaProducto, { props: camposProps({ tipo: 'NORMAL', soloLectura: false }) }).body)
    expect(t).toContain('Grupo de precio')
    expect(t).toMatch(/Sumar a un grupo/)
  })

  it('pesable: sin fila de grupo', () => {
    const t = texto(render(CamposFichaProducto, { props: camposProps({ tipo: 'PESABLE', soloLectura: false }) }).body)
    expect(t).not.toContain('Grupo de precio')
    expect(t).not.toContain('Sumar a un grupo')
  })

  it('precio libre: sin fila de grupo', () => {
    const t = texto(render(CamposFichaProducto, { props: camposProps({ tipo: 'PRECIO_LIBRE', soloLectura: false }) }).body)
    expect(t).not.toContain('Grupo de precio')
    expect(t).not.toContain('Sumar a un grupo')
  })

  it('un agrupado de la ficha (Dueño) muestra el nombre del grupo y «Sacar del grupo»', () => {
    const t = texto(render(CamposFichaProducto, { props: camposProps({ tipo: 'NORMAL', soloLectura: false, producto: coca, id: 1 }) }).body)
    expect(t).toContain('Coca-Cola 1,5 L')
    expect(t).toContain('3 productos')
    expect(t).toContain('Sacar del grupo')
  })
})

describe('FormProducto: Cajero, solo lectura (RN-21)', () => {
  it('RN-21: el Cajero ve el grupo (nombre y cantidad) sin botones ni costo', () => {
    const h = render(CamposFichaProducto, { props: camposProps({ tipo: 'NORMAL', soloLectura: true, producto: { ...coca, costoCentavos: undefined }, id: 1 }) }).body
    const t = texto(h)
    expect(t).toContain('Coca-Cola 1,5 L')
    expect(t).toContain('3 productos')
    expect(t).not.toContain('Sacar del grupo')
    expect(t).not.toContain('Ver grupo')
    expect(t).not.toContain('Sumar a un grupo')
    expect(t).not.toContain('Costo')
  })

  it('RN-21: la cabecera del Cajero no trae «Guardar»; la del Dueño sí', () => {
    const base = { titulo: 'Coca-Cola 1,5 L Original', id: 1, producto: coca as never, guardando: false, textoVolver: 'Volver', alCerrar: () => {} }
    expect(texto(render(CabeceraFichaProducto, { props: { ...base, soloLectura: true } }).body)).not.toContain('Guardar')
    expect(texto(render(CabeceraFichaProducto, { props: { ...base, soloLectura: false } }).body)).toContain('Guardar')
  })

  it('RN-21: la ficha entera sin operador cargado (rol sin definir) es de solo lectura: sin Guardar, sin costo', () => {
    const t = texto(
      render(FormProducto, {
        props: { productoId: 1, categorias: [], proveedores: [], productosApi, eanApi: {} as never, alAbrir: () => {}, alCerrar: () => {}, variante: 'pagina' as const },
      }).body,
    )
    expect(t).not.toContain('Guardar')
    expect(t).not.toContain('Sumar a un grupo')
    expect(t).not.toContain('Costo')
  })
})

describe('FormProducto: variante modal (alta desde Compras)', () => {
  it('RF-93: sin fila ni selector de grupo de precio, y con su «Guardar»', () => {
    const t = texto(
      render(FormProducto, {
        props: { productoId: null, categorias: [], proveedores: [], productosApi, eanApi: {} as never, alAbrir: () => {}, alCerrar: () => {}, variante: 'modal' as const },
      }).body,
    )
    expect(t).not.toContain('Grupo de precio')
    expect(t).not.toContain('Sumar a un grupo')
    expect(t).toContain('Guardar')
  })
})
