// T-NUE-161, tanda 3: el detalle por estado, los cupones y la vista del Cajero. RF-100, RN-32, RN-30, CP-139, CP-140,
// CP-142. Láminas P-Sorteo-{en-marcha,programado,suspendido,ganador,retirado,plazo-vencido,ganador-anulado,
// otro-ganador,cajero,lista-larga}.
//
// Sigue el módulo `lib/sorteosVista.ts` («hoy» es «AAAA-MM-DD»; las horas se muestran en Buenos Aires):
//   accionesDetalle(ficha, hoy): {editar: boolean, suspender: boolean, cuponGratis: boolean,
//     reanudar | elegir | retirar | elegirOtro: Accion | null}     // Accion = {habilitado: boolean, nota: string|null}
//   textoSuspension(ficha): {titulo, motivo} | null
//   filasCuando(ficha): {rotulo, valor}[]
//   panelGanador(ficha, hoy): {numero, anulado, filas:{rotulo,valor}[], aviso:{tono,titulo,texto}|null,
//     principal: 'retirar'|'otro'|null} | null            // tono: 'gris'|'ambar'|'rojo'|'verde'
//   filasAnteriores(ficha): {numero, ticket, elegido, que}[]
//   columnasCupones(rol): string[]
//   filaCupon(cupon, {rol, tope}): {cuando, ticket, total: string|null, numeros: {texto, anulado}[],
//     aclaracion: {texto, tono}|null, reimprimir: boolean}
//   filtrarCupones(cupones, busqueda): Cupon[]; textoVerMas(vistos, total: number|null): string|null
//   SIN_NUMEROS, SIN_RESULTADOS_CUPONES
//   tarjetasConteo(x: {enJuego, anulados, ventas, gratis}): {rotulo, valor}[]; textoGratisHoy(hoy, tope): string
//   panelElSorteo(sorteoEnMarcha): {premio:{nombre,cantidad}[], cuando:{rotulo,valor}[], numeros:{rotulo,valor}[]}
import { describe, expect, it } from 'vitest'
import {
  ANTERIOR_WIRE,
  CUPONES_WIRE,
  EN_MARCHA_WIRE,
  FICHA_WIRE,
  OTRO_RESULTADO_WIRE,
  RESULTADO_WIRE,
  SORTEADO_WIRE,
} from './fixtures/sorteo'
import { mapearCupones, mapearEnMarcha, mapearFicha } from './sorteosApi'
import {
  SIN_NUMEROS,
  SIN_RESULTADOS_CUPONES,
  accionesDetalle,
  columnasCupones,
  filaCupon,
  filasAnteriores,
  filasCuando,
  filtrarCupones,
  panelElSorteo,
  panelGanador,
  tarjetasConteo,
  textoGratisHoy,
  textoSuspension,
  textoVerMas,
} from './sorteosVista'

const ficha = (p: Record<string, unknown> = {}) => mapearFicha({ ...FICHA_WIRE, ...p })
const sorteado = (p: Record<string, unknown> = {}) => mapearFicha({ ...SORTEADO_WIRE, ...p })
const cupones = () => mapearCupones({ cupones: CUPONES_WIRE, total: 94 }).cupones

