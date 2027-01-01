// T-NUE-161, tanda 3: las ventanas del sorteo y su PIN. RF-100, RN-21, RN-32, CP-141, CP-142, CP-149. Láminas
// P-Sorteo-{elegir-ganador,elegir-ganador-pin-incorrecto,elegir-otro,suspender,reanudar,retirar,reimprimir-pin,
// cajero-cupon-gratis-pin}.
//
// Módulo que asumen estas pruebas, `lib/sorteosDialogos.ts` (puro):
//   pidePinSorteo(accion, {directo, hayGanador?, gratisHoy?, gratisTope?}): boolean
//     accion: 'guardar'|'suspender'|'reanudar'|'elegir'|'elegirOtro'|'retirar'|'reimprimir'|'cuponGratis'
//   Dialogo = {titulo, filas: {rotulo,valor}[], texto: string, lineaPin: string|null, boton, volver: 'Volver'}
//   dialogoElegir(ficha); dialogoElegirOtro(ficha, hoy); dialogoSuspender(ficha); dialogoReanudar(ficha);
//   dialogoRetirar(ficha); dialogoReimprimir(cupon, {hayGanador}); dialogoCuponGratis({gratisHoy, gratisTope})
//   errorMotivo(motivo): string|null
//   resultadoDialogo(e): {tipo:'pin', mensaje, bloqueado?} | {tipo:'cerrar', mensaje} | {tipo:'error', mensaje}
import { describe, expect, it } from 'vitest'
import { ErrorApi, MENSAJE_SIN_CONEXION } from './api'
import { ANTERIOR_WIRE, CUPONES_WIRE, FICHA_WIRE, OTRO_RESULTADO_WIRE, RESULTADO_WIRE, SORTEADO_WIRE } from './fixtures/sorteo'
import { mapearCupones, mapearFicha } from './sorteosApi'
import {
  dialogoCuponGratis,
  dialogoElegir,
  dialogoElegirOtro,
  dialogoReanudar,
  dialogoReimprimir,
  dialogoRetirar,
  dialogoSuspender,
  errorMotivo,
  pidePinSorteo,
  resultadoDialogo,
} from './sorteosDialogos'

const ficha = (p: Record<string, unknown> = {}) => mapearFicha({ ...FICHA_WIRE, ...p })
const sorteado = (p: Record<string, unknown> = {}) => mapearFicha({ ...SORTEADO_WIRE, ...p })
const pares = (d: { filas: { rotulo: string; valor: string }[] }) => d.filas.map((f) => [f.rotulo, f.valor])
const LINEA = 'Pide el PIN del Dueño y queda registrado.'

describe('RN-21 filas 66 y 70: cuándo se ve el campo del PIN', () => {
  it('elegir y elegir otro lo piden siempre, aunque el Dueño ya esté verificado', () => {
    expect(pidePinSorteo('elegir', { directo: true })).toBe(true)
    expect(pidePinSorteo('elegirOtro', { directo: true })).toBe(true)
  })

  it('marcar retirado no lo pide nunca', () => {
    expect(pidePinSorteo('retirar', { directo: false })).toBe(false)
  })

  it.each(['guardar', 'suspender', 'reanudar'] as const)('%s lo pide salvo con el Dueño verificado', (a) => {
    expect(pidePinSorteo(a, { directo: false })).toBe(true)
    expect(pidePinSorteo(a, { directo: true })).toBe(false)
  })

  it('reimprimir lo pide solo después del sorteo', () => {
    expect(pidePinSorteo('reimprimir', { directo: false, hayGanador: false })).toBe(false)
    expect(pidePinSorteo('reimprimir', { directo: false, hayGanador: true })).toBe(true)
    expect(pidePinSorteo('reimprimir', { directo: true, hayGanador: true })).toBe(false)
  })

  it('CP-149: el cupón gratis lo pide recién pasado el tope del día', () => {
    expect(pidePinSorteo('cuponGratis', { directo: false, gratisHoy: 9, gratisTope: 10 })).toBe(false)
    expect(pidePinSorteo('cuponGratis', { directo: false, gratisHoy: 10, gratisTope: 10 })).toBe(true)
    expect(pidePinSorteo('cuponGratis', { directo: true, gratisHoy: 10, gratisTope: 10 })).toBe(false)
  })
})

