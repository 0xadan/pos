// T-PC5-01 tandas 1 y 2 (pantalla de Ofertas): funciones puras de la lista, el formulario y el simulador.
// HU-11 @PC-5, RF-14, RF-85, RN-25, CP-58, CP-60, RNF-12 (centavos y pb enteros, sin float), AD-4, AD-9, AD-10.
//
// Contrato que asumen estas pruebas (frontend/src/lib/ofertasVista.ts):
//   Tanda 1 (lista):
//     estadoVisible(o: Oferta, ahora: Date): string          // «✓ Vigente» | «Empieza el 19/12» | «Vencida» | «Borrador» | «Terminada»
//     subtitulo(o: Oferta): string                           // «Por cantidad · 11/12 al 20/12» (Buenos Aires)
//     textoMargenPb(pb: number | null): string               // «20,6 %», «10 %», «−0,5 %», «—»
//     marca(o, idsAlerta: readonly number[]): 'bajo-piso' | 'costo-estimado' | null
//     filtrar(ofertas, chip: 'todas'|'activas'|'borradores'|'terminadas'|'bajo-piso', idsAlerta, ahora): Oferta[]
//     textoAvisoPiso(n: number): string
//   Tanda 2 (ficha y simulador):
//     inicioDiaBA(yyyyMmDd) / finDiaBA(yyyyMmDd) → instante UTC ISO; parsearPb(texto): number | null (AD-9)
//     FormOferta { titulo, tipo, cantidadMinima, precio, descuentoPesos, descuentoPct, margenMinimo (textos),
//       desde, hasta ('YYYY-MM-DD' en Buenos Aires), items: { productoId, tipoProducto, cantidad (texto), rol }[], … }
//     formNuevo(margenPb: number | null, hoy: string): FormOferta;  formDesdeOferta(o): FormOferta
//     cuerpoOferta(form): cuerpo del contrato (snake_case; sin clave si el margen está vacío; fechas originales
//       si no se tocaron); listoParaSimular(form): boolean
//     filasSimulador(ev, tipo): { filas: { rotulo: string; valor: string }[]; pie: string | null }
//     modoFicha(o: Oferta | null, conVentas: boolean): 'nueva'|'borrador'|'activa'|'con-ventas'|'terminada'
//     Forzado de AD-4: forzadoInicial() → { mensaje: null, pendiente: false }; forzadoBajoPiso(f, mensaje);
//       forzadoPedir(f) (tocó «Guardar igual · PIN»); forzadoEditar(f) (cualquier edición lo borra);
//       cuerpoForzado(form, pin) → cuerpoOferta(form) + { forzar_bajo_piso: true, pin } del formulario vigente.
import { describe, expect, it } from 'vitest'
import type { EvaluacionOferta, ItemOferta, Oferta } from './ofertasApi'
import {
  preguntaPerdida,
  cuerpoForzado,
  erroresOferta,
  faltaParaSimular,
  camposInvalidos,
  cuerpoOferta,
  textoTodoElGrupo,
  estadoVisible,
  filasSimulador,
  filtrar,
  finDiaBA,
  forzadoBajoPiso,
  forzadoEditar,
  forzadoInicial,
  forzadoPedir,
  formDesdeOferta,
  formNuevo,
  inicioDiaBA,
  listoParaSimular,
  marca,
  modoFicha,
  textoSinGuardar,
  parsearPb,
  subtitulo,
  textoAvisoPiso,
  textoMargenPb,
 ordenarLista,
} from './ofertasVista'
import { parsearCentavos } from './dinero'
import fixture from './fixtures/oferta.json'

// «Hoy» de las pruebas: 17/12/2026 12:00 en Buenos Aires.
const AHORA = new Date('2026-12-17T15:00:00.000Z')

function evaluacion(p: Partial<EvaluacionOferta> = {}): EvaluacionOferta {
  return {
    precioNormalCentavos: 0,
    precioOfertaCentavos: 0,
    descuentoCentavos: 0,
    costoTotalCentavos: 0,
    costoEstimado: false,
    margenCentavos: 0,
    margenPb: null,
    margenSinOfertaCentavos: 0,
    margenRequeridoCentavos: 0,
    cumplePiso: true,
    descuentoMaximoSeguroCentavos: 0,
    ventasExtraCada100: null,
    noAlcanza: false,
    ...p,
  }
}

// Día en Buenos Aires (UTC−3 fijo): desde 00:00 = 03:00Z; hasta 23:59:59.999 = 02:59:59.999Z del día siguiente.
const desde = (dia: string) => `2026-12-${dia}T03:00:00.000Z`
const hasta = (dia: number) => new Date(Date.UTC(2026, 11, dia + 1, 2, 59, 59, 999)).toISOString() // dia 31 → 2027-01-01

function oferta(p: Partial<Oferta> & { id: number; titulo: string }): Oferta {
  return {
    tipo: 'PRECIO',
    estado: 'ACTIVA',
    origen: 'MANUAL',
    precioCentavos: null,
    cantidadMinima: null,
    descuentoCentavos: null,
    descuentoPb: null,
    margenMinimoPb: 1500,
    vigenciaDesde: desde('01'),
    vigenciaHasta: hasta(31),
    vigente: true,
    items: [],
    evaluacion: evaluacion(),
    createdAt: '2026-11-30T12:00:00.000Z',
    updatedAt: '2026-11-30T12:00:00.000Z',
    ...p,
  }
}

