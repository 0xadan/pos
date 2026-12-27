// T-PC5-06 tanda 1 (RF-22, RN-26, HU-12 @PC-5, CP-66, CP-67): lógica pura de la pantalla de rentabilidad y del mapa.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import mapaJSON from './fixtures/mapaProductos.json'
import rentJSON from './fixtures/rentabilidad.json'
import type { Api } from './api'
import { crearClienteRentabilidad, type InformeRentabilidad, type MapaProductos } from './rentabilidadApi'
import {
  celdaComision,
  celdaGanancia,
  crearCargaMapa,
  crearCargaRentabilidad,
  filaMapa,
  filasGrupo,
  filasProductos,
  filasRubros,
  GRUPOS_MAPA,
  gruposMapa,
  hayEstimadas,
  hayEstimadasMapa,
  importeConSigno,
  maxNetaPositiva,
  otrasComisiones,
  pasoBarraNeta,
  tarjetasRentabilidad,
  textoCantidad,
  parteSobreVendidoPb,
  textoUnDecimalPb,
  textoPorcentajePb,
} from './rentabilidad'

async function informe(): Promise<InformeRentabilidad> {
  const api = { pedir: vi.fn().mockResolvedValue(rentJSON) } as unknown as Api
  return crearClienteRentabilidad(api).rentabilidad({ desde: 'a', hasta: 'b' })
}
async function mapa(): Promise<MapaProductos> {
  const api = { pedir: vi.fn().mockResolvedValue(mapaJSON) } as unknown as Api
  return crearClienteRentabilidad(api).mapa(30)
}

describe('importeConSigno', () => {
  it('los negativos van con «− » (U+2212)', () => {
    expect(importeConSigno(-4430)).toBe('− $44,30')
    expect(importeConSigno(300000)).toBe('$3.000')
    expect(importeConSigno(0)).toBe('$0')
  })
})

describe('celdas (CP-66, HU-12 «La rentabilidad neta descuenta la comisión»)', () => {
  it('Yerba 1 kg: Ganancia «$3.000» sin ≈, Comisión «$99» estimada y Neta «$2.901»', async () => {
    const inf = await informe()
    const f = filasProductos(inf)[2]
    expect(f.nombre).toBe('Yerba 1 kg')
    expect(f.ganancia).toEqual({ texto: '$3.000', estimada: false })
    expect(f.comision).toEqual({ texto: '$99', estimada: true })
    expect(f.neta).toBe('$2.901')
    expect(f.cantidad).toBe('42')
  })
  it('comisión real sin ≈, estimada con ≈ y ninguna «—»', () => {
    expect(celdaComision({ comisionCentavos: 12000, comisionTipo: 'real' })).toEqual({ texto: '$120', estimada: false })
    expect(celdaComision({ comisionCentavos: 12000, comisionTipo: 'estimada' })).toEqual({ texto: '$120', estimada: true })
    expect(celdaComision({ comisionCentavos: 0, comisionTipo: 'ninguna' })).toEqual({ texto: '—', estimada: false })
  })
  it('ninguna con comisión distinta de cero muestra el importe sin ≈ (nunca se oculta dinero)', () => {
    expect(celdaComision({ comisionCentavos: 500, comisionTipo: 'ninguna' })).toEqual({ texto: '$5', estimada: false })
  })
  it('ganancia estimada lleva ≈; los negativos van con «− »', () => {
    expect(celdaGanancia({ gananciaCentavos: 1940000, gananciaTipo: 'estimada' })).toEqual({ texto: '$19.400', estimada: true })
    expect(celdaGanancia({ gananciaCentavos: -4430, gananciaTipo: 'real' })).toEqual({ texto: '− $44,30', estimada: false })
  })
  it('la neta nunca lleva marca y los negativos van con «− »', async () => {
    const inf = await informe()
    const g = filasProductos(inf)[3]
    expect(g.neta).toBe('− $44,30')
    expect(g.id).toBeNull()
  })
})

