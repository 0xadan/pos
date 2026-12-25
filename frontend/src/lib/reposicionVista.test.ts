// RF-18, RF-90, HU-14, RN-05, RNF-12: lógica pura de la pantalla de Reposición. Enteros, sin float.
// Plan T-PC6-02, tanda 1 (incluye «Cambios del Dueño delegado» 4 y 6).
//
// Contrato que asumen estas pruebas (frontend/src/lib/reposicionVista.ts): ver las importaciones.
import { describe, expect, it } from 'vitest'
import type { GrupoReposicion, ItemReposicion, Pedido, Reposicion, ResumenPedido } from './reposicionApi'
import {
  TOPE_CANTIDAD_MILESIMAS,
  accionError,
  borradorPorProveedor,
  cuerpoDesdeGrupo,
  cuerpoDesdePedido,
  estadoDeChip,
  fechaFila,
  insigniasGrupo,
  milesimasDeTexto,
  packDeTexto,
  proveedoresReposicion,
  puedeRestar,
  puedeSumar,
  rangoTexto,
  restarPack,
  subvista,
  sumarPack,
  textoBultos,
  textoCantidad,
  textoCantidadCampo,
  textoPack,
  textoVacio,
  validarDias,
} from './reposicionVista'

const item = (o: Partial<ItemReposicion> = {}): ItemReposicion => ({
  productoId: 7,
  nombre: 'Yerba 1kg',
  marca: null,
  tipo: 'NORMAL',
  rubroId: 1,
  rubroNombre: 'Almacén',
  categoriaId: 1,
  categoriaNombre: 'Yerbas',
  vendidoMilesimas: 24000,
  cantidadSugeridaMilesimas: 24000,
  tickets: 3,
  unidadesPorPack: 12,
  ultimoCostoCentavos: null,
  costoReal: false,
  ...o,
})

const grupo = (o: Partial<GrupoReposicion> = {}): GrupoReposicion => ({
  proveedorId: 4,
  proveedorNombre: 'Sur',
  proveedorActivo: true,
  telefono: '011 1234-5678',
  telefonoNormalizado: '5491112345678',
  telefonoValido: true,
  items: [item(), item({ productoId: 8, tipo: 'PESABLE', cantidadSugeridaMilesimas: 4200, vendidoMilesimas: 4200, unidadesPorPack: 5 })],
  ...o,
})

describe('textoCantidad', () => {
  it.each([
    [24000, 'NORMAL', '24'],
    [1000, 'NORMAL', '1'],
    [800, 'PESABLE', '800 g'],
    [1, 'PESABLE', '1 g'],
    [4200, 'PESABLE', '4,2 kg'],
    [4000, 'PESABLE', '4 kg'],
    [1000, 'PESABLE', '1 kg'],
    [1250, 'PESABLE', '1,25 kg'],
    [4005, 'PESABLE', '4,005 kg'],
    [999999000, 'NORMAL', '999999'],
  ] as const)('%i %s → «%s»', (mil, tipo, quiero) => {
    expect(textoCantidad(mil, tipo)).toBe(quiero)
  })
})

describe('textoBultos y textoPack', () => {
  it('«3 bultos» solo con pack > 1 y múltiplo exacto', () => {
    expect(textoBultos(36000, 12)).toBe('3 bultos')
    expect(textoBultos(12000, 12)).toBe('1 bulto')
    expect(textoBultos(24000, 12)).toBe('2 bultos')
  })
  it.each([
    [30000, 12],
    [36000, 1],
    [36000, 0],
    [0, 12],
  ])('%i con pack %i no muestra bultos', (mil, pack) => {
    expect(textoBultos(mil, pack)).toBeNull()
  })
  it('el pack se ve «—» en pesables', () => {
    expect(textoPack(12, 'NORMAL')).toBe('12')
    expect(textoPack(1, 'PESABLE')).toBe('—')
  })
})