// Las 7 filas del dibujo Ofertas, en su orden.
const YOGURES = oferta({ id: 1, titulo: '2 Yogures Tregar 900ml a $3.500', tipo: 'CANTIDAD', vigenciaDesde: desde('11'), vigenciaHasta: hasta(20), evaluacion: evaluacion({ margenPb: 2060 }) })
const HAMBURGUESA = oferta({ id: 2, titulo: 'Hamburguesa + pan: 100 g de cheddar con $300 menos', tipo: 'CRUZADA', vigenciaDesde: desde('12'), vigenciaHasta: hasta(31), evaluacion: evaluacion({ margenPb: 1734 }) })
const FIDEOS = oferta({ id: 3, titulo: 'Fideos Matarazzo 500 g a $1.100', vigenciaDesde: desde('01'), vigenciaHasta: hasta(24), evaluacion: evaluacion({ margenPb: 1000, costoEstimado: true, cumplePiso: false }) })
const MATE = oferta({ id: 4, titulo: 'Combo mate: yerba + azúcar a $5.500', tipo: 'COMBO', vigenciaDesde: desde('19'), vigenciaHasta: hasta(21), vigente: false, evaluacion: evaluacion({ margenPb: 1820, costoEstimado: true }) })
const COCA = oferta({ id: 5, titulo: 'Coca-Cola 2,25 L a $1.350', estado: 'BORRADOR', vigenciaDesde: desde('20'), vigenciaHasta: hasta(27), vigente: false, evaluacion: evaluacion({ margenPb: 1640 }) })
const ALFAJORES = oferta({ id: 6, titulo: '3 Alfajores Jorgito a $2.000', tipo: 'CANTIDAD', vigenciaDesde: desde('01'), vigenciaHasta: hasta(7), vigente: false, evaluacion: evaluacion({ margenPb: 2100 }) })
const MERIENDA = oferta({ id: 7, titulo: 'Combo merienda: galletitas + leche a $2.400', tipo: 'COMBO', estado: 'FINALIZADA', vigenciaDesde: '2026-11-20T03:00:00.000Z', vigenciaHasta: '2026-12-01T02:59:59.999Z', vigente: false, evaluacion: evaluacion({ margenPb: 2000, costoEstimado: true }) })
const LISTA = [YOGURES, HAMBURGUESA, FIDEOS, MATE, COCA, ALFAJORES, MERIENDA]

describe('estadoVisible y subtitulo (dibujo Ofertas)', () => {
  // HU-11, decisión 1 del Dueño: los 5 estados que ve la persona.
  it.each([
    [YOGURES, '✓ Vigente'],
    [HAMBURGUESA, '✓ Vigente'],
    [FIDEOS, '✓ Vigente'],
    [MATE, 'Empieza el 19/12'],
    [COCA, 'Borrador'],
    [ALFAJORES, 'Vencida'],
    [MERIENDA, 'Terminada'],
  ])('%#: estado visible', (o, esperado) => {
    expect(estadoVisible(o, AHORA)).toBe(esperado)
  })

  // HU-11: tipo · desde al hasta, en hora de Buenos Aires (el fin de día cae a las 02:59Z del día siguiente).
  it.each([
    [YOGURES, 'Por cantidad · 11/12 al 20/12'],
    [HAMBURGUESA, 'Venta cruzada · 12/12 al 31/12'],
    [FIDEOS, 'Precio · 01/12 al 24/12'],
    [MATE, 'Combo · 19/12 al 21/12'],
    [COCA, 'Precio · 20/12 al 27/12'],
    [ALFAJORES, 'Por cantidad · 01/12 al 07/12'],
  ])('%#: subtítulo', (o, esperado) => {
    expect(subtitulo(o)).toBe(esperado)
  })
})

describe('textoMargenPb', () => {
  // RNF-12: pb enteros, un decimal truncado con enteros (sin float).
  it('2060 → «20,6 %», 1734 → «17,34 %», 1000 → «10 %», null → «—»', () => {
    expect(textoMargenPb(2060)).toBe('20,6 %')
    expect(textoMargenPb(1734)).toBe('17,34 %')
    expect(textoMargenPb(825)).toBe('8,25 %')
    expect(textoMargenPb(2065)).toBe('20,65 %')
    expect(textoMargenPb(1000)).toBe('10 %')
    expect(textoMargenPb(1820)).toBe('18,2 %')
    expect(textoMargenPb(2100)).toBe('21 %')
    expect(textoMargenPb(null)).toBe('—')
  })
  // AD-9: negativos (margen bajo costo) con signo menos, sin romper el truncado.
  it('negativos: −50 → «−0,5 %»; −5 → «−0,05 %»; −1666 → «−16,66 %»; 0 → «0 %»', () => {
    expect(textoMargenPb(-50)).toBe('−0,5 %')
    expect(textoMargenPb(-5)).toBe('−0,05 %')
    expect(textoMargenPb(-1666)).toBe('−16,66 %')
    expect(textoMargenPb(0)).toBe('0 %')
  })
})

