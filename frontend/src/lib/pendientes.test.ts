// T-PC3-08: lógica pura de la pantalla de facturación pendiente. 7.4, RN-19, RN-21, decisiones 4, 5 y 10.
// `ahora` se inyecta: nada lee el reloj.
import { describe, expect, it } from 'vitest'
import type { ComprobantePendiente, LadoComprobante, Pendientes } from './pendientesApi'
import {
  origenSinFactura,
  numeroDeVenta,
  AVISO_MOTIVO,
  MOTIVO_MAX,
  accionDeFila,
  accionesVisibles,
  AVISO_REENVIA_DUENO,
  antiguedad,
  cuentaAlertas,
  filasConflicto,
  nombreTipoCbte,
  numeroComprobante,
  opcionesCondicion,
  puedeEditarReceptor,
  textoResultadoDestrabe,
  validarMotivo,
  receptorDelReenvio,
  validarReceptorReenvio,
  textoReceptor,
} from './pendientes'

const BASE: ComprobantePendiente = {
  id: 1, ventaId: 10, pagoId: 20, cuit: '20300000011', puntoVenta: 3, tipoCbte: 11, numero: null, fechaCbte: null,
  limiteFecha: null, montoCentavos: 100_000, estado: 'RechazadaARCA', intentos: 1, creado: '2026-12-12T10:00:00Z',
  motivo: 'RECHAZADO', codigo: '10015', receptor: { docTipo: 96, docNroEnmascarado: '*****111', condicionIva: 5 },
  rechazo: [], acciones: ['reenviar', 'descartar'], alerta: true,
}

describe('textos', () => {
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
  // Auditoría 2026-12-26, F-010 (decisión D3): corregir y reenviar una factura rechazada es solo del Dueño.
  it('operando un Cajero no se ofrece «Corregir y reenviar»; la nota de crédito sí se reenvía', () => {
    expect(accionesVisibles(BASE, true)).toEqual(['descartar'])
    expect(accionDeFila(BASE, true)).toBe('ver')
    expect(accionesVisibles({ ...BASE, tipoCbte: 13, acciones: ['reenviar'] }, true)).toEqual(['reenviar'])
    expect(accionDeFila({ ...BASE, tipoCbte: 13, acciones: ['reenviar'] }, true)).toBe('reenviar')
    expect(accionesVisibles({ ...BASE, estado: 'PendienteCAE', acciones: ['destrabar'] }, true)).toEqual(['destrabar'])
    expect(accionesVisibles(BASE, false)).toEqual(['reenviar', 'descartar'])
    expect(AVISO_REENVIA_DUENO).toBe('Corregirla y reenviarla lo hace el Dueño.')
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

// SIM-20261228 G2 (RF-38, RN-09): el servidor reenvía igual una factura sin documento; el tope lo controla él.
describe('reenvío de una factura que salió sin documento', () => {
  const ANONIMO = { docTipo: 99, docNro: '0', condicionIva: 5 }
  it('con el número vacío va sin corregir', () => {
    expect(receptorDelReenvio(ANONIMO, 96, '', 5)).toEqual({ valido: true, receptor: null })
    expect(receptorDelReenvio(ANONIMO, 96, '  ', 5)).toEqual({ valido: true, receptor: null })
  })
  it('si se escribe un documento, se valida y se manda', () => {
    expect(receptorDelReenvio(ANONIMO, 96, '22.222.222', 5)).toEqual({ valido: true, receptor: { docTipo: 96, docNro: '22222222', condicionIva: 5 } })
    expect(receptorDelReenvio(ANONIMO, 96, '0', 5)).toMatchObject({ valido: false })
  })
  it('otra condición de IVA necesita el documento', () => {
    expect(receptorDelReenvio(ANONIMO, 80, '', 1)).toEqual({ valido: false, mensaje: 'Ingresá el número de documento.' })
  })
  it('la que tenía documento no sale sin él', () => {
    expect(receptorDelReenvio({ docTipo: 96, docNro: '11111111', condicionIva: 5 }, 96, '', 5)).toMatchObject({ valido: false })
    expect(receptorDelReenvio(null, 96, '', 5)).toMatchObject({ valido: false })
  })
})

describe('cuenta de alertas', () => {
  it('suma lo que marca alerta', () => {
    const p: Pendientes = {
      alertas: 0,
      comprobantes: [BASE, { ...BASE, id: 2, alerta: false }],
      eventos: [{ id: 1, evento: 'x', estado: 'ERROR', motivo: 'ERROR', codigo: null, ventaId: null, pagoId: null, cobroRecibidoId: null, intentos: 1, creado: '', alerta: true }],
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
      { etiqueta: 'Importe', arca: '$1.000', propio: '$1.250,50', difiere: true },
      { etiqueta: 'Fecha', arca: '10/12/2026', propio: '10/12/2026', difiere: false },
      { etiqueta: 'Cliente', arca: 'DNI *****678', propio: 'DNI *****678', difiere: false },
    ])
  })
  it('con punto de venta, el número va completo', () => {
    expect(filasConflicto(arca, propio, 3)[0]).toMatchObject({ arca: '0003-00000124', propio: '0003-00000124' })
  })
  it('documento CUIT y distinto', () => {
    const f = filasConflicto({ ...arca, docTipo: 80, docNroEnmascarado: '*******1234' }, propio)
    expect(f[3]).toEqual({ etiqueta: 'Cliente', arca: 'CUIT *******1234', propio: 'DNI *****678', difiere: true })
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

// B-015 (auditoría 2026-12-26): un cobro recibido sin venta con la factura pedida también figura en la lista.
describe('origenSinFactura', () => {
  it('dice la venta, el cobro de cuenta o el cobro recibido', () => {
    expect(origenSinFactura({ ventaId: 40, numeroTicket: 1281 })).toBe(numeroDeVenta(1281))
    expect(origenSinFactura({ ventaId: 40 })).toBe(numeroDeVenta(40))
    expect(origenSinFactura({ ventaId: null })).toBe('Cobro de cuenta')
    expect(origenSinFactura({ ventaId: null, cobroRecibidoId: null })).toBe('Cobro de cuenta')
    expect(origenSinFactura({ ventaId: null, cobroRecibidoId: 7 })).toBe('Cobro recibido')
  })
})

// Auditoría 2026-12-26, U-150: a consumidor final sin documento decía «DNI 0».
describe('textoReceptor', () => {
  it('consumidor final sin documento: sin «DNI 0» ni repetir la condición', () => {
    expect(textoReceptor({ docTipo: 99, docNroEnmascarado: '0', condicionIva: 5 })).toBe('Consumidor final, sin documento')
  })
  it('con documento: igual que antes', () => {
    expect(textoReceptor({ docTipo: 96, docNroEnmascarado: '*****456', condicionIva: 5 })).toBe('DNI *****456 · Consumidor final')
  })
})
