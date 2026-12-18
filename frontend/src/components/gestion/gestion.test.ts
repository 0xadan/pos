// T-DIS-06 tanda 0 (relevamiento §(a) y §(c); guía §2.1 y §3; HU-04, RNF-10): piezas del marco de gestión.
// HTML inicial con `render` de svelte/server (como ExportarPLU.test.ts); los clics y la navegación van en
// Playwright (e2e/gestion-marco.spec.ts).
import { createRawSnippet } from 'svelte'
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { SECCIONES_CONFIGURACION, hrefSeccionConfiguracion } from '../../lib/gestion'
import AvisoGestion from './AvisoGestion.svelte'
import BarraGestion from './BarraGestion.svelte'
import Buscador from './Buscador.svelte'
import CabeceraGestion from './CabeceraGestion.svelte'
import CampoGestion from './CampoGestion.svelte'
import Chips from './Chips.svelte'
import Desplegable from './Desplegable.svelte'
import EstadoVacio from './EstadoVacio.svelte'
import FilaGestion from './FilaGestion.svelte'
import Insignia from './Insignia.svelte'
import SubNavegacion from './SubNavegacion.svelte'
import TablaGestion from './TablaGestion.svelte'
import TarjetaResumen from './TarjetaResumen.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const fragmento = (html: string) => createRawSnippet(() => ({ render: () => html }))

describe('BarraGestion', () => {
  it('«Volver a la caja», las pantallas en tres grupos y «Sesión: Dueño»; la activa con aria-current', () => {
    const h = render(BarraGestion, { props: { activa: 'clientes', contadores: { cobros: 0, facturacion: 0, ofertas: 0, pagos: 0 } } }).body
    expect(texto(h)).toBe(
      'Volver a la caja Día a día Productos Clientes Ofertas Etiquetas y carteles Compras Plata y facturas Cobros recibidos Facturación pendiente Conciliación Dueño Informes Asistente Control Configuración Sesión: Dueño',
    )
    expect(h).toContain('href="#/"')
    const activos = [...h.matchAll(/<a[^>]*aria-current="page"[^>]*>/g)]
    expect(activos).toHaveLength(1)
    expect(activos[0][0]).toContain('href="#/clientes"')
    expect(activos[0][0]).toContain('bg-superficie')
    expect(activos[0][0]).toContain('text-marca')
  })

  // T-PC5-01, CP-60: el contador de Ofertas es ámbar, como Facturación pendiente.
  it('contador de Ofertas en ámbar (ofertas bajo el piso); con 0 no se ve', () => {
    const h = render(BarraGestion, { props: { activa: 'productos', contadores: { cobros: 0, facturacion: 0, ofertas: 1, pagos: 0 } } }).body
    const of = h.match(/<span[^>]*data-testid="contador-nav-ofertas"[^>]*>(\d+)<\/span>/)
    expect(of?.[1]).toBe('1')
    expect(of?.[0]).toContain('bg-aviso-fondo')
    const sin = render(BarraGestion, { props: { activa: 'productos', contadores: { cobros: 0, facturacion: 0, ofertas: 0, pagos: 0 } } }).body
    expect(sin).not.toContain('contador-nav-ofertas')
  })

  it('RF-43: el contador de Compras (pagos por vencer) es ámbar y con 0 no se ve', () => {
    const h = render(BarraGestion, { props: { activa: 'productos', contadores: { cobros: 0, facturacion: 0, ofertas: 0, pagos: 3 } } }).body
    expect(h).toMatch(/data-testid="contador-nav-compras"[^>]*bg-aviso-fondo[^>]*>3</)
    const sin = render(BarraGestion, { props: { activa: 'productos', contadores: { cobros: 0, facturacion: 0, ofertas: 0, pagos: 0 } } }).body
    expect(sin).not.toContain('contador-nav-compras')
  })

  it('contadores: azul en Cobros recibidos, ámbar en Facturación pendiente; con 0 no se ven', () => {
    const h = render(BarraGestion, { props: { activa: 'productos', contadores: { cobros: 2, facturacion: 3, ofertas: 0, pagos: 0 } } }).body
    const cobros = h.match(/<span[^>]*data-testid="contador-nav-cobros-recibidos"[^>]*>(\d+)<\/span>/)
    const fact = h.match(/<span[^>]*data-testid="contador-nav-facturacion-pendiente"[^>]*>(\d+)<\/span>/)
    expect(cobros?.[1]).toBe('2')
    expect(cobros?.[0]).toContain('bg-info-fondo')
    expect(fact?.[1]).toBe('3')
    expect(fact?.[0]).toContain('bg-aviso-fondo')
    const sin = render(BarraGestion, { props: { activa: 'productos', contadores: { cobros: 0, facturacion: 1, ofertas: 0, pagos: 0 } } }).body
    expect(sin).not.toContain('contador-nav-cobros-recibidos')
    expect(sin).toContain('contador-nav-facturacion-pendiente')
  })
})

