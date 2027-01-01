// T-NUE-161, tanda 3: lista de sorteos y formulario. RF-100, RN-32, CP-138. Láminas P-Sorteos-*, P-Sorteo-nuevo-* y
// P-Sorteo-editar-con-numeros (textos de `docs/tareas/T-NUE-161/laminas.md` y `DELEGADO-20261231.md` filas 68 a 77).
//
// Módulo que asumen estas pruebas, `lib/sorteosVista.ts` (puro; «hoy» llega siempre como «AAAA-MM-DD»):
//   TEXTOS: LISTA_VACIA, LISTA_VACIA_AYUDA, ERROR_LISTA, SIN_SORTEO, ERROR_SORTEO, SORTEO_NO_EXISTE, ERROR_CUPONES
//   FILTROS_SORTEO: readonly string[]; filtrarSorteos(filas, filtro, busqueda): FilaSorteo[]
//   filaLista(fila): {nombre, estado: {texto, tono}, compras, seSortea, numeros, premio, ganador}
//   tarjetasLista(filas, hoy): {rotulo, valor, nota?}[]
//   pestanasOfertasPara(rol): {id, nombre, href}[]; hrefSorteos(destino?: 'nuevo' | number): string
//   FormSorteo {nombre, premio:{productoId,nombre,cantidad,costoCentavos|null}[], desde, hasta, fechaSorteo,
//     plazoDias: string, montoPorNumero: string (pesos), tope: string, enlace}
//   formNuevo(): FormSorteo; formDesdeSorteo(ficha): FormSorteo
//   erroresSorteo(form, activar: boolean): Partial<Record<CampoSorteo, string>>
//     CampoSorteo = 'nombre'|'premio'|'desde'|'hasta'|'fechaSorteo'|'plazoDias'|'montoPorNumero'|'tope'|'enlace'
//   campoDeError(e): CampoSorteo | 'arriba'      // usa ErrorApi.detalle.campo, con los nombres de la API
//   cuerpoSorteo(form, {activar, pin, claveSolicitud?}): Record<string, unknown>
//   soloNombreYEnlace(ficha | null): boolean
//   bloqueCosto({costoCentavos, margenPb, ventasDeMasCentavos}): {premio, margen: string|null, sePagaCon, calculable}
//   textoEjemplos(ejemplos: {compraCentavos, numeros}[]): string | null
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import { FICHA_WIRE, LISTA_WIRE } from './fixtures/sorteo'
import { navGestionPara, pantallaPermitida } from './gestion'
import { mapearFicha, mapearFilas } from './sorteosApi'
import {
  ERROR_CUPONES,
  ERROR_LISTA,
  ERROR_SORTEO,
  FILTROS_SORTEO,
  LISTA_VACIA,
  LISTA_VACIA_AYUDA,
  SIN_SORTEO,
  SORTEO_NO_EXISTE,
  bloqueCosto,
  campoDeError,
  cuerpoSorteo,
  erroresSorteo,
  filaLista,
  filtrarSorteos,
  formDesdeSorteo,
  formNuevo,
  hrefSorteos,
  pestanasOfertasPara,
  soloNombreYEnlace,
  tarjetasLista,
  textoEjemplos,
  type FormSorteo,
} from './sorteosVista'

const filas = () => mapearFilas(LISTA_WIRE)
const ficha = (p: Record<string, unknown> = {}) => mapearFicha({ ...FICHA_WIRE, ...p })
const valido = (p: Partial<FormSorteo> = {}): FormSorteo => ({ ...formDesdeSorteo(ficha()), ...p })

