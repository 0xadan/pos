// T-DIS-02 Tanda 3: una sola banda de avisos en la caja, con prioridad. RF-31, RF-39, RF-47, RN-09, RN-15,
// ADR 0028. Ronda 1 de F4: el QR subió a la mayor prioridad.
//
// Contrato (función pura, sin DOM ni stores) que asumen estas pruebas:
//
//   export type TipoAviso = 'qr' | 'cuentaQR' | 'codigo' | 'ticket' | 'impresora' | 'cuenta' | 'cuotas' | 'tope' | 'reimpresion' | 'informativo' | 'nota' | 'retiro'  // T-NUE-130: 'retiro' último
//   export const PRIORIDAD_AVISOS: readonly TipoAviso[]
//     // de mayor a menor: QR > QR de una deuda > error de código > ticket sin cobrar > impresora > cuenta > cuotas > tope > reimpresión > informativos
//   export function prioridadAviso(tipo: TipoAviso): number          // 0 = la más alta
//   export function ordenarAvisos<T extends { tipo: TipoAviso }>(avisos: readonly T[]): T[]
//     // por prioridad; estable (mismo tipo = mismo orden de llegada); no muta la entrada
import { describe, expect, it } from 'vitest'
import { MENSAJE_SIN_CONEXION } from './api'
import { avisosDelSistema, textoFacturasTrabadas, PRIORIDAD_AVISOS, repartoAvisos, avisoConSalida, ordenarAvisos, prioridadAviso, type TipoAviso } from './avisosCaja'

const aviso = (tipo: TipoAviso, id: string = tipo) => ({ tipo, id })

describe('avisosCaja: prioridad de la banda', () => {
  it('el orden es QR > QR de una deuda (T-NUE-124) > error del ticket (U-002) > error de código > ticket sin cobrar > impresora > cuenta (I10) > cuotas distintas (T-NUE-131) > reimpresión > informativos > oferta (U-002) > tope > nota (T-PC4-08, RF-91) > retiro (T-NUE-130, RF-20)', () => {
    expect(PRIORIDAD_AVISOS).toEqual(['qr', 'cuentaQR', 'error', 'codigo', 'ticket', 'impresora', 'cuenta', 'cuotas', 'reimpresion', 'informativo', 'devoluciones', 'oferta', 'tope', 'nota', 'retiro'])
  })

  it('prioridadAviso: 0 es la más alta y crece en el orden de la lista', () => {
    expect(prioridadAviso('qr')).toBe(0)
    PRIORIDAD_AVISOS.forEach((t, i) => expect(prioridadAviso(t)).toBe(i))
  })

  it.each(PRIORIDAD_AVISOS.map((t, i) => [t, PRIORIDAD_AVISOS.slice(i + 1)] as const).filter(([, resto]) => resto.length > 0))(
    '%s gana contra cada tipo de menor prioridad',
    (tipo, menores) => {
      for (const menor of menores) {
        expect(ordenarAvisos([aviso(menor), aviso(tipo)])[0]?.tipo).toBe(tipo)
        expect(ordenarAvisos([aviso(tipo), aviso(menor)])[0]?.tipo).toBe(tipo)
      }
    },
  )

  it('sin avisos no hay banda', () => {
    expect(ordenarAvisos([])).toEqual([])
  })

  it('con todos los avisos activos se ve el del QR (plata cobrada sin ticket)', () => {
    const todos = [...PRIORIDAD_AVISOS].reverse().map((t) => aviso(t))
    expect(ordenarAvisos(todos)[0]?.tipo).toBe('qr')
  })

  it('ordenarAvisos ordena por prioridad, es estable y no muta la entrada', () => {
    const entrada = [aviso('informativo', 'a'), aviso('qr', 'b'), aviso('qr', 'c'), aviso('impresora', 'd'), aviso('informativo', 'e')]
    const copia = entrada.map((a) => ({ ...a }))
    expect(ordenarAvisos(entrada).map((a) => a.id)).toEqual(['b', 'c', 'd', 'a', 'e'])
    expect(entrada).toEqual(copia)
  })
})