describe('marca', () => {
  // CP-60, RN-25: «bajo el piso» gana sobre «costo estimado».
  it('bajo el piso gana sobre costo estimado; si no, costo estimado; si no, nada', () => {
    expect(marca(FIDEOS, [3])).toBe('bajo-piso')
    expect(marca(FIDEOS, [])).toBe('costo-estimado')
    expect(marca(MATE, [])).toBe('costo-estimado')
    expect(marca(YOGURES, [])).toBeNull()
    expect(marca(YOGURES, [3])).toBeNull()
  })
})

describe('filtrar', () => {
  const ids = (l: Oferta[]) => l.map((o) => o.id)
  // HU-11, decisión 1: «Terminadas» incluye las vencidas; «Activas» incluye «Empieza el…»; orden del backend.
  it('todas deja las 7 en el orden recibido', () => {
    expect(ids(filtrar(LISTA, 'todas', [3], AHORA))).toEqual([1, 2, 3, 4, 5, 6, 7])
  })
  it('activas = ACTIVA no vencida (incluye la que empieza el 19/12)', () => {
    expect(ids(filtrar(LISTA, 'activas', [3], AHORA))).toEqual([1, 2, 3, 4])
  })
  it('borradores = solo BORRADOR', () => {
    expect(ids(filtrar(LISTA, 'borradores', [3], AHORA))).toEqual([5])
  })
  it('terminadas = FINALIZADA + vencidas', () => {
    expect(ids(filtrar(LISTA, 'terminadas', [3], AHORA))).toEqual([6, 7])
  })
  // CP-60: el chip «Bajo el piso» deja solo las de alertas (el aviso «Ver» elige este chip).
  it('bajo-piso = las que están en alertas (solo los fideos)', () => {
    expect(ids(filtrar(LISTA, 'bajo-piso', [3], AHORA))).toEqual([3])
    expect(filtrar(LISTA, 'bajo-piso', [], AHORA)).toEqual([])
  })
})

describe('textoAvisoPiso', () => {
  // CP-60, dibujo Ofertas; el plural lo aprobó el Dueño delegado (diferencia 4).
  it('singular y plural', () => {
    expect(textoAvisoPiso(1)).toBe('1 oferta quedó bajo el margen mínimo.')
    expect(textoAvisoPiso(2)).toBe('2 ofertas quedaron bajo el margen mínimo.')
  })
})

describe('fechas de Buenos Aires', () => {
  // RN-25 / contrato: el frontend arma el fin de día en Buenos Aires (UTC−3 fijo).
  it('inicioDiaBA y finDiaBA exactos', () => {
    expect(inicioDiaBA('2026-12-12')).toBe('2026-12-12T03:00:00.000Z')
    expect(finDiaBA('2026-12-31')).toBe('2027-01-01T02:59:59.999Z')
    expect(finDiaBA('2026-12-20')).toBe('2026-12-21T02:59:59.999Z')
  })
})

describe('parsearPb (AD-9: porcentajes por texto, sin float)', () => {
  it('coma o punto, hasta 2 decimales', () => {
    expect(parsearPb('8,2')).toBe(820)
    expect(parsearPb('8.2')).toBe(820)
    expect(parsearPb('8,25')).toBe(825)
    expect(parsearPb('15')).toBe(1500)
    expect(parsearPb(' 15 ')).toBe(1500)
    expect(parsearPb('0')).toBe(0)
    expect(parsearPb('100')).toBe(10_000)
  })
  it('más de 2 decimales, letras, negativos y vacío son error (null)', () => {
    expect(parsearPb('8,255')).toBeNull()
    expect(parsearPb('abc')).toBeNull()
    expect(parsearPb('-5')).toBeNull()
    expect(parsearPb('')).toBeNull()
    expect(parsearPb('8,')).toBeNull()
  })
  it('AD-9: más de 5 dígitos enteros es error y «00,5» cuenta como 0,5', () => {
    expect(parsearPb('100000')).toBeNull()
    expect(parsearPb('123456,5')).toBeNull()
    expect(parsearPb('99999')).toBe(9_999_900)
    expect(parsearPb('00,5')).toBe(50)
    expect(parsearPb('0,05')).toBe(5)
  })
})

// --- Formulario ---
function formCon(p: Partial<ReturnType<typeof formNuevo>>) {
  return { ...formNuevo(null, '2026-12-17'), ...p }
}
const item = (productoId: number, cantidad: string, rol: string, tipoProducto: 'NORMAL' | 'PESABLE' = 'NORMAL') => ({ productoId, tipoProducto, cantidad, rol })

describe('formNuevo', () => {
  // H5: el margen mínimo arranca con el valor configurado, o vacío si no viene (y entonces no se manda).
  it('margen 1500 → «15»; sin margen → vacío; desde = hoy', () => {
    expect(formNuevo(1500, '2026-12-17').margenMinimo).toBe('15')
    expect(formNuevo(null, '2026-12-17').margenMinimo).toBe('')
    expect(formNuevo(null, '2026-12-17').desde).toBe('2026-12-17')
  })
})