describe('CabeceraGestion', () => {
  it('h1 con subtítulo', () => {
    const h = render(CabeceraGestion, { props: { titulo: 'Productos', subtitulo: '4.012 productos' } }).body
    expect(h).toMatch(/<h1[^>]*>Productos<\/h1>/)
    expect(texto(h)).toBe('Productos 4.012 productos')
  })
  it('miga: enlaces en los pasos anteriores y el último como página actual', () => {
    const h = render(CabeceraGestion, {
      props: { titulo: 'Categorías y rubros', miga: [{ texto: 'Productos', href: '#/productos' }, { texto: 'Categorías y rubros' }] },
    }).body
    expect(texto(h)).toBe('Categorías y rubros Productos › Categorías y rubros')
    expect(h).toMatch(/<a[^>]*href="#\/productos"[^>]*>Productos<\/a>/)
    expect(h).toMatch(/aria-current="page"[^>]*>Categorías y rubros</)
  })
  it('miga: «Productos › Ficha» con espacio a los dos lados del separador (integración)', () => {
    const h = render(CabeceraGestion, { props: { titulo: 'Leche', miga: [{ texto: 'Productos', href: '#/productos' }, { texto: 'Ficha' }] } }).body
    // Un espacio duro antes de «›» (Svelte recorta el común) y uno solo después (el blanco entre los bloques).
    const sep = h.replace(/<!--[^>]*-->/g, '').match(/<span aria-hidden="true">([^<]*)<\/span>(\s*)</)
    expect(sep?.[1]).toMatch(/^(&nbsp;|\u00a0)›$/)
    expect(sep?.[2]).toBe(' ')
  })
})

describe('Compartidos de gestión (integración T-DIS-06)', () => {
  it('BarraGestion: el ítem activo con contador no se corta (dos renglones, sin truncate)', () => {
    const h = render(BarraGestion, { props: { activa: 'facturacion-pendiente', contadores: { cobros: 0, facturacion: 2, ofertas: 0, pagos: 0 } } }).body
    const activo = h.match(/<a[^>]*aria-current="page"[^>]*>[\s\S]*?<\/a>/)?.[0] ?? ''
    expect(activo).toContain('Facturación pendiente')
    expect(activo).not.toContain('truncate')
  })
  it('Buscador: 54 de alto e inválido con aria-invalid y la clase propia', () => {
    const ok = render(Buscador, { props: { valor: '' } }).body
    expect(ok).toContain('h-[3.375em]')
    expect(ok).not.toContain('aria-invalid="true"')
    const mal = render(Buscador, { props: { valor: '779', invalido: true } }).body
    expect(mal).toContain('aria-invalid="true"')
    expect(mal).toContain('buscador-invalido')
  })
  it('FilaGestion: 57 de alto (56 + la línea)', () => {
    const h = render(FilaGestion, { props: { columnas: 'grid-cols-[1fr]', children: fragmento('<span>a</span>') } }).body
    expect(h).toContain('min-h-[3.5625em]')
  })
  it('AvisoGestion de un renglón: relleno 0 8 0 12 y texto 15 en negrita', () => {
    const h = render(AvisoGestion, { props: { tono: 'error', texto: 'Ese código no existe.' } }).body
    expect(h).toContain('pl-[0.75em]')
    expect(h).toContain('pr-[0.5em]')
    expect(h).toMatch(/<b[^>]*text-\[0\.9375em\][^>]*>Ese código no existe\.<\/b>/)
  })
  it('EstadoVacio: el ícono a la izquierda del título; en tarjeta si se pide; check con círculo', () => {
    const h = render(EstadoVacio, { props: { texto: 'No hay nada pendiente.', icono: 'check', tarjeta: true } }).body
    expect(h).toMatch(/data-testid="vacio-titulo"[^>]*>(?:\s*<!--[\s\S]*?-->)*\s*<svg[\s\S]*?<circle[\s\S]*?<\/svg>(?:<!--[\s\S]*?-->)*\s*No hay nada pendiente\./)
    expect(h).toContain('rounded-[0.75em] border border-borde bg-superficie')
    const t = render(EstadoVacio, { props: { texto: 'x', icono: 'tarjeta' } }).body
    expect(t).toContain('<rect')
    expect(t).not.toContain('border-borde bg-superficie')
  })
  it('Chips: ancho mínimo de 72 a pedido', () => {
    const op = [{ id: 'a', texto: '42' }]
    expect(render(Chips, { props: { opciones: op, elegido: 'a', onElegir: () => {}, etiqueta: 'C' } }).body).not.toContain('min-w-[4.8em]')
    expect(render(Chips, { props: { opciones: op, elegido: 'a', onElegir: () => {}, etiqueta: 'C', anchoMinimo: true } }).body).toContain('min-w-[4.8em]')
  })
  it('Desplegable: variante de 44 y de 48 para modales', () => {
    const op = fragmento('<option value="1">Uno</option>')
    expect(render(Desplegable, { props: { valor: '1', children: op, alto: 44 } }).body).toContain('h-[2.5882em]')
    expect(render(Desplegable, { props: { valor: '1', children: op, alto: 48 } }).body).toContain('h-[2.8235em]')
    expect(render(Desplegable, { props: { valor: '1', children: op } }).body).not.toMatch(/h-\[2\.(5882|8235)em\]/)
  })
  it('CampoGestion: la ayuda a 14 px del campo (lienzo ProductoFicha)', () => {
    const h = render(CampoGestion, { props: { etiqueta: 'Archivo', para: 'a', ayuda: 'Ruta completa.', children: fragmento('<input id="a">') } }).body
    expect(h).toMatch(/id="a-ayuda"[^>]*mt-\[1em\]|mt-\[1em\][^>]*id="a-ayuda"|class="[^"]*mt-\[1em\][^"]*"[^>]*>Ruta completa/)
  })
})