describe('avisosCaja: la nota del turno va después de los demás avisos (T-PC4-08, RF-91 CP-72)', () => {
  it.each(['qr', 'codigo', 'impresora', 'tope', 'reimpresion', 'informativo'] as const)('%s tapa a la nota en cualquier orden', (tipo) => {
    expect(ordenarAvisos([aviso('nota'), aviso(tipo)])[0]?.tipo).toBe(tipo)
    expect(ordenarAvisos([aviso(tipo), aviso('nota')])[0]?.tipo).toBe(tipo)
  })
  it('sola, la nota se muestra', () => {
    expect(ordenarAvisos([aviso('nota')])[0]?.tipo).toBe('nota')
  })
})

// Auditoría 2026-12-26, U-005: el encabezado ya dice «Sin conexión con el sistema»; la banda dice qué hacer.
describe('avisoConSalida', () => {
  it('cambia solo el aviso de sin conexión', () => {
    expect(avisoConSalida(MENSAJE_SIN_CONEXION)).toBe('El sistema no responde. Revisá y probá de nuevo.')
    expect(avisoConSalida('Cajón abierto.')).toBe('Cajón abierto.')
    expect(avisoConSalida(null)).toBeNull()
  })
})

// Revisión de caja de la Tanda 8 (U-002): en una sola zona, lo que el cajero acaba de provocar no puede quedar tapado.
describe('repartoAvisos: qué se ve en la zona única', () => {
  const de = (...tipos: TipoAviso[]) => tipos.map((t) => aviso(t))
  const tipos = (r: { visibles: readonly { tipo: TipoAviso }[] }) => r.visibles.map((a) => a.tipo)

  it('el error del ticket y el de código se ven siempre, junto al aviso principal', () => {
    const r = repartoAvisos(de('cuentaQR', 'error'), { haySalud: false, verTodos: false })
    expect(tipos(r)).toEqual(['error', 'cuentaQR'])
    expect(r.ocultos).toBe(0)
    expect(tipos(repartoAvisos(de('qr', 'codigo', 'impresora'), { haySalud: false, verTodos: false }))).toEqual(['codigo', 'qr'])
  })

  it('el código inexistente tapa a los avisos de menor prioridad, como siempre; solo se suma cuando otro le gana', () => {
    const r = repartoAvisos(de('impresora', 'codigo', 'nota'), { haySalud: false, verTodos: false })
    expect(tipos(r)).toEqual(['codigo'])
    expect(r.ocultos).toBe(2)
    expect(r.principal).toBe('codigo')
    expect(tipos(repartoAvisos(de('cuentaQR', 'codigo'), { haySalud: false, verTodos: false }))).toEqual(['codigo', 'cuentaQR'])
  })

  it('del resto se ve uno; los demás se cuentan', () => {
    const r = repartoAvisos(de('retiro', 'oferta', 'devoluciones', 'informativo'), { haySalud: false, verTodos: false })
    expect(tipos(r)).toEqual(['informativo'])
    expect(r.ocultos).toBe(3)
    expect(r.tiposOcultos).toEqual(['devoluciones', 'oferta', 'retiro'])
  })

  it('lo que falta devolver (puede durar días) no tapa la respuesta a lo que se acaba de hacer', () => {
    expect(tipos(repartoAvisos(de('devoluciones', 'informativo'), { haySalud: false, verTodos: false }))).toEqual(['informativo'])
    expect(tipos(repartoAvisos(de('devoluciones', 'reimpresion'), { haySalud: false, verTodos: false }))).toEqual(['reimpresion'])
  })

  it('el aviso del sistema va en la banda solo sin otro aviso (el del retiro queda detrás); si no, se cuenta entre los ocultos', () => {
    expect(repartoAvisos(de(), { haySalud: true, verTodos: false })).toMatchObject({ salud: 'banda', ocultos: 0 })
    const conRetiro = repartoAvisos(de('retiro'), { haySalud: true, verTodos: false })
    expect(conRetiro).toMatchObject({ salud: 'banda', ocultos: 1 })
    expect(tipos(conRetiro)).toEqual([])
    const conOferta = repartoAvisos(de('oferta'), { haySalud: true, verTodos: false })
    expect(conOferta).toMatchObject({ salud: 'oculta', ocultos: 1, saludALaVista: false })
    expect(tipos(conOferta)).toEqual(['oferta'])
    expect(repartoAvisos(de('oferta'), { haySalud: true, verTodos: true })).toMatchObject({ salud: 'oculta', saludALaVista: true })
    // Con un error o un código inexistente a la vista, el aviso del sistema cede y se cuenta.
    expect(repartoAvisos(de('error'), { haySalud: true, verTodos: false })).toMatchObject({ salud: 'oculta', ocultos: 1 })
    expect(repartoAvisos(de('codigo', 'retiro'), { haySalud: true, verTodos: false })).toMatchObject({ salud: 'oculta', ocultos: 2 })
    expect(repartoAvisos(de(), { haySalud: false, verTodos: false }).salud).toBe('nada')
  })

  it('el recordatorio de recategorización (RF-70), que dura semanas, no tapa el aviso del sistema (RF-75): queda detrás', () => {
    const r = repartoAvisos(de('tope', 'retiro'), { haySalud: true, verTodos: false })
    expect(r).toMatchObject({ salud: 'banda', saludALaVista: true, ocultos: 2, tiposOcultos: ['tope', 'retiro'] })
    expect(tipos(r)).toEqual([])
    expect(tipos(repartoAvisos(de('tope'), { haySalud: true, verTodos: true }))).toEqual(['tope'])
    // Sin aviso del sistema, el recordatorio se ve como siempre.
    expect(tipos(repartoAvisos(de('tope', 'retiro'), { haySalud: false, verTodos: false }))).toEqual(['tope'])
  })

  it('con «Ver N avisos más» se ven todos, los que no se tapan primero', () => {
    const r = repartoAvisos(de('retiro', 'qr', 'error'), { haySalud: false, verTodos: true })
    expect(tipos(r)).toEqual(['error', 'qr', 'retiro'])
    expect(r.ocultos).toBe(1)
  })

  it('dice si la oferta está a la vista: recién ahí cuenta como mostrada (RF-84)', () => {
    expect(repartoAvisos(de('oferta'), { haySalud: false, verTodos: false }).ofertaALaVista).toBe(true)
    expect(repartoAvisos(de('oferta', 'impresora'), { haySalud: false, verTodos: false }).ofertaALaVista).toBe(false)
    expect(repartoAvisos(de('oferta', 'impresora'), { haySalud: false, verTodos: true }).ofertaALaVista).toBe(true)
  })
})

