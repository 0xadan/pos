// Mapa de atajos de la caja: RF-27 (atajos de la sección 5, mapa
// configurable en config/atajos.json, tres modos), hueco 17 (mayúscula =
// minúscula, con Shift o Bloq Mayús), RF-63 (Alt+1…Alt+5), RF-67 (F6 y P
// significan otra cosa en el cobro) y hueco 6 (en la ayuda H, las teclas de
// otra etapa se ven «Desde PC-x» y las de PC-1 todavía sin hacer,
// «Próximamente»). Los atajos salen del vector testdata/teclado/catalogo.json
// (el mismo que lee el backend). Lógica pura, sin DOM. Plan T-PC1-11,
// "Teclas" y "Plan de pruebas". T-PC1-11. T-PC1-13: V (consultar_precio)
// habilitada en la ayuda con ACCIONES_IMPLEMENTADAS (RF-30).
//
// Contrato que asumen estas pruebas:
//
//   frontend/src/lib/teclado.ts:
//     export type ModoAtajo = 'escaneo' | 'busqueda' | 'cobro' | 'global'
//     export interface Atajo { accion: string; tecla: string; modo: ModoAtajo; descripcion: string; etapa: string }
//
//   frontend/src/teclado/mapa.ts:
//     export function idDeEvento(ev: EventoTecla): string | null   // EventoTecla de ./teclasVerificar
//       // Id con la gramática de atajos.json: 'A'…'Z' (letra sin Ctrl/Alt/Meta,
//       // Shift y Bloq Mayús dan lo mismo), 'Alt+A'…'Alt+Z', 'Alt+0'…'Alt+9',
//       // 'F1'…'F12', 'Espacio', 'Supr', '↑', '↓', y las fijas '0'…'9', '*',
//       // ',', '.', 'Enter', 'Esc'. Ctrl o Meta → null; otra tecla → null.
//     export interface MapaTeclas { … }
//     export function crearMapa(atajos: readonly Atajo[]): MapaTeclas
//     export function accionPara(mapa: MapaTeclas, id: string | null, modo: 'escaneo' | 'busqueda' | 'cobro'): string | null
//       // la acción de ese modo o de 'global' con esa tecla; si no, null
//     export const ETAPA_ACTUAL = 'PC-1'
//     export interface FilaAyuda {
//       accion: string; tecla: string; descripcion: string; modo: ModoAtajo
//       disponible: boolean
//       nota: string | null   // null si está disponible; 'Desde PC-x' si es de otra etapa; si no, 'Próximamente'
//     }
//     export function filasAyuda(atajos: readonly Atajo[], implementadas: ReadonlySet<string>, etapaActual?: string): FilaAyuda[]
//       // una fila por atajo, en el mismo orden; etapaActual por defecto ETAPA_ACTUAL
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { Atajo } from '../lib/teclado'
import { ACCIONES_IMPLEMENTADAS } from './acciones'
import { ETAPA_ACTUAL, FILAS_MEDIO_COBRO, accionPara, crearMapa, filasAyuda, filasFijas, idDeEvento } from './mapa'

function atajosVector(): Atajo[] {
  const ruta = new URL('../../../testdata/teclado/catalogo.json', import.meta.url)
  return (JSON.parse(readFileSync(ruta, 'utf8')) as { acciones: Atajo[] }).acciones
}

type Mods = { alt?: boolean; ctrl?: boolean; shift?: boolean; meta?: boolean }
function ev(key: string, m: Mods = {}) {
  return { key, altKey: !!m.alt, ctrlKey: !!m.ctrl, shiftKey: !!m.shift, metaKey: !!m.meta }
}

const ATAJOS = atajosVector()
const MAPA = crearMapa(ATAJOS)