describe('SubNavegacion (Configuración)', () => {
  it('las 17 secciones como enlaces, la activa marcada', () => {
    const items = SECCIONES_CONFIGURACION.map((s) => ({ ...s, href: hrefSeccionConfiguracion(s.id) }))
    const h = render(SubNavegacion, { props: { items, activa: 'impresora' } }).body
    expect([...h.matchAll(/<a /g)]).toHaveLength(17)
    expect(h).toMatch(/<a[^>]*href="#\/configuracion\/impresora"[^>]*aria-current="page"|<a[^>]*aria-current="page"[^>]*href="#\/configuracion\/impresora"/)
    expect(h).toContain('aria-label="Secciones"')
    expect(h).not.toContain('-grupo-')
  })

  it('con conGrupos dibuja un rótulo por grupo, en el orden del menú (T-DIS-10)', () => {
    const items = SECCIONES_CONFIGURACION.map((s) => ({ ...s, href: hrefSeccionConfiguracion(s.id) }))
    const h = render(SubNavegacion, { props: { items, activa: 'fiado', conGrupos: true } }).body
    const rotulos = [...h.matchAll(/data-testid="subnav-grupo-([^"]+)"/g)].map((m) => m[1])
    expect(rotulos).toEqual(['El local', 'La caja', 'Cobros y facturas', 'Seguridad y sistema'])
  })
})

describe('TablaGestion y FilaGestion', () => {
  it('cabecera con las columnas y filas con la misma grilla', () => {
    const columnas = 'grid-cols-[9.375em_1fr]'
    const h = render(TablaGestion, {
      props: {
        columnas,
        etiqueta: 'Productos',
        encabezados: [{ texto: 'Código' }, { texto: 'Precio', alinear: 'derecha' }],
        children: fragmento('<div role="row">fila</div>'),
      },
    }).body
    expect(h).toContain('role="table"')
    expect(h).toContain('aria-label="Productos"')
    expect([...h.matchAll(/role="columnheader"/g)]).toHaveLength(2)
    expect(h).toMatch(/text-right[^"]*"[^>]*>Precio/)
    expect(h).toContain(columnas)
    expect(h).toContain('fila')
  })
  it('vacía: muestra el vacío y conserva la cabecera', () => {
    const h = render(TablaGestion, {
      props: { columnas: 'grid-cols-[1fr]', etiqueta: 'x', encabezados: [{ texto: 'Nombre' }], vacia: true, vacio: fragmento('<p>Sin datos</p>') },
    }).body
    expect(texto(h)).toBe('Nombre Sin datos')
  })
  it('fila elegible: se llega con Tab y marca la elegida', () => {
    const h = render(FilaGestion, { props: { columnas: 'grid-cols-[1fr]', elegida: true, onElegir: () => {}, children: fragmento('<span>a</span>') } }).body
    expect(h).toContain('tabindex="0"')
    expect(h).toContain('aria-selected="true"')
    expect(h).toContain('bg-seleccion')
  })
})

describe('Insignia y TarjetaResumen', () => {
  it('la insignia lleva el texto (nunca solo color) y la clase de su familia', () => {
    const h = render(Insignia, { props: { tono: 'exito', texto: '✓ Al día' } }).body
    expect(h).toContain('insignia-exito')
    expect(texto(h)).toBe('✓ Al día')
  })
  it('tarjeta de resumen: rótulo, cifra y tono', () => {
    const h = render(TarjetaResumen, { props: { rotulo: 'Debe', cifra: '$12.500', tono: 'aviso' } }).body
    expect(texto(h)).toBe('Debe $12.500')
    expect(h).toContain('bg-aviso-fondo')
  })
})