// Propuesta 0159-1 (RF-75, RF-20): en plena venta no salen; el aviso del sistema es solo del Dueño.
describe('avisosDelSistema', () => {
  const salud = [{ codigo: 'arca' }]
  it('con el ticket vacío el Dueño ve los dos', () => {
    expect(avisosDelSistema({ rol: 'DUENO', ticketVacio: true, salud, convieneRetiro: true })).toEqual({ salud, convieneRetiro: true })
  })
  it('con el ticket cargado no sale ninguno', () => {
    expect(avisosDelSistema({ rol: 'DUENO', ticketVacio: false, salud, convieneRetiro: true })).toEqual({ salud: [], convieneRetiro: false })
  })
  it('el Cajero (o sin saber quién opera) no ve el aviso del sistema', () => {
    for (const rol of ['CAJERO', null] as const) expect(avisosDelSistema({ rol, ticketVacio: true, salud, convieneRetiro: false }).salud).toEqual([])
  })
  it('la impresora sin respuesta la ve cualquiera, también en plena venta (revisor de caja, Tanda 8.6)', () => {
    const impresora = { codigo: 'IMPRESORA_SIN_RESPUESTA' }
    for (const rol of ['CAJERO', 'DUENO', null] as const)
      expect(avisosDelSistema({ rol, ticketVacio: false, salud: [...salud, impresora], convieneRetiro: false }).salud).toEqual([impresora])
  })
})

// Propuesta 0159-2.
describe('textoFacturasTrabadas', () => {
  it('singular y plural', () => {
    expect(textoFacturasTrabadas(1)).toBe('1 factura trabada')
    expect(textoFacturasTrabadas(2)).toBe('2 facturas trabadas')
  })
})
