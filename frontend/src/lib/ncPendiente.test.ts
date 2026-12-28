// RF-33 RN-21 ADR 0044 (auditoría 2026-12-26, B-002/F-002): una Nota de Crédito pedida cuya respuesta se perdió no se
// repite al reabrir la ventana ni al recargar la página. La clave del pedido se guarda fuera de la memoria, atada a la
// factura y a los datos enviados, sin el PIN.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import {
  borrarNcPendiente,
  claveDelEnvio,
  guardarNcPendiente,
  leerNcPendiente,
  PREFIJO_NC_PENDIENTE,
  pendienteTras,
  quedaPendienteTras,
  repiteElPendiente,
  restaurarNcPendiente,
  VIGENCIA_NC_PENDIENTE_MS,
  type AlmacenNc,
} from './ncPendiente'

function almacen(): AlmacenNc & { datos: Map<string, string> } {
  const datos = new Map<string, string>()
  return {
    datos,
    getItem: (k) => datos.get(k) ?? null,
    setItem: (k, v) => void datos.set(k, v),
    removeItem: (k) => void datos.delete(k),
  }
}

const AHORA = new Date('2026-12-26T15:00:00Z')

describe('guardar y leer', () => {
  it('guarda el pedido de esa factura sin el PIN y lo devuelve igual', () => {
    const a = almacen()
    guardarNcPendiente(7, { clave: 'c-1', montoCentavos: 150_000, motivo: 'Precio mal cargado' }, AHORA, a)
    expect(leerNcPendiente(7, AHORA, a)).toEqual({ clave: 'c-1', montoCentavos: 150_000, motivo: 'Precio mal cargado', creadoEn: '2026-12-26T15:00:00.000Z' })
    expect(leerNcPendiente(8, AHORA, a)).toBeNull()
    expect([...a.datos.keys()]).toEqual([`${PREFIJO_NC_PENDIENTE}7`])
    expect(a.datos.get(`${PREFIJO_NC_PENDIENTE}7`)).not.toContain('pin')
  })

  it('«Todo lo que queda» sin importe se guarda como null', () => {
    const a = almacen()
    guardarNcPendiente(7, { clave: 'c-1', montoCentavos: null, motivo: 'x' }, AHORA, a)
    expect(leerNcPendiente(7, AHORA, a)?.montoCentavos).toBeNull()
  })

  it('repetir el mismo pedido conserva cuándo se hizo por primera vez', () => {
    const a = almacen()
    guardarNcPendiente(7, { clave: 'c-1', montoCentavos: 100, motivo: 'x' }, AHORA, a)
    guardarNcPendiente(7, { clave: 'c-1', montoCentavos: 100, motivo: 'x' }, new Date(AHORA.getTime() + 60_000), a)
    expect(leerNcPendiente(7, AHORA, a)?.creadoEn).toBe('2026-12-26T15:00:00.000Z')
    guardarNcPendiente(7, { clave: 'c-2', montoCentavos: 200, motivo: 'y' }, new Date(AHORA.getTime() + 120_000), a)
    expect(leerNcPendiente(7, AHORA, a)).toMatchObject({ clave: 'c-2', creadoEn: '2026-12-26T15:02:00.000Z' })
  })

  it('pasado un día ya no vale y se borra', () => {
    const a = almacen()
    guardarNcPendiente(7, { clave: 'c-1', montoCentavos: 100, motivo: 'x' }, AHORA, a)
    expect(leerNcPendiente(7, new Date(AHORA.getTime() + VIGENCIA_NC_PENDIENTE_MS - 1), a)).not.toBeNull()
    expect(leerNcPendiente(7, new Date(AHORA.getTime() + VIGENCIA_NC_PENDIENTE_MS + 1), a)).toBeNull()
    expect(a.datos.size).toBe(0)
  })

  it('algo roto o con otra forma se ignora y se borra', () => {
    const a = almacen()
    for (const roto of ['{', '[]', '{"clave":"","montoCentavos":1,"motivo":"x","creadoEn":"2026-12-26T15:00:00.000Z"}', '{"clave":"c","montoCentavos":"1","motivo":"x","creadoEn":"2026-12-26T15:00:00.000Z"}', '{"clave":"c","montoCentavos":1,"motivo":"x","creadoEn":"ayer"}']) {
      a.datos.set(`${PREFIJO_NC_PENDIENTE}7`, roto)
      expect(leerNcPendiente(7, AHORA, a)).toBeNull()
      expect(a.datos.size).toBe(0)
    }
  })

  it('borrar saca solo el de esa factura', () => {
    const a = almacen()
    guardarNcPendiente(7, { clave: 'c-1', montoCentavos: 100, motivo: 'x' }, AHORA, a)
    guardarNcPendiente(8, { clave: 'c-2', montoCentavos: 100, motivo: 'x' }, AHORA, a)
    borrarNcPendiente(7, a)
    expect(leerNcPendiente(7, AHORA, a)).toBeNull()
    expect(leerNcPendiente(8, AHORA, a)?.clave).toBe('c-2')
  })

  it('sin almacén (o si falla) no rompe: no guarda y no lee', () => {
    const roto: AlmacenNc = {
      getItem: () => { throw new Error('x') },
      setItem: () => { throw new Error('x') },
      removeItem: () => { throw new Error('x') },
    }
    expect(() => guardarNcPendiente(7, { clave: 'c', montoCentavos: 1, motivo: 'x' }, AHORA, roto)).not.toThrow()
    expect(leerNcPendiente(7, AHORA, roto)).toBeNull()
    expect(() => borrarNcPendiente(7, roto)).not.toThrow()
    expect(leerNcPendiente(7, AHORA, null)).toBeNull()
  })
})

