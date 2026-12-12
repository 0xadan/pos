// T-PC3-08: lógica pura de la pantalla de facturación pendiente. 7.4, RN-19, RN-21, decisiones 4, 5 y 10.
// `ahora` se inyecta: nada lee el reloj.
import { describe, expect, it } from 'vitest'
import type { ComprobantePendiente, LadoComprobante, Pendientes } from './pendientesApi'
import {
  AVISO_MOTIVO,
  AVISO_PUNTO_VENTA,
  MOTIVO_MAX,
  accionesVisibles,
  antiguedad,
  cuentaAlertas,
  filasConflicto,
  nombreTipoCbte,
  numeroComprobante,
  opcionesCondicion,
  puedeEditarReceptor,
  textoEvento,
  textoMotivo,
  textoResultadoDestrabe,
  validarMotivo,
  validarReceptorReenvio,
} from './pendientes'

const BASE: ComprobantePendiente = {
  id: 1, ventaId: 10, pagoId: 20, cuit: '20300000011', puntoVenta: 3, tipoCbte: 11, numero: null, fechaCbte: null,
  limiteFecha: null, montoCentavos: 100_000, estado: 'RechazadaARCA', intentos: 1, creado: '2026-12-12T10:00:00Z',
  motivo: 'RECHAZADO', codigo: '10015', receptor: { docTipo: 96, docNroEnmascarado: '*****111', condicionIva: 5 },
  rechazo: [], acciones: ['reenviar', 'descartar'], alerta: true,
}

describe('textos', () => {
  it('motivo del comprobante en rioplatense corto', () => {
    expect(textoMotivo('RECHAZADO')).toBe('Rechazado por ARCA')
    expect(textoMotivo('MAS_DE_24H')).toBe('Sin CAE hace más de 24 horas')
    expect(textoMotivo('SERIE_TRABADA')).toBe('Serie trabada')
    expect(textoMotivo('VENCIDO')).toBe('Vencido: pasaron más de 5 días')
    expect(textoMotivo('EN_TRAMITE')).toBe('En trámite')
  })
  it('motivo de eventos', () => {
    expect(textoEvento('SIN_PUNTO_VENTA')).toBe('Falta el punto de venta del CUIT')
    expect(textoEvento('ERROR')).toBe('Falló y no se reintenta solo')
    expect(textoEvento('EN_ESPERA')).toBe('En espera')
  })
  it('tipo de comprobante', () => {
    expect(nombreTipoCbte(11)).toBe('Factura C')
    expect(nombreTipoCbte(13)).toBe('Nota de crédito C')
    expect(nombreTipoCbte(99)).toBe('Comprobante')
  })
  it('resultado del destrabe', () => {
    expect(textoResultadoDestrabe('FACTURADO')).toBe('ARCA ya lo tenía: quedó facturado.')
    expect(textoResultadoDestrabe('REENCOLADO')).toBe('Se vuelve a enviar a ARCA.')
    expect(textoResultadoDestrabe('LIBERADO')).toBe('Se liberó el número. Ahora lo podés reenviar o descartar.')
  })
  it('avisos fijos', () => {
    expect(AVISO_MOTIVO).toBe('No pongas el DNI ni el CUIT en el motivo.')
    expect(AVISO_PUNTO_VENTA).toBe('Antes de cambiar el punto de venta, resolvé la facturación pendiente.')
  })
})

describe('acciones por comprobante', () => {
  it('muestra las del backend', () => {
    expect(accionesVisibles(BASE)).toEqual(['reenviar', 'descartar'])
    expect(accionesVisibles({ ...BASE, estado: 'PendienteCAE', acciones: ['destrabar'] })).toEqual(['destrabar'])
  })
  it('la nota de crédito nunca se descarta (decisión 5), aunque llegue la acción', () => {
    expect(accionesVisibles({ ...BASE, tipoCbte: 13, acciones: ['reenviar', 'descartar'] })).toEqual(['reenviar'])
  })
  it('ignora acciones desconocidas', () => {
    expect(accionesVisibles({ ...BASE, acciones: ['reenviar', 'borrar' as never] })).toEqual(['reenviar'])
  })
  it('el receptor es editable salvo en la nota de crédito (decisión 4)', () => {
    expect(puedeEditarReceptor(BASE)).toBe(true)
    expect(puedeEditarReceptor({ ...BASE, tipoCbte: 13 })).toBe(false)
  })
})

