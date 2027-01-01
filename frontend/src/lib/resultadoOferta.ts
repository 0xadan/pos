// Resultado de una oferta (RF-85 b, RN-25, RN-17, RN-26; T-PC5-12 tanda 1): lógica pura del panel «Resultado».
// Los importes llegan en centavos del backend y se muestran solo con `formatearPantalla` / `importeConSigno`.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import type { ResultadoOferta, TotalesResultado } from './combosApi'
import { textoMiles } from './combos'
import { textoCantidadCorta } from './ofertasVista'
import { importeConSigno, SIN_DATO, type Celda } from './rentabilidad'

export const MENSAJE_NO_EXISTE = 'Esa oferta no existe.'

export type Pestana = 'simulador' | 'resultado'

/** Condición 2 (falla cerrado): una oferta ACTIVA no se edita hasta que el GET resultado contestó 200 (si falló o no llegó, bloqueada). */
export function fichaSinVerificar(estado: 'BORRADOR' | 'ACTIVA' | 'FINALIZADA', resultadoRecibido: boolean): boolean {
  return estado === 'ACTIVA' && !resultadoRecibido
}

function comisionConSigno(centavos: number): string {
  return centavos === 0 ? importeConSigno(0) : importeConSigno(-centavos)
}

/** Ninguna comisión: «$0» si no hay avisos de comisión faltante; «—» solo si los hay (condición 8). */
export function celdaComision(t: Pick<TotalesResultado, 'comisionCentavos' | 'comisionTipo'>, hayAvisos = false): Celda {
  if (t.comisionTipo === 'ninguna' && t.comisionCentavos === 0) return { texto: hayAvisos ? SIN_DATO : importeConSigno(0), estimada: false }
  return { texto: comisionConSigno(t.comisionCentavos), estimada: t.comisionTipo === 'estimada' }
}

export interface FilaResultado {
  id: 'tickets' | 'avisos' | 'ventas' | 'vendido' | 'costo' | 'ganancia' | 'minimo' | 'comisiones'
  rotulo: string
  valor: string
  estimada?: boolean
}

export interface VistaResultado {
  sinVentas?: false
  rotulo: 'Va dejando' | 'La oferta dejó'
  /** Con «≈ » delante si la comisión del conjunto es estimada. */
  cifra: string
  bajoPiso: boolean
  estado: 'parcial' | 'final'
  costoEstimado: boolean
  comisionEstimada: boolean
  filas: FilaResultado[]
  soloOfrecido: string | null
  avisos: string[]
}

/** Vacío solo con 0 ventas, 0 avisos mostrados y los cinco importes del conjunto en 0 (condición 1). */
export function sinVentas(r: ResultadoOferta): boolean {
  const c = r.conjunto
  return r.ventasAsociadas === 0 && r.avisosMostrados === 0 && c.montoCentavos === 0 && c.costoCentavos === 0 && c.gananciaCentavos === 0 && c.comisionCentavos === 0 && c.netaCentavos === 0
}

export function vistaResultado(r: ResultadoOferta): VistaResultado | { sinVentas: true } {
  if (sinVentas(r)) return { sinVentas: true }
  const c = r.conjunto
  const costoEstimado = c.gananciaTipo === 'estimada'
  const comisionEstimada = c.comisionTipo === 'estimada'
  const marca = (t: TotalesResultado) => (t.comisionTipo === 'estimada' ? '≈ ' : '')
  const cel = celdaComision(c, r.avisosComision.length > 0)
  const filas: FilaResultado[] = []
  if (r.tipo === 'CRUZADA' || (r.tipo === 'CANTIDAD' && r.avisosMostrados > 0)) filas.push({ id: 'avisos', rotulo: 'Avisos aceptados', valor: `${textoMiles(r.avisosAceptados)} de ${textoMiles(r.avisosMostrados)}` })
  const escalones = r.ticketsPorEscalon ?? []
  if (r.tipo === 'ESCALERA' && escalones.length > 0) {
    filas.push({
      id: 'tickets',
      rotulo: `Tickets que llevaron ${escalones.map((e) => e.cantidadDesde).join(' · ')}${escalones.length > 1 ? ' o más' : ''}`,
      valor: escalones.map((e) => textoMiles(e.tickets)).join(' · '),
    })
  }
  filas.push(
    { id: 'ventas', rotulo: 'Ventas', valor: textoMiles(r.ventasAsociadas) },
    { id: 'vendido', rotulo: 'Vendido', valor: importeConSigno(c.montoCentavos) },
    { id: 'costo', rotulo: costoEstimado ? 'Costo estimado' : 'Costo real', valor: importeConSigno(c.costoCentavos) },
    { id: 'ganancia', rotulo: 'Ganancia', valor: importeConSigno(c.gananciaCentavos) },
    { id: 'minimo', rotulo: 'Margen mínimo', valor: importeConSigno(c.margenRequeridoCentavos) },
    { id: 'comisiones', rotulo: 'Comisiones', valor: cel.texto, estimada: cel.estimada },
  )
  return {
    rotulo: r.final ? 'La oferta dejó' : 'Va dejando',
    cifra: marca(c) + importeConSigno(c.netaCentavos),
    bajoPiso: !c.cumplePiso,
    estado: r.final ? 'final' : 'parcial',
    costoEstimado,
    comisionEstimada,
    filas,
    soloOfrecido: r.tipo === 'CRUZADA' ? marca(r.oferta) + importeConSigno(r.oferta.netaCentavos) : null,
    avisos: r.avisosComision.map((a) => a.mensaje),
  }
}

/** «212 u. y 3,4 kg»: las unidades (milésimas) y los kilos de los productos por peso van separados. */
export function textoVendidas(milesimas: number, gramos: number): string {
  const partes = [
    milesimas > 0 || gramos === 0 ? `${textoCantidadCorta(milesimas)} u.` : '',
    gramos > 0 ? textoCantidadCorta(gramos, true) : '',
  ]
  return partes.filter((t) => t !== '').join(' y ')
}

/** Mensaje del pedido del resultado y si ofrece «Reintentar». */
export function estadoErrorResultado(e: unknown): { texto: string; reintentar: boolean } {
  if (e instanceof ErrorApi) {
    if (e.codigo === 'oferta_sin_resultado') return { texto: e.message, reintentar: false }
    if (e.codigo === 'no_existe' || e.estado === 404) return { texto: e.message || MENSAJE_NO_EXISTE, reintentar: false }
    if (e.codigo === 'sin_conexion') return { texto: MENSAJE_SIN_CONEXION, reintentar: true }
  }
  return { texto: MENSAJE_GENERICO, reintentar: true }
}
