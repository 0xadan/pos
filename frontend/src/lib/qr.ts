// Código QR (ISO/IEC 18004), modo byte y corrección M, para mostrar en el visor el enlace de ARCA de una factura
// (RF-55). Sin librerías: devuelve la matriz de módulos (true = negro). Algoritmo estándar (tablas de la norma para
// el nivel M). Puro, sin DOM.

// Bytes de corrección por bloque y cantidad de bloques, nivel M, versiones 1 a 40 (índice 0 sin uso).
const ECC = [0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26, 26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28]
const BLOQUES = [0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16, 17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49]

/** Módulos de datos y corrección de la versión (sin los patrones fijos). */
function modulosCrudos(v: number): number {
  let r = (16 * v + 128) * v + 64
  if (v >= 2) {
    const n = Math.floor(v / 7) + 2
    r -= (25 * n - 10) * n - 55
    if (v >= 7) r -= 36
  }
  return r
}

const bytesDeDatos = (v: number): number => Math.floor(modulosCrudos(v) / 8) - ECC[v] * BLOQUES[v]

function multiplicar(x: number, y: number): number {
  let z = 0
  for (let i = 7; i >= 0; i--) {
    z = (z << 1) ^ ((z >>> 7) * 0x11d)
    z ^= ((y >>> i) & 1) * x
  }
  return z & 0xff
}

function divisorRS(grado: number): number[] {
  const r = new Array<number>(grado).fill(0)
  r[grado - 1] = 1
  let raiz = 1
  for (let i = 0; i < grado; i++) {
    for (let j = 0; j < grado; j++) {
      r[j] = multiplicar(r[j], raiz)
      if (j + 1 < grado) r[j] ^= r[j + 1]
    }
    raiz = multiplicar(raiz, 0x02)
  }
  return r
}

function restoRS(datos: readonly number[], divisor: readonly number[]): number[] {
  const r = new Array<number>(divisor.length).fill(0)
  for (const b of datos) {
    const factor = b ^ (r.shift() as number)
    r.push(0)
    divisor.forEach((c, i) => (r[i] ^= multiplicar(c, factor)))
  }
  return r
}

/** Datos del mensaje con relleno, partidos en bloques, con su corrección e intercalados. */
function palabras(bytes: Uint8Array, v: number): number[] {
  const bits: number[] = []
  const poner = (valor: number, largo: number): void => {
    for (let i = largo - 1; i >= 0; i--) bits.push((valor >>> i) & 1)
  }
  poner(0b0100, 4)
  poner(bytes.length, v < 10 ? 8 : 16)
  for (const b of bytes) poner(b, 8)
  const capacidad = bytesDeDatos(v) * 8
  poner(0, Math.min(4, capacidad - bits.length))
  poner(0, (8 - (bits.length % 8)) % 8)
  for (let relleno = 0xec; bits.length < capacidad; relleno ^= 0xec ^ 0x11) poner(relleno, 8)
  const datos: number[] = []
  for (let i = 0; i < bits.length; i += 8) datos.push(bits.slice(i, i + 8).reduce((a, b) => (a << 1) | b, 0))

  const nBloques = BLOQUES[v]
  const largoEcc = ECC[v]
  const total = Math.floor(modulosCrudos(v) / 8)
  const cortos = nBloques - (total % nBloques)
  const largoCorto = Math.floor(total / nBloques)
  const divisor = divisorRS(largoEcc)
  const bloques: number[][] = []
  for (let i = 0, k = 0; i < nBloques; i++) {
    const d = datos.slice(k, k + largoCorto - largoEcc + (i < cortos ? 0 : 1))
    k += d.length
    const ecc = restoRS(d, divisor)
    if (i < cortos) d.push(-1) // hueco de los bloques cortos: se saltea al intercalar
    bloques.push(d.concat(ecc))
  }
  const salida: number[] = []
  for (let i = 0; i < bloques[0].length; i++) for (const b of bloques) if (b[i] >= 0) salida.push(b[i])
  return salida
}

const MASCARAS: ReadonlyArray<(x: number, y: number) => boolean> = [
  (x, y) => (x + y) % 2 === 0,
  (_, y) => y % 2 === 0,
  (x) => x % 3 === 0,
  (x, y) => (x + y) % 3 === 0,
  (x, y) => (Math.floor(x / 3) + Math.floor(y / 2)) % 2 === 0,
  (x, y) => ((x * y) % 2) + ((x * y) % 3) === 0,
  (x, y) => (((x * y) % 2) + ((x * y) % 3)) % 2 === 0,
  (x, y) => (((x + y) % 2) + ((x * y) % 3)) % 2 === 0,
]

/** Penalidad de una máscara (rachas, bloques de 2 × 2, patrones parecidos al buscador y balance). */
function penalidad(m: boolean[][]): number {
  const n = m.length
  let p = 0
  let negros = 0
  const lineas = [...m.map((f) => f), ...m.map((_, x) => m.map((f) => f[x]))]
  for (const l of lineas) {
    let racha = 1
    for (let i = 1; i <= n; i++) {
      if (i < n && l[i] === l[i - 1]) racha++
      else {
        if (racha >= 5) p += racha - 2
        racha = 1
      }
    }
    const t = l.map((c) => (c ? '1' : '0')).join('')
    const conMargen = `0000${t}0000`
    for (const patron of ['10111010000', '00001011101']) {
      for (let i = conMargen.indexOf(patron); i >= 0; i = conMargen.indexOf(patron, i + 1)) p += 40
    }
  }
  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      if (m[y][x]) negros++
      if (x + 1 < n && y + 1 < n && m[y][x] === m[y][x + 1] && m[y][x] === m[y + 1][x] && m[y][x] === m[y + 1][x + 1]) p += 3
    }
  }
  return p + Math.floor(Math.abs((negros * 100) / (n * n) - 50) / 5) * 10
}

