// T-NUE-161, tanda 3: «Así sale el cupón». RF-100, RN-32, CP-140. Láminas P-Cupon-sorteo-{80mm,gratis-80mm,
// reimpresion-80mm,cinco-sin-qr-80mm}; filas 71 y 72.
//
// Módulo que asumen estas pruebas, `lib/sorteosCupon.ts` (puro):
//   renglonesNombre(nombre, columnas = 21): string[]          // en mayúsculas, parte por palabra, dos renglones como mucho
//   filasNumeros(numeros: number[]): string[][]               // 3 por renglón; 2 si alguno tiene 5 cifras
//   vistaCupon({comercio, nombre, fechaSorteo, premio:{nombre,cantidadMilesimas}[], numeros, ticket: number|null,
//       cuando: string (UTC), retiraHasta, enlace: string|null, reimpresion}):
//     {reimpresion, comercio, nombre: string[], sortea, premio: string[], tituloNumeros, numeros: string[][], origen,
//      qr: string|null, grupo: string[], retiro: string[], legal}
//   cuponDeMuestra(form: FormSorteo, comercio): lo mismo, con los números y el ticket de muestra de la lámina
import { describe, expect, it } from 'vitest'
import { FICHA_WIRE, PREMIO_WIRE } from './fixtures/sorteo'
import { mapearFicha } from './sorteosApi'
import { cuponDeMuestra, filasNumeros, renglonesNombre, vistaCupon } from './sorteosCupon'
import { formDesdeSorteo } from './sorteosVista'

const datos = (p: Record<string, unknown> = {}) => ({
  comercio: 'El Molino',
  nombre: 'Canasta de Reyes',
  fechaSorteo: '2027-01-06',
  premio: PREMIO_WIRE.map((x) => ({ nombre: x.nombre, cantidadMilesimas: x.cantidad_milesimas })),
  numeros: [212, 213, 214],
  ticket: 4871 as number | null,
  cuando: '2027-01-02T15:14:00Z',
  retiraHasta: '2027-01-13',
  enlace: 'https://chat.whatsapp.com/AbCd1234' as string | null,
  reimpresion: false,
  ...p,
})

describe('RF-100: el cupón como sale', () => {
  it('compra con tres números y QR', () => {
    expect(vistaCupon(datos())).toEqual({
      reimpresion: false,
      comercio: 'EL MOLINO',
      nombre: ['CANASTA DE REYES'],
      sortea: 'Se sortea el miércoles 06/01/2027',
      premio: ['1 Fernet Branca 750 ml', '2 Coca-Cola 2,25 L', '1 Pan dulce Arcor 500 g', '1 Sidra Real 720 ml'],
      tituloNumeros: 'TUS NÚMEROS',
      numeros: [['0212', '0213', '0214']],
      origen: 'Ticket 004871 · 02/01/2027 12:14',
      qr: 'https://chat.whatsapp.com/AbCd1234',
      grupo: ['Entrá al grupo de WhatsApp:', 'ofertas y el número ganador'],
      retiro: ['El premio se retira hasta el 13/01/2027', 'con este cupón.'],
      legal: 'SIN OBLIGACIÓN DE COMPRA',
    })
  })

  it('cupón gratis: un número, «TU NÚMERO»', () => {
    const c = vistaCupon(datos({ numeros: [211], ticket: null, cuando: '2027-01-02T14:52:00Z' }))
    expect(c).toMatchObject({ tituloNumeros: 'TU NÚMERO', numeros: [['0211']], origen: 'Cupón gratis · 02/01/2027 11:52' })
  })

  it('la reimpresión va marcada', () => {
    expect(vistaCupon(datos({ reimpresion: true, numeros: [205], ticket: 4861 })).reimpresion).toBe(true)
  })

  it('con el enlace de un canal dice «canal» (propuesta 0197)', () => {
    const c = vistaCupon(datos({ enlace: 'https://whatsapp.com/channel/AbCd1234' }))
    expect(c.grupo).toEqual(['Entrá al canal de WhatsApp:', 'ofertas y el número ganador'])
  })

  it('sin enlace no van el QR ni las dos frases del grupo', () => {
    const c = vistaCupon(datos({ enlace: null }))
    expect(c.qr).toBeNull()
    expect(c.grupo).toEqual([])
    expect(c.retiro).toHaveLength(2)
  })

  it('el nombre largo parte por palabra en dos renglones de 21', () => {
    expect(renglonesNombre('Canasta de Reyes y de Año Nuevo')).toEqual(['CANASTA DE REYES Y DE', 'AÑO NUEVO'])
    expect(renglonesNombre('Canasta de Reyes')).toEqual(['CANASTA DE REYES'])
    const largo = renglonesNombre('Gran sorteo aniversario del almacén y la fiambrería de la esquina')
    expect(largo).toHaveLength(2)
    for (const r of largo) expect(r.length).toBeLessThanOrEqual(21)
  })

  it('tres números por renglón; cinco quedan 3 y 2; con 5 cifras van de a dos', () => {
    expect(filasNumeros([206, 207, 208, 209, 210])).toEqual([
      ['0206', '0207', '0208'],
      ['0209', '0210'],
    ])
    expect(filasNumeros([9999, 10000, 10001])).toEqual([['9999', '10000'], ['10001']])
  })

  it('la vista del formulario usa lo escrito y calcula el plazo desde el día del sorteo', () => {
    const c = cuponDeMuestra(formDesdeSorteo(mapearFicha(FICHA_WIRE)), 'El Molino')
    expect(c).toMatchObject({
      nombre: ['CANASTA DE REYES'],
      sortea: 'Se sortea el miércoles 06/01/2027',
      tituloNumeros: 'TUS NÚMEROS',
      numeros: [['0212', '0213', '0214']],
      qr: 'https://chat.whatsapp.com/AbCd1234',
    })
    expect(c.retiro[0]).toBe('El premio se retira hasta el 13/01/2027')
    expect(c.premio[1]).toBe('2 Coca-Cola 2,25 L')
  })
})
