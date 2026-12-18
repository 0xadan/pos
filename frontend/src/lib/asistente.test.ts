// T-PC5-10 tanda 1 (RF-82, RN-24, HU-23 @PC-5): formas puras del Asistente. Los textos de aviso, el cupo y los
// importes los manda el backend; acá solo se prueba la forma, sin recalcular nada.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import {
  avisoDeError,
  avisoDeEstado,
  EJEMPLOS,
  estadoDelPaso,
  etiquetaUso,
  fechaHistorial,
  formatearPedido,
  MENSAJE_ALGO_FALLO,
  MOTIVOS_NO_DISPONIBLE,
  nombreCorto,
  NOMBRES_FUNCION,
  puedeVerDatos,
  tablaDeResultado,
  textoCupo,
} from './asistente'
import datos from './fixtures/asistente.json'

describe('nombres de las funciones', () => {
  it('las 11 de la decisión 5 del Dueño', () => {
    expect(NOMBRES_FUNCION).toEqual({
      ventas_resumen: 'Ventas del período',
      productos_mas_vendidos: 'Más vendidos',
      buscar_producto: 'Buscar producto',
      historial_precio_costo: 'Historial de precio y costo',
      etiquetas_pendientes: 'Etiquetas pendientes',
      ofertas_vigentes: 'Ofertas vigentes',
      cobros_recibidos: 'Cobros recibidos',
      caja_turno_actual: 'Turno de caja',
      rentabilidad: 'Rentabilidad',
      compras_resumen: 'Compras',
      comparar_costos: 'Comparar costos',
    })
    expect(nombreCorto('productos_mas_vendidos')).toBe('Más vendidos')
    expect(nombreCorto('historial_precio_costo')).toBe('Historial de precio y costo')
    expect(nombreCorto('caja_turno_actual')).toBe('Turno de caja')
    expect(nombreCorto('comparar_costos')).toBe('Comparar costos')
  })
  it('una función fuera de la tabla no tiene nombre corto (ni «toString»)', () => {
    expect(nombreCorto('cambiar_precio')).toBeNull()
    expect(nombreCorto('armar_cartel')).toBeNull()
    expect(nombreCorto('toString')).toBeNull()
  })
  it('hay 4 ejemplos', () => {
    expect(EJEMPLOS).toHaveLength(4)
  })
})

describe('formatearPedido', () => {
  it('clave: valor con « · » y en el orden del JSON', () => {
    expect(formatearPedido({ dias: 7, limite: 5 })).toBe('dias: 7 · limite: 5')
  })
  it('las fechas AAAA-MM-DD salen dd/mm', () => {
    expect(formatearPedido({ desde: '2026-12-10', hasta: '2026-12-16' })).toBe('desde: 10/12 · hasta: 16/12')
  })
  it('sin argumentos, «—»', () => {
    expect(formatearPedido({})).toBe('—')
    expect(formatearPedido(null)).toBe('—')
    expect(formatearPedido([1])).toBe('—')
  })
})

describe('estado del paso', () => {
  it('los 4 estados con su texto y tono', () => {
    expect(estadoDelPaso('OK')).toEqual({ texto: '✓ Bien', tono: 'exito' })
    expect(estadoDelPaso('RECHAZADA')).toEqual({ texto: '✕ Rechazada', tono: 'error' })
    expect(estadoDelPaso('ARGUMENTOS_INVALIDOS')).toEqual({ texto: '! Mal pedida', tono: 'aviso' })
    expect(estadoDelPaso('ERROR')).toEqual({ texto: '✕ Falló', tono: 'error' })
  })
  it('«Ver datos» solo con OK y filas', () => {
    expect(puedeVerDatos({ estado: 'OK', filas: 5 })).toBe(true)
    expect(puedeVerDatos({ estado: 'OK', filas: 0 })).toBe(false)
    expect(puedeVerDatos({ estado: 'RECHAZADA', filas: 3 })).toBe(false)
  })
})

describe('tablaDeResultado', () => {
  it('productos_mas_vendidos: producto, cantidad y monto, sin los *_centavos ni *_milesimas ni ids', () => {
    const t = tablaDeResultado(datos.masVendidos.pasos[0]!.resultado)!
    expect(t.columnas.map((c) => c.titulo)).toEqual(['Producto', 'Cantidad', 'Monto'])
    expect(t.columnas.map((c) => c.derecha)).toEqual([false, true, true])
    expect(t.filas[0]).toEqual(['Coca-Cola 2,25 L', '48 u.', '$72.000'])
    expect(t.filas).toHaveLength(5)
    expect(t.filas[2]![1]).toBe('5,250 kg')
  })
  it('un resultado sin arreglo da dos columnas con los escalares', () => {
    const t = tablaDeResultado({ turno: 'Mañana', abierto: true, ventas: '$1.250,50', ventas_centavos: 125050, tickets: 12 })!
    expect(t.columnas.map((c) => c.titulo)).toEqual(['Dato', 'Valor'])
    expect(t.filas).toEqual([['Turno', 'Mañana'], ['Ventas', '$1.250,50'], ['Tickets', '12']])
  })
  it('las fechas salen dd/mm y el título de una clave desconocida lleva espacios', () => {
    const t = tablaDeResultado({ filas: [{ fecha: '2026-12-10', costo_unitario: '$5' }] })!
    expect(t.columnas.map((c) => c.titulo)).toEqual(['Fecha', 'Costo unitario'])
    expect(t.filas[0]).toEqual(['10/12', '$5'])
  })
  it('algo que no es un objeto o sin nada para mostrar da null', () => {
    expect(tablaDeResultado(null)).toBeNull()
    expect(tablaDeResultado([1, 2])).toBeNull()
    expect(tablaDeResultado({ a_centavos: 1 })).toBeNull()
  })
})

