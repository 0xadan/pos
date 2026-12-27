// RNF-10 HU-04 (Configuración por secciones). T-DIS-06 tanda 0: marco de gestión y navegación (relevamiento §(a), §(c); decisiones 3 y 4 del Dueño).
// Barra lateral en el orden del lienzo, subrutas en lugar de pestañas, Configuración en 12 secciones y
// «Esc» que vuelve primero a la lista. ADR 0028: todo se llega tocando; las teclas son aceleradores.
import { describe, expect, it } from 'vitest'
import {
  cuentaDeComisiones,
  cuentaDeRuta,
  hrefCuentaCobro,
  hashControlRedirigido,
  hrefComisionesCuenta,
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
  it('orden del lienzo «desde cero», con los avisos de Ofertas, Compras, Cobros y Facturas', () => {
    expect(NAV_GESTION.map((i) => i.texto)).toEqual(['Hoy', 'Productos', 'Ofertas', 'Etiquetas', 'Clientes', 'Compras', 'Cobros', 'Facturas', 'Informes', 'Asistente', 'Configuración'])
    expect(NAV_GESTION.map((i) => i.href)).toEqual([
      '#/hoy',
      '#/productos',
      '#/ofertas',
      '#/etiquetas',
      '#/clientes',
      '#/compras',
      '#/cobros-recibidos',
      '#/facturacion-pendiente',
      '#/informes',
      '#/asistente',
      '#/configuracion',
    ])
    expect(NAV_GESTION.find((i) => i.id === 'cobros-recibidos')?.contador).toBe('cobros')
    expect(NAV_GESTION.find((i) => i.id === 'facturacion-pendiente')?.contador).toBe('facturacion')
    expect(NAV_GESTION.find((i) => i.id === 'ofertas')?.contador).toBe('ofertas')
    expect(NAV_GESTION.find((i) => i.id === 'compras')?.contador).toBe('pagos')
    expect(NAV_GESTION.filter((i) => i.contador !== undefined)).toHaveLength(4)
    expect(TEXTO_VOLVER_CAJA).toBe('Caja')
  })

  it('reconoce las pantallas de gestión y nada más', () => {
    for (const i of NAV_GESTION) expect(esPantallaGestion(i.id)).toBe(true)
    // Sin lugar propio en el menú, pero sigue siendo pantalla de gestión (pestaña de Cobros).
    expect(esPantallaGestion('conciliacion')).toBe(true)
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
  it('9 secciones en cuatro grupos, la primera es «Local y equipos» y «Opciones» ya no está', () => {
    const porGrupo = (g: string) => SECCIONES_CONFIGURACION.filter((s) => s.grupo === g).map((s) => s.texto)
    expect(porGrupo('El local')).toEqual(['Local y equipos'])
    expect(porGrupo('La caja')).toEqual(['Caja y teclas', 'Fiado, precios y stock'])
    expect(porGrupo('Cobros y facturas')).toEqual(['Cuentas de cobro', 'Facturación y tope'])
    expect(porGrupo('Seguridad y sistema')).toEqual(['Usuarios y PIN', 'Copias de seguridad', 'Asistente e IA', 'Diagnóstico'])
    expect(SECCIONES_CONFIGURACION.map((s) => s.grupo)).toEqual([...SECCIONES_CONFIGURACION.map((s) => s.grupo)].sort((x, y) => GRUPOS.indexOf(x) - GRUPOS.indexOf(y)))
    expect(SECCIONES_CONFIGURACION.some((s) => s.texto === 'Opciones')).toBe(false)
    expect(new Set(SECCIONES_CONFIGURACION.map((s) => s.id)).size).toBe(9)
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

  // RN-26 (propuesta 0132): el aviso de «Hoy» abre las comisiones de una cuenta.
  it('la ruta de las comisiones de una cuenta', () => {
    const { partes } = partesDeHash(hrefComisionesCuenta(7))
    expect(seccionConfiguracionDe(partes)).toBe('cuentas-de-cobro')
    expect(cuentaDeComisiones(partes)).toBe(7)
    for (const p of [[], ['cuentas-de-cobro'], ['cuentas-de-cobro', '7'], ['cuentas-de-cobro', '0', 'comisiones'], ['cuentas-de-cobro', 'x', 'comisiones'], ['fiado', '7', 'comisiones']]) {
      expect(cuentaDeComisiones(p)).toBeNull()
    }
  })
  // Auditoría 2026-12-26, U-081: el cartel de Cobros abre la cuenta que nombra.
  it('la ruta de una cuenta de cobro abre esa cuenta, sin las comisiones', () => {
    const { partes } = partesDeHash(hrefCuentaCobro(7))
    expect(seccionConfiguracionDe(partes)).toBe('cuentas-de-cobro')
    expect(cuentaDeRuta(partes)).toBe(7)
    expect(cuentaDeComisiones(partes)).toBeNull()
    expect(cuentaDeRuta(partesDeHash(hrefComisionesCuenta(7)).partes)).toBe(7)
    for (const p of [[], ['cuentas-de-cobro'], ['cuentas-de-cobro', '0'], ['cuentas-de-cobro', 'x'], ['fiado', '7']]) {
      expect(cuentaDeRuta(p)).toBeNull()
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

describe('menú en grupos (SISTEMA «Navegación»)', () => {
  it('Dueño: los cinco grupos con sus secciones en orden', () => {
    expect(gruposNavGestionPara('DUENO').map((g) => [g.id, g.items.map((i) => i.id)])).toEqual([
      ['vender', ['hoy']],
      ['productos', ['productos', 'ofertas', 'etiquetas']],
      ['gente', ['clientes', 'compras']],
      ['plata', ['cobros-recibidos', 'facturacion-pendiente', 'informes']],
      ['sistema', ['asistente', 'configuracion']],
    ])
  })
  it('Cajero: Productos, Etiquetas, Clientes, Cobros, Facturas e Informes (la caja va aparte)', () => {
    expect(gruposNavGestionPara('CAJERO').map((g) => g.items.map((i) => i.id))).toEqual([
      ['productos', 'etiquetas'],
      ['clientes'],
      ['cobros-recibidos', 'facturacion-pendiente', 'informes'],
    ])
  })
})

describe('pestañas de Informes (propuesta 0053)', () => {
  it('el Dueño ve las cuatro; el Cajero solo Ventas (RN-21)', () => {
    expect(pestanasInformesPara('DUENO').map((p) => p.id)).toEqual(['ventas', 'rentabilidad', 'mapa', 'mermas', 'control'])
    expect(pestanasInformesPara(null)).toHaveLength(5)
    expect(pestanasInformesPara('CAJERO').map((p) => p.id)).toEqual(['ventas', 'mermas'])
  })
  it('sin subruta o desconocida entra por Ventas; una vedada al Cajero también', () => {
    expect(pestanaInformesPermitida([], 'DUENO')).toBe('ventas')
    expect(pestanaInformesPermitida(['xx'], 'DUENO')).toBe('ventas')
    expect(pestanaInformesPermitida(['mermas'], 'DUENO')).toBe('mermas')
    expect(pestanaInformesPermitida(['mermas'], 'CAJERO')).toBe('mermas')
    expect(pestanaInformesPermitida(['mapa'], 'CAJERO')).toBe('ventas')
  })
})