describe('mapa: idDeEvento (hueco 17)', () => {
  const casos: Array<[string, ReturnType<typeof ev>, string | null]> = [
    ['letra minúscula', ev('r'), 'R'],
    ['letra con Bloq Mayús', ev('R'), 'R'],
    ['letra con Shift', ev('R', { shift: true }), 'R'],
    ['Alt+letra', ev('v', { alt: true }), 'Alt+V'],
    ['Alt+letra con Bloq Mayús', ev('V', { alt: true }), 'Alt+V'],
    ['Alt+1 (RF-63)', ev('1', { alt: true }), 'Alt+1'],
    ['Alt+5', ev('5', { alt: true }), 'Alt+5'],
    ['F3', ev('F3'), 'F3'],
    ['F11', ev('F11'), 'F11'],
    ['Espacio', ev(' '), 'Espacio'],
    ['Supr', ev('Delete'), 'Supr'],
    ['+ (propuesta 0161-35)', ev('+'), '+'],
    ['+ con Shift', ev('+', { shift: true }), '+'],
    ['-', ev('-'), '-'],
    ['Ctrl++ sigue sin ser tecla', ev('+', { ctrl: true }), null],
    ['↑', ev('ArrowUp'), '↑'],
    ['↓', ev('ArrowDown'), '↓'],
    ['Enter', ev('Enter'), 'Enter'],
    ['Esc', ev('Escape'), 'Esc'],
    ['dígito', ev('7'), '7'],
    ['* con Shift', ev('*', { shift: true }), '*'],
    ['coma', ev(','), ','],
    ['punto', ev('.'), '.'],
    ['Ctrl+letra', ev('r', { ctrl: true }), null],
    ['Ctrl+Alt+letra', ev('r', { ctrl: true, alt: true }), null],
    ['Meta+letra', ev('r', { meta: true }), null],
    ['Tab', ev('Tab'), null],
    ['Shift sola', ev('Shift', { shift: true }), null],
    ['Backspace', ev('Backspace'), null],
    ['símbolo fuera del mapa', ev('!', { shift: true }), null],
  ]
  for (const [nombre, e, quiero] of casos) {
    it(nombre, () => {
      expect(idDeEvento(e)).toBe(quiero)
    })
  }
})

describe('mapa: accionPara por modo (RF-27, sección 5)', () => {
  const casos: Array<[string, 'escaneo' | 'busqueda' | 'cobro', string | null]> = [
    ['R', 'escaneo', 'retiro'],
    ['A', 'escaneo', 'buscar_articulo'],
    ['M', 'escaneo', 'buscar_nombre'],
    ['B', 'escaneo', 'buscar_referencia'],
    ['F', 'escaneo', 'fondo_fijo'],
    ['H', 'escaneo', 'ayuda'],
    ['Supr', 'escaneo', 'borrar_item'],
    ['+', 'escaneo', 'sumar_uno'],
    ['-', 'escaneo', 'restar_uno'],
    ['+', 'busqueda', null],
    ['-', 'cobro', null],
    ['↑', 'escaneo', 'linea_anterior'],
    ['↓', 'escaneo', 'linea_siguiente'],
    ['Espacio', 'escaneo', 'cobrar'],
    ['Alt+1', 'escaneo', 'panel_pestana_1'],
    ['F6', 'escaneo', 'reimprimir_cierres'],
    // T-PC1-18: teclas de caja de la sección 5.
    ['Y', 'escaneo', 'pago_proveedores'],
    ['X', 'escaneo', 'cierre_x'],
    ['Z', 'escaneo', 'cierre_z'],
    ['F2', 'escaneo', 'declaracion_caja'],
    ['Alt+I', 'escaneo', 'ingreso_valores'],
    ['Alt+I', 'busqueda', null],
    ['F2', 'cobro', null],
    ['Alt+P', 'escaneo', 'reimprimir_ultimo'],
    // T-DIS-11 (propuesta 0059): la P sola ya no reimprime en Escaneo.
    ['P', 'escaneo', null],
    // T-PC1-20 (RF-13, RN-15): Alt+E abre la cola de etiquetas solo en
    // Escaneo; en Búsqueda y en el cobro no es una acción.
    ['Alt+E', 'escaneo', 'etiquetas'],
    ['Alt+E', 'busqueda', null],
    ['Alt+E', 'cobro', null],
    // Global: vale en todos los modos.
    ['Alt+V', 'escaneo', 'volver'],
    ['Alt+V', 'busqueda', 'volver'],
    ['Alt+V', 'cobro', 'volver'],
    // Búsqueda: las letras escriben; solo Alt+S y las globales.
    ['R', 'busqueda', null],
    ['E', 'busqueda', null],
    ['M', 'busqueda', null],
    ['Alt+S', 'busqueda', 'stock_articulo'],
    ['Alt+S', 'escaneo', null],
    ['F3', 'busqueda', null],
    // Cobro: F6 es $2.000 y P confirma e imprime (RF-67, sección 5).
    ['F6', 'cobro', 'billete_2000'],
    ['F5', 'cobro', 'billete_1000'],
    ['J', 'cobro', 'justo'],
    ['P', 'cobro', 'confirmar_imprimir'],
    ['J', 'escaneo', null],
    // Eliminadas, reservada y fijas no son acciones.
    ['N', 'escaneo', null],
    ['I', 'escaneo', null],
    ['K', 'escaneo', null],
    ['F4', 'escaneo', null],
    ['Enter', 'escaneo', null],
    ['5', 'escaneo', null],
  ]
  for (const [id, modo, quiero] of casos) {
    it(`${id} en ${modo} → ${quiero}`, () => {
      expect(accionPara(MAPA, id, modo)).toBe(quiero)
    })
  }

  it('id null → null', () => {
    expect(accionPara(MAPA, null, 'escaneo')).toBeNull()
  })

  it('el evento resuelve de punta a punta (r, R y Shift+R → retiro)', () => {
    for (const e of [ev('r'), ev('R'), ev('R', { shift: true })]) {
      expect(accionPara(MAPA, idDeEvento(e), 'escaneo')).toBe('retiro')
    }
  })
})