describe('claveDelEnvio', () => {
  const guardada = { clave: 'c-1', montoCentavos: 150_000, motivo: 'Precio mal cargado', creadoEn: '2026-12-26T15:00:00.000Z' }

  it('con los mismos datos va la clave guardada: el backend reconoce la repetición', () => {
    expect(claveDelEnvio(guardada, { montoCentavos: 150_000, motivo: '  Precio mal cargado ' }, 'nueva')).toBe('c-1')
  })

  it('con otro importe, otro motivo o sin nada guardado va la clave nueva', () => {
    expect(claveDelEnvio(guardada, { montoCentavos: 150_001, motivo: 'Precio mal cargado' }, 'nueva')).toBe('nueva')
    expect(claveDelEnvio(guardada, { montoCentavos: null, motivo: 'Precio mal cargado' }, 'nueva')).toBe('nueva')
    expect(claveDelEnvio(guardada, { montoCentavos: 150_000, motivo: 'Otro' }, 'nueva')).toBe('nueva')
    expect(claveDelEnvio(null, { montoCentavos: 150_000, motivo: 'Precio mal cargado' }, 'nueva')).toBe('nueva')
  })
})

describe('quedaPendienteTras', () => {
  it('sin respuesta, con un error del servidor o con algo raro, no se sabe: queda', () => {
    expect(quedaPendienteTras(new ErrorApi('sin_conexion', 'x', 0), false)).toBe(true)
    expect(quedaPendienteTras(new ErrorApi('error_interno', 'x', 500), false)).toBe(true)
    expect(quedaPendienteTras(new ErrorApi('error_interno', 'x', 200), false)).toBe(true)
    expect(quedaPendienteTras(new ErrorApi('x', 'x', 408), false)).toBe(true)
    expect(quedaPendienteTras(new Error('x'), false)).toBe(true)
  })

  it('un rechazo claro dice que no se hizo: se borra', () => {
    expect(quedaPendienteTras(new ErrorApi('nc_pendiente', 'x', 409), false)).toBe(false)
    expect(quedaPendienteTras(new ErrorApi('datos_invalidos', 'x', 400), true)).toBe(false)
    expect(quedaPendienteTras(new ErrorApi('no_existe', 'x', 404), true)).toBe(false)
  })

  it('un PIN malo o sin permiso no dice nada del intento anterior', () => {
    for (const e of [new ErrorApi('pin_incorrecto', 'x', 403), new ErrorApi('pin_bloqueado', 'x', 429), new ErrorApi('sin_sesion', 'x', 401), new ErrorApi('sin_permiso', 'x', 403)]) {
      expect(quedaPendienteTras(e, true)).toBe(true) // había un intento sin respuesta: sigue sin saberse
      expect(quedaPendienteTras(e, false)).toBe(false) // no había: este intento seguro no hizo nada
    }
  })
})