describe('RN-32: qué se puede hacer en cada estado', () => {
  it('programado: editar y suspender, sin cupón gratis y sin elegir todavía', () => {
    const a = accionesDetalle(ficha({ situacion: 'PROGRAMADO', en_juego: 0, anulados: 0 }), '2026-12-20')
    expect(a).toMatchObject({ editar: true, suspender: true, cuponGratis: false, reanudar: null, retirar: null, elegirOtro: null })
    expect(a.elegir).toEqual({ habilitado: false, nota: 'Se elige desde el 06/01' })
  })

  it('en marcha: suma el cupón gratis', () => {
    const a = accionesDetalle(ficha(), '2027-01-02')
    expect(a).toMatchObject({ editar: true, suspender: true, cuponGratis: true })
    expect(a.elegir).toEqual({ habilitado: false, nota: 'Se elige desde el 06/01' })
  })

  it('listo para sortear: se elige desde el día del sorteo', () => {
    const listo = ficha({ situacion: 'LISTO_PARA_SORTEAR' })
    expect(accionesDetalle(listo, '2027-01-06').elegir).toEqual({ habilitado: true, nota: null })
    expect(accionesDetalle(listo, '2027-01-06').cuponGratis).toBe(false)
  })

  it('sin números válidos el botón queda apagado y dice por qué', () => {
    const a = accionesDetalle(ficha({ situacion: 'LISTO_PARA_SORTEAR', en_juego: 0 }), '2027-01-06')
    expect(a.elegir).toEqual({ habilitado: false, nota: 'No hay números para sortear.' })
  })

  it('suspendido: reanudar hasta el último día de compras', () => {
    const s = ficha({ situacion: 'SUSPENDIDO', suspendido_el: '2027-01-03', motivo_suspension: 'Se rompió la heladera: no llego con el premio' })
    const a = accionesDetalle(s, '2027-01-05')
    expect(a).toMatchObject({ editar: true, suspender: false, cuponGratis: false })
    expect(a.reanudar).toEqual({ habilitado: true, nota: null })
    expect(a.elegir).toEqual({ habilitado: false, nota: 'Suspendido: no se sortea' })
    // Terminadas las compras: con números entregados, aunque estén anulados, sí; sin números, no (propuesta 0197).
    expect(accionesDetalle(s, '2027-01-06').reanudar).toEqual({ habilitado: true, nota: null })
    expect(accionesDetalle({ ...s, enJuego: 0, anulados: 1 }, '2027-01-06').reanudar).toEqual({ habilitado: true, nota: null })
    expect(accionesDetalle({ ...s, enJuego: 0, anulados: 0 }, '2027-01-06').reanudar).toEqual({
      habilitado: false,
      nota: 'Se podía reanudar hasta el 05/01',
    })
    expect(textoSuspension(s)).toEqual({ titulo: 'Suspendido el 03/01.', motivo: 'Se rompió la heladera: no llego con el premio' })
    expect(textoSuspension(ficha())).toBeNull()
  })

  it('CP-142: sorteado, otro ganador se prende recién el 14/01', () => {
    const a = accionesDetalle(sorteado(), '2027-01-06')
    expect(a).toMatchObject({ editar: false, suspender: false, cuponGratis: false, elegir: null })
    expect(a.retirar).toEqual({ habilitado: true, nota: null })
    expect(a.elegirOtro).toEqual({ habilitado: false, nota: 'Desde el 14/01' })
    expect(accionesDetalle(sorteado(), '2027-01-13').elegirOtro?.habilitado).toBe(false)
    expect(accionesDetalle(sorteado(), '2027-01-14').elegirOtro).toEqual({ habilitado: true, nota: null })
  })

  it('CP-139: con el número ganador anulado no se entrega y se elige otro ya', () => {
    const f = sorteado({ resultado: { ...RESULTADO_WIRE, anulado_en: '2027-01-09T20:40:00Z' } })
    const a = accionesDetalle(f, '2027-01-09')
    expect(a.retirar?.habilitado).toBe(false)
    expect(a.elegirOtro).toEqual({ habilitado: true, nota: null })
  })

  it('premio retirado: no queda ningún botón', () => {
    const f = sorteado({ situacion: 'RETIRADO', retiro: { entregado_en: '2027-01-08T19:20:00Z', usuario: 'Carlos' } })
    expect(accionesDetalle(f, '2027-01-08')).toEqual({ editar: false, suspender: false, cuponGratis: false, reanudar: null, elegir: null, retirar: null, elegirOtro: null })
  })

  it('las fechas del panel suman «Compras desde» solo en el programado', () => {
    expect(filasCuando(ficha()).map((x) => [x.rotulo, x.valor])).toEqual([
      ['Compras hasta', '05/01/2027'],
      ['Se sortea el', '06/01/2027'],
      ['Se retira hasta el', '13/01/2027'],
    ])
    expect(filasCuando(ficha({ situacion: 'PROGRAMADO' }))[0]).toEqual({ rotulo: 'Compras desde', valor: '26/12/2026' })
  })
})

