// Marco de gestión y navegación (T-DIS-06 tanda 0; relevamiento §(a) y §(c); decisiones 3 y 4 del Dueño).
// Puro, sin DOM: barra lateral (orden del lienzo), subrutas que reemplazan las pestañas, las 12 secciones de
// Configuración y adónde vuelve «Esc». Los textos son los del lienzo.

import { puedeVer, type Operador, type Visible } from './operador'

export type PantallaGestion = 'hoy' | 'productos' | 'ofertas' | 'etiquetas' | 'clientes' | 'compras' | 'cobros-recibidos' | 'facturacion-pendiente' | 'conciliacion' | 'lotes-tarjeta' | 'informes' | 'asistente' | 'configuracion'

/** Grupos del menú (SISTEMA «Navegación»): vender, lo que se vende, la gente, la plata y los papeles, el sistema. */
export type GrupoNav = 'vender' | 'productos' | 'gente' | 'plata' | 'sistema'

export const GRUPOS_NAV: readonly { id: GrupoNav; rotulo: string }[] = [
  { id: 'vender', rotulo: 'Vender' },
  { id: 'productos', rotulo: 'Lo que se vende' },
  { id: 'gente', rotulo: 'La gente' },
  { id: 'plata', rotulo: 'La plata y los papeles' },
  { id: 'sistema', rotulo: 'El sistema' },
]

/** Aviso del menú: 'cobros' (número: novedades), 'facturacion', 'ofertas' o 'pagos' (ícono: hay algo para resolver). */
export type ContadorNav = 'cobros' | 'facturacion' | 'ofertas' | 'pagos'

export interface ItemNavGestion {
  id: PantallaGestion
  texto: string
  href: string
  grupo: GrupoNav
  contador?: ContadorNav
}

/** Primera sección del menú: la caja (en el grupo «Vender», antes de «Hoy»). */
export const TEXTO_VOLVER_CAJA = 'Caja'

export const NAV_GESTION: readonly ItemNavGestion[] = [
  // «Hoy»: lo primero que ve el Dueño; el Cajero no la ve (RN-21).
  { id: 'hoy', texto: 'Hoy', href: '#/hoy', grupo: 'vender' },
  { id: 'productos', texto: 'Productos', href: '#/productos', grupo: 'productos' },
  { id: 'ofertas', texto: 'Ofertas', href: '#/ofertas', grupo: 'productos', contador: 'ofertas' },
  { id: 'etiquetas', texto: 'Etiquetas', href: '#/etiquetas', grupo: 'productos' },
  { id: 'clientes', texto: 'Clientes', href: '#/clientes', grupo: 'gente' },
  { id: 'compras', texto: 'Compras', href: '#/compras', grupo: 'gente', contador: 'pagos' },
  { id: 'cobros-recibidos', texto: 'Cobros', href: '#/cobros-recibidos', grupo: 'plata', contador: 'cobros' },
  { id: 'facturacion-pendiente', texto: 'Facturas', href: '#/facturacion-pendiente', grupo: 'plata', contador: 'facturacion' },
  { id: 'informes', texto: 'Informes', href: '#/informes', grupo: 'plata' },
  { id: 'asistente', texto: 'Asistente', href: '#/asistente', grupo: 'sistema' },
  { id: 'configuracion', texto: 'Configuración', href: '#/configuracion', grupo: 'sistema' },
]

/** «Conciliación del mes» y «Lotes de tarjeta» no están en el menú: son pestañas de Cobros. */
const PANTALLAS = new Set<string>([...NAV_GESTION.map((i) => i.id), 'conciliacion', 'lotes-tarjeta'])

export function esPantallaGestion(r: string): r is PantallaGestion {
  return PANTALLAS.has(r)
}

