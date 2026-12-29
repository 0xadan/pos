// Tanda 8.6, zona Plata (propuestas 0151, 0160 y 0161, decididas el 2026-12-27): las partes puras.
import { describe, expect, it } from 'vitest'
import { textoCopiaNoHecha, varianteConectar } from './backupDrive'
import { textoArchivoBalanza } from './balanza'
import type { Cliente } from './clientesApi'
import { estadoFilaCliente } from './clientesVista'
import { etiquetaMotivoARevisar } from './cobrosFacturacion'
import { esPuestaEnMarcha, textoPuestaEnMarcha, textoTeDeben, tonoRenglonHoy } from './hoyVista'
import { avisoSinInternet, tituloVentasEsperando } from './pendientes'
import type { Aviso } from './saludApi'
import { agruparAvisos } from './saludVista'

const aviso = (codigo: string, datos: Record<string, unknown> = {}): Aviso => ({ codigo, nivel: 'advertencia', texto: 'Aviso.', datos })

describe('0151: Facturas con ventas esperando', () => {
  it('cuenta las que esperan, en singular y plural; sin ninguna, no hay título', () => {
    expect(tituloVentasEsperando(0)).toBeNull()
    expect(tituloVentasEsperando(1)).toEqual({ titulo: 'Hay 1 venta que todavía espera su factura.', boton: 'Ver la venta' })
    expect(tituloVentasEsperando(3)).toEqual({ titulo: 'Hay 3 ventas que todavía esperan su factura.', boton: 'Ver las 3' })
  })
  // RF-09: sin internet solo se promete lo que el sistema reintenta solo.
  it('sin internet: promete que salen solas solo las que esperan a ARCA', () => {
    expect(avisoSinInternet(2, 2)).toBe('Sin internet: las facturas salen solas cuando vuelva.')
    expect(avisoSinInternet(3, 1)).toBe('Sin internet: las que esperan a ARCA salen solas cuando vuelva. Las rechazadas o trabadas, no.')
    expect(avisoSinInternet(2, 0)).toBeNull()
    expect(avisoSinInternet(0, 0)).toBeNull()
  })
})

describe('0160 punto 1: la puesta en marcha', () => {
  it('son los pasos salteados, los datos del tope y la comisión sin cargar', () => {
    for (const a of [
      aviso('PRIMER_USO_PENDIENTE', { paso: 'local' }),
      aviso('TOPE_SIN_CARGAR'),
      aviso('FACTURADO_AFUERA_SIN_CARGAR'),
      aviso('COMISION_DISTINTA', { cargada_pb: null }),
    ])
      expect(esPuestaEnMarcha(a), a.codigo).toBe(true)
  })
  it('lo demás queda como estaba', () => {
    for (const a of [
      aviso('COMISION_DISTINTA', { cargada_pb: 80 }),
      aviso('COMISION_DISTINTA'),
      // Sin la contraseña no se arma ninguna copia: sigue en rojo, aparte.
      aviso('BACKUP_NO_CREADO', { estado: 'SIN_FRASE' }),
      aviso('BACKUP_NO_CREADO', { estado: 'FALLIDO' }),
      aviso('BACKUP_NO_SUBIDO'),
      aviso('CERTIFICADO_VENCIDO'),
      aviso('FACTURA_RECHAZADA'),
      aviso('DEUDA_VENCIDA'),
    ])
      expect(esPuestaEnMarcha(a), a.codigo).toBe(false)
  })
  it('el renglón, en singular y plural', () => {
    expect(textoPuestaEnMarcha(1)).toBe('Falta 1 cosa de la puesta en marcha')
    expect(textoPuestaEnMarcha(4)).toBe('Faltan 4 cosas de la puesta en marcha')
  })
})