// Revisión de pagos (Tanda 3): lo que queda guardado después de un error, cuando ya había un pedido sin respuesta.
describe('pendienteTras', () => {
  const anterior = { clave: 'k-anterior', montoCentavos: 1_500_000, motivo: 'Precio mal cargado', creadoEn: '2026-12-26T12:00:00.000Z' }
  const otra = { clave: 'k-otra', montoCentavos: 1_500_000, motivo: 'Otro motivo', creadoEn: '2026-12-26T12:05:00.000Z' }
  const misma = { ...anterior }
  const pinMalo = new ErrorApi('pin_incorrecto', 'x', 403)
  const rechazo = new ErrorApi('nc_supera_saldo', 'x', 409)
  const corte = new ErrorApi('sin_conexion', 'x', 0)

  it('sin respuesta queda el último pedido', () => {
    expect(pendienteTras(anterior, otra, corte)).toEqual(otra)
    expect(pendienteTras(null, otra, corte)).toEqual(otra)
    expect(pendienteTras(anterior, misma, new ErrorApi('error_interno', 'x', 500))).toEqual(misma)
  })

  it('un PIN mal puesto con otros datos no borra el pedido anterior sin respuesta', () => {
    expect(pendienteTras(anterior, otra, pinMalo)).toEqual(anterior)
    expect(pendienteTras(anterior, misma, pinMalo)).toEqual(anterior)
    expect(pendienteTras(null, otra, pinMalo)).toBeNull()
  })

  it('un rechazo claro de otros datos tampoco dice nada del pedido anterior', () => {
    expect(pendienteTras(anterior, otra, rechazo)).toEqual(anterior)
  })

  it('un rechazo claro del mismo pedido dice que no salió: se borra', () => {
    expect(pendienteTras(anterior, misma, rechazo)).toBeNull()
    expect(pendienteTras(null, otra, rechazo)).toBeNull()
  })
})

describe('repiteElPendiente y restaurarNcPendiente', () => {
  const guardada = { clave: 'k', montoCentavos: 1_500_000, motivo: 'Precio mal cargado', creadoEn: '2026-12-26T12:00:00.000Z' }

  // Factura de $20.000, nota de $15.000 que sí salió: quedan $5.000, pero repetir el mismo pedido no supera nada.
  it('lo mismo que quedó sin respuesta se repite, aunque el importe ya no entre en lo que queda', () => {
    expect(repiteElPendiente(guardada, { montoCentavos: 1_500_000, motivo: ' Precio mal cargado ' })).toBe(true)
    expect(repiteElPendiente(guardada, { montoCentavos: 500_000, motivo: 'Precio mal cargado' })).toBe(false)
    expect(repiteElPendiente(guardada, { montoCentavos: 1_500_000, motivo: 'Otro' })).toBe(false)
    expect(repiteElPendiente(null, { montoCentavos: 1_500_000, motivo: 'Precio mal cargado' })).toBe(false)
  })

  it('restaurar deja el pedido como estaba, con su fecha', () => {
    const a = almacen()
    guardarNcPendiente(7, { clave: 'k-otra', montoCentavos: 1, motivo: 'x' }, new Date('2026-12-26T12:05:00.000Z'), a)
    restaurarNcPendiente(7, guardada, a)
    expect(leerNcPendiente(7, new Date('2026-12-26T12:06:00.000Z'), a)).toEqual(guardada)
  })
})
