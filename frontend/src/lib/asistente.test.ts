// T-PC5-10 tanda 1 (RF-82, RN-24, HU-23 @PC-5): formas puras del Asistente. Los textos de aviso, el cupo y los
// importes los manda el backend; acá solo se prueba la forma, sin recalcular nada.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import {
  avisoDeError,
  avisoDeEstado,
  trozosConNegrita,
  EJEMPLOS,
  estadoDelPaso,
  etiquetaUso,
  fechaHistorial,
  nombrePaso,
  periodoDePedido,
  MENSAJE_ALGO_FALLO,
  MOTIVOS_NO_DISPONIBLE,
  nombreCorto,
  NOMBRES_FUNCION,
  puedeVerDatos,
  tablaDeResultado,
  textoPeso,
  textoVenceEn,
  validarAdjunto,
} from './asistente'
import datos from './fixtures/asistente.json'

describe('nombres de las funciones', () => {
  it('las de lectura (con las 7 de T-NUE-156) y las 5 de borrador (decisión 1 de T-PC6-09)', () => {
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
      encolar_etiquetas: 'Poner etiquetas',
      proponer_oferta: 'Armar oferta',
      armar_cartel: 'Cartel',
      cargar_boleta: 'Leer boleta',
      armar_reposicion: 'Armar pedido',
      cambiar_precio: 'Cambiar un precio',
      que_falta: 'Qué falta reponer',
      vencimientos: 'Vencimientos',
      ventas_por_hora_y_dia: 'Ventas por hora y día',
      mermas: 'Mermas',
      pagos_pendientes: 'Pagos a proveedores',
      fiado_totales: 'Fiado en totales',
      facturado_vs_tope: 'Facturado y tope',
    })
    expect(nombreCorto('productos_mas_vendidos')).toBe('Más vendidos')
    expect(nombreCorto('historial_precio_costo')).toBe('Historial de precio y costo')
    expect(nombreCorto('caja_turno_actual')).toBe('Turno de caja')
    expect(nombreCorto('comparar_costos')).toBe('Comparar costos')
  })
  it('una función fuera de la tabla no tiene nombre corto (ni «toString»)', () => {
    expect(nombreCorto('cambiar_precio')).toBe('Cambiar un precio')
    expect(nombreCorto('inventada')).toBeNull()
    expect(nombreCorto('toString')).toBeNull()
  })
  it('«Para probar» tiene las tres preguntas del lienzo', () => {
    expect(EJEMPLOS).toHaveLength(3)
    expect(EJEMPLOS).toContain('Armá una oferta con lo que no se mueve')
  })
})