describe('0160 punto 2: el mismo color en Hoy y en «Cómo está el sistema»', () => {
  const tres = ['PENDIENTE_CAE', 'TURNO_SIN_CERRAR', 'HORA_POSTERIOR_EN_TURNO']
  it('en Hoy van en ámbar; los demás con el color de su panel', () => {
    for (const c of tres) expect(tonoRenglonHoy(c), c).toBe('atencion')
    expect(tonoRenglonHoy('FACTURA_RECHAZADA')).toBeUndefined()
  })
  it('en «Cómo está el sistema» van en el grupo ámbar', () => {
    expect(agruparAvisos(tres.map((c) => aviso(c))).map((g) => g.grupo)).toEqual(['tener-en-cuenta'])
  })
})

const cliente = (saldoCentavos: number, activo = true) => ({ activo, saldoCentavos }) as Cliente

describe('0161 punto 33: «Te deben» en Hoy', () => {
  it('suma en centavos solo lo que deben los activos', () => {
    const lista = [cliente(14_100_050), cliente(54_950), cliente(-3_000), cliente(0), cliente(999, false)]
    expect(textoTeDeben(lista)).toBe('Te deben $141.550')
    expect(textoTeDeben([cliente(1_250_050)])).toBe('Te deben $12.500,50')
  })
  it('sin deudas no dice nada', () => {
    expect(textoTeDeben([cliente(0), cliente(-100)])).toBeNull()
  })
})

describe('0161 punto 27: «al día» en gris y sin ícono', () => {
  it('quien debe sin vencido queda apagado y sin ícono', () => {
    const c = { activo: true, saldoCentavos: 1_840_000, estadoDeuda: 'ok', antiguedad: null, plazoEfectivoDias: null } as unknown as Cliente
    expect(estadoFilaCliente(c)).toEqual({ tono: 'apagado', texto: 'Debe $18.400', detalle: 'al día', sinIcono: true })
  })
  it('RF-43, L4: la deuda y el vencimiento van en dos renglones, para que no se corten los días', () => {
    const c = {
      activo: true, saldoCentavos: 17_079_000, estadoDeuda: 'vencida', plazoEfectivoDias: 30,
      antiguedad: { tramo0a30Centavos: 0, tramo31a60Centavos: 17_079_000, tramoMas60Centavos: 0, diasDeudaMasVieja: 55, vencidoCentavos: 17_079_000 },
    } as unknown as Cliente
    expect(estadoFilaCliente(c)).toEqual({ tono: 'error', texto: 'Debe $170.790', detalle: 'vencido hace 25 días' })
    expect(estadoFilaCliente({ ...c, estadoDeuda: 'limite_superado' })).toEqual({ tono: 'error', texto: 'Debe $170.790', detalle: 'pasó su límite' })
    expect(estadoFilaCliente({ ...c, saldoCentavos: 0 })).toEqual({ tono: 'listo', texto: 'Al día' })
  })
})

describe('0161 punto 32: el motivo con mayúscula', () => {
  it('como los demás', () => {
    expect(etiquetaMotivoARevisar('monto_distinto_venta')).toBe('El monto no es el de la venta')
  })
})

describe('0161 punto 30: la balanza sin el nombre del archivo', () => {
  it('dice cuántos productos y cuándo', () => {
    expect(textoArchivoBalanza(48, 'hoy 08:02')).toBe('48 productos · actualizado hoy 08:02.')
    expect(textoArchivoBalanza(1, 'el 12/12 09:00')).toBe('1 producto · actualizado el 12/12 09:00.')
  })
})

describe('0160 punto 4: copias sin contraseña', () => {
  it('la que no se armó no repite el motivo', () => {
    expect(textoCopiaNoHecha('SIN_FRASE', '')).toBe('No se armó')
    expect(textoCopiaNoHecha('FALLIDO', 'write: no space left on device')).toBe('No se guardó: disco lleno')
    expect(textoCopiaNoHecha('FALLIDO', 'otra cosa')).toBe('No se guardó')
  })
  it('«Conectar con Google Drive» es blanco hasta que la contraseña está cargada', () => {
    expect(varianteConectar({ cargada: false, cargadaEn: null })).toBe('secundario')
    expect(varianteConectar({ cargada: true, cargadaEn: null })).toBe('principal')
    expect(varianteConectar(undefined)).toBe('principal')
  })
})
