// RF-75, RN-26, CP-92 (propuesta 0132): el aviso de «Hoy» de la comisión distinta de la cargada.
import { describe, expect, it } from 'vitest'
import { accionDeAviso, partirAvisoHoy } from './hoyVista'
import type { Aviso } from './saludApi'

const aviso = (datos: Record<string, unknown>): Aviso => ({
  codigo: 'COMISION_DISTINTA',
  nivel: 'advertencia',
  texto: 'En QR te cobran 1,2 % y tenés cargado 0,8 %. Cuenta Almacén MP.',
  datos,
})

describe('aviso de comisión distinta de la cargada', () => {
  it('va para tener en cuenta, con la cuenta en el renglón de abajo', () => {
    expect(partirAvisoHoy(aviso({ cuenta_id: 7, cuenta: 'Almacén MP' }))).toMatchObject({
      grupo: 'tener-en-cuenta',
      titulo: 'En QR te cobran 1,2 % y tenés cargado 0,8 %.',
      detalle: 'Cuenta Almacén MP.',
    })
  })
  it('sin el nombre de la cuenta deja la frase entera', () => {
    expect(partirAvisoHoy(aviso({}))).toMatchObject({ titulo: 'En QR te cobran 1,2 % y tenés cargado 0,8 %. Cuenta Almacén MP.', detalle: '' })
  })
  it('el botón lleva a las comisiones de esa cuenta; sin el dato, a Cuentas de cobro', () => {
    expect(accionDeAviso('COMISION_DISTINTA', { cuenta_id: 7 })).toEqual({ rotulo: 'Ir a Comisiones', href: '#/configuracion/cuentas-de-cobro/7/comisiones' })
    expect(accionDeAviso('COMISION_DISTINTA')).toEqual({ rotulo: 'Ir a Cuentas de cobro', href: '#/configuracion/cuentas-de-cobro' })
  })
})