describe('sumarPack y restarPack', () => {
  it('24 → 36 con pack 12 y vuelve a 24', () => {
    expect(sumarPack(24000, 12, 'NORMAL')).toBe(36000)
    expect(restarPack(36000, 12, 'NORMAL')).toBe(24000)
  })
  it('pack 1 va de a una unidad', () => {
    expect(sumarPack(5000, 1, 'NORMAL')).toBe(6000)
    expect(restarPack(5000, 1, 'NORMAL')).toBe(4000)
  })
  it('NORMAL: «−» se apaga si quedaría menos de 1 unidad', () => {
    expect(puedeRestar(12000, 12, 'NORMAL')).toBe(false)
    expect(puedeRestar(24000, 12, 'NORMAL')).toBe(true)
    expect(puedeRestar(1000, 1, 'NORMAL')).toBe(false)
    expect(puedeRestar(2000, 1, 'NORMAL')).toBe(true)
    expect(restarPack(12000, 12, 'NORMAL')).toBe(12000)
  })
  it('PESABLE va de a 1 kg y «−» se apaga si quedaría 0 o menos', () => {
    expect(sumarPack(4200, 1, 'PESABLE')).toBe(5200)
    expect(restarPack(4200, 1, 'PESABLE')).toBe(3200)
    expect(puedeRestar(1000, 1, 'PESABLE')).toBe(false)
    expect(puedeRestar(1001, 1, 'PESABLE')).toBe(true)
    expect(restarPack(800, 1, 'PESABLE')).toBe(800)
  })
  it('el tope es 999 999 999 milésimas', () => {
    expect(TOPE_CANTIDAD_MILESIMAS).toBe(999_999_999)
    expect(puedeSumar(999_000_000, 1, 'NORMAL')).toBe(true)
    expect(puedeSumar(999_999_000, 1, 'NORMAL')).toBe(false)
    expect(sumarPack(999_999_000, 1, 'NORMAL')).toBe(999_999_000)
    expect(puedeSumar(999_995_000, 12, 'NORMAL')).toBe(false)
  })
})

describe('milesimasDeTexto (cambio 6: sin float)', () => {
  it.each([
    ['24', 'NORMAL', 24000],
    [' 3 ', 'NORMAL', 3000],
    ['1', 'NORMAL', 1000],
    ['999999', 'NORMAL', 999_999_000],
    ['1,5', 'PESABLE', 1500],
    ['1,500', 'PESABLE', 1500],
    ['0,001', 'PESABLE', 1],
    ['0,25', 'PESABLE', 250],
    ['4', 'PESABLE', 4000],
    ['4,2', 'PESABLE', 4200],
    ['999999,999', 'PESABLE', 999_999_999],
  ] as const)('«%s» %s → %i', (texto, tipo, quiero) => {
    expect(milesimasDeTexto(texto, tipo)).toBe(quiero)
  })

  it.each([
    ['0', 'NORMAL'],
    ['0', 'PESABLE'],
    ['0,000', 'PESABLE'],
    ['', 'NORMAL'],
    ['abc', 'NORMAL'],
    ['abc', 'PESABLE'],
    ['1,5', 'NORMAL'],
    ['1.5', 'PESABLE'],
    ['1,2345', 'PESABLE'],
    ['1,', 'PESABLE'],
    [',5', 'PESABLE'],
    ['-1', 'NORMAL'],
    ['1e3', 'NORMAL'],
    ['1000000', 'NORMAL'],
    ['1000000', 'PESABLE'],
    ['999999,9999', 'PESABLE'],
    ['99999999999999999999', 'NORMAL'],
  ] as const)('«%s» %s es inválido', (texto, tipo) => {
    expect(milesimasDeTexto(texto, tipo)).toBeNull()
  })
})

describe('packDeTexto', () => {
  it.each([
    ['1', 1],
    ['12', 12],
    ['9999', 9999],
    [' 6 ', 6],
  ])('«%s» → %i', (t, q) => expect(packDeTexto(t)).toBe(q))
  it.each(['0', '10000', '', 'abc', '1,5', '-3', '00'])('«%s» es inválido', (t) => expect(packDeTexto(t)).toBeNull())
})

describe('textoCantidadCampo', () => {
  it('lo que se edita no lleva unidad', () => {
    expect(textoCantidadCampo(24000, 'NORMAL')).toBe('24')
    expect(textoCantidadCampo(4200, 'PESABLE')).toBe('4,2')
    expect(textoCantidadCampo(800, 'PESABLE')).toBe('0,8')
    expect(textoCantidadCampo(4000, 'PESABLE')).toBe('4')
  })
  it('ida y vuelta con milesimasDeTexto', () => {
    for (const mil of [1, 250, 4005, 1500, 999_999_999]) expect(milesimasDeTexto(textoCantidadCampo(mil, 'PESABLE'), 'PESABLE')).toBe(mil)
  })
})