describe('textoCantidad', () => {
  it('u, kg sin ceros de más y vacío', () => {
    expect(textoCantidad(42000, 'u')).toBe('42')
    expect(textoCantidad(18450, 'kg')).toBe('18,45 kg')
    expect(textoCantidad(9200, 'kg')).toBe('9,2 kg')
    expect(textoCantidad(1000, 'kg')).toBe('1 kg')
    expect(textoCantidad(0, '')).toBe('—')
    expect(textoCantidad(5000, '')).toBe('—')
  })
  it('negativas con «− »', () => {
    expect(textoCantidad(-1500, 'kg')).toBe('− 1,5 kg')
    expect(textoCantidad(-2000, 'u')).toBe('− 2')
  })
})

describe('otrasComisiones (decisión 4)', () => {
  it('solo las partes que no son cero', () => {
    const r = otrasComisiones({ cuentaCorrienteCentavos: 120000, cobrosRecibidosCentavos: 0, ventasSinProductosCentavos: 18000 })
    expect(r).toEqual([
      { id: 'cuenta_corriente', rotulo: 'Cuenta corriente', texto: '$1.200' },
      { id: 'ventas_sin_productos', rotulo: 'Ventas sin productos', texto: '$180' },
    ])
  })
  it('con las tres en cero, nada', () => {
    expect(otrasComisiones({ cuentaCorrienteCentavos: 0, cobrosRecibidosCentavos: 0, ventasSinProductosCentavos: 0 })).toEqual([])
  })
})

describe('hayEstimadas, barras y tarjetas', () => {
  it('hayEstimadas mira ganancia y comisión de las filas', async () => {
    const inf = await informe()
    expect(hayEstimadas(filasProductos(inf))).toBe(true)
    expect(hayEstimadas(filasProductos(inf).filter((f) => f.nombre === 'Jamón cocido'))).toBe(false)
    expect(hayEstimadas([])).toBe(false)
  })
  it('pasoBarraNeta: la mayor llena, negativa 0 pasos y máximo ≤ 0 sin dividir', () => {
    expect(pasoBarraNeta(1000, 1000)).toBe(20)
    expect(pasoBarraNeta(500, 1000)).toBe(10)
    expect(pasoBarraNeta(-4430, 1000)).toBe(0)
    expect(pasoBarraNeta(0, 1000)).toBe(0)
    expect(pasoBarraNeta(500, 0)).toBe(0)
    expect(pasoBarraNeta(500, -10)).toBe(0)
  })
  it('pasoBarraNeta: neta 0 y máximo 0 dan 0 pasos (nunca NaN)', () => {
    expect(pasoBarraNeta(0, 0)).toBe(0)
    expect(Number.isNaN(pasoBarraNeta(0, 0))).toBe(false)
  })
  it('maxNetaPositiva ignora negativas', () => {
    expect(maxNetaPositiva([{ netaCentavos: -5 }, { netaCentavos: 7 }, { netaCentavos: 3 }])).toBe(7)
    expect(maxNetaPositiva([{ netaCentavos: -5 }])).toBe(0)
    expect(maxNetaPositiva([])).toBe(0)
  })
  it('tarjetas: neta primero, y «—» sin informe', async () => {
    const t = tarjetasRentabilidad(await informe())
    expect(t.map((x) => x.id)).toEqual(['neta', 'vendido', 'margen', 'comisiones'])
    expect(t.map((x) => x.rotulo)).toEqual(['Ganancia', 'Vendido', 'Margen', 'Comisiones de Mercado Pago y tarjeta'])
    expect(t[2].cifra).toMatch(/^\d+,\d %$/)
    expect(t[0].cifra).toBe('$412.350')
    expect(tarjetasRentabilidad(null).map((x) => x.cifra)).toEqual(['—', '—', '—', '—'])
  })
  it('rubros: sin id queda null y sin cantidad', async () => {
    const f = filasRubros(await informe())
    expect(f[1].id).toBeNull()
    expect(f[0].neta).toBe('$14.240')
  })
  it('las filas llevan paso de barra relativo a la mayor neta', async () => {
    const f = filasProductos(await informe())
    expect(Math.max(...f.map((x) => x.paso))).toBe(20)
    expect(f[3].paso).toBe(0)
  })
})

