// T-DIS-23 (RF-93, CP-77, CP-79): lógica pura de los grupos de precio, sin DOM (contrato de lib/grupoPrecio.ts).
import { describe, expect, it } from 'vitest'
import { alTomaPrecioDelGrupo, diferenciaConGrupo, necesitaConfirmarGrupo, textoBotonCambiar, textoCantidad, textoConfirmacion, textoGanancia, textoMuestra } from './grupoPrecio'

const grupo3 = { id: 7, nombre: 'Coca-Cola 1,5 L', cantidadProductos: 3 }

describe('necesitaConfirmarGrupo', () => {
  // RF-93 CP-77 «Coca-Cola 1,5 L»: $2.500 → $2.800 en uno de 3 pide confirmar.
  it('CP-77: cambia el precio de un agrupado: pide confirmar', () => {
    expect(necesitaConfirmarGrupo(grupo3, { precioCentavos: 250_000, costoCentavos: 185_000 }, { precioCentavos: 280_000, costoCentavos: 185_000 })).toBe(true)
  })
  it('CP-77: cambia solo el costo: también pide confirmar', () => {
    expect(necesitaConfirmarGrupo(grupo3, { precioCentavos: 250_000, costoCentavos: 185_000 }, { precioCentavos: 250_000, costoCentavos: 190_000 })).toBe(true)
  })
  it('RF-93: cambia otra cosa (mismo precio y costo): no pide nada', () => {
    const p = { precioCentavos: 250_000, costoCentavos: 185_000 }
    expect(necesitaConfirmarGrupo(grupo3, p, { ...p })).toBe(false)
  })
  it('RF-93: sin grupo nunca pide confirmar, cambie lo que cambie', () => {
    expect(necesitaConfirmarGrupo(null, { precioCentavos: 250_000, costoCentavos: 185_000 }, { precioCentavos: 280_000, costoCentavos: 0 })).toBe(false)
  })
})

describe('diferenciaConGrupo', () => {
  // CP-79: producto $2.400 contra grupo $2.500.
  it('CP-79: $2.400 contra $2.500 difiere en el precio', () => {
    expect(diferenciaConGrupo({ precioCentavos: 240_000, costoCentavos: 185_000 }, { precioCentavos: 250_000, costoCentavos: 185_000 })).toEqual({ precioDistinto: true, costoDistinto: false, difiere: true })
  })
  it('CP-79: mismo precio y otro costo ($1.780 contra $1.850) difiere en el costo', () => {
    expect(diferenciaConGrupo({ precioCentavos: 250_000, costoCentavos: 178_000 }, { precioCentavos: 250_000, costoCentavos: 185_000 })).toEqual({ precioDistinto: false, costoDistinto: true, difiere: true })
  })
  it('CP-79: precio y costo iguales: no difiere', () => {
    expect(diferenciaConGrupo({ precioCentavos: 250_000, costoCentavos: 185_000 }, { precioCentavos: 250_000, costoCentavos: 185_000 }).difiere).toBe(false)
  })
  it('RF-93: grupo vacío (precio y costo nulos) nunca difiere', () => {
    expect(diferenciaConGrupo({ precioCentavos: 240_000, costoCentavos: 178_000 }, { precioCentavos: null, costoCentavos: null })).toEqual({ precioDistinto: false, costoDistinto: false, difiere: false })
  })
})

describe('textoConfirmacion y compañía', () => {
  it('CP-77: «los 3 productos» y «los 4 productos»', () => {
    expect(textoConfirmacion(3)).toBe('los 3 productos')
    expect(textoConfirmacion(4)).toBe('los 4 productos')
  })
  it('un solo producto: «el producto»', () => {
    expect(textoConfirmacion(1)).toBe('el producto')
  })
  it('RF-93: «3 productos» y «1 producto»', () => {
    expect(textoCantidad(3)).toBe('3 productos')
    expect(textoCantidad(1)).toBe('1 producto')
  })
  it('CP-77 09: «Cambiar los 3 precios»', () => {
    expect(textoBotonCambiar(3)).toBe('Cambiar los 3 precios')
    expect(textoBotonCambiar(1)).toBe('Cambiar el precio')
  })
})