describe('cupo, uso e historial', () => {
  it('textoCupo', () => {
    expect(textoCupo(4, 30)).toBe('Quedan 26 consultas hoy')
    expect(textoCupo(29, 30)).toBe('Queda 1 consulta hoy')
    expect(textoCupo(31, 30)).toBe('Quedan 0 consultas hoy')
  })
  it('etiquetaUso', () => {
    expect(etiquetaUso(1)).toBe('Usó 1 consulta')
    expect(etiquetaUso(3)).toBe('Usó 3 consultas')
  })
  it('fechaHistorial: hoy, ayer y dd/mm, en hora de Buenos Aires', () => {
    const ahora = new Date('2026-12-17T18:00:00.000Z') // 15:00 en Buenos Aires
    expect(fechaHistorial('2026-12-17T13:42:10.000Z', ahora)).toBe('hoy 10:42')
    expect(fechaHistorial('2026-12-16T22:30:00.000Z', ahora)).toBe('ayer 19:30')
    expect(fechaHistorial('2026-12-14T14:05:00.000Z', ahora)).toBe('14/12 11:05')
    // 01:00 UTC del 17 es todavía el 16 a las 22:00 en Buenos Aires
    expect(fechaHistorial('2026-12-17T01:00:00.000Z', ahora)).toBe('ayer 22:00')
    expect(fechaHistorial('basura', ahora)).toBe('')
  })
})

describe('avisos', () => {
  it('por estado de la respuesta: la forma, con el texto del backend', () => {
    expect(avisoDeEstado('RESPONDIDO', 'x')).toBeNull()
    expect(avisoDeEstado('SIN_CONEXION', 't')).toEqual({ tono: 'ambar', texto: 't' })
    expect(avisoDeEstado('CORTADO_PASOS', 't')?.tono).toBe('ambar')
    expect(avisoDeEstado('CORTADO_TIEMPO', 't')?.tono).toBe('ambar')
    expect(avisoDeEstado('RESPUESTA_INVALIDA', 't')?.tono).toBe('ambar')
    expect(avisoDeEstado('CLAVE_RECHAZADA', 't')?.tono).toBe('rojo')
    expect(avisoDeEstado('CANCELADO', 't')?.tono).toBe('neutro')
  })
  it('el fixture trae los textos del contrato para cada estado', () => {
    for (const [estado, m] of Object.entries(datos.porEstado)) {
      expect(avisoDeEstado(estado, m.respuesta.texto)?.texto).toBe(m.respuesta.texto)
    }
  })
  it('por código de error', () => {
    const e = (codigo: string, msg = 'm') => new ErrorApi(codigo, msg, 400)
    expect(avisoDeError(e('cupo_agotado', 'Tope'))).toEqual({ tipo: 'aviso', aviso: { tono: 'ambar', texto: 'Tope' }, cupoCerrado: true })
    expect(avisoDeError(e('asistente_ocupado'))).toMatchObject({ aviso: { tono: 'azul' }, ocupado: true })
    expect(avisoDeError(e('datos_invalidos', 'Escribí'))).toMatchObject({ aviso: { tono: 'rojo', texto: 'Escribí' }, bordeRojo: true })
    expect(avisoDeError(e('conversacion_no_existe', 'No encontré esa conversación.'))).toMatchObject({ aviso: { tono: 'rojo' } })
    expect(avisoDeError(e('dueno_sin_verificar'))).toMatchObject({ tipo: 'nodisponible', motivo: 'sin_verificar' })
    expect(avisoDeError(e('asistente_desactivado'))).toMatchObject({ tipo: 'nodisponible', motivo: 'desactivado' })
    expect(avisoDeError(e('ia_desactivada'))).toMatchObject({ tipo: 'nodisponible', motivo: 'ia_desactivada' })
    expect(avisoDeError(e('ia_sin_clave', MOTIVOS_NO_DISPONIBLE.sin_clave))).toMatchObject({ tipo: 'nodisponible', motivo: 'sin_clave' })
    expect(avisoDeError(e('ia_sin_clave', MOTIVOS_NO_DISPONIBLE.clave_danada))).toMatchObject({ tipo: 'nodisponible', motivo: 'clave_danada' })
    expect(avisoDeError(e('sin_consulta_en_curso'))).toEqual({ tipo: 'ignorar' })
    expect(avisoDeError(e('sin_conexion'))).toMatchObject({ aviso: { tono: 'ambar', texto: expect.stringContaining('No me pude conectar') } })
    expect(avisoDeError(e('error_interno'))).toEqual({ tipo: 'aviso', aviso: { tono: 'rojo', texto: MENSAJE_ALGO_FALLO } })
    expect(avisoDeError(new Error('x'))).toEqual({ tipo: 'aviso', aviso: { tono: 'rojo', texto: MENSAJE_ALGO_FALLO } })
  })
})
