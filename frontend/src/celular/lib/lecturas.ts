// Lo que lee la cámara vale con dos lecturas iguales y el dígito verificador bien (RN-15, ADR 0145).
export type Formato = 'EAN13' | 'EAN8' | 'UPCA' | 'UPCE'

const LARGO: Record<Formato, number> = { EAN13: 13, EAN8: 8, UPCA: 12, UPCE: 8 }

/** El UPC-A de un UPC-E de 8 dígitos (sistema, seis y verificador). */
function expandirUpcE(c: string): string {
  const [s, a, b, d, e, f, g, v] = c
  if (g <= '2') return `${s}${a}${b}${g}0000${d}${e}${f}${v}`
  if (g === '3') return `${s}${a}${b}${d}00000${e}${f}${v}`
  if (g === '4') return `${s}${a}${b}${d}${e}00000${f}${v}`
  return `${s}${a}${b}${d}${e}${f}0000${g}${v}`
}

export function digitoValido(codigo: string, formato: Formato): boolean {
  if (codigo.length !== LARGO[formato] || !/^\d+$/.test(codigo)) return false
  const completo = formato === 'UPCE' ? expandirUpcE(codigo) : codigo
  let suma = 0
  for (let i = completo.length - 2, peso = 3; i >= 0; i--, peso = 4 - peso) suma += Number(completo[i]) * peso
  return (10 - (suma % 10)) % 10 === Number(completo[completo.length - 1])
}

/** El UPC-E que daría este UPC-A, o null si no se puede abreviar. */
function abreviarUpc(a: string): string | null {
  const [s, m, p, v] = [a[0], a.slice(1, 6), a.slice(6, 11), a[11]]
  let seis: string | null = null
  if (m[2] <= '2' && m.endsWith('00') && p.startsWith('00')) seis = m.slice(0, 2) + p.slice(2) + m[2]
  else if (m.endsWith('00') && p.startsWith('000')) seis = m.slice(0, 3) + p.slice(3) + '3'
  else if (m.endsWith('0') && p.startsWith('0000')) seis = m.slice(0, 4) + p[4] + '4'
  else if (p.startsWith('0000') && p[4] >= '5') seis = m + p[4]
  return seis === null ? null : s + seis + v
}

/**
 * El lector de la cámara informa UPC-A como EAN-13 con un cero adelante, y UPC-E expandido a 13. Acá se vuelve a la
 * forma que manda el lector de la caja, que es como se guardan los códigos.
 */
export function normalizar(texto: string, formato: Formato): { codigo: string; formato: Formato } {
  if (formato === 'UPCE' && texto.length === 13) {
    const corto = abreviarUpc(texto.slice(1))
    return corto === null ? { codigo: texto.slice(1), formato: 'UPCA' } : { codigo: corto, formato: 'UPCE' }
  }
  if (formato === 'EAN13' && texto.length === 13 && texto.startsWith('0')) return { codigo: texto.slice(1), formato: 'UPCA' }
  return { codigo: texto, formato }
}

export function crearLecturas() {
  let previo: string | null = null
  let entregado: string | null = null
  return {
    /** El código solo cuando hay que actuar. */
    ver(codigo: string, formato: Formato): string | null {
      if (!digitoValido(codigo, formato)) return null
      if (codigo !== previo) {
        previo = codigo
        return null
      }
      if (codigo === entregado) return null
      entregado = codigo
      return codigo
    },
    olvidar(): void {
      previo = null
      entregado = null
    },
  }
}
