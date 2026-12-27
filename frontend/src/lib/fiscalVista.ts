// Lógica pura de la pantalla de datos fiscales (RF-09, ADR 0028).
import { formatearPantalla } from './dinero'
import type { CertificadoFiscal, DatosFiscales, FacturasAtrasadas } from './fiscalApi'

export type NivelAlerta = 'ninguna' | 'ambar' | 'rojo' | 'gris'

export interface AlertaCertificado {
  nivel: NivelAlerta
  texto: string
}

export interface FormFiscal {
  domicilio: string
  inicioActividades: string
  iibb: string
  puntoVenta: string
  categoria: string
}

export type ValidacionFiscal =
  | { ok: true; datos: DatosFiscales }
  | { ok: false; errores: Partial<Record<keyof FormFiscal, string>> }

export type LecturaPEM = { ok: true; pem: string } | { ok: false; error: string }

const MAX_PEM = 64 * 1024

export function alertaCertificado(c: CertificadoFiscal): AlertaCertificado {
  switch (c.estado) {
    case 'VENCIDO':
      return { nivel: 'rojo', texto: 'Certificado vencido' }
    case 'SIN_CERTIFICADO':
      return { nivel: 'gris', texto: 'Sin certificado' }
    case 'POR_VENCER':
      if (c.diasRestantes <= 0) return { nivel: 'ambar', texto: 'Vence hoy' }
      return { nivel: 'ambar', texto: c.diasRestantes === 1 ? 'Vence en 1 día' : `Vence en ${c.diasRestantes} días` }
    default:
      return { nivel: 'ninguna', texto: '' }
  }
}

const ENTORNOS: Record<string, string> = { falso: 'falso', homologacion: 'homologación', produccion: 'producción' }

export function etiquetaEntorno(entorno: string): string {
  return `Entorno de ARCA: ${ENTORNOS[entorno] ?? entorno}`
}

function fechaValida(t: string): boolean {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(t)
  if (!m) return false
  const [a, mes, d] = [Number(m[1]), Number(m[2]), Number(m[3])]
  const f = new Date(Date.UTC(a, mes - 1, d))
  return f.getUTCFullYear() === a && f.getUTCMonth() === mes - 1 && f.getUTCDate() === d
}

const largo = (t: string): number => [...t].length

export function validarFormFiscal(f: FormFiscal): ValidacionFiscal {
  const errores: Partial<Record<keyof FormFiscal, string>> = {}
  const domicilio = f.domicilio.trim()
  const inicio = f.inicioActividades.trim()
  const iibb = f.iibb.trim()
  const pv = f.puntoVenta.trim()
  const categoria = f.categoria.trim().toUpperCase()

  if (largo(domicilio) > 150) errores.domicilio = 'El domicilio puede tener hasta 150 caracteres.'
  if (inicio !== '' && !fechaValida(inicio)) errores.inicioActividades = 'Poné una fecha válida con el formato AAAA-MM-DD.'
  if (largo(iibb) > 30) errores.iibb = 'Ingresos Brutos puede tener hasta 30 caracteres.'
  let puntoVenta: number | null = null
  if (pv !== '') {
    const n = /^\d{1,5}$/.test(pv) ? Number(pv) : 0
    if (n < 1 || n > 99999) errores.puntoVenta = 'El punto de venta es un número de 1 a 99999.'
    else puntoVenta = n
  }
  if (categoria !== '' && !/^[A-K]$/.test(categoria)) errores.categoria = 'La categoría es una letra de la A a la K.'

  if (Object.keys(errores).length > 0) return { ok: false, errores }
  return { ok: true, datos: { domicilio, inicioActividades: inicio, iibb, puntoVenta, categoria } }
}

export function leerPEM(texto: string, tipo: 'certificado' | 'clave'): LecturaPEM {
  const nombre = tipo === 'certificado' ? 'el certificado' : 'la clave'
  const limpio = texto.replaceAll('\r\n', '\n').replaceAll('\r', '\n').trim()
  if (limpio === '') return { ok: false, error: `Falta ${nombre}: elegí el archivo o pegá su contenido.` }
  if (limpio.length > MAX_PEM) return { ok: false, error: `El archivo de ${nombre} es demasiado grande.` }
  const bloque = /^-----BEGIN ([A-Z0-9 ]+)-----\n[\s\S]*\n-----END \1-----$/.exec(limpio)
  if (!bloque) return { ok: false, error: `El archivo de ${nombre} tiene que estar en formato PEM (texto que empieza con -----BEGIN).` }
  const etiqueta = bloque[1]
  if (tipo === 'certificado') {
    if (etiqueta !== 'CERTIFICATE') return { ok: false, error: 'Ese archivo no es un certificado PEM: cargá el .crt.' }
  } else {
    if (/ENCRYPTED/.test(etiqueta) || /Proc-Type:\s*4,ENCRYPTED/.test(limpio)) {
      return { ok: false, error: 'La clave tiene frase: sacásela y probá de nuevo.' }
    }
    if (etiqueta !== 'PRIVATE KEY' && etiqueta !== 'RSA PRIVATE KEY') {
      return { ok: false, error: 'Ese archivo no es una clave PEM: cargá el .key.' }
    }
  }
  return { ok: true, pem: limpio + '\n' }
}

/** «Van a salir 3 facturas atrasadas por $4.200» (RF-09): antes de cargar el punto de venta o el certificado que faltaba. */
export function tituloAtrasadas(a: FacturasAtrasadas): string {
  const n = a.facturas.length
  return `${n === 1 ? 'Va a salir 1 factura atrasada' : `Van a salir ${n} facturas atrasadas`} por ${formatearPantalla(a.totalCentavos)}`
}

/**
 * El cartel del certificado sano en la ficha del CUIT. «Conectado con ARCA» se dice solo si ARCA contestó alguna vez
 * con ese certificado (`ultimaPrueba` no vacío: «hoy 08:02»); si no, se dice que falta probar.
 */
export function cartelConexionArca(e: { produccion: boolean; ultimaPrueba: string; puntoVenta: number | null; vence: string }): {
  tipo: 'listo' | 'info' | 'atencion'
  titulo: string
  texto: string
} {
  const seProbo = e.ultimaPrueba !== ''
  if (!e.produccion) {
    return {
      tipo: 'info',
      titulo: seProbo ? 'Conectado con ARCA en Modo prueba.' : 'Modo prueba: todavía no se probó la conexión con ARCA.',
      texto: 'Las facturas no son reales. Sirve para probar antes de empezar.',
    }
  }
  const datos = `punto de venta ${e.puntoVenta ?? '—'} · el certificado vence el ${e.vence}.`
  return seProbo
    ? { tipo: 'listo', titulo: 'Conectado con ARCA, en Producción.', texto: `Probado ${e.ultimaPrueba} · ${datos}` }
    : { tipo: 'atencion', titulo: 'Todavía no se probó la conexión con ARCA.', texto: `Tocá «Probar la conexión» · ${datos}` }
}
