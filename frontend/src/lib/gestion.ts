// Marco de gestión y navegación (T-DIS-06 tanda 0; relevamiento §(a) y §(c); decisiones 3 y 4 del Dueño).
// Puro, sin DOM: barra lateral (orden del lienzo), subrutas que reemplazan las pestañas, las 12 secciones de
// Configuración y adónde vuelve «Esc». Los textos son los del lienzo.

import { puedeVer, type Operador, type Visible } from './operador'

export type PantallaGestion = 'productos' | 'ofertas' | 'etiquetas' | 'clientes' | 'compras' | 'cobros-recibidos' | 'facturacion-pendiente' | 'conciliacion' | 'informes' | 'asistente' | 'configuracion'

/** Grupos de la barra (propuesta 0055): «Día a día», «Plata y facturas» y «Dueño». */
export type GrupoNav = 'dia' | 'plata' | 'dueno'

export const GRUPOS_NAV: readonly { id: GrupoNav; rotulo: string }[] = [
  { id: 'dia', rotulo: 'Día a día' },
  { id: 'plata', rotulo: 'Plata y facturas' },
  { id: 'dueno', rotulo: 'Dueño' },
]

/** Contador de la barra lateral: 'cobros' (azul, novedades), 'facturacion', 'ofertas' o 'pagos' (ámbar: pendientes / bajo el piso / pagos a proveedores por vencer). */
export type ContadorNav = 'cobros' | 'facturacion' | 'ofertas' | 'pagos'

export interface ItemNavGestion {
  id: PantallaGestion
  texto: string
  href: string
  grupo: GrupoNav
  contador?: ContadorNav
}

export const TEXTO_VOLVER_CAJA = 'Volver a la caja'

