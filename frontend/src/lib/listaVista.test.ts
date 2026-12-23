// RF-17, CP-17, RN-24: textos puros de «Listas de corredores». Importes enteros; el % sale de diferencia_max_pb entero
// (sin float). Plan T-PC6-01, tanda 1.
import { describe, expect, it } from 'vitest'
import {
  MAX_LISTA_BYTES,
  MENSAJE_LISTA_INVALIDA,
  MENSAJE_LISTA_PESADA,
  MOTIVOS_LISTA,
  claseErrorLeerLista,
  motivoPrincipalLista,
  textoActual,
  textoCostoActual,
  textoDiferenciaCentavos,
  textoDiferenciaPb,
  textoCotizacionesGuardadas,
  textoGuardarCotizaciones,
  textoMotivoLista,
  textoOtroProveedor,
  textoPeso,
  textoPorUnidad,
  textoPresentacion,
  textoSinResultados,
  validarArchivoLista,
} from './listaVista'

describe('motivos (diseno.md decisión 8)', () => {
  it('son los nueve del contrato, cada uno con su texto', () => {
    expect(MOTIVOS_LISTA).toHaveLength(9)
    expect(MOTIVOS_LISTA.map((m) => textoMotivoLista(m))).toEqual([
      'Lectura dudosa.',
      'No está en el catálogo.',
      'Hay varios parecidos.',
      'El código no coincide con el nombre.',
      'No se leyó el costo.',
      'El pack no es válido.',
      'Ya está en otra línea.',
      'Muy distinto del costo actual.',
      'Revisá si es por pack.',
    ])
  })

  it('pack_invalido de un pesable dice que no va por pack; fuera de 1–9999, «El pack no es válido.»', () => {
    expect(textoMotivoLista('pack_invalido', true)).toBe('Un pesable no va por pack.')
    expect(textoMotivoLista('pack_invalido', false)).toBe('El pack no es válido.')
  })

  it('un código desconocido (o heredado de la boleta) no tiene texto', () => {
    for (const m of ['pack_dudoso', 'sin_cantidad', 'unidad_distinta', '__proto__', 'toString', '']) expect(textoMotivoLista(m)).toBeNull()
  })

  it('el motivo principal es el que impide tildar, antes que el que pide revisar', () => {
    expect(motivoPrincipalLista(['confianza_baja', 'sin_cruce', 'pack_invalido'])).toBe('pack_invalido')
    expect(motivoPrincipalLista(['confianza_baja', 'variacion_grande'])).toBe('variacion_grande')
    expect(motivoPrincipalLista(['confianza_baja'])).toBe('confianza_baja')
    expect(motivoPrincipalLista([])).toBeNull()
  })
})

describe('claseErrorLeerLista (un caso por código del contrato)', () => {
  it.each([
    ['tope_lecturas', 'aviso', true, false],
    ['ia_desactivada', 'aviso', true, false],
    ['ia_sin_clave', 'aviso', true, false],
    ['ia_clave_danada', 'aviso', true, false],
    ['ia_no_disponible', 'error', false, false],
    ['ia_clave_rechazada', 'error', false, false],
    ['ia_respuesta_invalida', 'error', false, false],
    ['lista_invalida', 'error', false, true],
    ['lista_muy_grande', 'error', false, true],
    ['leyendo_lista', 'error', false, false],
    ['datos_invalidos', 'error', false, false],
    ['padre_inactivo', 'error', false, false],
    ['sin_conexion', 'error', false, false],
    ['algo_nuevo', 'error', false, false],
  ] as const)('%s → %s, bloquea=%s, limpia archivo=%s', (codigo, tono, bloquea, limpiaArchivo) => {
    expect(claseErrorLeerLista(codigo)).toEqual({ tono, bloquea, limpiaArchivo })
  })
})

describe('validarArchivoLista (RF-17)', () => {
  it('acepta PDF, JPG y PNG hasta 10 MB', () => {
    for (const type of ['application/pdf', 'image/jpeg', 'image/png']) {
      expect(validarArchivoLista({ type, size: 1 })).toBeNull()
      expect(validarArchivoLista({ type, size: MAX_LISTA_BYTES })).toBeNull()
    }
  })
  it('rechaza otros tipos y vacíos con el texto de la API', () => {
    expect(validarArchivoLista({ type: 'image/gif', size: 10 })).toBe(MENSAJE_LISTA_INVALIDA)
    expect(validarArchivoLista({ type: 'text/html', size: 10 })).toBe(MENSAJE_LISTA_INVALIDA)
    expect(validarArchivoLista({ type: '', size: 10 })).toBe(MENSAJE_LISTA_INVALIDA)
    expect(validarArchivoLista({ type: 'application/pdf', size: 0 })).toBe(MENSAJE_LISTA_INVALIDA)
  })
  it('rechaza lo que pesa más de 10 MB', () => {
    expect(validarArchivoLista({ type: 'application/pdf', size: MAX_LISTA_BYTES + 1 })).toBe(MENSAJE_LISTA_PESADA)
  })
  it('los textos son los del backend', () => {
    expect(MENSAJE_LISTA_INVALIDA).toBe('Ese archivo no se puede leer. Subí un PDF o una foto JPG o PNG.')
    expect(MENSAJE_LISTA_PESADA).toBe('El archivo es muy pesado (hasta 10 MB).')
  })
})