describe('RF-100: la lista de sorteos', () => {
  it('cada renglón dice estado, compras, día, números, premio y ganador', () => {
    const [marcha, navidad, madre, cole] = filas().map(filaLista)
    expect(marcha).toMatchObject({ nombre: 'Canasta de Reyes', compras: '26/12 al 05/01', seSortea: '06/01', numeros: '211', premio: '$22.501,60', ganador: '—' })
    expect(marcha.estado.texto).toBe('En marcha')
    expect(navidad).toMatchObject({ premio: '$18.900', ganador: '0093' })
    expect(navidad.estado.texto).toBe('Premio retirado')
    expect(madre.estado.texto).toBe('Suspendido')
    expect(cole).toMatchObject({ compras: 'sin fechas', seSortea: '—', numeros: '—', ganador: '—' })
    expect(cole.estado.texto).toBe('Borrador')
  })

  it.each([
    ['PROGRAMADO', 'Programado'],
    ['LISTO_PARA_SORTEAR', 'Listo para sortear'],
    ['SORTEADO', 'Sorteado · sin retirar'],
  ])('el estado %s se lee «%s»', (situacion, texto) => {
    const fila = mapearFilas({ sorteos: [{ ...LISTA_WIRE.sorteos[0], situacion }] })[0]
    expect(filaLista(fila).estado.texto).toBe(texto)
  })

  it('las tarjetas son del sorteo en marcha; sin ninguno en marcha no hay', () => {
    const t = tarjetasLista(filas(), '2027-01-02')
    expect(t.map((x) => [x.rotulo, x.valor])).toEqual([
      ['Números en juego', '211'],
      ['Se sortea', '06/01'],
      ['El premio te cuesta', '$22.501,60'],
    ])
    expect(t[1].nota).toBe('en 4 días')
    expect(tarjetasLista(filas().slice(1), '2027-01-02')).toEqual([])
  })

  it('los filtros y la búsqueda por nombre', () => {
    expect(FILTROS_SORTEO).toEqual(['Todos', 'En marcha', 'Borradores', 'Terminados'])
    const ids = (f: string, b = '') => filtrarSorteos(filas(), f, b).map((s) => s.id)
    expect(ids('Todos')).toEqual([7, 6, 5, 8])
    expect(ids('En marcha')).toEqual([7])
    expect(ids('Borradores')).toEqual([8])
    expect(ids('Terminados')).toEqual([6])
    expect(ids('Todos', 'dia de la')).toEqual([5])
  })

  it('los textos de vacío y de error', () => {
    expect(LISTA_VACIA).toBe('Todavía no armaste ningún sorteo.')
    expect(LISTA_VACIA_AYUDA).toBe('Empezá con «Sorteo nuevo».')
    expect(ERROR_LISTA).toBe('No se pudieron cargar los sorteos.')
    expect(ERROR_SORTEO).toBe('No se pudo cargar el sorteo.')
    expect(SORTEO_NO_EXISTE).toBe('Ese sorteo no existe.')
    expect(ERROR_CUPONES).toBe('No se pudieron cargar los cupones.')
    expect(SIN_SORTEO).toBe('No hay un sorteo en marcha.')
  })
})

describe('RN-30 fila 70: el Cajero entra a Ofertas y ve solo Sorteos', () => {
  it('«Ofertas» está en el menú del Cajero', () => {
    expect(pantallaPermitida('ofertas', 'CAJERO')).toBe(true)
    expect(navGestionPara('CAJERO').some((i) => i.id === 'ofertas')).toBe(true)
  })

  it('el Cajero tiene una sola pestaña; el Dueño suma Sorteos a las suyas', () => {
    expect(pestanasOfertasPara('CAJERO').map((p) => p.nombre)).toEqual(['Sorteos'])
    const dueno = pestanasOfertasPara('DUENO')
    expect(dueno).toHaveLength(3)
    expect(dueno[1]).toMatchObject({ id: 'sorteos', nombre: 'Sorteos', href: '#/ofertas/sorteos' })
    expect(dueno[2].nombre).toBe('Ideas: se llevan juntos')
  })

  it('las rutas de Sorteos', () => {
    expect(hrefSorteos()).toBe('#/ofertas/sorteos')
    expect(hrefSorteos('nuevo')).toBe('#/ofertas/sorteos/nuevo')
    expect(hrefSorteos(7)).toBe('#/ofertas/sorteos/7')
  })
})