describe('cuerpos de POST y PUT', () => {
  it('cuerpoDesdeGrupo: cantidad = sugerida, pack de la reposición, sin costos; pesable con pack 1', () => {
    expect(cuerpoDesdeGrupo(grupo())).toEqual({
      proveedorId: 4,
      incluyeCostos: false,
      items: [
        { productoId: 7, cantidadMilesimas: 24000, unidadesPorPack: 12, cantidadSugeridaMilesimas: 24000 },
        { productoId: 8, cantidadMilesimas: 4200, unidadesPorPack: 1, cantidadSugeridaMilesimas: 4200 },
      ],
    })
  })

  it('cuerpoDesdePedido: reemplazo completo con la foto que se está editando', () => {
    const p = {
      proveedorId: 4,
      incluyeCostos: true,
      items: [
        { id: 1, productoId: 7, tipo: 'NORMAL', descripcion: 'Yerba', cantidadMilesimas: 36000, unidadesPorPack: 12, cantidadSugeridaMilesimas: 24000, ultimoCostoCentavos: 100 },
        { id: 2, productoId: 9, tipo: 'PESABLE', descripcion: 'Queso', cantidadMilesimas: 1000, unidadesPorPack: 1, cantidadSugeridaMilesimas: null, ultimoCostoCentavos: null },
      ],
    } as Pick<Pedido, 'proveedorId' | 'incluyeCostos' | 'items'>
    expect(cuerpoDesdePedido(p)).toEqual({
      proveedorId: 4,
      incluyeCostos: true,
      items: [
        { productoId: 7, cantidadMilesimas: 36000, unidadesPorPack: 12, cantidadSugeridaMilesimas: 24000 },
        { productoId: 9, cantidadMilesimas: 1000, unidadesPorPack: 1, cantidadSugeridaMilesimas: null },
      ],
    })
  })
})

describe('validarDias', () => {
  it.each([
    ['1', 1],
    ['7', 7],
    ['90', 90],
    [' 15 ', 15],
  ])('«%s» → %i', (t, dias) => expect(validarDias(t)).toEqual({ ok: true, dias }))
  it.each(['0', '91', 'a', '', '1,5', '-3', '7.5', '100000'])('«%s» → «Elegí entre 1 y 90 días.»', (t) =>
    expect(validarDias(t)).toEqual({ ok: false, mensaje: 'Elegí entre 1 y 90 días.' }),
  )
})

describe('textos de la lista', () => {
  it('rangoTexto', () => {
    expect(rangoTexto('2026-12-10', '2026-12-16')).toBe('Del 10/12 al 16/12')
  })
  it('textoVacio', () => {
    expect(textoVacio(7)).toBe('Sin ventas en estos 7 días.')
    expect(textoVacio(30)).toBe('Sin ventas en estos 30 días.')
    expect(textoVacio(1)).toBe('Sin ventas en este día.')
  })
  it('estadoDeChip', () => {
    expect(estadoDeChip('Todos')).toBeUndefined()
    expect(estadoDeChip('Borradores')).toBe('BORRADOR')
    expect(estadoDeChip('Enviados')).toBe('ENVIADO')
    expect(estadoDeChip('Recibidos')).toBe('RECIBIDO')
    expect(estadoDeChip('Anulados')).toBe('ANULADO')
  })
  it('fechaFila usa enviadoEn y si no createdAt, en hora de Buenos Aires', () => {
    expect(fechaFila({ enviadoEn: '2026-12-16T13:42:00Z', createdAt: '2026-12-15T10:00:00Z' })).toBe('16/12 10:42')
    expect(fechaFila({ enviadoEn: null, createdAt: '2026-12-15T02:05:00Z' })).toBe('14/12 23:05')
  })
})

describe('borradorPorProveedor (cambio 4)', () => {
  const r = (o: Partial<ResumenPedido>): ResumenPedido => ({
    id: 1,
    proveedorId: 4,
    proveedorNombre: 'Sur',
    telefonoValido: true,
    usuarioId: 1,
    usuarioNombre: 'Dueño',
    estado: 'BORRADOR',
    incluyeCostos: false,
    cantidadItems: 2,
    enviadoEn: null,
    cerradoEn: null,
    createdAt: '2026-12-16T13:00:00Z',
    updatedAt: '2026-12-16T13:00:00Z',
    ...o,
  })

  it('devuelve el borrador del proveedor y nunca uno enviado ni de otro proveedor', () => {
    const lista = [r({ id: 3, proveedorId: 5 }), r({ id: 2, estado: 'ENVIADO' }), r({ id: 1 })]
    expect(borradorPorProveedor(lista, 4)?.id).toBe(1)
    expect(borradorPorProveedor(lista, 5)?.id).toBe(3)
    expect(borradorPorProveedor(lista, 9)).toBeNull()
  })
  it('si hay más de un borrador del mismo proveedor, abre el más nuevo (id mayor)', () => {
    expect(borradorPorProveedor([r({ id: 1 }), r({ id: 8 }), r({ id: 5 })], 4)?.id).toBe(8)
  })
  it('lista vacía', () => expect(borradorPorProveedor([], 4)).toBeNull())
})