describe('oferta de todo un grupo (RF-14, RF-93, CP-100)', () => {
  const grupo = { id: 4, nombre: 'Pepsi 1,5 L', cantidadProductos: 3 }
  const base = { titulo: '2 Pepsi', desde: '2026-12-26', hasta: '2027-01-10', precio: '3500', cantidadMinima: '2' }
  it('manda el grupo en precio y por cantidad, nunca en un combo', () => {
    const f = formCon({ ...base, tipo: 'CANTIDAD', items: [item(9, '1', 'ITEM')], grupo })
    expect(cuerpoOferta(f).grupo_precio_id).toBe(4)
    expect(cuerpoOferta({ ...f, tipo: 'PRECIO' }).grupo_precio_id).toBe(4)
    expect(cuerpoOferta({ ...f, tipo: 'COMBO' })).not.toHaveProperty('grupo_precio_id')
    expect(cuerpoOferta({ ...f, grupo: undefined })).not.toHaveProperty('grupo_precio_id')
  })
  it('el texto de la casilla', () => {
    expect(textoTodoElGrupo(grupo, 'CANTIDAD')).toBe('Todo el grupo Pepsi 1,5 L (3 productos), se pueden mezclar')
    expect(textoTodoElGrupo({ ...grupo, nombre: '', cantidadProductos: 1 }, 'PRECIO')).toBe('Todo el grupo (1 producto)')
  })
})

describe('cuerpoOferta', () => {
  const base = { titulo: 'x', desde: '2026-12-12', hasta: '2026-12-31', margenMinimo: '' }

  // HU-11, CP-26 @PC-5 «La oferta se aplica en caja»: 2 yogures a $3.500 (ítem de 1000 y cantidad_minima 2).
  it('CANTIDAD: un ítem ITEM de 1000, cantidad_minima 2 y precio en centavos', () => {
    const c = cuerpoOferta(formCon({ ...base, titulo: '2 Yogures Tregar 900ml a $3.500', tipo: 'CANTIDAD', cantidadMinima: '2', precio: '3500', items: [item(9, '1', 'ITEM')] }))
    expect(c).toMatchObject({
      titulo: '2 Yogures Tregar 900ml a $3.500',
      tipo: 'CANTIDAD',
      cantidad_minima: 2,
      precio_centavos: 350_000,
      vigencia_desde: '2026-12-12T03:00:00.000Z',
      vigencia_hasta: '2027-01-01T02:59:59.999Z',
      items: [{ producto_id: 9, cantidad_milesimas: 1000, rol: 'ITEM' }],
    })
  })

  // RF-14: PRECIO lleva un ítem de 1000 y no manda cantidad_minima.
  it('PRECIO: un ítem de 1000 y sin cantidad_minima', () => {
    const c = cuerpoOferta(formCon({ ...base, tipo: 'PRECIO', precio: '1100', items: [item(9, '1', 'ITEM')] }))
    expect(c.precio_centavos).toBe(110_000)
    expect(c.items).toEqual([{ producto_id: 9, cantidad_milesimas: 1000, rol: 'ITEM' }])
    expect(c).not.toHaveProperty('cantidad_minima')
  })

  // RF-14: el combo lleva cada ítem con su cantidad en unidades × 1000.
  it('COMBO: cada ítem con su cantidad (2 → 2000)', () => {
    const c = cuerpoOferta(formCon({ ...base, tipo: 'COMBO', precio: '5500', items: [item(1, '1', 'ITEM'), item(2, '2', 'ITEM')] }))
    expect(c.items).toEqual([
      { producto_id: 1, cantidad_milesimas: 1000, rol: 'ITEM' },
      { producto_id: 2, cantidad_milesimas: 2000, rol: 'ITEM' },
    ])
  })

  // RN-18 / dibujo OfertaCruzada: 4 hamburguesas → 4000; 100 g de cheddar (pesable) → 100 (gramos = milésimas).
  it('CRUZADA: DISPARADOR 4 hamburguesas → 4000 y COMPLEMENTO pesable 100 g → 100', () => {
    const c = cuerpoOferta(formCon({ ...base, tipo: 'CRUZADA', descuentoPesos: '300', items: [item(3, '4', 'DISPARADOR'), item(8, '100', 'COMPLEMENTO', 'PESABLE')] }))
    expect(c.items).toEqual([
      { producto_id: 3, cantidad_milesimas: 4000, rol: 'DISPARADOR' },
      { producto_id: 8, cantidad_milesimas: 100, rol: 'COMPLEMENTO' },
    ])
    expect(c.descuento_centavos).toBe(30_000)
  })

  // RN-25 / CP-58: «$300» → 30000 centavos; «15» → 1500 pb (sin float).
  it('descuento «$300» da 30000 centavos y «15» da 1500 pb', () => {
    const pesos = cuerpoOferta(formCon({ ...base, tipo: 'CRUZADA', descuentoPesos: '300', items: [item(3, '1', 'DISPARADOR'), item(4, '1', 'COMPLEMENTO')] }))
    expect(pesos.descuento_centavos).toBe(30_000)
    expect(pesos).not.toHaveProperty('descuento_pb')
    const pct = cuerpoOferta(formCon({ ...base, tipo: 'CRUZADA', descuentoPct: '15', items: [item(3, '1', 'DISPARADOR'), item(4, '1', 'COMPLEMENTO')] }))
    expect(pct.descuento_pb).toBe(1500)
    expect(pct).not.toHaveProperty('descuento_centavos')
  })

  // Contrato: «Indicá el descuento en pesos o en porcentaje, no los dos.» lo dice el backend: el frontend manda las dos claves.
  it('con «en $» y «en %» llenos van las dos claves', () => {
    const c = cuerpoOferta(formCon({ ...base, tipo: 'CRUZADA', descuentoPesos: '300', descuentoPct: '15', items: [item(3, '1', 'DISPARADOR'), item(4, '1', 'COMPLEMENTO')] }))
    expect(c.descuento_centavos).toBe(30_000)
    expect(c.descuento_pb).toBe(1500)
  })

  // RN-25, H5: margen vacío → no se manda la clave (el backend usa el configurado); «12,5» → 1250.
  it('margen mínimo vacío no manda la clave; con valor, en pb', () => {
    const vacio = JSON.parse(JSON.stringify(cuerpoOferta(formCon({ ...base, tipo: 'PRECIO', precio: '1100', items: [item(9, '1', 'ITEM')] }))))
    expect(vacio).not.toHaveProperty('margen_minimo_pb')
    const con = cuerpoOferta(formCon({ ...base, margenMinimo: '12,5', tipo: 'PRECIO', precio: '1100', items: [item(9, '1', 'ITEM')] }))
    expect(con.margen_minimo_pb).toBe(1250)
  })

  // AD-5 / plan tanda 2: editar solo el título no corre las fechas (se conservan los instantes originales).
  it('fechas sin tocar → los instantes originales del backend', () => {
    const o = oferta({ id: 12, titulo: 'x', vigenciaDesde: '2026-12-12T03:00:00.000Z', vigenciaHasta: '2026-12-31T18:30:00.000Z' })
    const f = formDesdeOferta(o)
    // el fin original no cae en el borde del día: si se rearmara desde «hasta» cambiaría.
    expect(cuerpoOferta(f).vigencia_hasta).toBe('2026-12-31T18:30:00.000Z')
    expect(cuerpoOferta(f).vigencia_desde).toBe('2026-12-12T03:00:00.000Z')
    // Si la persona toca «Hasta», se arma el fin de día en Buenos Aires.
    expect(cuerpoOferta({ ...f, hasta: '2026-12-20' }).vigencia_hasta).toBe('2026-12-21T02:59:59.999Z')
  })
})