describe('RF-100 RN-32: el formulario', () => {
  it('se arma desde la ficha con el monto en pesos', () => {
    const f = valido()
    expect(f).toMatchObject({ nombre: 'Canasta de Reyes', desde: '2026-12-26', hasta: '2027-01-05', fechaSorteo: '2027-01-06', plazoDias: '7', montoPorNumero: '10000', tope: '5' })
    expect(f.premio[1]).toMatchObject({ productoId: 12, cantidad: 2, costoCentavos: 300_080 })
    expect(erroresSorteo(f, true)).toEqual({})
  })

  it.each<[string, Partial<FormSorteo>, string, string]>([
    ['sin nombre', { nombre: '  ' }, 'nombre', 'Escribí el nombre.'],
    ['sin premio', { premio: [] }, 'premio', 'Sumá al menos un producto al premio.'],
    ['sorteo el último día', { fechaSorteo: '2027-01-05' }, 'fechaSorteo', 'El sorteo va después del último día de compras.'],
    ['último antes del primero', { hasta: '2026-12-25' }, 'hasta', 'El último día va después del primero.'],
    ['monto cero', { montoPorNumero: '0' }, 'montoPorNumero', 'Poné un monto mayor que cero.'],
    ['tope cero', { tope: '0' }, 'tope', 'Poné un número mayor que cero.'],
    ['plazo cero', { plazoDias: '0' }, 'plazoDias', 'Poné un número mayor que cero.'],
    ['enlace de otro sitio', { enlace: 'https://wa.me/5491100000000' }, 'enlace', 'El enlace tiene que empezar con https://chat.whatsapp.com/ o https://whatsapp.com/channel/.'],
    ['enlace sin https', { enlace: 'http://chat.whatsapp.com/AbC' }, 'enlace', 'El enlace tiene que empezar con https://chat.whatsapp.com/ o https://whatsapp.com/channel/.'],
  ])('al activar, %s', (_caso, cambio, campo, mensaje) => {
    expect(erroresSorteo(valido(cambio), true)).toMatchObject({ [campo]: mensaje })
  })

  it('un producto sin costo cargado no va al premio', () => {
    const premio = [{ productoId: 20, nombre: 'Vino', cantidad: 1, costoCentavos: null }]
    expect(erroresSorteo(valido({ premio }), true).premio).toBe('Ese producto no tiene costo cargado.')
  })

  it('las fechas vacías al activar piden completarlas', () => {
    const e = erroresSorteo(valido({ desde: '', hasta: '', fechaSorteo: '' }), true)
    expect(Object.values(e)).toContain('Completá las fechas.')
  })

  it('«Guardar borrador» guarda igual con el formulario a medias; el enlace del canal y vacío valen', () => {
    expect(erroresSorteo({ ...formNuevo(), nombre: 'Vuelta al cole' }, false)).toEqual({})
    expect(erroresSorteo(valido({ enlace: '' }), true)).toEqual({})
    expect(erroresSorteo(valido({ enlace: 'https://whatsapp.com/channel/0029Va_x-1' }), true)).toEqual({})
  })

  it('el cuerpo lleva centavos, milésimas, activar, PIN y clave', () => {
    const c = cuerpoSorteo(valido(), { activar: true, pin: '1234', claveSolicitud: 'a1' })
    expect(c).toMatchObject({
      nombre: 'Canasta de Reyes',
      desde: '2026-12-26',
      hasta: '2027-01-05',
      fecha_sorteo: '2027-01-06',
      plazo_dias: 7,
      monto_por_numero_centavos: 1_000_000,
      tope: 5,
      enlace: 'https://chat.whatsapp.com/AbCd1234',
      activar: true,
      pin: '1234',
      clave_solicitud: 'a1',
    })
    expect((c.premio as unknown[])[1]).toEqual({ producto_id: 12, cantidad_milesimas: 2000 })
  })

  it('en un borrador las fechas y los números vacíos viajan en null, no en cero', () => {
    const c = cuerpoSorteo({ ...formNuevo(), nombre: 'Vuelta al cole', montoPorNumero: '', tope: '', plazoDias: '', enlace: '' }, { activar: false, pin: '' })
    expect(c).toMatchObject({ desde: null, hasta: null, fecha_sorteo: null, monto_por_numero_centavos: null, tope: null, plazo_dias: null, enlace: null })
    expect(c).not.toHaveProperty('clave_solicitud')
  })

  it('con números entregados solo se cambian el nombre y el enlace (fila 69)', () => {
    expect(soloNombreYEnlace(null)).toBe(false)
    expect(soloNombreYEnlace(ficha())).toBe(true)
    expect(soloNombreYEnlace(ficha({ en_juego: 0, anulados: 3 }))).toBe(true)
    expect(soloNombreYEnlace(ficha({ en_juego: 0, anulados: 0, situacion: 'PROGRAMADO' }))).toBe(false)
  })

  it('los errores del servidor van debajo de su campo, y los demás arriba con su texto', () => {
    const de = (codigo: string, mensaje: string, campo?: string) => campoDeError(new ErrorApi(codigo, mensaje, 409, campo ? { campo } : {}))
    expect(de('datos_invalidos', 'Poné un monto mayor que cero.', 'monto_por_numero_centavos')).toBe('montoPorNumero')
    expect(de('datos_invalidos', 'El sorteo va después del último día de compras.', 'fecha_sorteo')).toBe('fechaSorteo')
    expect(de('datos_invalidos', 'Ese producto no tiene costo cargado.', 'premio')).toBe('premio')
    expect(de('otro_en_marcha', 'Ya hay otro sorteo.')).toBe('arriba')
    expect(de('sorteo_con_numeros', 'Ya se entregaron números: solo se cambian el nombre y el enlace.')).toBe('arriba')
  })
})

describe('RF-100: «¿Cuánto te cuesta?»', () => {
  it('con margen dice con cuánto de ventas de más se paga', () => {
    expect(bloqueCosto({ costoCentavos: 2_250_160, margenPb: 2100, ventasDeMasCentavos: 10_715_100 })).toEqual({
      premio: '$22.501,60',
      margen: '$21',
      sePagaCon: '$107.151 de ventas de más',
      calculable: true,
    })
  })

  it('sin margen no inventa un número (lámina 18)', () => {
    expect(bloqueCosto({ costoCentavos: 2_250_160, margenPb: null, ventasDeMasCentavos: null })).toEqual({
      premio: '$22.501,60',
      margen: null,
      sePagaCon: 'Todavía no se puede calcular.',
      calculable: false,
    })
  })

  it('CP-138: el renglón de ejemplos sale de la simulación; sin ejemplos no se ve', () => {
    const ejemplos = [
      { compraCentavos: 999_900, numeros: 0 },
      { compraCentavos: 3_500_000, numeros: 3 },
      { compraCentavos: 8_000_000, numeros: 5 },
    ]
    expect(textoEjemplos(ejemplos)).toBe('Una compra de $9.999 no lleva número · $35.000 lleva 3 · $80.000 lleva 5.')
    expect(textoEjemplos([])).toBeNull()
  })
})
