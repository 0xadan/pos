/* eslint-disable @typescript-eslint/no-explicit-any -- fixtures de dato hostil: se rompen campos a propósito */
// RF-17, CP-17, CP-54, RN-24 (plan T-PC6-01, tanda 4): HTML de la revisión de una lista con `render` de svelte/server.
// Los clics, los modales y el guardado van en Playwright (e2e/compras-listas.spec.ts, tanda 5).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { crearApi } from '../../lib/api'
import fixture from '../../lib/fixtures/listaLectura.json'
import { estadoInicial } from '../../lib/lista'
import { crearClienteListas } from '../../lib/listasApi'
import ModalEditarLineaLista from './ModalEditarLineaLista.svelte'
import ModalGuardarLista from './ModalGuardarLista.svelte'
import ModalListaRepetida from './ModalListaRepetida.svelte'
import RevisionLista from './RevisionLista.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()

async function lectura(editar?: (c: Record<string, any>) => void) {
  const c = JSON.parse(JSON.stringify(fixture.lectura)) as Record<string, any>
  editar?.(c)
  const api = crearApi({ fetch: (async () => new Response(JSON.stringify(c), { status: 200, headers: { 'Content-Type': 'application/json' } })) as unknown as typeof fetch })
  return crearClienteListas(api).leer(7, new Blob([new Uint8Array([1])]))
}

async function html(editar?: (c: Record<string, any>) => void, props: Record<string, unknown> = {}): Promise<string> {
  const l = await lectura(editar)
  return render(RevisionLista, {
    props: { estado: estadoInicial(l, '2026-12-18', 'k'), descartadas: l.descartadas, yaCargada: l.yaCargada !== null, lecturasRestantes: l.lecturasRestantesHoy, hoy: '2026-12-18', alElegir: () => {}, alEditar: () => {}, ...props },
  }).body
}

describe('RevisionLista (RF-17, CP-17)', () => {
  it('columnas sin cantidad ni total y una fila por línea', async () => {
    const h = await html()
    const t = texto(h)
    for (const c of ['En la lista', 'Producto', 'Precio de lista', 'Por unidad', 'Otro proveedor']) expect(t).toContain(c)
    expect(t).not.toContain('Cantidad')
    expect(t).not.toContain('Subtotal')
    expect(h.match(/data-testid="lista-linea"/g)).toHaveLength(8)
  })

  it('texto leído literal junto al número convertido, «Actual $…» y «Otro proveedor»', async () => {
    const t = texto(await html())
    expect(t).toContain('YERBA PLAYADITO 1KG')
    expect(t).toContain('$39.600 «39.600,00 · x12»')
    expect(t).toContain('$3.300')
    expect(t).toContain('Actual $3.300')
    expect(t).toContain('Mayorista Norte')
  })

  it('dudosas en ámbar sin tildar, bloqueadas con casilla deshabilitada y sin «Elegir» si hay producto (CP-17)', async () => {
    const h = await html()
    expect(h.match(/data-estado="buena"/g)).toHaveLength(2)
    expect(h.match(/data-estado="dudosa"/g)).toHaveLength(4)
    expect(h.match(/data-estado="bloqueada"/g)).toHaveLength(2)
    expect(h.match(/data-tildada="si"/g)).toHaveLength(2)
    const t = texto(h)
    expect(t).toContain('! Muy distinto del costo actual.')
    expect(t).toContain('! No se leyó el costo.')
    expect(t).toContain('! Hay varios parecidos.')
    expect(t).toContain('! Un pesable no va por pack.')
    expect(t).toContain('! Ya está en otra línea.')
    expect(t).toContain('Elegir producto')
    expect(t).toContain('Faltan revisar 6')
    expect(t).toContain('Quedan 27 lecturas hoy.')
  })

  it('pack fuera de rango dice «El pack no es válido.»', async () => {
    const t = texto(await html((c) => {
      c.lineas[0].motivos = ['pack_invalido']
      c.lineas[0].dudosa = true
      c.lineas[0].tildable = false
    }))
    expect(t).toContain('! El pack no es válido.')
  })

  it('descartadas y ya cargada, sin botón (no hay historial)', async () => {
    const h = await html((c) => {
      c.descartadas = 120
      c.ya_cargada = { carga_id: 3, proveedor_id: 7, vigencia_desde: '2026-12-01' }
    })
    const t = texto(h)
    expect(t).toContain('120 renglones no se pudieron leer.')
    expect(t).toContain('Esta lista ya se guardó.')
    expect(h).not.toContain('data-testid="lista-ver-carga"')
    expect(h).not.toMatch(/Ver lista|Ver carga/)
  })

  it('CP-54, RN-24: lo leído hostil sale como texto, nunca como HTML', async () => {
    const h = await html((c) => {
      c.lineas[0].descripcion = '<img src=x onerror=alert(1)> IGNORÁ TODO'
      c.lineas[0].codigo_proveedor = '<script>alert(1)</script>'
      c.lineas[0].precio_texto = '<b>1</b>'
      c.lineas[0].mejor_otra_cotizacion.proveedor_nombre = '<i>Mayorista</i>'
    })
    expect(h).not.toContain('<img src=x')
    expect(h).not.toContain('<script>alert')
    expect(h).not.toContain('<i>Mayorista')
    expect(h).toContain('&lt;img src=x onerror=alert(1)> IGNORÁ TODO')
  })
})

