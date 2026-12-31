// Ayuda H como la lámina C-Teclas (RF-27, sección 5): cinco columnas (Vender, Ticket, Caja y turno, Al cobrar, Ir a)
// con el texto corto. Manda el catálogo (GET /api/caja/teclado), no la lámina: las acciones que comparten texto van en
// una fila («↑ ↓», «Alt+1…5»), las de etapas posteriores en gris con su etapa, y las teclas fijas se reparten con
// textos cortos. Puro, sin DOM.
import type { FilaAyuda, FilaFija } from './mapa'

export type ClaveColumna = 'vender' | 'ticket' | 'caja' | 'cobro' | 'ir'

const TITULOS: Record<ClaveColumna, string> = { vender: 'Vender', ticket: 'Ticket', caja: 'Caja y turno', cobro: 'Al cobrar', ir: 'Ir a' }

/** Lugar de cada acción (el orden de la lista es el de las filas) y su texto en la ayuda; sin texto, el `corto`. */
const LUGARES: ReadonlyArray<readonly [accion: string, columna: ClaveColumna, texto?: string]> = [
  ['cobrar', 'vender'], ['buscar_articulo', 'vender'], ['buscar_nombre', 'vender'], ['buscar_referencia', 'vender'],
  ['consultar_precio', 'vender'], ['N*', 'vender', 'Varios iguales'], ['01…09 + Enter', 'vender', 'Genérico (importe libre)'],
  ['borrar_item', 'vender', 'Quitar uno'], ['sumar_uno', 'vender', 'Sumar o restar uno'], ['restar_uno', 'vender', 'Sumar o restar uno'],
  ['linea_anterior', 'vender', 'Renglón arriba o abajo'], ['linea_siguiente', 'vender', 'Renglón arriba o abajo'],
  ['stock_articulo', 'vender'],
  ['asignar_cliente', 'ticket'], ['descuento', 'ticket'], ['recargo', 'ticket'], ['alternar_factura', 'ticket', 'Factura en efectivo'],
  ['enviar_espera', 'ticket', 'Mandar a espera (también esperando una transferencia)'], ['ver_espera', 'ticket'], ['1…9', 'ticket', 'En espera: retomar ese'], ['Tab', 'ticket', 'En espera: poner seña'],
  ['cancelar_ticket', 'ticket'], ['reimprimir_ultimo', 'ticket'],
  ['cobro_cuenta_corriente', 'ticket', 'Cobrar una cuenta'],
  // Los mismos nombres que el menú «Caja y turno».
  ['fondo_fijo', 'caja', 'Abrir turno'], ['retiro', 'caja', 'Retiro de efectivo'], ['ingreso_valores', 'caja', 'Ingreso de efectivo'],
  ['pago_proveedores', 'caja', 'Pago a proveedor'], ['abrir_cajon', 'caja', 'Abrir el cajón'],
  ['declaracion_caja', 'caja', 'Contar el efectivo'], ['cierre_x', 'caja', 'Cómo va el turno'], ['cierre_z', 'caja', 'Cerrar el turno'],
  ['reimprimir_cierres', 'caja', 'Cierres anteriores'],
  ['cambiar_usuario', 'caja', 'Cambiar de usuario'],
  ['billete_1000', 'cobro', 'Billete de $1.000'], ['billete_2000', 'cobro', 'Billete de $2.000'], ['billete_10000', 'cobro', 'Billete de $10.000'],
  ['billete_20000', 'cobro', 'Billete de $20.000'], ['justo', 'cobro', 'Agregar otro pago'], ['confirmar_imprimir', 'cobro', 'Confirmar e imprimir'],
  ['medio_efectivo', 'cobro', 'Medio de pago'], ['medio_transferencia', 'cobro', 'Medio de pago'], ['medio_qr', 'cobro', 'Medio de pago'],
  ['medio_tarjeta', 'cobro', 'Medio de pago'], ['medio_fiado', 'cobro', 'Medio de pago'],
  ['↑ ↓ ← →', 'cobro', 'Otro medio'],['0…9', 'cobro', 'Escribir el monto'], [', .', 'cobro', 'Decimales (o el punto del numérico)'],
  ['Enter', 'cobro', 'Confirmar'], ['Esc', 'cobro', 'Volver'],
  ['consultar_ventas', 'ir', 'Ventas y devoluciones'], ['etiquetas', 'ir'], ['reportes', 'ir', 'Informes'],
  ['panel_pestana_1', 'ir', 'Pestañas de rápidos'], ['panel_pestana_2', 'ir', 'Pestañas de rápidos'], ['panel_pestana_3', 'ir', 'Pestañas de rápidos'],
  ['panel_pestana_4', 'ir', 'Pestañas de rápidos'], ['panel_pestana_5', 'ir', 'Pestañas de rápidos'],
  ['volver', 'ir'], ['ayuda', 'ir', 'Esta ayuda'],
]

