// RNF-10 HU-04 (Configuración por secciones). T-DIS-06 tanda 0: marco de gestión y navegación (relevamiento §(a), §(c); decisiones 3 y 4 del Dueño).
// Barra lateral en el orden del lienzo, subrutas en lugar de pestañas, Configuración en 12 secciones y
// «Esc» que vuelve primero a la lista. ADR 0028: todo se llega tocando; las teclas son aceleradores.
import { describe, expect, it } from 'vitest'
import {
  hashControlRedirigido,
  esPantallaGestion,
  gruposNavGestionPara,
  hashAlVolver,
  pestanaInformesPermitida,
  pestanasInformesPara,
  hrefGestion,
  hrefSeccionConfiguracion,
  NAV_GESTION,
  partesDeHash,
  pestanaDe,
  SECCION_CONFIGURACION_INICIAL,
  SECCIONES_CONFIGURACION,
  seccionConfiguracionDe,
  textoContador,
  TEXTO_VOLVER_CAJA,
} from './gestion'

describe('NAV_GESTION', () => {
  // T-PC5-01 tanda 1, HU-11 @PC-5, decisión 1 del Dueño: «Ofertas» después de Productos, con contador ámbar (CP-60).
  it('orden del lienzo, con los contadores de Ofertas (aviso), Cobros recibidos (info) y Facturas pendientes (aviso)', () => {
    expect(NAV_GESTION.map((i) => i.texto)).toEqual([
      'Hoy',
      'Productos',
      'Clientes',
      'Ofertas',
      'Etiquetas',
      'Compras',
      'Cobros recibidos',
      'Facturas pendientes',
      'Conciliación',
      'Informes',
      'Asistente',
      'Configuración',
    ])
    expect(NAV_GESTION.map((i) => i.href)).toEqual([
      '#/hoy',
      '#/productos',
      '#/clientes',
      '#/ofertas',
      '#/etiquetas',
      '#/compras',
      '#/cobros-recibidos',
      '#/facturacion-pendiente',
      '#/conciliacion',
      '#/informes',
      '#/asistente',
      '#/configuracion',
    ])
    expect(NAV_GESTION.find((i) => i.id === 'cobros-recibidos')?.contador).toBe('cobros')
    expect(NAV_GESTION.find((i) => i.id === 'facturacion-pendiente')?.contador).toBe('facturacion')
    expect(NAV_GESTION.find((i) => i.id === 'ofertas')?.contador).toBe('ofertas')
    expect(NAV_GESTION.find((i) => i.id === 'compras')?.contador).toBe('pagos')
    expect(NAV_GESTION.filter((i) => i.contador !== undefined)).toHaveLength(4)
    expect(TEXTO_VOLVER_CAJA).toBe('Ir a la caja')
  })

  it('reconoce las pantallas de gestión y nada más', () => {
    for (const i of NAV_GESTION) expect(esPantallaGestion(i.id)).toBe(true)
    for (const r of ['inicio', 'prueba-ram', 'prueba-teclas', '']) expect(esPantallaGestion(r)).toBe(false)
  })
})

describe('textoContador', () => {
  it('con 0 no se muestra; si no, el número', () => {
    expect(textoContador(0)).toBeNull()
    expect(textoContador(-1)).toBeNull()
    expect(textoContador(2)).toBe('2')
    expect(textoContador(1234)).toBe('1234')
  })
})

describe('partesDeHash', () => {
  it.each([
    ['', '', []],
    ['#/', '', []],
    ['#/productos', 'productos', []],
    ['#/productos/', 'productos', []],
    ['#/productos/aumento', 'productos', ['aumento']],
    ['#/productos/12', 'productos', ['12']],
    ['#/clientes/7', 'clientes', ['7']],
    ['#/configuracion/caja-y-teclas', 'configuracion', ['caja-y-teclas']],
    ['#/compras/nueva', 'compras', ['nueva']],
  ] as const)('%s', (hash, pantalla, partes) => {
    expect(partesDeHash(hash)).toEqual({ pantalla, partes: [...partes] })
  })
})

describe('hrefGestion', () => {
  it('arma la subruta', () => {
    expect(hrefGestion('productos')).toBe('#/productos')
    expect(hrefGestion('productos', 'aumento')).toBe('#/productos/aumento')
    expect(hrefGestion('clientes', 7)).toBe('#/clientes/7')
    expect(hrefGestion('compras', 'proveedores')).toBe('#/compras/proveedores')
  })
})

describe('hashAlVolver (Esc)', () => {
  it('desde una subpantalla vuelve a la lista; desde la lista, a la caja', () => {
    expect(hashAlVolver('productos', ['aumento'])).toBe('#/productos')
    expect(hashAlVolver('clientes', ['7'])).toBe('#/clientes')
    expect(hashAlVolver('productos', [])).toBe('#/')
    expect(hashAlVolver('cobros-recibidos', [])).toBe('#/')
  })
  it('Conciliación: el mes de la ruta no es una subpantalla, siempre vuelve a la caja (T-PC5-08)', () => {
    expect(hashAlVolver('conciliacion', ['2026-11'])).toBe('#/')
    expect(hashAlVolver('conciliacion', ['2026-11', '20123456789'])).toBe('#/')
    expect(hashAlVolver('conciliacion', [])).toBe('#/')
  })
  it('las secciones de Configuración no son subpantallas: vuelve a la caja', () => {
    expect(hashAlVolver('configuracion', ['impresora'])).toBe('#/')
    expect(hashAlVolver('informes', ['mermas'])).toBe('#/')
  })
})

