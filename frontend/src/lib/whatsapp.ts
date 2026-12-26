// Enlaces wa.me con textos prearmados para cuenta corriente y deudores (RF-44,
// RF-71, sección 1.5 [S9], RNF-12). Puro, sin API ni credenciales externas.
// Plan T-PC1-15.
import { formatearPantalla } from './dinero'

const CARACTERES_TELEFONO = /^[+\s0-9()-]+$/

function exigirEnteroSeguro(n: number, nombre: string): void {
  if (!Number.isSafeInteger(n)) {
    throw new RangeError(`${nombre} no es un entero seguro: ${n}`)
  }
}

/**
 * Normaliza un teléfono móvil argentino a `549` + área (sin 0) + número (sin 15).
 * Devuelve null si falta, tiene caracteres inválidos o no tiene 10 dígitos nacionales.
 */
export function normalizarTelefonoAR(telefono: string | null | undefined): string | null {
  if (telefono === null || telefono === undefined) return null
  const limpio = telefono.trim()
  if (limpio === '' || !CARACTERES_TELEFONO.test(limpio)) return null
  if (limpio.indexOf('+', 1) !== -1) return null

  const digitos = limpio.replace(/\D/g, '')
  let resto: string
  if (digitos.startsWith('549')) {
    resto = digitos.slice(3)
  } else if (digitos.startsWith('54')) {
    resto = digitos.slice(2)
  } else {
    resto = digitos
  }

  if (resto.startsWith('0')) resto = resto.slice(1)
  if (resto.length === 11 && resto.startsWith('9')) resto = resto.slice(1)

  if (resto.length === 12) {
    if (resto.startsWith('11') && resto.slice(2, 4) === '15') {
      resto = resto.slice(0, 2) + resto.slice(4)
    } else if (resto.slice(3, 5) === '15') {
      resto = resto.slice(0, 3) + resto.slice(5)
    } else if (resto.slice(4, 6) === '15') {
      resto = resto.slice(0, 4) + resto.slice(6)
    }
  }

  if (resto.length === 10 && resto.startsWith('15')) {
    resto = `11${resto.slice(2)}`
  }

  if (!/^[1-9][0-9]{9}$/.test(resto)) return null
  return `549${resto}`
}

export function urlWhatsApp(telefono: string | null | undefined, texto: string): string | null {
  const normalizado = normalizarTelefonoAR(telefono)
  if (normalizado === null) return null
  return `https://wa.me/${normalizado}?text=${encodeURIComponent(texto)}`
}

export interface DatosRecordatorio {
  /** Nombre del comercio; vacío = no se nombra. */
  comercio?: string
  /** Fecha «dd/mm» de la deuda más vieja. */
  desde?: string | null
}

/**
 * CP-63, RF-86 (L-Enviar-saldo): el recordatorio dice el saldo y, si hay, lo vencido y desde cuándo. En partes para
 * que la pantalla marque en negrita los importes; `texto` es exactamente lo que se manda o se copia.
 */
export function textoRecordatorio(
  nombre: string,
  saldoCentavos: number,
  vencidoCentavos: number | null | undefined,
  d: DatosRecordatorio = {},
): { texto: string; lineas: { texto: string; fuerte: boolean }[][] } {
  exigirEnteroSeguro(saldoCentavos, 'saldoCentavos')
  const vencido = vencidoCentavos ?? 0
  exigirEnteroSeguro(vencido, 'vencidoCentavos')
  const n = (t: string, fuerte = false) => ({ texto: t, fuerte })
  const comercio = (d.comercio ?? '').trim()
  const nombrePila = nombre.trim().split(/\s+/)[0] ?? ''
  const lineas = [[n(comercio ? `Hola ${nombrePila}, te escribimos de ${comercio}.` : `Hola ${nombrePila}, te escribimos por tu cuenta.`)]]
  lineas.push(
    vencido > 0
      ? [n('Tu cuenta tiene un saldo de '), n(formatearPantalla(saldoCentavos), true), n(', y '), n(`${formatearPantalla(vencido)} están vencidos`, true), n('.')]
      : [n('Tu cuenta tiene un saldo de '), n(formatearPantalla(saldoCentavos), true), n('.')],
  )
  if (vencido > 0 && d.desde) lineas.push([n(`Lo más viejo es del ${d.desde}.`)])
  lineas.push([n('Cuando puedas, pasá a ponerte al día. ¡Gracias!')])
  return { texto: lineas.map((l) => l.map((p) => p.texto).join('')).join('\n'), lineas }
}

