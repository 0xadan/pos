// Cola ordenada de lecturas del lector: RN-15 (cada lectura en Escaneo o
// Búsqueda se agrega al ticket), RNF-01 (una lectura nunca espera a que el
// cajero repita: se encola) y hueco 11 del análisis (si llega una lectura
// mientras otra espera respuesta del backend, se encola y se procesa en
// orden; hoy CajaPC la descartaba). Tope 20 para no acumular sin límite.
// Promesas controladas a mano, sin esperas ni reloj real. Plan T-PC1-11,
// "CajaPC" y "Plan de pruebas". T-PC1-11.
//
// Contrato que asumen estas pruebas (frontend/src/lib/colaSerial.ts):
//
//   export const TOPE_COLA = 20
//   export interface ColaSerial<T> {
//     encolar(v: T): boolean        // false (y no la agrega) si ya hay TOPE pendientes
//     readonly pendientes: number   // en proceso + esperando
//     esperar(): Promise<void>      // se resuelve cuando no queda nada pendiente
//   }
//   export function crearColaSerial<T>(procesar: (v: T) => Promise<unknown>, op?: { tope?: number }): ColaSerial<T>
//
// Reglas: procesa de a uno y en el orden de llegada; un error en procesar no
// frena la cola (sigue con la siguiente) ni se propaga a encolar.
import { describe, expect, it } from 'vitest'
import { TOPE_COLA, crearColaSerial } from './colaSerial'

interface Diferido {
  resolver(): void
  rechazar(e: Error): void
  promesa: Promise<void>
}

function diferido(): Diferido {
  let resolver!: () => void
  let rechazar!: (e: Error) => void
  const promesa = new Promise<void>((res, rej) => {
    resolver = res
    rechazar = rej
  })
  return { resolver, rechazar, promesa }
}

/** Deja correr las microtareas pendientes. */
async function vaciarMicrotareas(): Promise<void> {
  for (let i = 0; i < 10; i++) await Promise.resolve()
}

function colaControlada() {
  const empezados: string[] = []
  const diferidos = new Map<string, Diferido>()
  const cola = crearColaSerial<string>((v) => {
    empezados.push(v)
    const d = diferido()
    diferidos.set(v, d)
    return d.promesa
  })
  return { cola, empezados, diferidos }
}

describe('colaSerial (hueco 11)', () => {
  it('el tope es 20', () => {
    expect(TOPE_COLA).toBe(20)
  })

  it('procesa de a uno y en orden', async () => {
    const { cola, empezados, diferidos } = colaControlada()
    expect(cola.encolar('A')).toBe(true)
    expect(cola.encolar('B')).toBe(true)
    expect(cola.encolar('C')).toBe(true)
    await vaciarMicrotareas()
    expect(empezados).toEqual(['A'])
    expect(cola.pendientes).toBe(3)

    diferidos.get('A')!.resolver()
    await vaciarMicrotareas()
    expect(empezados).toEqual(['A', 'B'])
    expect(cola.pendientes).toBe(2)

    diferidos.get('B')!.resolver()
    await vaciarMicrotareas()
    diferidos.get('C')!.resolver()
    await cola.esperar()
    expect(empezados).toEqual(['A', 'B', 'C'])
    expect(cola.pendientes).toBe(0)
  })

  it('lo que llega con un envío en curso no se pierde', async () => {
    const { cola, empezados, diferidos } = colaControlada()
    cola.encolar('7790895000997')
    await vaciarMicrotareas()
    // Mientras la primera espera respuesta llegan dos lecturas más.
    cola.encolar('7790895000998')
    cola.encolar('7790895000999')
    diferidos.get('7790895000997')!.resolver()
    await vaciarMicrotareas()
    diferidos.get('7790895000998')!.resolver()
    await vaciarMicrotareas()
    diferidos.get('7790895000999')!.resolver()
    await cola.esperar()
    expect(empezados).toEqual(['7790895000997', '7790895000998', '7790895000999'])
  })

  it('un error no frena la cola', async () => {
    const { cola, empezados, diferidos } = colaControlada()
    cola.encolar('A')
    cola.encolar('B')
    await vaciarMicrotareas()
    diferidos.get('A')!.rechazar(new Error('sin conexión'))
    await vaciarMicrotareas()
    expect(empezados).toEqual(['A', 'B'])
    diferidos.get('B')!.resolver()
    await expect(cola.esperar()).resolves.toBeUndefined()
  })

  it('con 20 pendientes rechaza la siguiente; al liberar, acepta de nuevo', async () => {
    const { cola, diferidos } = colaControlada()
    for (let i = 0; i < TOPE_COLA; i++) expect(cola.encolar(`c${i}`), `c${i}`).toBe(true)
    expect(cola.pendientes).toBe(TOPE_COLA)
    expect(cola.encolar('sobra')).toBe(false)
    expect(cola.pendientes).toBe(TOPE_COLA)

    await vaciarMicrotareas()
    diferidos.get('c0')!.resolver()
    await vaciarMicrotareas()
    expect(cola.pendientes).toBe(TOPE_COLA - 1)
    expect(cola.encolar('otra')).toBe(true)
  })

  it('el tope se puede cambiar', () => {
    const cola = crearColaSerial<number>(() => new Promise(() => {}), { tope: 2 })
    expect(cola.encolar(1)).toBe(true)
    expect(cola.encolar(2)).toBe(true)
    expect(cola.encolar(3)).toBe(false)
  })

  it('esperar() con la cola vacía se resuelve enseguida', async () => {
    const cola = crearColaSerial<number>(async () => {})
    await expect(cola.esperar()).resolves.toBeUndefined()
  })
})