// RF-82, punto 95: el paso dice el nombre en criollo y el período, sin nombres de función ni claves.
describe('periodoDePedido y nombrePaso', () => {
  it('últimos N días o un rango dd/mm', () => {
    expect(periodoDePedido({ dias: 7, limite: 5 })).toBe('últimos 7 días')
    expect(periodoDePedido({ desde: '2026-12-10', hasta: '2026-12-16' })).toBe('del 10/12 al 16/12')
    expect(periodoDePedido({ desde: '2026-12-10' })).toBe('desde el 10/12')
  })
  it('sin fechas, nada', () => {
    expect(periodoDePedido({ texto: 'yerba' })).toBe('')
    expect(periodoDePedido(null)).toBe('')
  })
  it('una función fuera de la tabla sale sin guiones bajos', () => {
    expect(nombrePaso('productos_mas_vendidos')).toBe('Más vendidos')
    expect(nombrePaso('borrar_todo')).toBe('Borrar todo')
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

describe('tablaDeResultado: las consultas de T-NUE-156', () => {
  const plata = (texto: string) => ({ centavos: 1, texto })

  it('el fiado con muy pocos clientes es solo el aviso, a la izquierda', () => {
    const aviso = 'Hay menos de 3 clientes con deuda: son muy pocos para dar totales.'
    expect(tablaDeResultado({ muy_pocos_clientes: true, aviso })).toEqual({
      columnas: [{ clave: 'aviso', titulo: 'Aviso', derecha: false }],
      filas: [[aviso]],
    })
  })

  it('los importes que vienen como {centavos, texto} se muestran con su texto', () => {
    const t = tablaDeResultado({ clientes_con_deuda: 5, deuda_total: plata('$12.000'), mas_de_60_dias: plata('$0') })!
    expect(t.filas).toEqual([
      ['Clientes con deuda', '5'],
      ['Deuda total', '$12.000'],
      ['Más de 60 días', '$0'],
    ])
  })

  it('cada monotributo se identifica por sus cuentas', () => {
    const t = tablaDeResultado({ desde: '2025-12-31', monotributos: [{ cuentas: ['Mercado Pago', 'Banco'], facturado: plata('$100'), porcentaje_usado_pb: 5 }] })!
    expect(t.columnas.map((c) => [c.titulo, c.derecha])).toEqual([
      ['Cuentas', false],
      ['Facturado', true],
    ])
    expect(t.filas).toEqual([['Mercado Pago, Banco', '$100']])
  })
})

describe('cupo, uso e historial', () => {
  it('etiquetaUso', () => {
    expect(etiquetaUso(1)).toBe('Usó 1 consulta')
    expect(etiquetaUso(3)).toBe('Usó 3 consultas')
  })
  it('fechaHistorial: «Hoy» y dd/mm, en hora de Buenos Aires', () => {
    const ahora = new Date('2026-12-17T18:00:00.000Z') // 15:00 en Buenos Aires
    expect(fechaHistorial('2026-12-17T13:42:10.000Z', ahora)).toBe('Hoy 10:42')
    expect(fechaHistorial('2026-12-16T22:30:00.000Z', ahora)).toBe('16/12 19:30')
    expect(fechaHistorial('2026-12-14T14:05:00.000Z', ahora)).toBe('14/12 11:05')
    // 01:00 UTC del 17 es todavía el 16 a las 22:00 en Buenos Aires
    expect(fechaHistorial('2026-12-17T01:00:00.000Z', ahora)).toBe('16/12 22:00')
    expect(fechaHistorial('basura', ahora)).toBe('')
  })
})

describe('avisos', () => {
  it('por estado de la respuesta: la forma, con el texto del backend', () => {
    expect(avisoDeEstado('RESPONDIDO', 'x')).toBeNull()
    expect(avisoDeEstado('SIN_CONEXION', 't')).toEqual({ tono: 'ambar', texto: 't', sinRespuesta: true })
    expect(avisoDeEstado('CORTADO_PASOS', 't')?.tono).toBe('ambar')
    expect(avisoDeEstado('CORTADO_TIEMPO', 't')?.tono).toBe('ambar')
    expect(avisoDeEstado('RESPUESTA_INVALIDA', 't')?.tono).toBe('ambar')
    expect(avisoDeEstado('CLAVE_RECHAZADA', 't')?.tono).toBe('rojo')
    expect(avisoDeEstado('CANCELADO', 't')?.tono).toBe('neutro')
    expect(avisoDeEstado('CANCELADO', 't')?.sinRespuesta).toBeUndefined()
    // RF-82: solo se dibujan las negritas; lo demás queda como texto
    expect(trozosConNegrita('Hay **3** <b>x</b>')).toEqual([{ texto: 'Hay ', negrita: false }, { texto: '3', negrita: true }, { texto: ' <b>x</b>', negrita: false }])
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

// RF-83 (T-PC6-09, tanda 1)
describe('textoVenceEn', () => {
  const ahora = new Date('2026-12-17T14:05:20.000Z')
  it('horas y minutos enteros', () => {
    expect(textoVenceEn('2026-12-18T14:03:20.000Z', ahora)).toBe('Vence en 23 h 58 min')
  })
  it('menos de una hora, solo minutos; vencida o inválida', () => {
    expect(textoVenceEn('2026-12-17T14:35:20.000Z', ahora)).toBe('Vence en 30 min')
    expect(textoVenceEn('2026-12-17T14:05:20.000Z', ahora)).toBe('Venció')
    expect(textoVenceEn('no es fecha', ahora)).toBe('')
  })
})

describe('textoPeso', () => {
  it('MB con una coma decimal y KB debajo del mega', () => {
    expect(textoPeso(2516582)).toBe('2,4 MB')
    expect(textoPeso(1932735)).toBe('1,8 MB')
    expect(textoPeso(10 * 1024 * 1024)).toBe('10,0 MB')
    expect(textoPeso(327680)).toBe('320 KB')
    expect(textoPeso(10)).toBe('1 KB')
  })
})

describe('validarAdjunto', () => {
  it('las reglas y textos de «Leer boleta»', () => {
    expect(validarAdjunto({ type: 'image/png', size: 2048 })).toBeNull()
    expect(validarAdjunto({ type: 'image/heic', size: 2048 })).toBe('Esa imagen no se puede leer. Subí una foto JPG o PNG.')
    expect(validarAdjunto({ type: 'image/jpeg', size: 10 * 1024 * 1024 + 1 })).toBe('La foto es muy pesada (hasta 10 MB).')
  })
})

describe('errores del adjunto', () => {
  it('foto y proveedor: aviso rojo con el texto del backend', () => {
    for (const [codigo, estado] of [['boleta_invalida', 400], ['boleta_muy_grande', 413], ['padre_inactivo', 409]] as const) {
      expect(avisoDeError(new ErrorApi(codigo, 'texto del backend', estado))).toEqual({ tipo: 'aviso', aviso: { tono: 'rojo', texto: 'texto del backend' } })
    }
  })
})