describe('formDesdeOferta', () => {
  // HU-11: la ficha de una oferta guardada vuelve a mostrar los mismos valores.
  it('la cruzada del fixture: tipo, título, fechas en Buenos Aires, descuento y productos', () => {
    const o = (fixture.oferta as unknown) as Record<string, unknown>
    const of = {
      ...oferta({ id: 12, titulo: String(o.titulo), tipo: 'CRUZADA', descuentoCentavos: 42_000, margenMinimoPb: 1500, vigenciaDesde: '2026-12-12T03:00:00.000Z', vigenciaHasta: '2027-01-01T02:59:59.999Z' }),
      items: [
        { productoId: 3, nombre: 'Hamburguesa', tipoProducto: 'NORMAL', cantidadMilesimas: 1000, rol: 'DISPARADOR' },
        { productoId: 4, nombre: 'Pan', tipoProducto: 'NORMAL', cantidadMilesimas: 1000, rol: 'COMPLEMENTO' },
      ] as ItemOferta[],
    }
    const f = formDesdeOferta(of)
    expect(f.tipo).toBe('CRUZADA')
    expect(f.desde).toBe('2026-12-12')
    expect(f.hasta).toBe('2026-12-31')
    expect(f.margenMinimo).toBe('15')
    expect(parsearCentavos(f.descuentoPesos)).toBe(42_000)
    expect(f.items.map((i) => [i.productoId, i.cantidad, i.rol])).toEqual([
      [3, '1', 'DISPARADOR'],
      [4, '1', 'COMPLEMENTO'],
    ])
  })
})

describe('listoParaSimular', () => {
  // Plan: el simulador solo pide /simular con datos completos; sin datos no hay pedido.
  it('falta título, producto o importe → false; cruzada completa → true', () => {
    expect(listoParaSimular(formNuevo(null, '2026-12-17'))).toBe(false)
    const cruzada = formCon({ tipo: 'CRUZADA', titulo: 'x', descuentoPesos: '420', hasta: '2026-12-31', items: [item(3, '1', 'DISPARADOR'), item(4, '1', 'COMPLEMENTO')] })
    expect(listoParaSimular(cruzada)).toBe(true)
    expect(listoParaSimular({ ...cruzada, items: [item(3, '1', 'DISPARADOR')] })).toBe(false)
    expect(listoParaSimular({ ...cruzada, descuentoPesos: '', descuentoPct: '' })).toBe(false)
  })
})

