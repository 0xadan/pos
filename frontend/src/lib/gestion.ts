// Marco de gestión y navegación (T-DIS-06 tanda 0; relevamiento §(a) y §(c); decisiones 3 y 4 del Dueño).
// Puro, sin DOM: barra lateral (orden del lienzo), subrutas que reemplazan las pestañas, las 12 secciones de
// Configuración y adónde vuelve «Esc». Los textos son los del lienzo.

export type PantallaGestion = 'productos' | 'clientes' | 'compras' | 'cobros-recibidos' | 'facturacion-pendiente' | 'configuracion'

/** Contador de la barra lateral: 'cobros' (azul, novedades) o 'facturacion' (ámbar, pendientes). */
export type ContadorNav = 'cobros' | 'facturacion'

export interface ItemNavGestion {
  id: PantallaGestion
  texto: string
  href: string
  contador?: ContadorNav
}

export const TEXTO_VOLVER_CAJA = 'Volver a la caja'
export const TEXTO_SESION = 'Sesión: Dueño'

export const NAV_GESTION: readonly ItemNavGestion[] = [
  { id: 'productos', texto: 'Productos', href: '#/productos' },
  { id: 'clientes', texto: 'Clientes', href: '#/clientes' },
  { id: 'compras', texto: 'Compras', href: '#/compras' },
  { id: 'cobros-recibidos', texto: 'Cobros recibidos', href: '#/cobros-recibidos', contador: 'cobros' },
  { id: 'facturacion-pendiente', texto: 'Facturación pendiente', href: '#/facturacion-pendiente', contador: 'facturacion' },
  { id: 'configuracion', texto: 'Configuración', href: '#/configuracion' },
]

const PANTALLAS = new Set<string>(NAV_GESTION.map((i) => i.id))

export function esPantallaGestion(r: string): r is PantallaGestion {
  return PANTALLAS.has(r)
}

/** Texto del contador; con 0 no se muestra (null). */
export function textoContador(n: number): string | null {
  return n > 0 ? String(n) : null
}

/** '#/productos/12' → { pantalla: 'productos', partes: ['12'] }. */
export function partesDeHash(hash: string): { pantalla: string; partes: string[] } {
  const limpio = hash.replace(/^#\/?/, '')
  const [pantalla = '', ...partes] = limpio.split('/').filter((p) => p !== '')
  return { pantalla, partes }
}

/** '#/<pantalla>/<partes…>'. */
export function hrefGestion(pantalla: PantallaGestion, ...partes: Array<string | number>): string {
  return ['#', pantalla, ...partes.map(String)].join('/')
}

/** Adónde vuelve «Esc»: de una subpantalla a su lista; de la lista (o de Configuración) a la caja. */
export function hashAlVolver(pantalla: PantallaGestion, partes: readonly string[]): string {
  if (pantalla !== 'configuracion' && partes.length > 0) return hrefGestion(pantalla)
  return '#/'
}

/** Pestaña (o subpantalla) que pide la ruta; sin subruta o desconocida, la de por defecto. */
export function pestanaDe<T extends string>(partes: readonly string[], validas: readonly T[], porDefecto: T): T {
  const p = partes[0]
  return p !== undefined && (validas as readonly string[]).includes(p) ? (p as T) : porDefecto
}

// --- Configuración en 13 secciones (decisión 3; guía §9; «Backup» de T-PC4-03 antes de «Opciones»). Una por vez, con menú lateral. ---

export type SeccionConfiguracion =
  | 'comercio'
  | 'impresora'
  | 'impresion'
  | 'caja-y-teclas'
  | 'genericos'
  | 'balanza'
  | 'pin'
  | 'cuentas-de-cobro'
  | 'cobros-recibidos'
  | 'facturacion'
  | 'tope-anual'
  | 'backup'
  | 'opciones'

export const SECCIONES_CONFIGURACION: readonly { id: SeccionConfiguracion; texto: string }[] = [
  { id: 'comercio', texto: 'Comercio' },
  { id: 'impresora', texto: 'Impresora' },
  { id: 'impresion', texto: 'Impresión' },
  { id: 'caja-y-teclas', texto: 'Caja y teclas' },
  { id: 'genericos', texto: 'Genéricos' },
  { id: 'balanza', texto: 'Balanza' },
  { id: 'pin', texto: 'PIN del Dueño' },
  { id: 'cuentas-de-cobro', texto: 'Cuentas de cobro' },
  { id: 'cobros-recibidos', texto: 'Cobros recibidos' },
  { id: 'facturacion', texto: 'Facturación' },
  { id: 'tope-anual', texto: 'Tope anual' },
  { id: 'backup', texto: 'Backup' },
  { id: 'opciones', texto: 'Opciones' },
]

export const SECCION_CONFIGURACION_INICIAL: SeccionConfiguracion = 'comercio'

export function seccionConfiguracionDe(partes: readonly string[]): SeccionConfiguracion {
  return pestanaDe(
    partes,
    SECCIONES_CONFIGURACION.map((s) => s.id),
    SECCION_CONFIGURACION_INICIAL,
  )
}

export function hrefSeccionConfiguracion(id: SeccionConfiguracion): string {
  return hrefGestion('configuracion', id)
}

/** Rol del operador para la gestión; null = todavía no cargó (se ve todo, el backend igual valida). */
export type RolGestion = 'DUENO' | 'CAJERO' | null

/** Barra de gestión sin «Compras» para el Cajero (RN-21). */
export function navGestionPara(rol: RolGestion): readonly ItemNavGestion[] {
  return rol === 'CAJERO' ? NAV_GESTION.filter((i) => i.id !== 'compras') : NAV_GESTION
}

export function pantallaPermitida(pantalla: string, rol: RolGestion): boolean {
  return !(rol === 'CAJERO' && pantalla === 'compras')
}