describe('textoPeso', () => {
  it('bytes, KB y MB con un decimal, sin float', () => {
    expect(textoPeso(0)).toBe('0 B')
    expect(textoPeso(850)).toBe('850 B')
    expect(textoPeso(1024)).toBe('1 KB')
    expect(textoPeso(12_600)).toBe('12,3 KB')
    expect(textoPeso(2_621_440)).toBe('2,5 MB')
    expect(textoPeso(MAX_LISTA_BYTES)).toBe('10 MB')
  })
  it('un valor inválido da vacío', () => {
    expect(textoPeso(-1)).toBe('')
    expect(textoPeso(1.5)).toBe('')
  })
})

describe('comparación (CP-17)', () => {
  it('la diferencia sale de los puntos básicos, con un solo proveedor o sin dato es «—»', () => {
    expect(textoDiferenciaPb(1000, 3)).toBe('10 %')
    expect(textoDiferenciaPb(500, 2)).toBe('5 %')
    expect(textoDiferenciaPb(1234, 2)).toBe('12,3 %')
    expect(textoDiferenciaPb(1250, 2)).toBe('12,5 %')
    expect(textoDiferenciaPb(0, 2)).toBe('0 %')
    expect(textoDiferenciaPb(null, 2)).toBe('—')
    expect(textoDiferenciaPb(1000, 1)).toBe('—')
    expect(textoDiferenciaPb(1000, 0)).toBe('—')
  })

  it('el % no pasa por float: un valor grande y uno con resto no se corrompen', () => {
    expect(textoDiferenciaPb(10_000_001, 2)).toBe('100.000 %')
    expect(textoDiferenciaPb(7, 2)).toBe('0,1 %')
  })

  it('la diferencia en pesos solo si hay dato', () => {
    expect(textoDiferenciaCentavos(30000, 1000, 3)).toBe('$300')
    expect(textoDiferenciaCentavos(6050, 100, 2)).toBe('$60,50')
    expect(textoDiferenciaCentavos(0, null, 2)).toBeNull()
    expect(textoDiferenciaCentavos(30000, 1000, 1)).toBeNull()
  })

  it('por unidad, costo actual (≈ si es estimado) y presentación', () => {
    expect(textoPorUnidad(300000, 'NORMAL')).toBe('$3.000')
    expect(textoPorUnidad(620000, 'PESABLE')).toBe('$6.200/kg')
    expect(textoCostoActual({ costoActualCentavos: 330000, costoActualReal: true, productoTipo: 'NORMAL' })).toBe('Costo actual $3.300')
    expect(textoCostoActual({ costoActualCentavos: 950000, costoActualReal: false, productoTipo: 'PESABLE' })).toBe('Costo actual ≈ $9.500/kg')
    expect(textoPresentacion({ unidadesPorPack: 6, precioCostoCentavos: 1800000 }, 'NORMAL')).toBe('Pack x6 · $18.000')
    expect(textoPresentacion({ unidadesPorPack: 1, precioCostoCentavos: 119000 }, 'NORMAL')).toBe('Por unidad')
    expect(textoPresentacion({ unidadesPorPack: 1, precioCostoCentavos: 620000 }, 'PESABLE')).toBe('Por kilo')
    expect(textoActual(118000, 'NORMAL')).toBe('Actual $1.180')
    expect(textoActual(600000, 'PESABLE')).toBe('Actual $6.000/kg')
  })

  it('otro proveedor: día y mes del mismo año; con año si es de otro', () => {
    expect(textoOtroProveedor('Mayorista Norte', '2026-12-02', '2026-12-18')).toBe('Mayorista Norte · 02/12')
    expect(textoOtroProveedor('Mayorista Norte', '2025-12-02', '2026-12-18')).toBe('Mayorista Norte · 02/12/2025')
  })

  it('textos de estados', () => {
    expect(textoSinResultados(' oreo ')).toBe('Ninguna cotización de «oreo».')
    expect(textoGuardarCotizaciones(3)).toBe('Guardar 3 cotizaciones')
    expect(textoGuardarCotizaciones(1)).toBe('Guardar 1 cotización')
    expect(textoCotizacionesGuardadas(3)).toBe('3 cotizaciones guardadas.')
    expect(textoCotizacionesGuardadas(1)).toBe('1 cotización guardada.')
  })
})
