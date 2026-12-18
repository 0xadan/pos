// Módulos de barras EAN-13 y EAN-8 para los carteles (RF-16, RN-01). El backend manda el código de
// barras tal cual está en el producto; si no es un EAN válido (largo, dígitos o verificador) no se dibujan
// barras. Devuelve un texto de '1' (barra) y '0' (espacio): 95 módulos en EAN-13 y 67 en EAN-8.

const L = ['0001101', '0011001', '0010011', '0111101', '0100011', '0110001', '0101111', '0111011', '0110111', '0001011']
const G = ['0100111', '0110011', '0011011', '0100001', '0011101', '0111001', '0000101', '0010001', '0001001', '0010111']
const R = L.map((c) => [...c].map((b) => (b === '1' ? '0' : '1')).join(''))
// Paridad de los 6 dígitos de la izquierda según el primer dígito.
const PARIDAD = ['LLLLLL', 'LLGLGG', 'LLGGLG', 'LLGGGL', 'LGLLGG', 'LGGLLG', 'LGGGLL', 'LGLGLG', 'LGLGGL', 'LGGLGL']

function verificadorOk(codigo: string): boolean {
  const n = codigo.length
  let suma = 0
  // De derecha a izquierda, sin el verificador: pesos 3, 1, 3, 1…
  for (let i = n - 2, peso = 3; i >= 0; i--, peso = peso === 3 ? 1 : 3) suma += Number(codigo[i]) * peso
  return (10 - (suma % 10)) % 10 === Number(codigo[n - 1])
}

export function modulosEan(codigo: string | null | undefined): string | null {
  if (!codigo || !/^(\d{13}|\d{8})$/.test(codigo) || !verificadorOk(codigo)) return null
  if (codigo.length === 8) {
    const izq = [...codigo.slice(0, 4)].map((d) => L[Number(d)]).join('')
    const der = [...codigo.slice(4)].map((d) => R[Number(d)]).join('')
    return `101${izq}01010${der}101`
  }
  const par = PARIDAD[Number(codigo[0])]
  const izq = [...codigo.slice(1, 7)].map((d, i) => (par[i] === 'L' ? L[Number(d)] : G[Number(d)])).join('')
  const der = [...codigo.slice(7)].map((d) => R[Number(d)]).join('')
  return `101${izq}01010${der}101`
}
