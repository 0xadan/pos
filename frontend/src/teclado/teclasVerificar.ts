// Lista única de teclas y gestos a verificar en CP-46 (RNF-16): toda la tabla
// de la sección 5 del documento maestro (incluidas las teclas de adentro del
// modal de cobro), Alt+1…Alt+5 del panel de genéricos (RF-63, hueco 4a) y las
// teclas que el navegador usaría y se bloquean. La usan la pantalla
// #/prueba-teclas, las pruebas de Playwright y el ADR 0001. Sin DOM ni Svelte.
// Las acciones de caja (modos, atajos.json, ayuda H) son de T-PC1-11.
// T-PC1-08 (b).

export type GrupoTecla = 'seccion5' | 'modal' | 'panel' | 'bloqueada'

export interface TeclaVerificar {
  /** Único, como se muestra: 'A', '0', '*', 'Espacio', 'Esc', 'Alt+E', 'Ctrl++'. */
  id: string
  /** KeyboardEvent.key del keydown (letras en minúscula). */
  tecla: string
  alt: boolean
  ctrl: boolean
  shift: boolean
  /** Qué hace en la caja (o qué haría el navegador). */
  descripcion: string
  grupo: GrupoTecla
}

export interface GestoVerificar {
  id: string
  descripcion: string
}

export interface EventoTecla {
  key: string
  altKey: boolean
  ctrlKey: boolean
  shiftKey: boolean
  metaKey: boolean
}

type Def = [id: string, tecla: string, descripcion: string]

function teclas(grupo: GrupoTecla, defs: Def[], mods: { alt?: boolean; ctrl?: boolean; shift?: boolean } = {}): TeclaVerificar[] {
  return defs.map(([id, tecla, descripcion]) => ({
    id,
    tecla,
    alt: tecla === 'Alt' || !!mods.alt,
    ctrl: !!mods.ctrl,
    shift: !!mods.shift,
    descripcion,
    grupo,
  }))
}

const DIGITOS: Def[] = '0123456789'.split('').map((d) => [d, d, d >= '1' && d <= '5' ? 'Campo de código; en el cobro, el monto' : 'Campo de código'])

const SECCION5_SIN_MOD: Def[] = [
  ...DIGITOS,
  ['*', '*', 'Multiplicador (N* + código)'],
  [',', ',', 'Separador decimal'],
  ['.', '.', 'Separador decimal'],
  ['Enter', 'Enter', 'Genérico 01…09 / confirmar sin imprimir en el cobro'],
  ['Espacio', ' ', 'Cobrar'],
  ['A', 'a', 'Buscar artículo'],
  ['M', 'm', 'Buscar por nombre'],
  ['B', 'b', 'Buscar por código de referencia'],
  ['W', 'w', 'Buscar / asignar cliente'],
  ['C', 'c', 'Alternar Ticket / Factura'],
  ['G', 'g', 'Abrir cajón sin venta'],
  ['Q', 'q', 'Ver tickets en espera'],
  ['F3', 'F3', 'Enviar ticket a espera'],
  ['E', 'e', 'Recargo'],
  ['D', 'd', 'Descuento'],
  ['R', 'r', 'Retiro de valores'],
  ['Y', 'y', 'Pago a proveedores'],
  ['F', 'f', 'Fondo fijo'],
  ['F2', 'F2', 'Declaración de caja'],
  ['X', 'x', 'Cierre X'],
  ['Z', 'z', 'Cierre Z'],
  ['F6', 'F6', 'Reimpresión de cierres / billete de $2.000 en el cobro'],
  ['F11', 'F11', 'Cancelar el ticket en curso'],
  ['Esc', 'Escape', 'Volver a ventas / cancelar modal'],
  ['P', 'p', 'Confirmar e imprimir en el cobro'],
  ['V', 'v', 'Consultar precio sin sumar'],
  ['U', 'u', 'Cambiar usuario'],
  ['H', 'h', 'Ayuda con el mapa de teclas'],
  ['Supr', 'Delete', 'Borrar el ítem seleccionado'],
  ['+', '+', 'Sumar uno al ítem seleccionado'],
  ['-', '-', 'Restar uno al ítem seleccionado'],
  ['↑', 'ArrowUp', 'Seleccionar línea anterior'],
  ['↓', 'ArrowDown', 'Seleccionar línea siguiente'],
]

const SECCION5_ALT: Def[] = [
  ['Alt+S', 's', 'Stock del artículo (en la búsqueda)'],
  ['Alt+W', 'w', 'Cobro de cuenta corriente'],
  ['Alt+E', 'e', 'Etiquetas'],
  ['Alt+T', 't', 'Consultar ventas'],
  ['Alt+Z', 'z', 'Reportes y exportaciones'],
  ['Alt+V', 'v', 'Volver a ventas'],
  ['Alt+I', 'i', 'Ingreso de valores'],
  ['Alt+P', 'p', 'Reimprimir último ticket'],
]