describe('RN-32 CP-142: el panel «Ganador»', () => {
  it('sin retirar: número con cuatro cifras, ticket, quién lo eligió y cuántos días quedan', () => {
    const p = panelGanador(sorteado(), '2027-01-06')!
    expect(p).toMatchObject({ numero: '0147', anulado: false, principal: 'retirar' })
    expect(p.filas).toEqual([
      { rotulo: 'Ticket', valor: '004655 · 30/12 11:20 · $42.300' },
      { rotulo: 'Elegido', valor: '06/01 10:05 · Carlos' },
      { rotulo: 'Se retira hasta el', valor: '13/01/2027' },
    ])
    expect(p.aviso).toMatchObject({ titulo: 'Todavía no lo retiraron.', texto: 'Quedan 7 días.' })
  })

  it('plazo vencido: aviso ámbar y se sigue pudiendo entregar', () => {
    const p = panelGanador(sorteado(), '2027-01-14')!
    expect(p.filas[2]).toEqual({ rotulo: 'Se retiraba hasta el', valor: '13/01/2027' })
    expect(p.aviso).toEqual({ tono: 'ambar', titulo: 'El plazo venció el 13/01.', texto: 'Todavía se lo podés entregar.' })
    expect(p.principal).toBe('retirar')
  })

  it('anulado: aviso rojo y «Elegir otro ganador» pasa a ser el principal', () => {
    const p = panelGanador(sorteado({ resultado: { ...RESULTADO_WIRE, anulado_en: '2027-01-09T20:40:00Z' } }), '2027-01-09')!
    expect(p).toMatchObject({ anulado: true, principal: 'otro' })
    expect(p.filas[2]).toEqual({ rotulo: 'Anulado', valor: '09/01 17:40 · devolución' })
    expect(p.aviso).toEqual({ tono: 'rojo', titulo: 'El 0147 quedó anulado por una devolución.', texto: 'Elegí otro ganador.' })
  })

  it('retirado: quién lo entregó y que salieron del stock los 4 productos', () => {
    const p = panelGanador(sorteado({ situacion: 'RETIRADO', retiro: { entregado_en: '2027-01-08T19:20:00Z', usuario: 'Carlos' } }), '2027-01-09')!
    expect(p.filas[2]).toEqual({ rotulo: 'Lo entregó', valor: 'Carlos' })
    expect(p.aviso).toEqual({ tono: 'verde', titulo: 'Retirado el 08/01 16:20.', texto: 'Los 4 productos salieron del stock.' })
    expect(p.principal).toBeNull()
  })

  it('sin ganador no hay panel', () => {
    expect(panelGanador(ficha(), '2027-01-02')).toBeNull()
  })

  it('otro ganador: el anterior queda registrado', () => {
    const f = sorteado({ resultado: OTRO_RESULTADO_WIRE, anteriores: [ANTERIOR_WIRE], otro_desde: '2027-01-22' })
    expect(panelGanador(f, '2027-01-14')!.numero).toBe('0031')
    expect(accionesDetalle(f, '2027-01-14').elegirOtro).toEqual({ habilitado: false, nota: 'Desde el 22/01' })
    expect(filasAnteriores(f)).toEqual([{ numero: '0147', ticket: '004655 · 30/12 11:20', elegido: '06/01 10:05', que: 'No lo retiró' }])
    const anulado = sorteado({ anteriores: [{ ...ANTERIOR_WIRE, motivo: 'ANULADO' }] })
    expect(filasAnteriores(anulado)[0].que).toBe('Anulado')
  })
})