describe('mapa: reasignación desde atajos.json (RF-27)', () => {
  const reasignado = crearMapa(ATAJOS.map((a) => (a.accion === 'retiro' ? { ...a, tecla: 'Alt+R' } : a)))
  it('R ya no es retiro; Alt+R sí', () => {
    expect(accionPara(reasignado, 'R', 'escaneo')).toBeNull()
    expect(accionPara(reasignado, 'Alt+R', 'escaneo')).toBe('retiro')
    expect(accionPara(reasignado, idDeEvento(ev('r', { alt: true })), 'escaneo')).toBe('retiro')
  })
  it('las demás teclas no cambian', () => {
    expect(accionPara(reasignado, 'E', 'escaneo')).toBe('recargo')
    expect(accionPara(reasignado, 'F', 'escaneo')).toBe('fondo_fijo')
  })
})

describe('mapa: filas de la ayuda H (RF-27, hueco 6)', () => {
  const IMPLEMENTADAS = new Set(['fondo_fijo', 'ayuda', 'buscar_nombre'])

  it('la etapa en curso es PC-1', () => {
    expect(ETAPA_ACTUAL).toBe('PC-1')
  })

  it('una fila por cada acción del mapa, en el mismo orden', () => {
    const filas = filasAyuda(ATAJOS, IMPLEMENTADAS)
    expect(filas.map((f) => f.accion)).toEqual(ATAJOS.map((a) => a.accion))
    for (const [i, f] of filas.entries()) {
      expect(f.tecla).toBe(ATAJOS[i].tecla)
      expect(f.descripcion).toBe(ATAJOS[i].descripcion)
      expect(f.modo).toBe(ATAJOS[i].modo)
    }
  })

  it('implementada → disponible, sin nota', () => {
    const f = filasAyuda(ATAJOS, IMPLEMENTADAS).find((x) => x.accion === 'fondo_fijo')
    expect(f).toMatchObject({ disponible: true, nota: null, tecla: 'F' })
  })

  it('de PC-1 sin hacer → «Próximamente»', () => {
    const filas = filasAyuda(ATAJOS, IMPLEMENTADAS)
    for (const acc of ['retiro', 'recargo', 'cobrar', 'panel_pestana_1', 'billete_2000']) {
      expect(filas.find((x) => x.accion === acc), acc).toMatchObject({ disponible: false, nota: 'Próximamente' })
    }
  })

  it('de otra etapa → «Desde PC-x»', () => {
    const filas = filasAyuda(ATAJOS, IMPLEMENTADAS)
    expect(filas.find((x) => x.accion === 'alternar_factura')).toMatchObject({ disponible: false, nota: 'Desde PC-3' })
    // Con este conjunto de prueba (sin U); con ACCIONES_IMPLEMENTADAS, U ya está habilitada (teclado/operador.test.ts).
    expect(filas.find((x) => x.accion === 'cambiar_usuario')).toMatchObject({ disponible: false, nota: 'Desde PC-4' })
    // Con este conjunto de prueba (sin Alt+S); con ACCIONES_IMPLEMENTADAS ya está habilitada (T-PC6-04).
    expect(filas.find((x) => x.accion === 'stock_articulo')).toMatchObject({ disponible: false, nota: 'Desde PC-6' })
  })

  // RF-27 RF-30 (T-PC1-13): con las acciones implementadas de esta versión,
  // V (consultar_precio) se ve habilitada en la ayuda H.
  it('consultar_precio (V) habilitada con ACCIONES_IMPLEMENTADAS de T-PC1-13', () => {
    const f = filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS).find((x) => x.accion === 'consultar_precio')
    expect(f).toMatchObject({ disponible: true, nota: null, tecla: 'V', descripcion: 'Consultar precio sin sumar' })
  })

  // RF-27 RF-47 RF-67 (T-PC1-16): cobro, cancelación F11 y billetes rápidos
  // habilitados en la ayuda H. Desde T-PC1-17 reimprimir_ultimo (P en escaneo)
  // también (bloque siguiente).
  it('acciones de cobro y cancelación F11 habilitadas en ACCIONES_IMPLEMENTADAS de T-PC1-16', () => {
    const filas = filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS)
    for (const [accion, tecla] of [
      ['cobrar', 'Espacio'],
      ['cancelar_ticket', 'F11'],
      ['billete_1000', 'F5'],
      ['billete_2000', 'F6'],
      ['billete_10000', 'F7'],
      ['billete_20000', 'F8'],
      ['justo', 'J'],
      ['confirmar_imprimir', 'P'],
    ]) {
      expect(filas.find((x) => x.accion === accion), accion).toMatchObject({
        disponible: true,
        nota: null,
        tecla,
      })
    }
  })

  // RF-27 RF-47 @PC-1 HU-04 (T-PC1-17): P (reimprimir_ultimo) habilitada en H.
  // T-PC1-18 habilitó F6 y T-PC1-19 habilitó G (bloques siguientes).
  it('reimprimir_ultimo (Alt+P) habilitada en ACCIONES_IMPLEMENTADAS de T-PC1-17', () => {
    const filas = filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS)
    expect(filas.find((x) => x.accion === 'reimprimir_ultimo')).toMatchObject({
      disponible: true,
      nota: null,
      tecla: 'Alt+P',
      descripcion: 'Reimprimir último ticket',
    })
  })

  // RF-20 RF-50 RF-69 Sec. 5 CLAUDE.md (ayuda) @PC-1 HU-18 HU-20 (T-PC1-18):
  // las 7 acciones de caja se ven habilitadas en la ayuda H con su tecla del mapa.
  it('acciones de caja de T-PC1-18 habilitadas; F6 sigue también en cobro', () => {
    const filas = filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS)
    for (const [accion, tecla] of [
      ['retiro', 'R'],
      ['ingreso_valores', 'Alt+I'],
      ['pago_proveedores', 'Y'],
      ['declaracion_caja', 'F2'],
      ['cierre_x', 'X'],
      ['cierre_z', 'Z'],
      ['reimprimir_cierres', 'F6'],
    ]) {
      expect(filas.find((x) => x.accion === accion), accion).toMatchObject({ disponible: true, nota: null, tecla })
    }
    // F6 sigue siendo el billete de $2.000 en el cobro (RF-67): otra fila, también habilitada.
    expect(filas.find((x) => x.accion === 'billete_2000')).toMatchObject({ disponible: true, tecla: 'F6', modo: 'cobro' })
  })

  // RF-27, RN-15 (T-PC1-19): recargo (E), descuento (D), abrir_cajon (G) y
  // consultar_ventas (Alt+T) habilitados en ACCIONES_IMPLEMENTADAS y en H;
  // las teclas de etapas posteriores siguen deshabilitadas.
  it('E, D, G y Alt+T habilitados en H; etapas posteriores siguen deshabilitadas (T-PC1-19)', () => {
    for (const acc of ['recargo', 'descuento', 'abrir_cajon', 'consultar_ventas']) {
      expect(ACCIONES_IMPLEMENTADAS.has(acc), acc).toBe(true)
    }
    const filas = filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS)
    for (const [accion, tecla] of [
      ['recargo', 'E'],
      ['descuento', 'D'],
      ['abrir_cajon', 'G'],
      ['consultar_ventas', 'Alt+T'],
    ]) {
      expect(filas.find((x) => x.accion === accion), accion).toMatchObject({
        disponible: true,
        nota: null,
        tecla,
        modo: 'escaneo',
      })
    }
    // T-PC6-04 (cambio a propósito, RF-19): stock_articulo (Alt+S) ya está habilitada en H.
    expect(filas.find((x) => x.accion === 'stock_articulo')).toMatchObject({ disponible: true, nota: null, tecla: 'Alt+S', modo: 'busqueda' })
  })

  // RF-13, RF-15, RN-15 (T-PC1-20): etiquetas (Alt+E) habilitada en
  // ACCIONES_IMPLEMENTADAS y en la ayuda H.
  it('Alt+E (etiquetas) habilitada en H (T-PC1-20)', () => {
    expect(ACCIONES_IMPLEMENTADAS.has('etiquetas')).toBe(true)
    const filas = filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS)
    expect(filas.find((x) => x.accion === 'etiquetas')).toMatchObject({
      disponible: true,
      nota: null,
      tecla: 'Alt+E',
      modo: 'escaneo',
    })
  })

  // RF-64, RN-15, HU-19 (T-PC1-22): reportes (Alt+Z) habilitada y en la ayuda H.
  it('Alt+Z (reportes) habilitada en H (T-PC1-22)', () => {
    expect(ACCIONES_IMPLEMENTADAS.has('reportes')).toBe(true)
    expect(filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS).find((x) => x.accion === 'reportes')).toMatchObject({
      disponible: true,
      nota: null,
      tecla: 'Alt+Z',
      modo: 'escaneo',
    })
  })

  it('la tecla de la fila sigue al mapa (reasignada)', () => {
    const atajos = ATAJOS.map((a) => (a.accion === 'retiro' ? { ...a, tecla: 'Alt+R' } : a))
    expect(filasAyuda(atajos, IMPLEMENTADAS).find((x) => x.accion === 'retiro')?.tecla).toBe('Alt+R')
  })
})