describe('camposInvalidos (dinero: nada se omite en silencio)', () => {
  const ok = formCon({ tipo: 'CRUZADA', titulo: 'x', descuentoPesos: '420', hasta: '2026-12-31', margenMinimo: '8', items: [item(3, '1', 'DISPARADOR'), item(4, '1', 'COMPLEMENTO')] })
  it('un formulario sano no tiene inválidos; el margen vacío se puede omitir', () => {
    expect(camposInvalidos(ok)).toEqual([])
    expect(camposInvalidos({ ...ok, margenMinimo: '' })).toEqual([])
  })
  it('margen «8,255» y «abc» se marcan y frenan el simulador', () => {
    for (const m of ['8,255', 'abc']) {
      const f = { ...ok, margenMinimo: m }
      expect(camposInvalidos(f).map((c) => c.campo)).toEqual(['margenMinimo'])
      expect(listoParaSimular(f)).toBe(false)
    }
    expect(camposInvalidos({ ...ok, margenMinimo: '8,255' })[0].mensaje).toBe('Revisá el margen mínimo: hasta 2 decimales.')
  })
  it('descuentos de la cruzada, cantidad mínima y cantidades de ítem inválidos', () => {
    expect(camposInvalidos({ ...ok, descuentoPesos: '4x' }).map((c) => c.campo)).toEqual(['descuentoPesos'])
    expect(camposInvalidos({ ...ok, descuentoPct: '1,234' }).map((c) => c.campo)).toEqual(['descuentoPct'])
    const cant = formCon({ tipo: 'CANTIDAD', titulo: 'x', cantidadMinima: 'dos', precio: '3500', hasta: '2026-12-31', items: [item(9, '1', 'ITEM')] })
    expect(camposInvalidos(cant).map((c) => c.campo)).toEqual(['cantidadMinima'])
    const combo = formCon({ tipo: 'COMBO', titulo: 'x', precio: '100', hasta: '2026-12-31', items: [item(1, '0', 'ITEM'), item(2, '1', 'ITEM')] })
    expect(camposInvalidos(combo).map((c) => c.campo)).toEqual(['cantidadItem'])
  })
})

describe('filasSimulador', () => {
  it('seguro mayor al precio normal (mismo cálculo que el 409 del backend) → «—»', () => {
    const base = { precioNormalCentavos: 10_000, precioOfertaCentavos: 9_000, costoTotalCentavos: 5_000, costoEstimado: false, margenSinOfertaCentavos: 5_000, margenRequeridoCentavos: 500, descuentoMaximoSeguroCentavos: 20_000, ventasExtraCada100: null } as unknown as EvaluacionOferta
    expect(filasSimulador(base, 'PRECIO').filas.at(-1)?.valor).toBe('—')
  })
  const ev = (fixture.oferta.evaluacion as Record<string, unknown>)
  const evFixture: EvaluacionOferta = {
    precioNormalCentavos: Number(ev.precio_normal_centavos),
    precioOfertaCentavos: Number(ev.precio_oferta_centavos),
    descuentoCentavos: Number(ev.descuento_centavos),
    costoTotalCentavos: Number(ev.costo_total_centavos),
    costoEstimado: false,
    margenCentavos: Number(ev.margen_centavos),
    margenPb: 1500,
    margenSinOfertaCentavos: Number(ev.margen_sin_oferta_centavos),
    margenRequeridoCentavos: Number(ev.margen_requerido_centavos),
    cumplePiso: true,
    descuentoMaximoSeguroCentavos: 42_000,
    ventasExtraCada100: 140,
    noAlcanza: false,
  }
  const valor = (s: ReturnType<typeof filasSimulador>, rotulo: string) => s.filas.find((f) => f.rotulo === rotulo)?.valor

  // CP-58, RF-85 b: CRUZADA muestra «Descuento máximo seguro $420»; costo real; pie con las ventas extra.
  it('CRUZADA: «Descuento máximo seguro» $420, «Costo real» y el pie', () => {
    const s = filasSimulador(evFixture, 'CRUZADA')
    expect(s.filas).toHaveLength(6)
    expect(valor(s, 'Descuento máximo seguro')).toBe('$420')
    expect(valor(s, 'Costo real')).toBe('$2.000')
    expect(valor(s, 'Precio normal')).toBe('$2.720')
    expect(valor(s, 'Margen mínimo')).toBe('$300')
    expect(s.pie).toBe('Para ganar lo mismo: 140 ventas más cada 100')
  })

  // RN-17, dibujo OfertaTerminada: el combo con costo estimado dice «Costo estimado $2.000» y «Precio mínimo seguro $2.300».
  it('COMBO con costo estimado: «Costo estimado $2.000» y «Precio mínimo seguro $2.300»', () => {
    const s = filasSimulador({ ...evFixture, costoEstimado: true }, 'COMBO')
    expect(valor(s, 'Costo estimado')).toBe('$2.000')
    expect(valor(s, 'Costo real')).toBeUndefined()
    expect(valor(s, 'Precio mínimo seguro')).toBe('$2.300')
    expect(valor(s, 'Descuento máximo seguro')).toBeUndefined()
  })

  // AD-10: con descuento máximo seguro 0 no hay precio/descuento seguro que mostrar: «—», sin restar.
  it('descuento máximo seguro 0 muestra «—» (cruzada y precio)', () => {
    const cero = { ...evFixture, descuentoMaximoSeguroCentavos: 0, cumplePiso: false }
    expect(valor(filasSimulador(cero, 'CRUZADA'), 'Descuento máximo seguro')).toBe('—')
    expect(valor(filasSimulador(cero, 'PRECIO'), 'Precio mínimo seguro')).toBe('—')
  })

  // RF-85 b: sin ventas extra calculables (no alcanza) no hay pie.
  it('ventas_extra_cada_100 null → pie null', () => {
    expect(filasSimulador({ ...evFixture, ventasExtraCada100: null, noAlcanza: true }, 'CRUZADA').pie).toBeNull()
  })
})

