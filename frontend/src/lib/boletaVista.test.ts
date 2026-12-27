// RF-72, HU-12, HU-20, CP-17: textos puros de «Leer boleta». Los motivos del diseño son los de diseno.md (punto 4);
// la pantalla no calcula porcentajes: «Subió X%» sale de variacion_pb. Plan T-PC5-09, tanda 1.
//
// Contrato que asumen estas pruebas (frontend/src/lib/boletaVista.ts):
//   export const MOTIVOS: readonly string[]                      // los 11 códigos del contrato
//   export function textoMotivo(codigo: string): string | null   // variacion_grande: null (va el chip)
//   export function motivoPrincipal(motivos: readonly string[]): string | null   // el código que manda
//   export function textoVariacion(pb: number | null): string | null
//   export function textoLeido(cantidadTexto: string | null, packTexto: string | null): string | null
//   export function textoDescartadas(n: number): string
//   export function textoRestantes(n: number): string
//   export function textoTildadas(tildadas: number, total: number): string
//   export interface ClaseErrorLectura { tono: 'aviso' | 'error'; cargarAMano: boolean; bloquea: boolean; limpiaFoto: boolean }
//   export function claseErrorLectura(codigo: string): ClaseErrorLectura
//   export function validarFotoLocal(f: { type: string; size: number }): string | null
import { describe, expect, it } from 'vitest'
import {
  motivoNoGuardar,
  motivoNoLeer,
  motivoNoSumar,
  MOTIVOS,
  claseErrorLectura,
  motivoPrincipal,
  textoDescartadas,
  textoLeido,
  textoMotivo,
  textoOfertasBajoPiso,
  textoRestantes,
  textoTildadas,
  textoVariacion,
  validarFotoLocal,
} from './boletaVista'

describe('textoMotivo (CP-17)', () => {
  it.each([
    ['confianza_baja', 'Lectura dudosa.'],
    ['sin_cruce', 'No está en el catálogo.'],
    ['ambiguo', 'Hay varios parecidos.'],
    ['codigo_sin_nombre', 'El código no coincide con el nombre.'],
    ['sin_costo', 'No se leyó el costo.'],
    ['sin_cantidad', 'No se leyó la cantidad.'],
    ['pack_invalido', 'Un pesable no va por pack.'],
    ['repetido', 'Ya está en otra línea.'],
    ['factor_sospechoso', 'Revisá si es por pack.'],
    ['unidad_distinta', 'La unidad no coincide con el producto.'],
  ])('%s → %s', (codigo, texto) => {
    expect(textoMotivo(codigo)).toBe(texto)
  })

  it('variacion_grande no tiene texto: va el chip', () => {
    expect(textoMotivo('variacion_grande')).toBeNull()
  })

  it('cubre los 11 códigos del contrato y un código desconocido da null', () => {
    expect(MOTIVOS).toHaveLength(11)
    expect(new Set(MOTIVOS).size).toBe(11)
    expect(textoMotivo('inventado')).toBeNull()
  })
})

describe('motivoPrincipal', () => {
  it('sin motivos da null', () => {
    expect(motivoPrincipal([])).toBeNull()
  })
  it('lo que falta para tildar manda sobre lo que solo avisa', () => {
    expect(motivoPrincipal(['confianza_baja', 'sin_costo'])).toBe('sin_costo')
    expect(motivoPrincipal(['confianza_baja', 'ambiguo'])).toBe('ambiguo')
    expect(motivoPrincipal(['factor_sospechoso', 'confianza_baja'])).toBe('factor_sospechoso')
    expect(motivoPrincipal(['repetido', 'pack_invalido'])).toBe('pack_invalido')
  })
  it('variacion_grande no es motivo de texto: se salta', () => {
    expect(motivoPrincipal(['variacion_grande'])).toBeNull()
    expect(motivoPrincipal(['variacion_grande', 'confianza_baja'])).toBe('confianza_baja')
  })
  it('el orden completo', () => {
    const todos = [...MOTIVOS].reverse()
    const orden: string[] = []
    let resto = todos
    for (;;) {
      const m = motivoPrincipal(resto)
      if (m === null) break
      orden.push(m)
      resto = resto.filter((x) => x !== m)
    }
    expect(orden).toEqual([
      'sin_costo',
      'sin_cantidad',
      'pack_invalido',
      'repetido',
      'ambiguo',
      'sin_cruce',
      'codigo_sin_nombre',
      'unidad_distinta',
      'factor_sospechoso',
      'confianza_baja',
    ])
  })
})

describe('textoVariacion (HU-20)', () => {
  it('sube, baja y decimales: salen de variacion_pb, sin calcular', () => {
    expect(textoVariacion(1500)).toBe('Subió 15 %')
    expect(textoVariacion(-2200)).toBe('Bajó 22 %')
    expect(textoVariacion(1505)).toBe('Subió 15 %')
    expect(textoVariacion(1707)).toBe('Subió 17 %')
    expect(textoVariacion(50)).toBe('Subió 0,5 %')
    expect(textoVariacion(-3333)).toBe('Bajó 33 %')
  })
  it('0 y null no dicen nada', () => {
    expect(textoVariacion(0)).toBeNull()
    expect(textoVariacion(null)).toBeNull()
  })
})