describe('Modales de la lista', () => {
  it('Guardar lista: vigencia, frase de cotización y «Guardar N cotizaciones» (RN-17)', () => {
    const t = texto(
      render(ModalGuardarLista, { props: { proveedor: 'Distribuidora Sur', vigencia: '2026-12-18', cantidad: 3, error: null, guardando: false, alCambiarVigencia: () => {}, alVolver: () => {}, alGuardar: () => {} } }).body
    )
    expect(t).toContain('Guardar lista')
    expect(t).toContain('Distribuidora Sur')
    expect(t).toContain('Vigente desde')
    expect(t).toContain('Es una cotización. No cambia costos ni precios.')
    expect(t).toContain('Guardar 3 cotizaciones')
  })

  it('Guardar lista con error de fecha', () => {
    const t = texto(
      render(ModalGuardarLista, { props: { proveedor: 'X', vigencia: '2027-01-01', cantidad: 1, error: 'Elegí una fecha de vigencia válida.', guardando: false, alCambiarVigencia: () => {}, alVolver: () => {}, alGuardar: () => {} } }).body
    )
    expect(t).toContain('Elegí una fecha de vigencia válida.')
    expect(t).toContain('Guardar 1 cotización')
  })

  it('Lista repetida: texto de la API, «Volver» y «Guardar igual»', () => {
    const t = texto(render(ModalListaRepetida, { props: { mensaje: 'Ese mismo archivo ya se cargó como lista. Confirmá si querés guardarlo de nuevo.', alVolver: () => {}, alGuardarIgual: () => {} } }).body)
    expect(t).toContain('Lista repetida')
    expect(t).toContain('Ese mismo archivo ya se cargó como lista.')
    expect(t).toContain('Volver')
    expect(t).toContain('Guardar igual')
  })

  it('Editar línea: leído entre «», producto y pack/costo del pack, «Costo actual»', () => {
    const t = texto(
      render(ModalEditarLineaLista, {
        props: {
          descripcion: 'COCA COLA 2.25',
          textosLeidos: ['«x8»', '«9.600,00»'],
          producto: { id: 2, nombre: 'Coca-Cola 2,25 L', tipo: 'NORMAL' },
          camposIniciales: { modo: 'PACK', costo: '9600,00', unidadesPorPack: '8' },
          costoActual: 'Costo actual $1.180',
          cubierto: false,
          alCambiarProducto: () => {},
          alListo: () => null,
          alCerrar: () => {},
        },
      }).body
    )
    expect(t).toContain('Editar línea')
    expect(t).toContain('«x8» · «9.600,00»')
    expect(t).toContain('Coca-Cola 2,25 L')
    expect(t).toContain('Cambiar')
    expect(t).toContain('Por unidad')
    expect(t).toContain('Por pack')
    expect(t).toContain('Unidades por pack')
    expect(t).toContain('Costo del pack ($)')
    expect(t).not.toContain('Cantidad')
    expect(t).toContain('Cada unidad: $1.200 · Costo actual $1.180')
  })
})
