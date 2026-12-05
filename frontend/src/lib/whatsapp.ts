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

export function urlWhatsAppSaldo(
  telefono: string | null | undefined,
  nombre: string,
  saldoCentavos: number,
): string | null {
  exigirEnteroSeguro(saldoCentavos, 'saldoCentavos')
  const saldoTxt = formatearPantalla(saldoCentavos)
  const texto = `Hola ${nombre.trim()}, te recordamos tu saldo actual en cuenta corriente: ${saldoTxt}.`
  return urlWhatsApp(telefono, texto)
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