/** La sección del menú que se marca para una pantalla. */
export function seccionNav(pantalla: PantallaGestion): PantallaGestion {
  return pantalla === 'conciliacion' || pantalla === 'lotes-tarjeta' ? 'cobros-recibidos' : pantalla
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
  | 'caja-y-teclas'
  | 'genericos'
  | 'fiado'
  | 'cuentas-de-cobro'
  | 'facturacion'
  | 'usuarios'
  | 'backup'
  | 'asistente-e-ia'
  | 'diagnostico'

/**
 * Pantallas de Configuración que no están en el menú (lienzo 00f4, ConfSecciones: 14 secciones; 11 desde el lienzo 64be): se llega por un botón de
 * su sección y el menú deja marcada la sección madre. Siguen con su ruta de siempre.
 */
export type SubSeccionConfiguracion = 'cobros-recibidos' | 'tope-anual' | 'pin'

export type GrupoConfiguracion = 'El local' | 'La caja' | 'Cobros y facturas' | 'Seguridad y sistema'

export interface ItemSeccionConfiguracion {
  id: SeccionConfiguracion
  texto: string
  grupo: GrupoConfiguracion
}

export const SECCIONES_CONFIGURACION: readonly ItemSeccionConfiguracion[] = [
  { id: 'comercio', texto: 'Local y equipos', grupo: 'El local' },
  { id: 'caja-y-teclas', texto: 'Caja y teclas', grupo: 'La caja' },
  // Los genéricos se manejan en Productos › Genéricos (#/configuracion/genericos lleva ahí).
  { id: 'fiado', texto: 'Fiado, precios y stock', grupo: 'La caja' },
  { id: 'cuentas-de-cobro', texto: 'Cuentas de cobro', grupo: 'Cobros y facturas' },
  { id: 'facturacion', texto: 'Facturación y tope', grupo: 'Cobros y facturas' },
  { id: 'usuarios', texto: 'Usuarios y PIN', grupo: 'Seguridad y sistema' },
  { id: 'backup', texto: 'Copias de seguridad', grupo: 'Seguridad y sistema' },
  { id: 'asistente-e-ia', texto: 'Asistente e IA', grupo: 'Seguridad y sistema' },
  { id: 'diagnostico', texto: 'Diagnóstico', grupo: 'Seguridad y sistema' },
]

/** La sección del menú que queda marcada por cada pantalla fuera del menú. */
export const MADRE_DE_SUBSECCION: Record<SubSeccionConfiguracion, SeccionConfiguracion> = {
  'cobros-recibidos': 'cuentas-de-cobro',
  'tope-anual': 'facturacion',
  pin: 'usuarios',
}

export type PantallaConfiguracion = SeccionConfiguracion | SubSeccionConfiguracion

/** Enlaces viejos: «Opciones» ya no existe y lleva a «Caja y teclas». */
// «Fiado, precios y stock» es una sola sección (id `fiado`). Lienzo 64be: Comercio, Impresora, Impresión y Balanza son una sola sección, «Local y equipos» (id `comercio`).
const SECCION_ANTERIOR: Record<string, SeccionConfiguracion> = { opciones: 'caja-y-teclas', impresora: 'comercio', impresion: 'comercio', balanza: 'comercio', 'precios-y-stock': 'fiado' }

function conAnteriores(partes: readonly string[]): readonly string[] {
  const nueva = partes[0] === undefined ? undefined : SECCION_ANTERIOR[partes[0]]
  return nueva === undefined ? partes : [nueva, ...partes.slice(1)]
}

export const SECCION_CONFIGURACION_INICIAL: SeccionConfiguracion = 'comercio'

const TODAS_LAS_PANTALLAS: readonly PantallaConfiguracion[] = [...SECCIONES_CONFIGURACION.map((s) => s.id), 'cobros-recibidos', 'tope-anual', 'pin']

export function seccionConfiguracionDe(partes: readonly string[]): PantallaConfiguracion {
  return pestanaDe(conAnteriores(partes), TODAS_LAS_PANTALLAS, SECCION_CONFIGURACION_INICIAL)
}

/** La sección del menú que se marca para una pantalla (la misma, o su madre si no está en el menú). */
export function seccionDelMenu(pantalla: PantallaConfiguracion): SeccionConfiguracion {
  return pantalla in MADRE_DE_SUBSECCION ? MADRE_DE_SUBSECCION[pantalla as SubSeccionConfiguracion] : (pantalla as SeccionConfiguracion)
}

const VISIBLE_DE: Partial<Record<SeccionConfiguracion, Visible>> = {
  usuarios: 'usuarios',
  facturacion: 'facturacion',
}

/**
 * Secciones que ve el operador (RN-21): el Cajero no ve «Usuarios y PIN» ni «Facturación y tope»; «Usuarios y PIN» pide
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

/** Como `seccionConfiguracionDe`, pero una pantalla que el rol no ve (ni su madre) entra por Comercio. */
export function seccionConfiguracionPermitida(partes: readonly string[], op: Operador | null): PantallaConfiguracion {
  const permitidas = seccionesConfiguracionPara(op).map((s) => s.id)
  const pantalla = seccionConfiguracionDe(partes)
  return permitidas.includes(seccionDelMenu(pantalla)) ? pantalla : SECCION_CONFIGURACION_INICIAL
}

/** `'opciones'` (anterior) sigue valiendo: la ruta lleva a «Caja y teclas». */
export function hrefSeccionConfiguracion(id: PantallaConfiguracion | 'opciones'): string {
  return hrefGestion('configuracion', id)
}

/** Cuentas de cobro con las comisiones de esa cuenta abiertas (RN-26): ahí lleva el aviso de «Hoy». */
export function hrefComisionesCuenta(cuentaId: number): string {
  return hrefGestion('configuracion', 'cuentas-de-cobro', cuentaId, 'comisiones')
}

/** Cuentas de cobro con esa cuenta elegida: ahí lleva el cartel de Cobros que la nombra. */
export function hrefCuentaCobro(cuentaId: number): string {
  return hrefGestion('configuracion', 'cuentas-de-cobro', cuentaId)
}

/** La cuenta que pide la ruta (con o sin comisiones), o null. */
export function cuentaDeRuta(partes: readonly string[]): number | null {
  return partes[0] === 'cuentas-de-cobro' && /^[1-9]\d*$/.test(partes[1] ?? '') ? Number(partes[1]) : null
}

/** La cuenta de `hrefComisionesCuenta`, o null en cualquier otra ruta. */
export function cuentaDeComisiones(partes: readonly string[]): number | null {
  return partes[0] === 'cuentas-de-cobro' && partes[2] === 'comisiones' && /^[1-9]\d*$/.test(partes[1]) ? Number(partes[1]) : null
}

/** Rol del operador para la gestión; null = todavía no cargó (se ve todo, el backend igual valida). */
export type RolGestion = 'DUENO' | 'CAJERO' | null

/** Pantallas vedadas al Cajero (RN-21; la Conciliación del mes, RF-89, y los lotes de tarjeta, RN-22, son solo del Dueño): sus rutas dan 403. */
const VEDADAS_AL_CAJERO: readonly string[] = ['hoy', 'compras', 'ofertas', 'conciliacion', 'lotes-tarjeta', 'control', 'asistente']

/** El menú del Cajero (SISTEMA): sin las vedadas ni «Configuración» (la ruta sigue abierta para él). */
export function navGestionPara(rol: RolGestion): readonly ItemNavGestion[] {
  return rol === 'CAJERO' ? NAV_GESTION.filter((i) => !VEDADAS_AL_CAJERO.includes(i.id) && i.id !== 'configuracion') : NAV_GESTION
}

export function pantallaPermitida(pantalla: string, rol: RolGestion): boolean {
  return !(rol === 'CAJERO' && VEDADAS_AL_CAJERO.includes(pantalla))
}

/** El menú en sus grupos; un grupo sin pantallas visibles para el rol no aparece. */
export function gruposNavGestionPara(rol: RolGestion): readonly { id: GrupoNav; rotulo: string; items: readonly ItemNavGestion[] }[] {
  const items = navGestionPara(rol)
  return GRUPOS_NAV.map((g) => ({ ...g, items: items.filter((i) => i.grupo === g.id) })).filter((g) => g.items.length > 0)
}

// --- Informes (propuesta 0053): pestañas de #/informes/<pestaña>. El Cajero ve solo «Ventas» (RN-21). ---

export type PestanaInformes = 'ventas' | 'control' | 'rentabilidad' | 'mapa' | 'mermas'

export const PESTANAS_INFORMES: readonly { id: PestanaInformes; nombre: string }[] = [
  { id: 'ventas', nombre: 'Ventas' },
  { id: 'rentabilidad', nombre: 'Ganancia' },
  { id: 'mapa', nombre: 'Mapa de productos' },
  { id: 'mermas', nombre: 'Mermas' },
  { id: 'control', nombre: 'Movimientos de caja' },
]

export function pestanasInformesPara(rol: RolGestion): readonly { id: PestanaInformes; nombre: string }[] {
  return rol === 'CAJERO' ? PESTANAS_INFORMES.filter((p) => p.id === 'ventas' || p.id === 'mermas') : PESTANAS_INFORMES
}

/** Pestaña que pide la ruta; una que el rol no ve (o desconocida) entra por «Ventas». */
export function pestanaInformesPermitida(partes: readonly string[], rol: RolGestion): PestanaInformes {
  return pestanaDe(
    partes,
    pestanasInformesPara(rol).map((p) => p.id),
    'ventas',
  )
}