describe('insigniasGrupo', () => {
  const borrador = { id: 2 } as ResumenPedido
  it('sin borrador y con teléfono: sin insignias y «Armar pedido»', () => {
    expect(insigniasGrupo(grupo(), null)).toEqual({ insignias: [], boton: 'Armar pedido' })
  })
  it('con borrador: «Borrador» y «Editar pedido»', () => {
    expect(insigniasGrupo(grupo(), borrador)).toEqual({ insignias: ['Borrador'], boton: 'Editar pedido' })
  })
  it('sin teléfono válido: «Sin teléfono»', () => {
    expect(insigniasGrupo(grupo({ telefonoValido: false }), borrador)).toEqual({ insignias: ['Borrador', 'Sin teléfono'], boton: 'Editar pedido' })
    expect(insigniasGrupo(grupo({ telefonoValido: false }), null)).toEqual({ insignias: ['Sin teléfono'], boton: 'Armar pedido' })
  })
})

describe('accionError', () => {
  it.each([
    ['pedido_no_editable', 'recargar_enviado'],
    ['pedido_ya_enviado', 'recargar_enviado'],
    ['padre_inactivo', 'aviso'],
    ['no_existe', 'volver'],
    ['datos_invalidos', 'aviso'],
    ['error_interno', 'aviso'],
    ['sin_conexion', 'aviso'],
    ['otra_cosa', 'aviso'],
  ] as const)('%s → %s', (codigo, quiero) => expect(accionError(codigo)).toBe(quiero))
})

describe('subvista (partes después de «reposicion»)', () => {
  it.each([
    [[], { tipo: 'lista' }],
    [['pedidos'], { tipo: 'pedidos' }],
    [['pedidos', '12'], { tipo: 'pedido', id: 12 }],
    [['pedidos', 'x'], { tipo: 'lista' }],
    [['pedidos', '0'], { tipo: 'lista' }],
    [['pedidos', '12', 'mas'], { tipo: 'pedido', id: 12 }],
    [['otra'], { tipo: 'lista' }],
    [['reposicion'], { tipo: 'lista' }],
    [['reposicion', 'pedidos', '3'], { tipo: 'pedido', id: 3 }],
    // T-PC6-03: agenda, pagos cerrados y borrador vacío de un proveedor
    [['agenda'], { tipo: 'agenda' }],
    [['reposicion', 'agenda'], { tipo: 'agenda' }],
    [['agenda', 'cerrados'], { tipo: 'pagos-cerrados' }],
    [['agenda', 'otra'], { tipo: 'lista' }],
    [['agenda', 'cerrados', 'x'], { tipo: 'lista' }],
    [['pedidos', 'nuevo', '4'], { tipo: 'pedido-nuevo', proveedorId: 4 }],
    [['pedidos', 'nuevo'], { tipo: 'lista' }],
    [['pedidos', 'nuevo', 'x'], { tipo: 'lista' }],
    [['pedidos', 'nuevo', '0'], { tipo: 'lista' }],
  ] as const)('%j → %j', (partes, quiero) => expect(subvista(partes)).toEqual(quiero))
})

describe('proveedoresReposicion (CP-87): lo anotado con «Se acabó» primero', () => {
  const anotado = { anotadoEn: '2026-12-25T12:00:00Z', usuarioNombre: 'Marta' }
  const it1 = { productoId: 1 } as ItemReposicion
  const con = { productoId: 2, anotado } as ItemReposicion
  const g = (proveedorId: number, items: ItemReposicion[]): GrupoReposicion => ({ proveedorId, proveedorNombre: `P${proveedorId}`, items }) as GrupoReposicion

  it('«Sin proveedor» sube si tiene alguno; si no, queda último', () => {
    const orden = (sinProveedor: ItemReposicion[]) => proveedoresReposicion({ grupos: [g(4, [con, it1]), g(5, [it1])], sinProveedor } as unknown as Reposicion)
    expect(orden([con]).map((x) => [x.id, x.anotados])).toEqual([[4, 1], [0, 1], [5, 0]])
    expect(orden([it1]).map((x) => x.id)).toEqual([4, 5, 0])
    expect(orden([]).map((x) => x.id)).toEqual([4, 5])
  })
})