export const NAV_GESTION: readonly ItemNavGestion[] = [
  { id: 'productos', texto: 'Productos', href: '#/productos', grupo: 'dia' },
  { id: 'clientes', texto: 'Clientes', href: '#/clientes', grupo: 'dia' },
  { id: 'ofertas', texto: 'Ofertas', href: '#/ofertas', grupo: 'dia', contador: 'ofertas' },
  { id: 'etiquetas', texto: 'Etiquetas y carteles', href: '#/etiquetas', grupo: 'dia' },
  { id: 'compras', texto: 'Compras', href: '#/compras', grupo: 'dia', contador: 'pagos' },
  { id: 'cobros-recibidos', texto: 'Cobros recibidos', href: '#/cobros-recibidos', grupo: 'plata', contador: 'cobros' },
  { id: 'facturacion-pendiente', texto: 'Facturas pendientes', href: '#/facturacion-pendiente', grupo: 'plata', contador: 'facturacion' },
  { id: 'conciliacion', texto: 'Conciliación', href: '#/conciliacion', grupo: 'plata' },
  { id: 'informes', texto: 'Informes', href: '#/informes', grupo: 'dueno' },
  { id: 'asistente', texto: 'Asistente', href: '#/asistente', grupo: 'dueno' },
  { id: 'configuracion', texto: 'Configuración', href: '#/configuracion', grupo: 'dueno' },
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

/** `#/control[/<sub>]` ya no es una pantalla (T-DIS-19): es la pestaña «Control» de Informes. Devuelve el hash nuevo o null. */
export function hashControlRedirigido(hash: string): string | null {
  const { pantalla, partes } = partesDeHash(hash)
  return pantalla === 'control' ? ['#', 'informes', 'control', ...partes].join('/') : null
}

/** '#/<pantalla>/<partes…>'. */
export function hrefGestion(pantalla: PantallaGestion, ...partes: Array<string | number>): string {
  return ['#', pantalla, ...partes.map(String)].join('/')
}

/** Adónde vuelve «Esc»: de una subpantalla a su lista; de la lista (o de Configuración) a la caja. */
export function hashAlVolver(pantalla: PantallaGestion, partes: readonly string[]): string {
  if (pantalla !== 'configuracion' && pantalla !== 'conciliacion' && pantalla !== 'informes' && partes.length > 0) return hrefGestion(pantalla)
  return '#/'
}

/** Pestaña (o subpantalla) que pide la ruta; sin subruta o desconocida, la de por defecto. */
export function pestanaDe<T extends string>(partes: readonly string[], validas: readonly T[], porDefecto: T): T {
  const p = partes[0]
  return p !== undefined && (validas as readonly string[]).includes(p) ? (p as T) : porDefecto
}

// --- Configuración en cuatro grupos (T-DIS-10, propuestas 0057 y 0056): una sección por vez, con menú lateral con rótulos de grupo.
// «Opciones» se repartió entre las secciones de su tema; la ruta vieja `#/configuracion/opciones` entra por «Caja y teclas». ---

export type SeccionConfiguracion =
  | 'comercio'
  | 'impresora'
  | 'impresion'
  | 'balanza'
  | 'caja-y-teclas'
  | 'genericos'
  | 'fiado'
  | 'precios-y-stock'
  | 'cuentas-de-cobro'
  | 'cobros-recibidos'
  | 'facturacion'
  | 'tope-anual'
  | 'pin'
  | 'usuarios'
  | 'backup'
  | 'asistente-e-ia'
  | 'diagnostico'

export type GrupoConfiguracion = 'El local' | 'La caja' | 'Cobros y facturas' | 'Seguridad y sistema'

export interface ItemSeccionConfiguracion {
  id: SeccionConfiguracion
  texto: string
  grupo: GrupoConfiguracion
}

export const SECCIONES_CONFIGURACION: readonly ItemSeccionConfiguracion[] = [
  { id: 'comercio', texto: 'Comercio', grupo: 'El local' },
  { id: 'impresora', texto: 'Impresora', grupo: 'El local' },
  { id: 'impresion', texto: 'Impresión', grupo: 'El local' },
  { id: 'balanza', texto: 'Balanza', grupo: 'El local' },
  { id: 'caja-y-teclas', texto: 'Caja y teclas', grupo: 'La caja' },
  { id: 'genericos', texto: 'Genéricos', grupo: 'La caja' },
  { id: 'fiado', texto: 'Fiado', grupo: 'La caja' },
  { id: 'precios-y-stock', texto: 'Precios y stock', grupo: 'La caja' },
  { id: 'cuentas-de-cobro', texto: 'Cuentas de cobro', grupo: 'Cobros y facturas' },
  { id: 'cobros-recibidos', texto: 'Cobros recibidos', grupo: 'Cobros y facturas' },
  { id: 'facturacion', texto: 'Facturación', grupo: 'Cobros y facturas' },
  { id: 'tope-anual', texto: 'Tope anual', grupo: 'Cobros y facturas' },
  { id: 'pin', texto: 'PIN del Dueño', grupo: 'Seguridad y sistema' },
  { id: 'usuarios', texto: 'Usuarios', grupo: 'Seguridad y sistema' },
  { id: 'backup', texto: 'Backup', grupo: 'Seguridad y sistema' },
  { id: 'asistente-e-ia', texto: 'Asistente e IA', grupo: 'Seguridad y sistema' },
  { id: 'diagnostico', texto: 'Diagnóstico', grupo: 'Seguridad y sistema' },
]

/** Enlaces viejos: «Opciones» ya no existe y lleva a «Caja y teclas». */
const SECCION_ANTERIOR: Record<string, SeccionConfiguracion> = { opciones: 'caja-y-teclas' }

function conAnteriores(partes: readonly string[]): readonly string[] {
  const nueva = partes[0] === undefined ? undefined : SECCION_ANTERIOR[partes[0]]
  return nueva === undefined ? partes : [nueva, ...partes.slice(1)]
}

export const SECCION_CONFIGURACION_INICIAL: SeccionConfiguracion = 'comercio'

export function seccionConfiguracionDe(partes: readonly string[]): SeccionConfiguracion {
  return pestanaDe(
    conAnteriores(partes),
    SECCIONES_CONFIGURACION.map((s) => s.id),
    SECCION_CONFIGURACION_INICIAL,
  )
}

const VISIBLE_DE: Partial<Record<SeccionConfiguracion, Visible>> = {
  usuarios: 'usuarios',
  facturacion: 'facturacion',
  'tope-anual': 'tope-anual',
}

/**
 * Secciones que ve el operador (RN-21): el Cajero no ve «Usuarios», «Facturación» ni «Tope anual»; «Usuarios» pide
 * además al Dueño verificado. Sin cargar (null) se ve todo menos «Usuarios»; el backend igual valida.
 */
export function seccionesConfiguracionPara(op: Operador | null): readonly ItemSeccionConfiguracion[] {
  return SECCIONES_CONFIGURACION.filter((s) => {
    const que = VISIBLE_DE[s.id]
    if (que === undefined) return true
    if (op === null) return s.id !== 'usuarios'
    return puedeVer(op, que)
  })
}

/** Como `seccionConfiguracionDe`, pero una sección que el rol no ve entra por Comercio. */
export function seccionConfiguracionPermitida(partes: readonly string[], op: Operador | null): SeccionConfiguracion {
  return pestanaDe(
    conAnteriores(partes),
    seccionesConfiguracionPara(op).map((s) => s.id),
    SECCION_CONFIGURACION_INICIAL,
  )
}

/** `'opciones'` (anterior) sigue valiendo: la ruta lleva a «Caja y teclas». */
export function hrefSeccionConfiguracion(id: SeccionConfiguracion | 'opciones'): string {
  return hrefGestion('configuracion', id)
}

/** Rol del operador para la gestión; null = todavía no cargó (se ve todo, el backend igual valida). */
export type RolGestion = 'DUENO' | 'CAJERO' | null

/** Pantallas vedadas al Cajero (RN-21; la Conciliación del mes, RF-89, es solo del Dueño): sus rutas dan 403. */
const VEDADAS_AL_CAJERO: readonly string[] = ['compras', 'ofertas', 'conciliacion', 'control', 'asistente']

/** Barra de gestión sin «Compras», «Ofertas», «Conciliación» ni «Asistente» para el Cajero (RN-21). */
export function navGestionPara(rol: RolGestion): readonly ItemNavGestion[] {
  return rol === 'CAJERO' ? NAV_GESTION.filter((i) => !VEDADAS_AL_CAJERO.includes(i.id)) : NAV_GESTION
}

export function pantallaPermitida(pantalla: string, rol: RolGestion): boolean {
  return !(rol === 'CAJERO' && VEDADAS_AL_CAJERO.includes(pantalla))
}

/** La barra en sus tres grupos (propuesta 0055); un grupo sin pantallas visibles para el rol no aparece. */
export function gruposNavGestionPara(rol: RolGestion): readonly { id: GrupoNav; rotulo: string; items: readonly ItemNavGestion[] }[] {
  const items = navGestionPara(rol)
  return GRUPOS_NAV.map((g) => ({ ...g, items: items.filter((i) => i.grupo === g.id) })).filter((g) => g.items.length > 0)
}

// --- Informes (propuesta 0053): pestañas de #/informes/<pestaña>. El Cajero ve solo «Ventas» (RN-21). ---

export type PestanaInformes = 'ventas' | 'control' | 'rentabilidad' | 'mermas'

export const PESTANAS_INFORMES: readonly { id: PestanaInformes; nombre: string }[] = [
  { id: 'ventas', nombre: 'Ventas' },
  { id: 'control', nombre: 'Control' },
  { id: 'rentabilidad', nombre: 'Rentabilidad' },
  { id: 'mermas', nombre: 'Mermas' },
]

export function pestanasInformesPara(rol: RolGestion): readonly { id: PestanaInformes; nombre: string }[] {
  return rol === 'CAJERO' ? PESTANAS_INFORMES.filter((p) => p.id === 'ventas') : PESTANAS_INFORMES
}

/** Pestaña que pide la ruta; una que el rol no ve (o desconocida) entra por «Ventas». */
export function pestanaInformesPermitida(partes: readonly string[], rol: RolGestion): PestanaInformes {
  return pestanaDe(
    partes,
    pestanasInformesPara(rol).map((p) => p.id),
    'ventas',
  )
}