describe('textoPorcentajePb', () => {
  it('exacto, sin redondear ni ceros de más', () => {
    expect(textoPorcentajePb(99)).toBe('0,99 %')
    expect(textoPorcentajePb(80)).toBe('0,8 %')
    expect(textoPorcentajePb(1500)).toBe('15 %')
    expect(textoPorcentajePb(0)).toBe('0 %')
    expect(textoPorcentajePb(2937)).toBe('29,37 %')
    expect(textoPorcentajePb(-150)).toBe('− 1,5 %')
  })
})

describe('mapa de productos (HU-12 «Mapa de productos», CP-67 en pantalla)', () => {
  it('cada producto está en un solo grupo o en SIN_CLASIFICAR, que no se muestra', async () => {
    const m = await mapa()
    const vistos: number[] = []
    for (const g of GRUPOS_MAPA) vistos.push(...filasGrupo(m.productos, g.id).map((f) => f.id))
    expect(new Set(vistos).size).toBe(vistos.length)
    const sinClasificar = m.productos.filter((p) => p.categoria === 'SIN_CLASIFICAR')
    expect(sinClasificar).toHaveLength(1)
    expect(vistos).not.toContain(sinClasificar[0].productoId)
    expect(vistos.length + sinClasificar.length).toBe(m.productos.length)
    expect(gruposMapa(m.productos).reduce((s, g) => s + g.cantidad, 0)).toBe(vistos.length)
  })
  it('grupos en el orden de RF-22, con las frases aprobadas', async () => {
    expect(GRUPOS_MAPA.map((g) => g.nombre)).toEqual(['Estrella', 'Gancho', 'Inmovilizado', 'A revisar'])
    expect(GRUPOS_MAPA.map((g) => g.id)).toEqual(['ESTRELLA', 'GANCHO', 'INMOVILIZADO', 'A_REVISAR'])
    expect(GRUPOS_MAPA[0].frases).toEqual(['Se venden mucho y dejan buen margen.', 'Que no falten.'])
    expect(GRUPOS_MAPA[1].frases).toEqual(['Se venden mucho y dejan poco.', 'Traen gente: no subir de golpe.'])
    expect(GRUPOS_MAPA[2].frases).toEqual(['Casi no se venden', 'y tienen stock.'])
    expect(GRUPOS_MAPA[3].frases).toEqual(['Pierden plata:', 'lo que dejan no cubre el costo y la comisión.'])
    expect(gruposMapa((await mapa()).productos).map((g) => g.cantidad)).toEqual([2, 1, 2, 1])
  })
  it('A revisar: neta «− $44,25» y margen «− 2 %»', async () => {
    const f = filasGrupo((await mapa()).productos, 'A_REVISAR')
    expect(f).toHaveLength(1)
    expect(f[0].neta).toEqual({ texto: '− $44,25', estimada: false })
    expect(f[0].margen).toBe('− 2 %')
  })
  it('ordena por tickets y después por id; dos llamadas dan lo mismo', async () => {
    const m = await mapa()
    const a = filasGrupo(m.productos, 'ESTRELLA').map((f) => f.nombre)
    expect(a).toEqual(['Queso cremoso', 'Aceitunas verdes sueltas'])
    expect(filasGrupo(m.productos, 'ESTRELLA').map((f) => f.nombre)).toEqual(a)
    const empate = [
      { ...m.productos[0], productoId: 9, tickets: 5, nombre: 'B' },
      { ...m.productos[0], productoId: 3, tickets: 5, nombre: 'A' },
    ]
    expect(filasGrupo(empate, 'ESTRELLA').map((f) => f.id)).toEqual([3, 9])
  })
  it('la neta lleva ≈ solo si la ganancia es estimada', async () => {
    const f = filasGrupo((await mapa()).productos, 'ESTRELLA')
    expect(f[0].neta.estimada).toBe(false)
    expect(f[1].neta).toEqual({ texto: '$40.320', estimada: true })
    expect(hayEstimadasMapa((await mapa()).productos)).toBe(true)
  })
  it('hayEstimadasMapa: un único estimado SIN_CLASIFICAR no cuenta y todo real da false', async () => {
    const base = (await mapa()).productos[0]
    const real = { ...base, categoria: 'ESTRELLA' as const, gananciaTipo: 'real' as const }
    expect(hayEstimadasMapa([{ ...real, categoria: 'SIN_CLASIFICAR', gananciaTipo: 'estimada' }])).toBe(false)
    expect(hayEstimadasMapa([real, { ...real, productoId: 99 }])).toBe(false)
    expect(hayEstimadasMapa([])).toBe(false)
  })
  it('el Inmovilizado sin ventas da Tickets 0 y Margen «—»', async () => {
    const f = filasGrupo((await mapa()).productos, 'INMOVILIZADO')
    const sal = f.find((x) => x.nombre === 'Sal fina 500 g')
    expect(sal?.tickets).toBe('0')
    expect(sal?.margen).toBe('—')
    expect(sal?.vendido).toBe('$0')
    expect(parteSobreVendidoPb(19836000, 68400000)).toBe(2900)
    expect(parteSobreVendidoPb(0, 0)).toBeNull()
    expect(textoUnDecimalPb(2720)).toBe('27,2 %')
  })
  it('filaMapa: barra relativa a la mayor neta del grupo', async () => {
    const f = filasGrupo((await mapa()).productos, 'ESTRELLA')
    expect(f[0].paso).toBe(20)
    expect(f[1].paso).toBe(4)
    expect(filaMapa).toBeTypeOf('function')
  })
})