describe('antigüedad', () => {
  const ahora = new Date('2026-12-12T12:00:00Z')
  it('en palabras cortas', () => {
    expect(antiguedad('2026-12-12T11:59:40Z', ahora)).toBe('hace un momento')
    expect(antiguedad('2026-12-12T11:15:00Z', ahora)).toBe('hace 45 min')
    expect(antiguedad('2026-12-12T09:00:00Z', ahora)).toBe('hace 3 h')
    expect(antiguedad('2026-12-11T12:00:00Z', ahora)).toBe('hace 1 día')
    expect(antiguedad('2026-12-09T11:00:00Z', ahora)).toBe('hace 3 días')
  })
  it('fecha futura o inválida no rompe', () => {
    expect(antiguedad('2026-12-12T13:00:00Z', ahora)).toBe('hace un momento')
    expect(antiguedad('basura', ahora)).toBe('')
  })
})

describe('motivo (decisión 10)', () => {
  it('es obligatorio y se recorta', () => {
    expect(validarMotivo('   ')).toEqual({ valido: false, mensaje: 'Escribí el motivo.' })
    expect(validarMotivo('  Se cayó ARCA ')).toEqual({ valido: true, motivo: 'Se cayó ARCA' })
  })
  it('hasta 200 letras', () => {
    expect(MOTIVO_MAX).toBe(200)
    expect(validarMotivo('a'.repeat(200)).valido).toBe(true)
    expect(validarMotivo('a'.repeat(201))).toEqual({ valido: false, mensaje: 'El motivo tiene hasta 200 letras.' })
  })
})

describe('receptor del reenvío', () => {
  it('DNI de 7 u 8 dígitos', () => {
    expect(validarReceptorReenvio(96, '22.222.222', 5)).toEqual({ valido: true, receptor: { docTipo: 96, docNro: '22222222', condicionIva: 5 } })
    expect(validarReceptorReenvio(96, '123', 5)).toMatchObject({ valido: false, mensaje: 'El DNI tiene 7 u 8 dígitos' })
  })
  it('CUIT con dígito verificador', () => {
    expect(validarReceptorReenvio(80, '20123456786', 1)).toMatchObject({ valido: true })
    expect(validarReceptorReenvio(80, '20123456780', 1)).toMatchObject({ valido: false })
  })
})

describe('cuenta de alertas', () => {
  it('suma lo que marca alerta', () => {
    const p: Pendientes = {
      alertas: 0,
      comprobantes: [BASE, { ...BASE, id: 2, alerta: false }],
      eventos: [{ id: 1, evento: 'x', estado: 'ERROR', motivo: 'ERROR', codigo: null, ventaId: null, pagoId: null, intentos: 1, creado: '', alerta: true }],
      omitidos: [{ eventoId: 1, ventaId: 1, pagoId: null, creado: '', alerta: false }],
    }
    expect(cuentaAlertas(p)).toBe(2)
  })
  it('sin datos es 0', () => {
    expect(cuentaAlertas(null)).toBe(0)
  })
  it('usa el número del backend si es mayor (por si la lista viene recortada)', () => {
    expect(cuentaAlertas({ alertas: 5, comprobantes: [], eventos: [], omitidos: [] })).toBe(5)
  })
})

describe('comparación del conflicto', () => {
  const arca: LadoComprobante = { numero: 124, fechaCbte: '2026-12-10', montoCentavos: 100_000, docTipo: 96, docNroEnmascarado: '*****678' }
  const propio: LadoComprobante = { numero: 124, fechaCbte: '2026-12-10', montoCentavos: 125_050, docTipo: 96, docNroEnmascarado: '*****678' }
  it('dos columnas con importes formateados y marca de lo que difiere', () => {
    expect(filasConflicto(arca, propio)).toEqual([
      { etiqueta: 'Número', arca: '124', propio: '124', difiere: false },
      { etiqueta: 'Fecha', arca: '10/12/2026', propio: '10/12/2026', difiere: false },
      { etiqueta: 'Monto', arca: '$1.000', propio: '$1.250,50', difiere: true },
      { etiqueta: 'Documento', arca: 'DNI *****678', propio: 'DNI *****678', difiere: false },
    ])
  })
  it('documento CUIT y distinto', () => {
    const f = filasConflicto({ ...arca, docTipo: 80, docNroEnmascarado: '*******1234' }, propio)
    expect(f[3]).toEqual({ etiqueta: 'Documento', arca: 'CUIT *******1234', propio: 'DNI *****678', difiere: true })
  })
})

describe('número y condiciones', () => {
  it('formatea el número con punto de venta', () => {
    expect(numeroComprobante(3, 123)).toBe('0003-00000123')
    expect(numeroComprobante(3, null)).toBe('sin número')
  })
  it('incluye la condición actual aunque no esté en la lista', () => {
    expect(opcionesCondicion(5).some((c) => c.id === 5)).toBe(true)
    expect(opcionesCondicion(99).at(-1)).toEqual({ id: 99, descripcion: 'Condición 99' })
  })
})