/** Matriz QR de `texto` (UTF-8). Tira si no entra en la versión 40. */
export function matrizQR(texto: string): boolean[][] {
  const bytes = new TextEncoder().encode(texto)
  let v = 1
  while (v <= 40 && 4 + (v < 10 ? 8 : 16) + bytes.length * 8 > bytesDeDatos(v) * 8) v++
  if (v > 40) throw new RangeError('El texto no entra en un código QR.')
  const n = v * 4 + 17
  const m = Array.from({ length: n }, () => new Array<boolean>(n).fill(false))
  const fijo = Array.from({ length: n }, () => new Array<boolean>(n).fill(false))
  const poner = (x: number, y: number, negro: boolean): void => {
    m[y][x] = negro
    fijo[y][x] = true
  }

  // Temporización, buscadores (con separador) y alineación.
  for (let i = 0; i < n; i++) {
    poner(6, i, i % 2 === 0)
    poner(i, 6, i % 2 === 0)
  }
  for (const [cx, cy] of [[3, 3], [n - 4, 3], [3, n - 4]]) {
    for (let dy = -4; dy <= 4; dy++) {
      for (let dx = -4; dx <= 4; dx++) {
        const x = cx + dx
        const y = cy + dy
        const d = Math.max(Math.abs(dx), Math.abs(dy))
        if (x >= 0 && x < n && y >= 0 && y < n) poner(x, y, d !== 2 && d !== 4)
      }
    }
  }
  if (v > 1) {
    const cuantos = Math.floor(v / 7) + 2
    const paso = v === 32 ? 26 : Math.ceil((v * 4 + 4) / (cuantos * 2 - 2)) * 2
    const pos = [6]
    for (let p = n - 7; pos.length < cuantos; p -= paso) pos.splice(1, 0, p)
    pos.forEach((cy, i) =>
      pos.forEach((cx, j) => {
        if ((i === 0 && j === 0) || (i === 0 && j === cuantos - 1) || (i === cuantos - 1 && j === 0)) return
        for (let dy = -2; dy <= 2; dy++) for (let dx = -2; dx <= 2; dx++) poner(cx + dx, cy + dy, Math.max(Math.abs(dx), Math.abs(dy)) !== 1)
      }),
    )
  }
  if (v >= 7) {
    let resto = v
    for (let i = 0; i < 12; i++) resto = (resto << 1) ^ ((resto >>> 11) * 0x1f25)
    const bits = (v << 12) | resto
    for (let i = 0; i < 18; i++) {
      const negro = ((bits >>> i) & 1) === 1
      const a = n - 11 + (i % 3)
      const b = Math.floor(i / 3)
      poner(a, b, negro)
      poner(b, a, negro)
    }
  }
  const formato = (mascara: number): void => {
    // Nivel M = bits 00.
    let resto = mascara
    for (let i = 0; i < 10; i++) resto = (resto << 1) ^ ((resto >>> 9) * 0x537)
    const bits = ((mascara << 10) | resto) ^ 0x5412
    const bit = (i: number): boolean => ((bits >>> i) & 1) === 1
    for (let i = 0; i <= 5; i++) poner(8, i, bit(i))
    poner(8, 7, bit(6))
    poner(8, 8, bit(7))
    poner(7, 8, bit(8))
    for (let i = 9; i < 15; i++) poner(14 - i, 8, bit(i))
    for (let i = 0; i < 8; i++) poner(n - 1 - i, 8, bit(i))
    for (let i = 8; i < 15; i++) poner(8, n - 15 + i, bit(i))
    poner(8, n - 8, true)
  }
  formato(0)

  // Datos en zigzag de a dos columnas, de abajo a la derecha.
  const datos = palabras(bytes, v)
  let i = 0
  for (let derecha = n - 1; derecha >= 1; derecha -= 2) {
    if (derecha === 6) derecha = 5
    for (let vuelta = 0; vuelta < n; vuelta++) {
      for (let j = 0; j < 2; j++) {
        const x = derecha - j
        const y = ((derecha + 1) & 2) === 0 ? n - 1 - vuelta : vuelta
        if (!fijo[y][x] && i < datos.length * 8) {
          m[y][x] = ((datos[i >>> 3] >>> (7 - (i & 7))) & 1) === 1
          i++
        }
      }
    }
  }

  const aplicar = (mascara: number): void => {
    for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) if (!fijo[y][x] && MASCARAS[mascara](x, y)) m[y][x] = !m[y][x]
  }
  let mejor = 0
  let menor = Number.POSITIVE_INFINITY
  for (let k = 0; k < 8; k++) {
    aplicar(k)
    formato(k)
    const p = penalidad(m)
    if (p < menor) {
      menor = p
      mejor = k
    }
    aplicar(k)
  }
  aplicar(mejor)
  formato(mejor)
  return m
}
