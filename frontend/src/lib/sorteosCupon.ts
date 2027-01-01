// «Así sale el cupón» (RF-100, RN-32, CP-140; láminas P-Cupon-sorteo-*). Puro, sin DOM: lo mismo que compone el papel,
// para verlo mientras se arma el sorteo. El papel de verdad lo arma el backend.
import { formatearCantidadEntera } from './dinero'
import { fechaCorta, fechaDMA4, horaAR } from './fechaAR'
import { sumarDias } from './sorteosDialogos'
import type { ProductoPremio } from './sorteosApi'
import { enteroPositivo, numeroCupon, numeroDeTicket, type FormSorteo } from './sorteosVista'

const COLUMNAS_NOMBRE = 21
const ENLACE_CANAL = 'https://whatsapp.com/channel/'
const DIAS = ['domingo', 'lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado']

/** El nombre en mayúsculas, partido por palabra, en dos renglones como mucho. */
export function renglonesNombre(nombre: string, columnas = COLUMNAS_NOMBRE): string[] {
  const renglones: string[] = []
  for (const palabra of nombre.toUpperCase().split(/\s+/).filter((p) => p !== '')) {
    const ultimo = renglones.length - 1
    if (ultimo >= 0 && renglones[ultimo].length + 1 + palabra.length <= columnas) renglones[ultimo] += ` ${palabra}`
    else renglones.push(palabra.slice(0, columnas))
  }
  return renglones.slice(0, 2)
}

/** Tres números por renglón; dos si alguno tiene cinco cifras. */
export function filasNumeros(numeros: readonly number[]): string[][] {
  const textos = numeros.map(numeroCupon)
  const por = textos.some((t) => t.length > 4) ? 2 : 3
  const filas: string[][] = []
  for (let i = 0; i < textos.length; i += por) filas.push(textos.slice(i, i + por))
  return filas
}

export interface DatosCupon {
  comercio: string
  nombre: string
  fechaSorteo: string
  premio: ProductoPremio[]
  numeros: number[]
  ticket: number | null
  cuando: string
  retiraHasta: string
  enlace: string | null
  reimpresion: boolean
}

export interface VistaCuponDatos {
  reimpresion: boolean
  comercio: string
  nombre: string[]
  sortea: string
  premio: string[]
  tituloNumeros: string
  numeros: string[][]
  origen: string
  qr: string | null
  grupo: string[]
  retiro: string[]
  legal: string
}

function diaConNombre(fecha: string): string {
  if (fecha === '') return '—'
  const d = new Date(Date.UTC(Number(fecha.slice(0, 4)), Number(fecha.slice(5, 7)) - 1, Number(fecha.slice(8, 10))))
  return `${DIAS[d.getUTCDay()]} ${fechaCorta(fecha)}`
}

export function vistaCupon(d: DatosCupon): VistaCuponDatos {
  const cuando = new Date(d.cuando)
  return {
    reimpresion: d.reimpresion,
    comercio: d.comercio.toUpperCase(),
    nombre: renglonesNombre(d.nombre),
    sortea: `Se sortea el ${diaConNombre(d.fechaSorteo)}`,
    premio: d.premio.map((p) => `${formatearCantidadEntera(p.cantidadMilesimas)} ${p.nombre}`),
    tituloNumeros: d.numeros.length === 1 ? 'TU NÚMERO' : 'TUS NÚMEROS',
    numeros: filasNumeros(d.numeros),
    origen: `${d.ticket === null ? 'Cupón gratis' : `Ticket ${numeroDeTicket(d.ticket)}`} · ${fechaDMA4(cuando)} ${horaAR(cuando)}`,
    qr: d.enlace,
    grupo: d.enlace === null ? [] : [`Entrá al ${d.enlace.startsWith(ENLACE_CANAL) ? 'canal' : 'grupo'} de WhatsApp:`, 'ofertas y el número ganador'],
    retiro: [`El premio se retira hasta el ${d.retiraHasta === '' ? '—' : fechaCorta(d.retiraHasta)}`, 'con este cupón.'],
    legal: 'SIN OBLIGACIÓN DE COMPRA',
  }
}

/** El cupón de lo que se está escribiendo, con los números y el ticket de muestra de la lámina. */
export function cuponDeMuestra(form: FormSorteo, comercio: string): VistaCuponDatos {
  const plazo = enteroPositivo(form.plazoDias)
  return vistaCupon({
    comercio,
    nombre: form.nombre,
    fechaSorteo: form.fechaSorteo,
    premio: form.premio.map((p) => ({ nombre: p.nombre, cantidadMilesimas: Math.round(p.cantidad * 1000) })),
    numeros: [212, 213, 214].slice(0, enteroPositivo(form.tope) ?? 3),
    ticket: 4871,
    cuando: '2027-01-02T15:14:00Z',
    retiraHasta: form.fechaSorteo === '' || plazo === null ? '' : sumarDias(form.fechaSorteo, plazo),
    enlace: form.enlace.trim() || null,
    reimpresion: false,
  })
}