describe('SECCIONES_CONFIGURACION (T-DIS-10, propuesta 0057)', () => {
  it('11 secciones en cuatro grupos, la primera es «Local y equipos» y «Opciones» ya no está (lienzo 64be)', () => {
    const porGrupo = (g: string) => SECCIONES_CONFIGURACION.filter((s) => s.grupo === g).map((s) => s.texto)
    expect(porGrupo('El local')).toEqual(['Local y equipos'])
    expect(porGrupo('La caja')).toEqual(['Caja y teclas', 'Genéricos', 'Fiado', 'Precios y stock'])
    expect(porGrupo('Cobros y facturas')).toEqual(['Cuentas de cobro', 'Facturación y tope'])
    expect(porGrupo('Seguridad y sistema')).toEqual(['Usuarios y PIN', 'Copias de seguridad', 'Asistente e IA', 'Diagnóstico'])
    expect(SECCIONES_CONFIGURACION.map((s) => s.grupo)).toEqual([...SECCIONES_CONFIGURACION.map((s) => s.grupo)].sort((x, y) => GRUPOS.indexOf(x) - GRUPOS.indexOf(y)))
    expect(SECCIONES_CONFIGURACION.some((s) => s.texto === 'Opciones')).toBe(false)
    expect(new Set(SECCIONES_CONFIGURACION.map((s) => s.id)).size).toBe(11)
    expect(SECCION_CONFIGURACION_INICIAL).toBe('comercio')
  })

  it('la sección se lee de la ruta; una desconocida o vacía entra por Comercio', () => {
    expect(seccionConfiguracionDe([])).toBe('comercio')
    for (const v of ['impresora', 'impresion', 'balanza']) expect(seccionConfiguracionDe([v])).toBe('comercio')
    expect(seccionConfiguracionDe(['tope-anual'])).toBe('tope-anual')
    expect(seccionConfiguracionDe(['no-existe'])).toBe('comercio')
    for (const s of SECCIONES_CONFIGURACION) {
      expect(hrefSeccionConfiguracion(s.id)).toBe(`#/configuracion/${s.id}`)
      expect(seccionConfiguracionDe(partesDeHash(hrefSeccionConfiguracion(s.id)).partes)).toBe(s.id)
    }
  })

  it('el enlace viejo #/configuracion/opciones lleva a «Caja y teclas»', () => {
    expect(seccionConfiguracionDe(['opciones'])).toBe('caja-y-teclas')
    expect(seccionConfiguracionDe(partesDeHash(hrefSeccionConfiguracion('opciones')).partes)).toBe('caja-y-teclas')
  })
})

const GRUPOS = ['El local', 'La caja', 'Cobros y facturas', 'Seguridad y sistema']

describe('#/control (T-DIS-19)', () => {
  it('redirige a la pestaña Control de Informes y conserva la subruta', () => {
    expect(hashControlRedirigido('#/control')).toBe('#/informes/control')
    expect(hashControlRedirigido('#/control/precios')).toBe('#/informes/control/precios')
    expect(hashControlRedirigido('#/informes/control')).toBeNull()
    expect(hashControlRedirigido('#/productos')).toBeNull()
  })
})

describe('pestanaDe', () => {
  const PESTANAS = ['productos', 'aumento', 'categorias'] as const
  it('la subruta elige la pestaña; sin subruta o desconocida, la de por defecto', () => {
    expect(pestanaDe(['aumento'], PESTANAS, 'productos')).toBe('aumento')
    expect(pestanaDe([], PESTANAS, 'productos')).toBe('productos')
    expect(pestanaDe(['x'], PESTANAS, 'productos')).toBe('productos')
  })
})

describe('barra en tres grupos (propuesta 0055)', () => {
  it('Dueño: Día a día, Plata y facturas y Dueño, con sus pantallas en orden', () => {
    expect(gruposNavGestionPara('DUENO').map((g) => [g.rotulo, g.items.map((i) => i.id)])).toEqual([
      ['Día a día', ['hoy', 'productos', 'clientes', 'ofertas', 'etiquetas', 'compras']],
      ['Plata y facturas', ['cobros-recibidos', 'facturacion-pendiente', 'conciliacion']],
      ['Dueño', ['informes', 'asistente', 'configuracion']],
    ])
  })
  it('Cajero: ve Productos y Clientes, las dos primeras de plata, Informes y Configuración', () => {
    expect(gruposNavGestionPara('CAJERO').map((g) => g.items.map((i) => i.id))).toEqual([
      ['productos', 'clientes', 'etiquetas'],
      ['cobros-recibidos', 'facturacion-pendiente'],
      ['informes', 'configuracion'],
    ])
  })
})

describe('pestañas de Informes (propuesta 0053)', () => {
  it('el Dueño ve las cuatro; el Cajero solo Ventas (RN-21)', () => {
    expect(pestanasInformesPara('DUENO').map((p) => p.id)).toEqual(['ventas', 'rentabilidad', 'mapa', 'mermas', 'control'])
    expect(pestanasInformesPara(null)).toHaveLength(5)
    expect(pestanasInformesPara('CAJERO').map((p) => p.id)).toEqual(['ventas'])
  })
  it('sin subruta o desconocida entra por Ventas; una vedada al Cajero también', () => {
    expect(pestanaInformesPermitida([], 'DUENO')).toBe('ventas')
    expect(pestanaInformesPermitida(['xx'], 'DUENO')).toBe('ventas')
    expect(pestanaInformesPermitida(['mermas'], 'DUENO')).toBe('mermas')
    expect(pestanaInformesPermitida(['mermas'], 'CAJERO')).toBe('ventas')
  })
})