describe('RN-32: las ventanas', () => {
  it('CP-141: elegir el ganador cuenta quiénes entran y avisa que no se repite', () => {
    const d = dialogoElegir(ficha({ situacion: 'LISTO_PARA_SORTEAR' }))
    expect(d).toMatchObject({ titulo: 'Elegir el ganador de «Canasta de Reyes»', texto: 'El ganador queda guardado y no se puede volver a sortear.', lineaPin: LINEA, boton: 'Elegir el ganador', volver: 'Volver' })
    expect(pares(d)).toEqual([
      ['Números entregados', '214'],
      ['De cupones gratis', '6'],
      ['Anulados', '3'],
      ['Entran al sorteo', '211'],
    ])
  })

  it('CP-142: elegir otro deja afuera al que ya ganó y dice hasta cuándo puede retirar', () => {
    const d = dialogoElegirOtro(sorteado(), '2027-01-14')
    expect(d).toMatchObject({ titulo: 'Elegir otro ganador de «Canasta de Reyes»', boton: 'Elegir otro ganador', lineaPin: LINEA })
    expect(d.texto).toBe('El nuevo ganador tiene hasta el 21/01 para retirar. Queda guardado y no se puede volver a sortear.')
    expect(pares(d)).toEqual([
      ['Números entregados', '214'],
      ['De cupones gratis', '6'],
      ['Anulados', '3'],
      ['Ya ganó y no lo retiró', '0147'],
      ['Entran al sorteo', '210'],
    ])
  })

  it('con el ganador anulado no se lo resta dos veces', () => {
    const d = dialogoElegirOtro(sorteado({ en_juego: 210, anulados: 4, resultado: { ...RESULTADO_WIRE, anulado_en: '2027-01-09T20:40:00Z' } }), '2027-01-09')
    expect(pares(d)).toContainEqual(['Ya ganó y quedó anulado', '0147'])
    expect(pares(d)).toContainEqual(['Entran al sorteo', '210'])
  })

  it('en el tercer sorteo quedan afuera los dos que ya ganaron', () => {
    const f = sorteado({ resultado: OTRO_RESULTADO_WIRE, anteriores: [ANTERIOR_WIRE], otro_desde: '2027-01-22' })
    expect(pares(dialogoElegirOtro(f, '2027-01-22'))).toContainEqual(['Entran al sorteo', '209'])
  })

  it('suspender dice cuántos números se conservan y pide el motivo', () => {
    const d = dialogoSuspender(ficha())
    expect(d).toMatchObject({ titulo: 'Suspender «Canasta de Reyes»', boton: 'Suspender el sorteo', lineaPin: LINEA })
    expect(d.texto).toBe('Deja de entregar números. Los 214 entregados se conservan. Lo podés reanudar; después del 05/01, solo para sortear.')
    expect(dialogoSuspender(ficha({ en_juego: 0, anulados: 0 })).texto).toBe('Deja de entregar números. Lo podés reanudar hasta el 05/01.')
    expect(errorMotivo('  ')).toBe('Escribí el motivo.')
    expect(errorMotivo('Se rompió la heladera')).toBeNull()
  })

  it('reanudar', () => {
    const d = dialogoReanudar(ficha({ situacion: 'SUSPENDIDO' }), '2027-01-05')
    expect(d).toMatchObject({ titulo: 'Reanudar «Canasta de Reyes»', boton: 'Reanudar el sorteo', lineaPin: LINEA })
    expect(d.texto).toBe('Vuelve a entregar números hasta el 05/01. Las ventas de estos días no suman.')
  })

  it('reanudar con las compras terminadas es solo para sortear (propuesta 0197)', () => {
    const d = dialogoReanudar(ficha({ situacion: 'SUSPENDIDO' }), '2027-01-06')
    expect(d).toMatchObject({ boton: 'Reanudar el sorteo', lineaPin: LINEA, resaltar: 'No entrega números nuevos' })
    expect(d.texto).toBe('Vas a poder elegir el ganador. No entrega números nuevos: las compras terminaron el 05/01.')
  })

  it('marcar retirado pide confirmación mostrando número y ticket, sin PIN', () => {
    const d = dialogoRetirar(sorteado())
    expect(d).toMatchObject({ titulo: 'Marcar el premio como retirado', boton: 'Marcar como retirado', volver: 'Volver', lineaPin: null })
    expect(pares(d)).toEqual([
      ['Número ganador', '0147'],
      ['Ticket', '004655 · 30/12 11:20 · $42.300'],
    ])
    expect(d.texto).toBe('Mirá que el cupón tenga ese número. Los 4 productos del premio salen del stock y no se puede deshacer.')
  })

  it('reimprimir dice qué ticket y qué número; el PIN solo después del sorteo', () => {
    const c = mapearCupones({ cupones: CUPONES_WIRE }).cupones[3]
    const d = dialogoReimprimir(c, { hayGanador: true })
    expect(d).toMatchObject({ titulo: 'Reimprimir el cupón del ticket 004861', boton: 'Reimprimir', lineaPin: 'Después del sorteo pide el PIN del Dueño y queda registrado.' })
    expect(d.texto).toBe('Sale con «REIMPRESIÓN» y el número 0205.')
    expect(dialogoReimprimir(c, { hayGanador: false }).lineaPin).toBeNull()
  })

  it('CP-149: cupón gratis pasado el tope', () => {
    const d = dialogoCuponGratis({ gratisHoy: 10, gratisTope: 10 })
    expect(d).toMatchObject({ titulo: 'Imprimir un cupón gratis', boton: 'Imprimir el cupón', volver: 'Volver' })
    expect(d.lineaPin).toBe('Hoy ya salieron 10 cupones gratis: ingresá el PIN del Dueño.')
  })
})