describe('cargas', () => {
  const periodo = { desde: '2026-12-01', hasta: '2026-12-17' }
  const vacio = {} as InformeRentabilidad

  it('descarta la respuesta vieja', async () => {
    let soltar1: (v: InformeRentabilidad) => void = () => {}
    const estados: string[] = []
    const pedir = vi
      .fn()
      .mockImplementationOnce(() => new Promise<InformeRentabilidad>((r) => (soltar1 = r)))
      .mockResolvedValueOnce(vacio)
    const c = crearCargaRentabilidad({ pedir, alCambiar: (e) => estados.push(e.tipo), completo: () => true })
    const p1 = c.cargar(periodo)
    await c.cargar(periodo)
    soltar1(vacio)
    await p1
    expect(estados).toEqual(['cargando', 'cargando', 'listo'])
  })
  it('un período incompleto no pide', async () => {
    const pedir = vi.fn()
    const estados: string[] = []
    const c = crearCargaRentabilidad({ pedir, alCambiar: (e) => estados.push(e.tipo), completo: () => false })
    await c.cargar(periodo)
    expect(pedir).not.toHaveBeenCalled()
    expect(estados).toEqual(['incompleto'])
  })
  it('período invertido: «fecha» con el aviso de siempre y sin pedir al backend', async () => {
    const estados: unknown[] = []
    const pedir = vi.fn()
    const c = crearCargaRentabilidad({ pedir, alCambiar: (e) => estados.push(e), completo: () => true })
    await c.cargar({ desde: '2026-12-10', hasta: '2026-12-01' })
    expect(pedir).not.toHaveBeenCalled()
    expect(estados).toEqual([{ tipo: 'fecha', mensaje: 'La fecha «Desde» no puede ser posterior a «Hasta».' }])
  })
  it('un 400 datos_invalidos da «fecha» con el mensaje; un 500 y la red dan «error»', async () => {
    const estados: unknown[] = []
    const pedir = vi
      .fn()
      .mockRejectedValueOnce(new ErrorApi('datos_invalidos', 'Elegí un período de hasta un año.', 400))
      .mockRejectedValueOnce(new ErrorApi('interno', 'Algo falló.', 500))
      .mockRejectedValueOnce(new ErrorApi('sin_conexion', 'Sin conexión.', 0))
    const c = crearCargaRentabilidad({ pedir, alCambiar: (e) => estados.push(e), completo: () => true })
    await c.cargar(periodo)
    await c.cargar(periodo)
    await c.cargar(periodo)
    expect(estados.filter((e) => (e as { tipo: string }).tipo !== 'cargando')).toEqual([
      { tipo: 'fecha', mensaje: 'Elegí un período de hasta un año.' },
      { tipo: 'error' },
      { tipo: 'error' },
    ])
  })
  it('reintentar repite el último pedido', async () => {
    const pedir = vi.fn().mockRejectedValueOnce(new ErrorApi('interno', 'x', 500)).mockResolvedValueOnce(vacio)
    const c = crearCargaRentabilidad({ pedir, alCambiar: () => {}, completo: () => true })
    await c.cargar(periodo)
    await c.reintentar()
    expect(pedir).toHaveBeenCalledTimes(2)
    expect(pedir.mock.calls[1][0]).toEqual(periodo)
  })
  it('el mapa: pide por días, error y reintenta', async () => {
    const estados: string[] = []
    const pedir = vi.fn().mockRejectedValueOnce(new ErrorApi('sin_permiso', 'No', 403)).mockResolvedValueOnce({} as MapaProductos)
    const c = crearCargaMapa({ pedir, alCambiar: (e) => estados.push(e.tipo) })
    await c.cargar(60)
    await c.reintentar()
    expect(pedir.mock.calls.map((x) => x[0])).toEqual([60, 60])
    expect(estados).toEqual(['cargando', 'error', 'cargando', 'listo'])
  })
})