describe('textos de la lectura', () => {
  it('textoLeido junta lo leído de cantidad y pack', () => {
    expect(textoLeido('2', 'x8')).toBe('2 · x8')
    expect(textoLeido('5 kg', 'x4')).toBe('5 kg · x4')
    expect(textoLeido('12', null)).toBe('12')
    expect(textoLeido(null, 'x8')).toBe('x8')
    expect(textoLeido(null, null)).toBeNull()
  })
  it('plurales de descartadas', () => {
    expect(textoDescartadas(1)).toBe('1 renglón no se pudo leer.')
    expect(textoDescartadas(2)).toBe('2 renglones no se pudieron leer.')
  })
  it('plurales de ofertas bajo el piso (CP-60): «está», no «quedó»', () => {
    expect(textoOfertasBajoPiso(1, 'Fanta a $2.700')).toBe('Con el costo nuevo, la oferta «Fanta a $2.700» queda bajo tu margen mínimo.')
    expect(textoOfertasBajoPiso(1)).toBe('Con el costo nuevo, una oferta queda bajo tu margen mínimo.')
    expect(textoOfertasBajoPiso(3)).toBe('Con el costo nuevo, 3 ofertas quedan bajo tu margen mínimo.')
  })
  it('plurales de lecturas restantes', () => {
    expect(textoRestantes(27)).toBe('Quedan 27 lecturas hoy.')
    expect(textoRestantes(1)).toBe('Queda 1 lectura hoy.')
    expect(textoRestantes(0)).toBe('Quedan 0 lecturas hoy.')
  })
  it('tildadas', () => {
    expect(textoTildadas(2, 7)).toBe('Faltan revisar 5')
  })
})

describe('claseErrorLectura (RF-72)', () => {
  it.each(['tope_lecturas', 'ia_desactivada', 'ia_sin_clave'])('%s: ámbar, cargar a mano y bloquea leer', (c) => {
    expect(claseErrorLectura(c)).toEqual({ tono: 'aviso', cargarAMano: true, bloquea: true, limpiaFoto: false })
  })
  it.each(['ia_no_disponible', 'ia_clave_rechazada', 'ia_respuesta_invalida'])('%s: rojo, cargar a mano, no bloquea', (c) => {
    expect(claseErrorLectura(c)).toEqual({ tono: 'error', cargarAMano: true, bloquea: false, limpiaFoto: false })
  })
  it.each(['boleta_invalida', 'boleta_muy_grande'])('%s: rojo, sin botón y limpia la foto', (c) => {
    expect(claseErrorLectura(c)).toEqual({ tono: 'error', cargarAMano: false, bloquea: false, limpiaFoto: true })
  })
  it.each(['leyendo_boleta', 'datos_invalidos', 'padre_inactivo', 'sin_conexion', 'error_interno', 'cualquier_otro'])(
    '%s: rojo, sin botón y conserva la foto',
    (c) => {
      expect(claseErrorLectura(c)).toEqual({ tono: 'error', cargarAMano: false, bloquea: false, limpiaFoto: false })
    },
  )
})

describe('validarFotoLocal (RF-72: mismas reglas y textos que el backend)', () => {
  const DIEZ_MIB = 10 * 1024 * 1024
  it('un GIF no se puede leer', () => {
    expect(validarFotoLocal({ type: 'image/gif', size: 1000 })).toBe('Esa imagen no se puede leer. Subí una foto JPG o PNG.')
    expect(validarFotoLocal({ type: '', size: 1000 })).toBe('Esa imagen no se puede leer. Subí una foto JPG o PNG.')
  })
  it('10 MiB + 1 es muy pesada; 10 MiB justos pasan', () => {
    expect(validarFotoLocal({ type: 'image/png', size: DIEZ_MIB + 1 })).toBe('La foto es muy pesada (hasta 10 MB).')
    expect(validarFotoLocal({ type: 'image/jpeg', size: DIEZ_MIB })).toBeNull()
  })
  it('un PNG o JPG válido pasa; uno vacío no', () => {
    expect(validarFotoLocal({ type: 'image/png', size: 2048 })).toBeNull()
    expect(validarFotoLocal({ type: 'image/jpeg', size: 2048 })).toBeNull()
    expect(validarFotoLocal({ type: 'image/png', size: 0 })).toBe('Esa imagen no se puede leer. Subí una foto JPG o PNG.')
  })
})

// U-092: un botón apagado dice por qué.
describe('motivos de un botón apagado (U-092)', () => {
  it('«Leer la boleta» sin proveedor', () => {
    expect(motivoNoLeer(null)).toBe('Elegí el proveedor para leerla.')
    expect(motivoNoLeer(7)).toBeNull()
  })
  it('«+» de un renglón', () => {
    expect(motivoNoSumar({ producto: null, propuesta: null, estadoRev: 'al_dia' })).toBeNull() // ya lo dice el renglón: «sin producto»
    expect(motivoNoSumar({ producto: {}, propuesta: null, estadoRev: 'al_dia' })).toBe('Falta la cantidad y el costo.')
    expect(motivoNoSumar({ producto: {}, propuesta: {}, estadoRev: 'pendiente' })).toBe('Comparando el costo…')
    expect(motivoNoSumar({ producto: {}, propuesta: {}, estadoRev: 'fallo' })).toBeNull() // ya lo dice el renglón, con «Reintentar»
    expect(motivoNoSumar({ producto: {}, propuesta: {}, estadoRev: 'al_dia' })).toBeNull()
  })
  it('«Guardar la compra»', () => {
    expect(motivoNoGuardar({ tildadas: 0, bloqueo: null, calculo: 'inactivo' })).toBe('Sumá al menos un producto.')
    expect(motivoNoGuardar({ tildadas: 2, bloqueo: 'Revisá el IVA.', calculo: 'inactivo' })).toBe('Revisá el IVA.')
    expect(motivoNoGuardar({ tildadas: 2, bloqueo: null, calculo: 'calculando' })).toBe('Calculando los impuestos…')
    expect(motivoNoGuardar({ tildadas: 2, bloqueo: null, calculo: 'error' })).toBe('Falta calcular los impuestos.')
    expect(motivoNoGuardar({ tildadas: 2, bloqueo: null, calculo: 'inactivo' })).toBeNull()
  })
})