describe('modoFicha', () => {
  const base = oferta({ id: 1, titulo: 'x' })
  // AD-5, decisiones 4 y 7: los 5 modos de la ficha.
  it('nueva, borrador, activa, con-ventas y terminada', () => {
    expect(modoFicha(null, false)).toBe('nueva')
    expect(modoFicha({ ...base, estado: 'BORRADOR' }, false)).toBe('borrador')
    expect(modoFicha({ ...base, estado: 'ACTIVA' }, false)).toBe('activa')
    expect(modoFicha({ ...base, estado: 'ACTIVA' }, true)).toBe('con-ventas')
    expect(modoFicha({ ...base, estado: 'FINALIZADA' }, false)).toBe('terminada')
    expect(modoFicha({ ...base, estado: 'FINALIZADA' }, true)).toBe('terminada')
  })
})

describe('forzado de «bajo el piso» (AD-4)', () => {
  const MSG = 'La oferta queda por debajo del margen mínimo (15 %). El descuento máximo seguro es $420.'
  const form = formCon({ titulo: 'Hamburguesa + pan con $500', tipo: 'CRUZADA', descuentoPesos: '500', hasta: '2026-12-31', items: [item(3, '1', 'DISPARADOR'), item(4, '1', 'COMPLEMENTO')] })

  // RN-25: el 409 deja el mensaje en la caja roja; «Guardar igual · PIN» deja el forzado pendiente.
  it('el 409 guarda el mensaje; pedir el PIN deja el forzado pendiente', () => {
    const f1 = forzadoBajoPiso(forzadoInicial(), MSG)
    expect(f1).toEqual({ mensaje: MSG, pendiente: false })
    expect(forzadoPedir(f1)).toEqual({ mensaje: MSG, pendiente: true })
  })

  // AD-4: cualquier edición del formulario borra la caja roja y el forzado pendiente.
  it('cualquier edición borra el mensaje y el forzado pendiente', () => {
    const pendiente = forzadoPedir(forzadoBajoPiso(forzadoInicial(), MSG))
    expect(forzadoEditar(pendiente)).toEqual({ mensaje: null, pendiente: false })
    expect(forzadoEditar(forzadoInicial())).toEqual({ mensaje: null, pendiente: false })
  })

  // AD-4: el pedido con PIN se arma del formulario vigente, no de uno anterior; lleva forzar_bajo_piso y pin.
  it('el pedido con PIN sale del formulario vigente', () => {
    const editado = { ...form, descuentoPesos: '420' }
    const c = cuerpoForzado(editado, '123456')
    expect(c.descuento_centavos).toBe(42_000)
    expect(c.forzar_bajo_piso).toBe(true)
    expect(c.pin).toBe('123456')
    expect(cuerpoForzado(form, '123456').descuento_centavos).toBe(50_000)
  })
})

// Lienzo 00f4, OfeFichaPanel: atajos de «Cuándo».
describe('atajos de «Cuándo»', () => {
  it('«Hoy» es hoy; «Este finde», el domingo que viene (hoy si es domingo); «Hasta fin de mes», el último día', async () => {
    const { hastaDeAtajo, diaMesDeFecha } = await import('./ofertasVista')
    expect(hastaDeAtajo('hoy', '2026-12-20')).toBe('2026-12-20')
    expect(hastaDeAtajo('finde', '2026-12-16')).toBe('2026-12-20') // miércoles
    expect(hastaDeAtajo('finde', '2026-12-19')).toBe('2026-12-20') // sábado
    expect(hastaDeAtajo('finde', '2026-12-20')).toBe('2026-12-20') // domingo
    expect(hastaDeAtajo('finde', '2026-12-28')).toBe('2027-01-03') // cruza el año
    expect(hastaDeAtajo('mes', '2026-12-11')).toBe('2026-12-31')
    expect(hastaDeAtajo('mes', '2028-02-03')).toBe('2028-02-29')
    expect(diaMesDeFecha('2026-12-11')).toBe('11/12')
  })
})

describe('ordenarLista (P-Ofertas)', () => {
  it('vigentes, programadas, borradores y al final las terminadas o vencidas; dentro de cada grupo no reordena', () => {
    const o = (id: number, p: Partial<Oferta> = {}) => oferta({ id, titulo: `O${id}`, ...p })
    const l = [
      o(1, { estado: 'FINALIZADA' }),
      o(2, { estado: 'BORRADOR' }),
      o(3),
      o(4, { vigenciaDesde: desde('20'), vigenciaHasta: hasta(31) }),
      o(5, { vigenciaHasta: hasta(5) }),
      o(6),
    ]
    expect(ordenarLista(l, new Date('2026-12-10T15:00:00Z')).map((x) => x.id)).toEqual([3, 6, 4, 2, 1, 5])
  })
})

