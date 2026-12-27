// Textos puros de «Leer boleta» (RF-72, HU-12, HU-20, CP-17). Sin DOM. Los motivos son los de diseno.md (punto 4):
// el contrato da solo códigos. La pantalla no calcula porcentajes: «Subió X%» sale de variacion_pb. Plan T-PC5-09, tanda 1.

/** Los 11 motivos del contrato. */
export const MOTIVOS: readonly string[] = [
  'confianza_baja',
  'sin_cruce',
  'ambiguo',
  'codigo_sin_nombre',
  'sin_costo',
  'sin_cantidad',
  'pack_invalido',
  'repetido',
  'variacion_grande',
  'factor_sospechoso',
  'unidad_distinta',
]

const TEXTO_MOTIVO: Readonly<Record<string, string>> = {
  confianza_baja: 'Lectura dudosa.',
  sin_cruce: 'No está en el catálogo.',
  ambiguo: 'Hay varios parecidos.',
  codigo_sin_nombre: 'El código no coincide con el nombre.',
  sin_costo: 'No se leyó el costo.',
  sin_cantidad: 'No se leyó la cantidad.',
  pack_invalido: 'Un pesable no va por pack.',
  repetido: 'Ya está en otra línea.',
  factor_sospechoso: 'Revisá si es por pack.',
  unidad_distinta: 'La unidad no coincide con el producto.',
}

/** Texto del motivo; `variacion_grande` no lo tiene (va el chip) y un código desconocido tampoco. */
export function textoMotivo(codigo: string): string | null {
  return Object.hasOwn(TEXTO_MOTIVO, codigo) ? (TEXTO_MOTIVO[codigo] ?? null) : null
}

/** Primero lo que impide tildar la línea, después lo que pide revisar, al final la confianza. */
const ORDEN_MOTIVOS: readonly string[] = [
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
]

/** El código del motivo que se muestra en la fila (uno solo); null si ninguno tiene texto. */
export function motivoPrincipal(motivos: readonly string[]): string | null {
  return ORDEN_MOTIVOS.find((m) => motivos.includes(m)) ?? null
}

/** «Subió 15 %» / «Bajó 22 %» a partir de variacion_pb (con signo), sin decimales (menos de 1 %: uno); null con 0 o sin dato. */
export function textoVariacion(pb: number | null): string | null {
  if (pb === null || pb === 0) return null
  const a = Math.abs(pb)
  // Entero, mitad hacia arriba; una suba chica no se muestra como «0 %».
  const pct = a >= 100 ? String(Math.floor((a + 50) / 100)) : `0,${Math.max(1, Math.floor(a / 10))}`
  return `${pb > 0 ? 'Subió' : 'Bajó'} ${pct} %`
}

/** Lo leído de cantidad y pack, como en la boleta: «2 · x8», «5 kg · x4». */
export function textoLeido(cantidadTexto: string | null, packTexto: string | null): string | null {
  const partes = [cantidadTexto, packTexto].filter((p): p is string => p !== null && p !== '')
  return partes.length === 0 ? null : partes.join(' · ')
}

export function textoDescartadas(n: number): string {
  return n === 1 ? '1 renglón no se pudo leer.' : `${n} renglones no se pudieron leer.`
}

export function textoRestantes(n: number): string {
  return n === 1 ? 'Queda 1 lectura hoy.' : `Quedan ${n} lecturas hoy.`
}

export function textoOfertasBajoPiso(n: number, titulo?: string): string {
  if (n === 1) return `Con el costo nuevo, ${titulo ? `la oferta «${titulo}»` : 'una oferta'} queda bajo tu margen mínimo.`
  return `Con el costo nuevo, ${n} ofertas quedan bajo tu margen mínimo.`
}

export function textoTildadas(tildadas: number, total: number): string {
  // Lienzo 00f4: «Faltan revisar 2» (las que quedan sin tildar).
  const faltan = Math.max(0, total - tildadas)
  return faltan === 0 ? 'No falta revisar nada' : `Faltan revisar ${faltan}`
}

/** Cómo se muestra un error al leer la boleta. */
export interface ClaseErrorLectura {
  tono: 'aviso' | 'error'
  /** Muestra «Cargar a mano» (#/compras/nueva). */
  cargarAMano: boolean
  /** Deja «Leer boleta» deshabilitado hasta salir de la pantalla. */
  bloquea: boolean
  /** Descarta la foto (no sirve). */
  limpiaFoto: boolean
}

export function claseErrorLectura(codigo: string): ClaseErrorLectura {
  switch (codigo) {
    case 'tope_lecturas':
    case 'ia_desactivada':
    case 'ia_sin_clave':
      return { tono: 'aviso', cargarAMano: true, bloquea: true, limpiaFoto: false }
    case 'ia_no_disponible':
    case 'ia_clave_rechazada':
    case 'ia_respuesta_invalida':
      return { tono: 'error', cargarAMano: true, bloquea: false, limpiaFoto: false }
    case 'boleta_invalida':
    case 'boleta_muy_grande':
      return { tono: 'error', cargarAMano: false, bloquea: false, limpiaFoto: true }
    default:
      // leyendo_boleta, datos_invalidos, padre_inactivo, sin_conexion y lo inesperado: conservan la foto.
      return { tono: 'error', cargarAMano: false, bloquea: false, limpiaFoto: false }
  }
}

export const MENSAJE_FOTO_INVALIDA = 'Esa imagen no se puede leer. Subí una foto JPG o PNG.'
export const MENSAJE_FOTO_PESADA = 'La foto es muy pesada (hasta 10 MB).'
const MAX_FOTO_BYTES = 10 * 1024 * 1024

/** Misma regla y mismos textos que el backend (RF-72), para no subir lo que va a rechazar. null = sirve. */
export function validarFotoLocal(f: { type: string; size: number }): string | null {
  if ((f.type !== 'image/jpeg' && f.type !== 'image/png') || f.size === 0) return MENSAJE_FOTO_INVALIDA
  if (f.size > MAX_FOTO_BYTES) return MENSAJE_FOTO_PESADA
  return null
}

// U-092: un botón apagado dice por qué. null = no hay nada que decir acá (se puede, o ya está dicho al lado).
export function motivoNoLeer(proveedorId: number | null): string | null {
  return proveedorId === null ? 'Elegí el proveedor para leerla.' : null
}

export function motivoNoSumar(l: { producto: object | null; propuesta: object | null; estadoRev: string }): string | null {
  if (l.producto === null || l.estadoRev === 'fallo') return null
  if (l.propuesta === null) return 'Falta la cantidad y el costo.'
  return l.estadoRev === 'al_dia' ? null : 'Comparando el costo…'
}

export function motivoNoGuardar(x: { tildadas: number; bloqueo: string | null; calculo: string }): string | null {
  if (x.bloqueo !== null) return x.bloqueo
  if (x.tildadas === 0) return 'Sumá al menos un producto.'
  if (x.calculo === 'inactivo') return null
  return x.calculo === 'error' ? 'Falta calcular los impuestos.' : 'Calculando los impuestos…'
}