// Auditoría 2026-12-26, U-013, y revisión de dinero: varios avisos de comisión en un renglón que nombra las cuentas.
describe('resumenAvisosComision', () => {
  const a = (cuenta: string, mensaje = `m-${cuenta}`) => ({ cuentaCobroId: 1, cuenta, medio: 'QR', cuotas: null, mensaje })

  it('con uno, el mensaje del backend', async () => {
    const { resumenAvisosComision } = await import('./rentabilidad')
    expect(resumenAvisosComision([a('Almacén MP', 'La cuenta «Almacén MP» no tiene comisión de QR cargada: se toma como cero.')])).toBe('La cuenta «Almacén MP» no tiene comisión de QR cargada: se toma como cero.')
    expect(resumenAvisosComision([])).toBe('')
  })

  it('con varios, cuántas cuentas y cuáles, sin repetir la que tiene dos medios', async () => {
    const { resumenAvisosComision } = await import('./rentabilidad')
    expect(resumenAvisosComision([a('Almacén MP'), a('Almacén MP'), a('Payway')])).toBe('Hay pagos sin comisión en 2 cuentas (Almacén MP y Payway): se toman como cero.')
    expect(resumenAvisosComision([a('Almacén MP'), a('Almacén MP')])).toBe('Hay pagos sin comisión en la cuenta «Almacén MP», en 2 medios: se toman como cero.')
  })

  it('con más de tres cuentas nombra tres y cuenta el resto', async () => {
    const { resumenAvisosComision } = await import('./rentabilidad')
    expect(resumenAvisosComision([a('A'), a('B'), a('C'), a('D'), a('E')])).toBe('Hay pagos sin comisión en 5 cuentas (A, B, C y 2 más): se toman como cero.')
  })
})