// La muestra recibe los nombres completos de los productos y deja solo lo que los distingue (10).
describe('textoMuestra', () => {
  const coca = ['Coca-Cola Original 1,5 L', 'Coca-Cola Zero 1,5 L', 'Coca-Cola Light 1,5 L']
  it('RF-93: tres productos: «Original, Zero y Light»', () => {
    expect(textoMuestra(coca, 3)).toBe('Original, Zero y Light')
  })
  it('RF-93: cuatro de cuatro, sin «más»', () => {
    const y = ['Yogur Ser Frutilla 190 g', 'Yogur Ser Vainilla 190 g', 'Yogur Ser Durazno 190 g', 'Yogur Ser Frutos del bosque 190 g']
    expect(textoMuestra(y, 4)).toBe('Frutilla, Vainilla, Durazno y Frutos del bosque')
  })
  it('RF-93: 4 de 6: «y 2 más»', () => {
    const f = ['Fideos Matarazzo Tallarín 500 g', 'Fideos Matarazzo Spaghetti 500 g', 'Fideos Matarazzo Mostachol 500 g', 'Fideos Matarazzo Tirabuzón 500 g']
    expect(textoMuestra(f, 6)).toBe('Tallarín, Spaghetti, Mostachol, Tirabuzón y 2 más')
  })
  it('RF-93: 4 de 8: «y 4 más»', () => {
    const j = ['Jugo Tang Naranja 18 g', 'Jugo Tang Manzana 18 g', 'Jugo Tang Durazno 18 g', 'Jugo Tang Multifruta 18 g']
    expect(textoMuestra(j, 8)).toBe('Naranja, Manzana, Durazno, Multifruta y 4 más')
  })
  it('RF-93: dos productos', () => {
    expect(textoMuestra(['Coca-Cola Original 1,5 L', 'Coca-Cola Zero 1,5 L'], 2)).toBe('Original y Zero')
  })
  it('RF-93: grupo vacío: texto vacío', () => {
    expect(textoMuestra([], 0)).toBe('')
  })
})

// RF-93 P5: la ganancia de la lista es el margen sobre el costo redondeado al entero, mitad lejos de cero.
describe('textoGanancia', () => {
  it.each([
    [3889, '39 %'], // Coca-Cola: 38,89
    [3850, '39 %'], // mitad exacta sube
    [3849, '38 %'],
    [150, '2 %'], // 1,5 → 2
    [-150, '-2 %'], // -1,5 → -2 (lejos de cero)
    [-3850, '-39 %'],
    [0, '0 %'],
    [49, '0 %'],
    [50, '1 %'],
    [-50, '-1 %'],
    [-49, '0 %'], // redondea a 0: sin signo menos
    [-10_000, '-100 %'],
    [null, '—'],
  ])('%s pb → %s', (pb, texto) => {
    expect(textoGanancia(pb as number | null)).toBe(texto)
  })
})

// RF-93 CP-79 P5: el alta copia precio y costo solo de un grupo existente que ya tiene productos con precio.
describe('alTomaPrecioDelGrupo', () => {
  const base = { id: 7, nombre: 'Coca-Cola 1,5 L', cantidadProductos: 3, precioCentavos: 250_000, costoCentavos: 185_000 }
  it('grupo existente con precio: toma el del grupo', () => {
    expect(alTomaPrecioDelGrupo(base)).toBe(true)
  })
  it('grupo existente vacío (sin precio): deja lo tipeado', () => {
    expect(alTomaPrecioDelGrupo({ ...base, cantidadProductos: 0, precioCentavos: null, costoCentavos: null })).toBe(false)
  })
  it('grupo nuevo (id null): deja lo tipeado, aunque traiga precio', () => {
    expect(alTomaPrecioDelGrupo({ ...base, id: null })).toBe(false)
  })
  it('sin grupo: no toma nada', () => {
    expect(alTomaPrecioDelGrupo(null)).toBe(false)
  })
  it('grupo con precio 0 es un precio: lo toma', () => {
    expect(alTomaPrecioDelGrupo({ ...base, precioCentavos: 0 })).toBe(true)
  })
})