const POR_CLAVE = new Map(LUGARES.map(([accion, columna, texto], orden) => [accion, { columna, texto, orden }]))
// En un importe el «.» del teclado principal separa miles: como tecla decimal se muestra solo la coma.
const TECLA_FIJA: Record<string, string> = { 'N*': '3* y el código', '01…09 + Enter': '01…09', ', .': ',' }

export interface FilaColumna {
  /** Acciones del mapa que muestra la fila (vacía en una fija). */
  acciones: string[]
  texto: string
  tecla: string
  disponible: boolean
  /** Tecla fija (no se reasigna): N*, Enter, Esc… */
  fija: boolean
}

export interface ColumnaAyuda {
  tema: ClaveColumna
  titulo: string
  filas: FilaColumna[]
}

/** Une las teclas de una fila: «↑ ↓»; «Alt+1 … Alt+5» seguidas → «Alt+1…5». */
export function unirTeclas(teclas: readonly string[]): string {
  if (teclas.length === 1) return teclas[0]
  const m = teclas.map((t) => /^(.*?)(\d+)$/.exec(t))
  if (m.every((x) => x !== null && x[1] === m[0]![1])) {
    const nums = m.map((x) => Number(x![2]))
    if (nums.every((n, i) => i === 0 || n === nums[i - 1] + 1)) return `${m[0]![1]}${nums[0]}…${nums[nums.length - 1]}`
  }
  return teclas.join(' ')
}

function textoFila(f: FilaAyuda, propio: string | undefined): string {
  const corto = propio ?? f.corto ?? f.descripcion
  if (f.disponible) return corto
  return f.etapa && f.nota !== 'Próximamente' ? `${corto} · ${f.etapa}` : `${corto} · Próximamente`
}

/** Arma las cinco columnas. Una acción sin lugar va a «Al cobrar» (teclas del cobro) o a «Ir a». */
export function columnasAyuda(filas: readonly FilaAyuda[], fijas: readonly FilaFija[]): ColumnaAyuda[] {
  const cols: Record<ClaveColumna, { orden: number; fila: FilaColumna }[]> = { vender: [], ticket: [], caja: [], cobro: [], ir: [] }
  const porTexto = new Map<string, { fila: FilaColumna; teclas: string[] }>()
  for (const f of filas) {
    const lugar = POR_CLAVE.get(f.accion)
    const columna = lugar?.columna ?? (f.modo === 'cobro' ? 'cobro' : 'ir')
    const texto = textoFila(f, lugar?.texto)
    const clave = `${columna}|${texto}|${f.disponible}`
    const previa = porTexto.get(clave)
    if (previa) {
      previa.fila.acciones.push(f.accion)
      previa.teclas.push(f.tecla)
      previa.fila.tecla = unirTeclas(previa.teclas)
      continue
    }
    const fila: FilaColumna = { acciones: [f.accion], texto, tecla: f.tecla, disponible: f.disponible, fija: false }
    porTexto.set(clave, { fila, teclas: [f.tecla] })
    cols[columna].push({ orden: lugar?.orden ?? LUGARES.length, fila })
  }
  for (const f of fijas) {
    const lugar = POR_CLAVE.get(f.tecla)
    cols[lugar?.columna ?? 'ir'].push({
      orden: lugar?.orden ?? LUGARES.length,
      fila: { acciones: [], texto: lugar?.texto ?? f.descripcion, tecla: TECLA_FIJA[f.tecla] ?? f.tecla, disponible: true, fija: true },
    })
  }
  return (Object.keys(TITULOS) as ClaveColumna[]).map((tema) => ({
    tema,
    titulo: TITULOS[tema],
    filas: cols[tema].sort((a, b) => a.orden - b.orden).map((x) => x.fila),
  }))
}

/** Lista corta de teclas para «No hacen nada»: Ctrl+0…9 si están los diez dígitos y las Ctrl+tecla simples juntas
 *  («Ctrl+R W Q»); las demás (F12, Alt, Ctrl+Shift+Supr…) quedan como vienen. Entra en pocos renglones sin truncar. */
export function compactarTeclas(teclas: readonly string[]): string {
  const sueltas: string[] = []
  const ctrl: string[] = []
  for (const t of teclas) {
    const m = /^Ctrl\+(.+)$/.exec(t)
    if (m && !m[1].includes('+', 1) && !/^Shift|^Alt/.test(m[1])) ctrl.push(m[1])
    else sueltas.push(t)
  }
  const digitos = '0123456789'.split('')
  const todosDigitos = digitos.every((d) => ctrl.includes(d))
  const resto = todosDigitos ? ctrl.filter((c) => !digitos.includes(c)) : ctrl
  const partes = [...sueltas]
  if (todosDigitos) partes.push('Ctrl+0…9')
  if (resto.length > 0) partes.push(`Ctrl+${resto.join(' ')}`)
  return partes.join(', ')
}