describe('RN-21: lo que contesta el servidor dentro de la ventana', () => {
  const de = (codigo: string, mensaje: string, estado = 409) => resultadoDialogo(new ErrorApi(codigo, mensaje, estado))

  it('PIN equivocado o pedido: la ventana sigue abierta con la frase del servidor', () => {
    expect(de('pin_incorrecto', 'Ese PIN no es el del Dueño. Te quedan 3 intentos.', 403)).toEqual({ tipo: 'pin', mensaje: 'Ese PIN no es el del Dueño. Te quedan 3 intentos.' })
    expect(de('pin_requerido', 'Hoy ya salieron 10 cupones gratis: ingresá el PIN del Dueño.')).toMatchObject({ tipo: 'pin' })
    expect(de('pin_bloqueado', 'Demasiados intentos. Esperá un rato.', 429)).toMatchObject({ tipo: 'pin', bloqueado: true })
  })

  it('«Ya hay un ganador: el 0147.» cierra la ventana y muestra al ganador', () => {
    expect(de('ya_hay_ganador', 'Ya hay un ganador: el 0147.')).toEqual({ tipo: 'cerrar', mensaje: 'Ya hay un ganador: el 0147.' })
  })

  it.each([
    ['otro_en_marcha', 'Ya hay otro sorteo.'],
    ['no_en_marcha', 'El sorteo no está en marcha.'],
    ['numero_anulado', 'Ese número quedó anulado: elegí otro ganador.'],
    ['ya_retirado', 'El premio ya se retiró.'],
    ['sin_numeros', 'No hay números para sortear.'],
    ['todavia_no', 'Se elige desde el 06/01.'],
  ])('%s se muestra con su texto', (codigo, mensaje) => {
    expect(de(codigo, mensaje)).toEqual({ tipo: 'error', mensaje })
  })

  it('sin conexión', () => {
    expect(de('sin_conexion', 'fetch failed', 0)).toEqual({ tipo: 'error', mensaje: MENSAJE_SIN_CONEXION })
  })
})
