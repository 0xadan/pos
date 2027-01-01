// Textos de la oferta por categoría (RF-14, RN-31, T-NUE-159; láminas P-Oferta-categoria-*, P-Ofertas-categoria-avisos
// e I-Hoy-oferta-categoria). Todo sale de lo que calculó el backend: acá no se decide quién participa ni se hace plata.
import { ErrorApi } from './api'
import { formatearPantalla } from './dinero'
import { fechaDM2 } from './fechaAR'
import type { Participantes, ProductoAfuera, SalidaOferta } from './ofertasApi'
import { textoMargenPb } from './ofertasVista'

const MOTIVOS: Record<string, string> = {
  SIN_COSTO: 'Sin costo cargado',
  NO_LLEGA_AL_MARGEN: 'No llega a tu margen',
  NO_CUBRE_COMISION: 'No cubre la comisión',
}

export function textoMotivo(a: Pick<ProductoAfuera, 'situacion' | 'motivo'>): string {
  if (a.situacion === 'NUEVO') return 'Nuevo en la categoría'
  if (a.situacion === 'VUELVE_A_CUMPLIR') return 'Vuelve a cumplir'
  return MOTIVOS[a.motivo ?? ''] ?? 'No puede ir en una oferta'
}

/** «subió el 20/12» si salió por el costo; «salió el 28/12» si fue por otra cosa o si hoy vuelve a cumplir. */
export function textoFechaSalida(a: Pick<ProductoAfuera, 'situacion' | 'salioEn' | 'subioCosto'>): string | null {
  if (a.salioEn === null) return null
  const verbo = a.subioCosto && a.situacion === 'NO_CUMPLE' ? 'subió' : 'salió'
  return `${verbo} el ${fechaDM2(new Date(a.salioEn))}`
}

/** RN-31: nunca entra solo; «Sumarlo» va en el nuevo y en el que vuelve a cumplir. */
export function puedeSumarse(a: Pick<ProductoAfuera, 'situacion'>): boolean {
  return a.situacion !== 'NO_CUMPLE'
}

/** «6 de 24 · 1 para sumar». `sinSumar`: no hay «Sumarlo» (borrador o terminada). */
export function textoCuentaAfuera(p: Pick<Participantes, 'total' | 'afuera'>, sinSumar = false): string {
  const n = sinSumar ? 0 : p.afuera.filter(puedeSumarse).length
  return `${p.afuera.length} de ${p.total}${n > 0 ? ` · ${n} para sumar` : ''}`
}

/** Dónde queda el foco después de «Sumarlo»: si el renglón pierde el botón (entró o ya no cumple), en el encabezado. */
export function focoTrasSumar(error: unknown): 'encabezado' | 'boton' {
  return error === null || (error instanceof ErrorApi && error.codigo === 'no_cumple') ? 'encabezado' : 'boton'
}

const MEDIOS = { TRANSFERENCIA: 'transferencia', QR: 'QR', TARJETA: 'tarjeta en un pago' } as const

export interface RenglonComision {
  rotulo: string
  valor: string
}

/** RN-31: la comisión más alta cargada sobre el que menos deja y, aparte, la de las cuotas. */
export function renglonesComision(p: Pick<Participantes, 'comision' | 'menosDejan'>): RenglonComision[] {
  const { medio, pb, cuotasPb } = p.comision
  if (medio === null) return [{ rotulo: 'Comisión más alta cargada', valor: 'Ninguna' }]
  const r: RenglonComision[] = []
  const menos = p.menosDejan[0]
  if (menos !== undefined && menos.conComisionCentavos !== null) {
    r.push({
      rotulo: `Con la comisión más alta (${MEDIOS[medio]}, ${textoMargenPb(pb)}) te quedan`,
      valor: `${formatearPantalla(menos.conComisionCentavos)} por ${menos.porKilo ? 'kilo' : 'unidad'}`,
    })
  }
  if (cuotasPb > 0) r.push({ rotulo: 'Comisión de las cuotas: la cubre tu recargo', valor: `hasta ${textoMargenPb(cuotasPb)}` })
  return r
}

function enLista(x: readonly string[]): string {
  return x.length < 2 ? x.join('') : `${x.slice(0, -1).join(', ')} y ${x[x.length - 1]}`
}

/** El aviso de los que salieron solos, igual en Ofertas y en Hoy. */
export function avisoSalida(s: Pick<SalidaOferta, 'titulo' | 'porCosto' | 'productos'>): { titulo: string; detalle: string; boton: string } {
  const n = s.productos.length
  const cuantos = n === 1 ? '1 producto salió solo de su oferta.' : `${n} productos salieron solos de su oferta.`
  return {
    titulo: s.porCosto ? `Subió el costo y ${cuantos}` : cuantos,
    detalle: `${enLista(s.productos)}.`,
    boton: `Ir a ${s.titulo}`,
  }
}

/** El `campo` de un 400 del backend, para dejar el error bajo su campo. */
export function campoDeErrorCategoria(e: unknown): 'categoria' | 'descuentoPct' | null {
  if (!(e instanceof ErrorApi)) return null
  if (e.detalle.campo === 'categoria_id') return 'categoria'
  return e.detalle.campo === 'descuento_pb' ? 'descuentoPct' : null
}