describe('RN-32 CP-140: la lista de cupones', () => {
  const filas = (rol: 'DUENO' | 'CAJERO') => cupones().map((c) => filaCupon(c, { rol, tope: 5 }))
  const textos = (f: { numeros: { texto: string; anulado: boolean }[] }) => f.numeros.map((n) => [n.texto, n.anulado])

  it('cuándo, ticket, total y los números seguidos en un tramo', () => {
    const [compra, gratis, tope, , dos] = filas('DUENO')
    expect(compra).toMatchObject({ cuando: '02/01 12:14', ticket: '004871', total: '$35.000', aclaracion: null, reimprimir: false })
    expect(textos(compra)).toEqual([['0212 a 0214', false]])
    expect(gratis).toMatchObject({ ticket: 'Cupón gratis', total: '—' })
    expect(textos(gratis)).toEqual([['0211', false]])
    expect(textos(tope)).toEqual([['0206 a 0210', false]])
    expect(textos(dos)).toEqual([['0203 y 0204', false]])
  })

  it('el número anulado va aparte, tachado (CP-139)', () => {
    expect(textos(filas('DUENO')[5])).toEqual([
      ['0200 y 0201', false],
      ['0202', true],
    ])
  })

  it('las aclaraciones del Dueño', () => {
    expect(filas('DUENO').map((f) => f.aclaracion?.texto ?? null)).toEqual([
      null,
      null,
      'Tope de 5',
      'Sin imprimir',
      'Fiado $15.000: no suma',
      'Devolvió $10.000: 1 anulado',
      'Venta anulada: 1 anulado',
      null,
    ])
  })

  it('el Cajero no ve plata: sin «Total», sin lo fiado y lo devuelto solo dice cuántos', () => {
    expect(columnasCupones('DUENO')).toEqual(['Cuándo', 'Ticket', 'Total', 'Números'])
    expect(columnasCupones('CAJERO')).toEqual(['Cuándo', 'Ticket', 'Números'])
    const f = filas('CAJERO')
    expect(f.map((x) => x.total)).toEqual(Array(8).fill(null))
    expect(f.map((x) => x.aclaracion?.texto ?? null)).toEqual([null, null, 'Tope de 5', 'Sin imprimir', null, '1 anulado', 'Venta anulada: 1 anulado', null])
    expect(JSON.stringify(f)).not.toContain('$')
  })

  it('«Reimprimir» está en el que quedó sin imprimir, y no si perdió todos sus números', () => {
    expect(filas('DUENO').map((f) => f.reimprimir)).toEqual([false, false, false, true, false, false, false, false])
    const muerto = mapearCupones({ cupones: [{ ...CUPONES_WIRE[6], sin_imprimir: true }] }).cupones[0]
    expect(filaCupon(muerto, { rol: 'DUENO', tope: 5 }).reimprimir).toBe(false)
  })

  it('buscar por número o por ticket', () => {
    const ids = (b: string) => filtrarCupones(cupones(), b).map((c) => c.id)
    expect(ids('')).toHaveLength(8)
    expect(ids('4861')).toEqual([107])
    expect(ids('004861')).toEqual([107])
    expect(ids('0202')).toEqual([105])
    expect(ids('9999')).toEqual([])
    expect(SIN_RESULTADOS_CUPONES).toBe('Ningún cupón con ese número o ticket.')
    expect(SIN_NUMEROS).toBe('Todavía no se entregó ningún número.')
  })

  it('lista larga: «Se ven 50 de 94»; completa o sin total, nada', () => {
    expect(textoVerMas(50, 94)).toBe('Se ven 50 de 94')
    expect(textoVerMas(94, 94)).toBeNull()
    expect(textoVerMas(8, null)).toBeNull()
  })
})

describe('RN-30 filas 46 y 70: la vista del Cajero', () => {
  const marcha = () => mapearEnMarcha(EN_MARCHA_WIRE).sorteo!

  it('las cuatro tarjetas y el contador de gratis del día', () => {
    expect(tarjetasConteo(marcha()).map((t) => [t.rotulo, t.valor])).toEqual([
      ['Números en juego', '211'],
      ['Anulados', '3'],
      ['Ventas que participaron', '91'],
      ['Cupones gratis', '6'],
    ])
    expect(textoGratisHoy(2, 10)).toBe('Hoy 2 de 10')
  })

  it('«El sorteo»: premio sin costos, fechas y cada cuánto', () => {
    const p = panelElSorteo(marcha())
    expect(p.premio).toEqual([
      { nombre: 'Fernet Branca 750 ml', cantidad: '1' },
      { nombre: 'Coca-Cola 2,25 L', cantidad: '2' },
      { nombre: 'Pan dulce Arcor 500 g', cantidad: '1' },
      { nombre: 'Sidra Real 720 ml', cantidad: '1' },
    ])
    expect(p.cuando.map((x) => x.rotulo)).toEqual(['Compras hasta', 'Se sortea el', 'Se retira hasta el'])
    expect(p.numeros).toEqual([
      { rotulo: 'Un número cada', valor: '$10.000' },
      { rotulo: 'Tope por compra', valor: '5 números' },
    ])
  })
})