const MODAL: Def[] = [
  ['F5', 'F5', 'Billete rápido en el cobro (en el navegador: recargar)'],
  ['F7', 'F7', 'Billete rápido en el cobro (en el navegador: cursor de texto)'],
  ['F8', 'F8', 'Billete rápido en el cobro'],
  ['J', 'j', 'Agregar este pago y seguir con otro medio'],
]

const PANEL: Def[] = [1, 2, 3, 4, 5].map((n): Def => [`Alt+${n}`, String(n), `Panel lateral, pestaña ${n}; en el cobro, medio de pago`])

const BLOQUEADAS_SIN_MOD: Def[] = [
  ['F12', 'F12', 'Herramientas del navegador'],
  ['Alt', 'Alt', 'Barra de menú del navegador'],
]

const BLOQUEADAS_CTRL: Def[] = [
  ['Ctrl+R', 'r', 'Recargar la página'],
  ['Ctrl+W', 'w', 'Cerrar la pestaña'],
  ['Ctrl+Q', 'q', 'Cerrar el navegador'],
  ['Ctrl+P', 'p', 'Imprimir la página'],
  ['Ctrl+F', 'f', 'Buscar en la página'],
  ['Ctrl++', '+', 'Acercar (zoom)'],
  ['Ctrl+-', '-', 'Alejar (zoom)'],
  // Revisión ronda 1, ítem 3.
  ['Ctrl+Tab', 'Tab', 'Pestaña siguiente'],
  ...'123456789'.split('').map((d): Def => [`Ctrl+${d}`, d, `Ir a la pestaña ${d}`]),
  ['Ctrl+0', '0', 'Zoom normal'],
  ['Ctrl+L', 'l', 'Barra de direcciones'],
  ['Ctrl+T', 't', 'Pestaña nueva'],
  ['Ctrl+N', 'n', 'Ventana nueva'],
  ['Ctrl+U', 'u', 'Ver el código de la página'],
]

const BLOQUEADAS_CTRL_SHIFT: Def[] = [['Ctrl+Shift+Supr', 'Delete', 'Borrar datos de navegación (se llevaría la sesión)']]

const BLOQUEADAS_SHIFT: Def[] = [['Shift+F10', 'F10', 'Menú contextual por teclado']]

export const TECLAS: readonly TeclaVerificar[] = Object.freeze([
  ...teclas('seccion5', SECCION5_SIN_MOD),
  ...teclas('seccion5', SECCION5_ALT, { alt: true }),
  ...teclas('modal', MODAL),
  ...teclas('panel', PANEL, { alt: true }),
  ...teclas('bloqueada', BLOQUEADAS_SIN_MOD),
  ...teclas('bloqueada', BLOQUEADAS_CTRL, { ctrl: true }),
  ...teclas('bloqueada', BLOQUEADAS_CTRL_SHIFT, { ctrl: true, shift: true }),
  ...teclas('bloqueada', BLOQUEADAS_SHIFT, { shift: true }),
])

export const GESTOS: readonly GestoVerificar[] = Object.freeze([
  { id: 'pellizcar', descripcion: 'Pellizcar la pantalla no cambia el zoom' },
  { id: 'deslizar-volver', descripcion: 'Deslizar desde el borde no vuelve atrás' },
  { id: 'toque-largo', descripcion: 'Un toque largo no abre menú ni selecciona texto' },
  { id: 'teclado-en-pantalla', descripcion: 'No aparece el teclado en pantalla al tocar' },
  { id: 'clic-derecho', descripcion: 'El clic derecho no abre el menú del navegador' },
])

/** Letras sin importar mayúscula; el resto, tal cual. */
function normalizar(key: string): string {
  return key.length === 1 ? key.toLowerCase() : key
}

function firma(tecla: string, alt: boolean, ctrl: boolean, shift: boolean): string {
  return `${alt ? 'A' : ''}${ctrl ? 'C' : ''}${shift ? 'S' : ''}|${normalizar(tecla)}`
}

const POR_FIRMA: ReadonlyMap<string, string> = new Map(TECLAS.map((t) => [firma(t.tecla, t.alt, t.ctrl, t.shift), t.id]))

/**
 * Id de la tecla de la lista que corresponde al keydown, o null.
 * Shift no cuenta en las teclas que escriben un carácter (letras con
 * Bloq Mayús o Shift, `*` con Shift+8); sí cuenta en las demás (F10 ≠ Shift+F10).
 */
export function identificar(ev: EventoTecla): string | null {
  if (ev.metaKey) return null
  const caracter = ev.key.length === 1
  return POR_FIRMA.get(firma(ev.key, ev.altKey, ev.ctrlKey, caracter ? false : ev.shiftKey)) ?? null
}