export function urlWhatsAppRecordatorio(
  telefono: string | null | undefined,
  nombre: string,
  saldoCentavos: number,
  vencidoCentavos: number | null | undefined,
  d: DatosRecordatorio = {},
): string | null {
  return urlWhatsApp(telefono, textoRecordatorio(nombre, saldoCentavos, vencidoCentavos, d).texto)
}

export function urlWhatsAppPago(
  telefono: string | null | undefined,
  nombre: string,
  montoPagoCentavos: number,
  saldoActualCentavos: number,
): string | null {
  exigirEnteroSeguro(montoPagoCentavos, 'montoPagoCentavos')
  exigirEnteroSeguro(saldoActualCentavos, 'saldoActualCentavos')
  const pagoTxt = formatearPantalla(montoPagoCentavos)
  const saldoTxt = formatearPantalla(saldoActualCentavos)
  const texto = `Hola ${nombre.trim()}, registramos tu pago de ${pagoTxt}. Tu saldo actual es ${saldoTxt}.`
  return urlWhatsApp(telefono, texto)
}

export interface DatosFacturaWhatsApp {
  tipo: string
  puntoVenta: number
  numero: number
  /** AAAA-MM-DD */
  fechaCbte: string
  montoCentavos: number
  cae: string
  /** AAAA-MM-DD */
  caeVto: string
  razonSocial: string
  urlQr: string
}

function rellenar(n: number, largo: number): string {
  return String(n).padStart(largo, '0')
}

function fechaLatina(iso: string): string {
  const [a, m, d] = iso.slice(0, 10).split('-')
  return `${d}/${m}/${a}`
}

/**
 * Enlace wa.me de una factura con CAE (RF-55). Null sin teléfono válido: nunca se arma
 * `wa.me/?text=`. Solo abre el chat con el texto listo; no se envía solo (S9).
 */
export function urlWhatsAppFactura(telefono: string | null | undefined, d: DatosFacturaWhatsApp): string | null {
  exigirEnteroSeguro(d.montoCentavos, 'montoCentavos')
  if (d.montoCentavos <= 0) return null
  const texto =
    `Hola, te enviamos tu ${d.tipo} ${rellenar(d.puntoVenta, 5)}-${rellenar(d.numero, 8)} del ${fechaLatina(d.fechaCbte)} ` +
    `por ${formatearPantalla(d.montoCentavos)} de ${d.razonSocial.trim()}. ` +
    `CAE ${d.cae} (vence ${fechaLatina(d.caeVto)}). Verificala acá: ${d.urlQr}`
  return urlWhatsApp(telefono, texto)
}

export interface DatosTicketWhatsApp {
  comercio: string
  numeroTicket: number
  items: ReadonlyArray<{ descripcion: string; importeCentavos: number }>
  totalCentavos: number
}

/** Ticket de una venta como mensaje de WhatsApp (RF-44). No es una factura: lo dice el texto. Null sin teléfono válido. */
export function urlWhatsAppTicket(telefono: string | null | undefined, d: DatosTicketWhatsApp): string | null {
  exigirEnteroSeguro(d.totalCentavos, 'totalCentavos')
  const lineas = d.items.map((i) => {
    exigirEnteroSeguro(i.importeCentavos, 'importeCentavos')
    return `${i.descripcion}: ${formatearPantalla(i.importeCentavos)}`
  })
  const texto = [
    `${d.comercio.trim() ? `${d.comercio.trim()} · ` : ''}Ticket Nº ${d.numeroTicket}`,
    ...lineas,
    `Total: ${formatearPantalla(d.totalCentavos)}`,
    'Documento no válido como factura.',
  ].join('\n')
  return urlWhatsApp(telefono, texto)
}