// U-095, U-072, U-096: todos los errores juntos, en el orden de la ficha, y qué falta para «¿Conviene?».
describe('erroresOferta y faltaParaSimular', () => {
  const lleno = { titulo: 'x', desde: '2026-12-12', hasta: '2026-12-31', margenMinimo: '' }
  const campos = (f: ReturnType<typeof formCon>) => erroresOferta(f, 'pesos').map((e) => e.campo)

  it('oferta nueva vacía: título, producto, precio y «Hasta», de una vez', () => {
    const f = formCon({ titulo: '', desde: '2026-12-12', hasta: '', margenMinimo: '' })
    expect(erroresOferta(f, 'pesos')).toEqual([
      { campo: 'titulo', mensaje: 'Poné un título.' },
      { campo: 'productos', mensaje: 'Elegí un producto.' },
      { campo: 'precio', mensaje: 'Poné el precio.' },
      { campo: 'hasta', mensaje: 'Poné hasta cuándo.' },
    ])
  })
  it('completa no tiene errores', () => {
    expect(campos(formCon({ ...lleno, precio: '900', items: [item(1, '1', 'ITEM')] }))).toEqual([])
  })
  it('por cantidad, combo y venta cruzada piden lo suyo', () => {
    expect(campos(formCon({ ...lleno, tipo: 'CANTIDAD', precio: '900', items: [item(1, '1', 'ITEM')] }))).toEqual(['cantidadMinima'])
    expect(campos(formCon({ ...lleno, tipo: 'COMBO', precio: '900', items: [item(1, '1', 'ITEM')] }))).toEqual(['productos'])
    expect(campos(formCon({ ...lleno, tipo: 'CRUZADA', items: [item(1, '1', 'DISPARADOR')] }))).toEqual(['complemento', 'descuentoPesos'])
    expect(erroresOferta(formCon({ ...lleno, tipo: 'CRUZADA', items: [] }), 'pct').map((e) => e.campo)).toEqual(['productos', 'complemento', 'descuentoPct'])
  })
  it('lo mal escrito va en su campo y «Hasta» antes de «Desde» también', () => {
    expect(campos(formCon({ ...lleno, hasta: '2026-12-01', precio: '1,234', items: [item(1, '1', 'ITEM')] }))).toEqual(['precio', 'hasta'])
    expect(campos(formCon({ ...lleno, precio: '0', desde: '', items: [item(1, '1', 'ITEM')] }))).toEqual(['precio', 'desde'])
  })
  it('«¿Conviene?»: con el precio puesto nombra lo que falta de verdad', () => {
    expect(faltaParaSimular(formCon({ titulo: '', desde: '2026-12-12', hasta: '', precio: '900', items: [item(1, '1', 'ITEM')] }))).toEqual(['el título', 'la fecha «Hasta»'])
    expect(faltaParaSimular(formCon({ ...lleno, precio: '900', items: [item(1, '1', 'ITEM')] }))).toEqual([])
  })
})

// U-132 ($): un combo que perdía plata (−$44,62) se activó sin ninguna parada. El importe lo calcula el backend.
describe('preguntaPerdida (U-132)', () => {
  it('con ganancia negativa pregunta con el importe exacto', () => {
    expect(preguntaPerdida(evaluacion({ margenCentavos: -4462 }), 'COMBO', false)).toBe('Con este precio perdés $44,62 por combo.')
    expect(preguntaPerdida(evaluacion({ margenCentavos: -5 }), 'PRECIO', false)).toBe('Con este precio perdés $0,05 por unidad.')
    expect(preguntaPerdida(evaluacion({ margenCentavos: -100_000 }), 'PRECIO', true)).toBe('Con este precio perdés $1.000 por kilo.')
    expect(preguntaPerdida(evaluacion({ margenCentavos: -4462 }), 'CANTIDAD', false)).toBe('Con este precio perdés $44,62 por lote.')
    expect(preguntaPerdida(evaluacion({ margenCentavos: -4462 }), 'CRUZADA', false)).toBe('Con este precio perdés $44,62.')
  })
  it('si no pierde, no pregunta', () => {
    expect(preguntaPerdida(evaluacion({ margenCentavos: 0 }), 'COMBO', false)).toBeNull()
    expect(preguntaPerdida(evaluacion({ margenCentavos: 4462 }), 'COMBO', false)).toBeNull()
  })
})

// Revisión de dinero de la Tanda 8 (U-132): la pregunta sale también al guardar una oferta que ya está activa.
describe('paradaPorPerdida (U-132)', () => {
  it('al activar y al guardar una activa; no al guardar un borrador', async () => {
    const { paradaPorPerdida } = await import('./ofertasVista')
    expect(paradaPorPerdida('activar', false)).toEqual({ titulo: '¿Activarla igual?', verbo: 'Activar igual' })
    expect(paradaPorPerdida('guardar', true)).toEqual({ titulo: '¿Guardarla igual?', verbo: 'Guardar igual' })
    expect(paradaPorPerdida('guardar', false)).toBeNull()
    expect(paradaPorPerdida('borrador', false)).toBeNull()
    expect(paradaPorPerdida('borrador', true)).toBeNull()
  })
})

// U-010 (tanda 8.4): una oferta nueva sin nada escrito no tiene nada para guardar.
describe('textoSinGuardar', () => {
  it('una oferta nueva vacía no dice nada; con algo escrito, «Sin guardar»', () => {
    expect(textoSinGuardar('nueva', false)).toBeNull()
    expect(textoSinGuardar('nueva', true)).toBe('Sin guardar')
  })
  it('una guardada dice «Cambios sin guardar» solo si cambió, y una terminada nunca', () => {
    expect(textoSinGuardar('activa', false)).toBeNull()
    expect(textoSinGuardar('activa', true)).toBe('Cambios sin guardar')
    expect(textoSinGuardar('terminada', true)).toBeNull()
  })
})