// Revisión ronda 1, hallazgo 6 (RF-27, hueco 15, sección 5): la ayuda H
// muestra también las teclas fijas que entrega la API (dígitos, *, ',', '.',
// Enter, Esc), agrupadas como las describe la sección 5.
describe('mapa: filas de teclas fijas en la ayuda (hallazgo 6)', () => {
  const FIJAS = (JSON.parse(readFileSync(new URL('../../../testdata/teclado/catalogo.json', import.meta.url), 'utf8')) as { fijas: string[] }).fijas

  it('con las fijas del catálogo: N*, genéricos, Enter, Esc y separador decimal', () => {
    expect(filasFijas(FIJAS).map((f) => f.tecla)).toEqual(['N*', '01…09 + Enter', 'Enter', 'Esc', ', .'])
    for (const f of filasFijas(FIJAS)) expect(f.descripcion.length).toBeGreaterThan(0)
  })

  it('cada fila sale solo si la API entrega sus teclas', () => {
    expect(filasFijas(['Enter', 'Esc']).map((f) => f.tecla)).toEqual(['Enter', 'Esc'])
    expect(filasFijas(['0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '*']).map((f) => f.tecla)).toEqual(['N*'])
    expect(filasFijas([])).toEqual([])
  })
})

// T-DIS-05, decisión 13: la ayuda H dice cómo se cambia el medio dentro del cobro.
describe('mapa: filas del medio de pago en la ayuda H (T-DIS-05)', () => {
  // D41: las teclas de cada medio (Alt+1…Alt+5 de fábrica) salen del mapa, no de estas filas fijas.
  it('las flechas cambian el medio; los dígitos escriben el monto', () => {
    expect(FILAS_MEDIO_COBRO.map((f) => f.tecla)).toEqual(['↑ ↓ ← →', '0…9'])
    expect(FILAS_MEDIO_COBRO[1].descripcion).toContain('monto')
  })
})
