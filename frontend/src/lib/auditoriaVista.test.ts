// T-PC6-06 tanda 1: vista pura de la auditoría (RF-46, HU-15): rótulos, opciones, detalle, fecha y paginación.
import { describe, expect, it, vi } from 'vitest'
import type { EntradaAuditoria } from './auditoriaApi'
import {
  ROTULOS_ACCION,
  agregarPagina,
  fechaCorta,
  filaDe,
  itemsDetalle,
  opcionesAccion,
  opcionesUsuario,
  periodoInicial,
  rotuloAccion,
  rotuloClave,
} from './auditoriaVista'

// Los cinco que la lámina I-Auditoria (2026-12-23) nombra distinto van como en la lámina.
const APROBADOS: Record<string, string> = {
  DEVOLUCION_REGISTRADA: 'Devolución',
  DESCUENTO_MANUAL: 'Descuento con autorización',
  RECARGO_MANUAL: 'Recargo',
  CAJON_ABIERTO: 'Cajón abierto sin venta',
  FIADO_SOBRE_LIMITE: 'Fiado sobre el límite',
  COBRO_DIGITAL_MANUAL: 'Cobro a mano',
  TICKET_CANCELADO: 'Ticket cancelado',
  ITEM_BORRADO: 'Ítem borrado',
  RETIRO_CAJA: 'Retiro',
  INGRESO_CAJA: 'Ingreso',
  PAGO_PROVEEDOR: 'Pago a proveedor',
  TURNO_ABIERTO: 'Apertura de turno',
  CIERRE_X: 'Cierre X',
  CIERRE_Z: 'Cierre de turno',
  PRECIO_CAMBIADO: 'Cambio de precios',
  COSTO_CAMBIADO: 'Cambio de costo',
  TICKET_REIMPRESO: 'Reimpresión de ticket',
  CIERRE_REIMPRESO: 'Reimpresión de cierre',
  CONFIGURACION_CAMBIADA: 'Cambio de configuración',
  USUARIO_CREADO: 'Usuario nuevo',
  PIN_RECHAZADO: 'PIN incorrecto',
}

describe('rótulos de acción', () => {
  it('los 21 aprobados por el Dueño, tal cual', () => {
    expect(Object.keys(APROBADOS)).toHaveLength(21)
    for (const [c, r] of Object.entries(APROBADOS)) expect(rotuloAccion(c)).toBe(r)
  })
  it('un código sin rótulo sale con guiones a espacios y mayúscula inicial', () => {
    expect(rotuloAccion('ALGO_NUEVO_RARO')).toBe('Algo nuevo raro')
  })
  it('RF-26 RF-99 RN-30 (T-AND1-04): la vista simple y los borradores del celular tienen rótulo', () => {
    expect(rotuloAccion('USUARIO_VISTA_SIMPLE')).toBe('Vista simple cambiada')
    expect(rotuloAccion('OFERTA_BORRADOR')).toBe('Oferta en borrador')
    expect(rotuloAccion('PEDIDO_BORRADOR')).toBe('Pedido en borrador')
  })
  it('RN-21 (T-AND1-04): el detalle de la vista simple se lee «Antes» y «Después»; el de un borrador, sin claves internas', () => {
    const lineas = (d: Record<string, unknown>) => itemsDetalle(d).map((i) => `${i.rotulo}: ${i.lineas.join(', ')}`)
    expect(lineas({ antes: true, despues: false })).toEqual(['Antes: Sí', 'Después: No'])
    expect(lineas({ accion: 'edicion', titulo: 'Yerba', precio_centavos: 210000 })).toEqual(['Acción: Cambio', 'Título: Yerba', 'Precio: $2.100'])
    expect(lineas({ accion: 'descarte' })).toEqual(['Acción: Descarte'])
    expect(lineas({ rol: 'ENCARGADO' })).toEqual(['Rol: Encargado'])
  })
  it('RF-26 RN-21: el PIN puesto con la frase tiene su nombre (0126)', () => {
    expect(rotuloAccion('PIN_DUENO_RESTABLECIDO')).toBe('PIN del Dueño restablecido con la contraseña de las copias')
  })
  it('RF-93 RN-21: las cinco acciones de grupos de precio tienen rótulo propio', () => {
    const grupos = Object.keys(ROTULOS_ACCION).filter((c) => c.startsWith('GRUPO_PRECIO_'))
    expect(grupos.sort()).toEqual(['GRUPO_PRECIO_BORRADO', 'GRUPO_PRECIO_CREADO', 'GRUPO_PRECIO_PRODUCTO_SACADO', 'GRUPO_PRECIO_PRODUCTO_SUMADO', 'GRUPO_PRECIO_RENOMBRADO'])
    expect(rotuloAccion('GRUPO_PRECIO_PRODUCTO_SUMADO')).toBe('Producto sumado a un grupo')
  })
  it('RN-21: corregir la deuda inicial tiene rótulo propio', () => {
    expect(ROTULOS_ACCION.DEUDA_INICIAL_CORREGIDA).toBe('Deuda inicial corregida')
  })
  it('RN-21: anular un cobro de cuenta tiene rótulo propio (0122)', () => {
    expect(ROTULOS_ACCION.COBRO_CC_ANULADO).toBe('Cobro de cuenta anulado')
  })
  it('RN-21: reimprimir el comprobante de un cobro de cuenta tiene rótulo propio (B-027)', () => {
    expect(rotuloAccion('COBRO_CC_REIMPRESO')).toBe('Reimpresión de comprobante de cobro')
  })
  it('RF-90 RN-21: cambiar el pedido de una compra tiene rótulo propio (0136)', () => {
    expect(ROTULOS_ACCION.COMPRA_PEDIDO_CAMBIADO).toBe('Pedido de la compra cambiado')
  })
  it('RF-23 RN-21: vincular y dar de baja un celular tienen rótulo propio (T-AND1-01)', () => {
    expect(ROTULOS_ACCION.DISPOSITIVO_VINCULADO).toBe('Celular vinculado')
    expect(ROTULOS_ACCION.DISPOSITIVO_REVOCADO).toBe('Celular dado de baja')
  })
  it('el catálogo completo (~45) tiene rótulo propio y sin guiones bajos', () => {
    expect(ROTULOS_ACCION.CUOTAS_DISTINTAS).toBe('Cuotas distintas a las elegidas') // RN-21, T-NUE-131
    expect(Object.keys(ROTULOS_ACCION).length).toBeGreaterThanOrEqual(45)
    for (const r of Object.values(ROTULOS_ACCION)) expect(r).not.toMatch(/_/)
  })
})

describe('opciones de los desplegables', () => {
  it('Acción: Todas primero y el catálogo ordenado por rótulo', () => {
    const o = opcionesAccion({ acciones: ['USUARIO_CREADO', 'CAJON_ABIERTO', 'ITEM_BORRADO', 'INGRESO_CAJA', 'PAGO_PROVEEDOR', 'PIN_RECHAZADO'], usuarios: [] })
    expect(o.map((x) => x.nombre)).toEqual(['Todas', 'Cajón abierto sin venta', 'Ingreso', 'Ítem borrado', 'Pago a proveedor', 'PIN incorrecto', 'Usuario nuevo'])
    expect(o[0].valor).toBe('')
    expect(o[1].valor).toBe('CAJON_ABIERTO')
  })
  it('Usuario: Todos primero, por nombre y «De baja» a los inactivos', () => {
    const o = opcionesUsuario({
      acciones: [],
      usuarios: [
        { id: 3, nombre: 'Marta', rol: 'CAJERO', activo: true },
        { id: 4, nombre: 'Lucas', rol: 'CAJERO', activo: false },
        { id: 1, nombre: 'Dueño', rol: 'DUENO', activo: true },
        { id: 2, nombre: 'Ana', rol: 'CAJERO', activo: true },
      ],
    })
    expect(o.map((x) => x.nombre)).toEqual(['Todos', 'Ana', 'Dueño', 'Lucas', 'Marta'])
    expect(o.find((x) => x.nombre === 'Lucas')).toEqual({ valor: '4', nombre: 'Lucas', baja: true })
    expect(o.find((x) => x.nombre === 'Ana')?.baja).toBeUndefined()
  })
})

describe('fechaCorta (hora argentina)', () => {
  const ahora = new Date('2026-12-28T15:00:00Z')
  it('del RFC 3339 con -03:00', () => {
    expect(fechaCorta('2026-12-16T10:05:03-03:00', ahora)).toBe('16/12 10:05')
    expect(fechaCorta('2026-12-28T10:05:03-03:00', ahora)).toBe('Hoy 10:05')
  })
  it('02:59Z es del día anterior y 03:00Z ya es del nuevo', () => {
    expect(fechaCorta('2026-12-17T02:59:00Z', ahora)).toBe('16/12 23:59')
    expect(fechaCorta('2026-12-17T03:00:00Z', ahora)).toBe('17/12 00:00')
  })
  it('ilegible: tal cual', () => {
    expect(fechaCorta('ayer')).toBe('ayer')
  })
  it('período inicial: últimos 7 días en hora argentina', () => {
    expect(periodoInicial(new Date('2026-12-17T02:59:00Z'))).toEqual({ desde: '2026-12-10', hasta: '2026-12-16' })
    expect(periodoInicial(new Date('2026-12-17T03:00:00Z'))).toEqual({ desde: '2026-12-11', hasta: '2026-12-17' })
  })
})

describe('rotuloClave', () => {
  it('sin sufijos, con acentos de la tabla y regla general', () => {
    expect(rotuloClave('devolucion_id')).toBe('Devolución')
    expect(rotuloClave('venta_id')).toBe('Venta')
    expect(rotuloClave('monto_centavos')).toBe('Monto')
    expect(rotuloClave('sin_nota_credito')).toBe('Factura sin anular')
    expect(rotuloClave('motivo')).toBe('Motivo')
    expect(rotuloClave('precio_anterior')).toBe('Precio anterior')
    expect(rotuloClave('despues')).toBe('Después')
  })
})

describe('itemsDetalle (regla única)', () => {
  const d = (o: Record<string, unknown>) => itemsDetalle(o)
  it('la devolución de HU-15: id, texto, booleano, importe y lista de tramos, en el orden que llega', () => {
    const r = d({
      devolucion_id: 312,
      venta_id: 845,
      tipo: 'VENTA',
      total: false,
      monto_centavos: 120000,
      motivo: 'Vencido',
      tramos: [{ medio: 'EFECTIVO', monto_centavos: 120000, sin_nota_credito: true }],
    })
    // Lienzo 64be (GestControlAuditoria): la devolución se lee en claro, con «Cómo se devolvió la plata».
    expect(r.map((x) => [x.rotulo, x.lineas])).toEqual([
      ['Devolución n.º', ['312']],
      ['De la venta n.º', ['845']],
      ['Qué se devolvió', ['Una parte']],
      ['Factura', ['No se anuló']],
      ['Monto', ['$1.200']],
      ['Motivo', ['Vencido']],
      ['Cómo se devolvió la plata', ['$1.200 en efectivo']],
    ])
    expect(r.map((x) => x.ancho)).toEqual([false, false, false, false, false, false, true])
  })
  it('una lista de textos: un renglón por elemento', () => {
    const r = d({ items: ['Arroz', 'Fideos'] })
    expect(r[0].lineas).toEqual(['Arroz', 'Fideos'])
    expect(r[0].ancho).toBe(true)
  })
  it('lista vacía, nulo y vacío no se muestran', () => {
    expect(d({ a: [], b: null, c: undefined, d: '', e: '  ' })).toEqual([])
  })
  it('cero y false sí se muestran', () => {
    expect(d({ n: 0, ok: false }).map((x) => x.lineas[0])).toEqual(['0', 'No'])
  })
  it('objeto anidado: pares en un renglón, nunca [object Object]', () => {
    const r = d({ antes: { precio_centavos: 5000, activo: true, nota: null } })
    expect(r[0].lineas).toEqual(['Precio: $50 · Activo: Sí'])
    expect(r[0].lineas.join('')).not.toContain('[object')
  })
  it('anidado dentro de anidado tampoco rompe', () => {
    expect(d({ a: { b: { c_centavos: 100 } } })[0].lineas).toEqual(['B: C: $1'])
  })
  it('texto hostil queda como texto (nunca se interpreta)', () => {
    const hostil = '<img src=x onerror=alert(1)>'
    const r = d({ motivo: hostil })
    expect(r[0].lineas).toEqual([hostil])
  })
  it('monto grande sin perder precisión (entero seguro)', () => {
    expect(d({ monto_centavos: 9_007_199_254_740_991 })[0].lineas[0]).toBe('$90.071.992.547.409,91')
  })
  it('un *_centavos que no es entero seguro o es texto sale tal cual, sin romper', () => {
    expect(d({ monto_centavos: 1.5 })[0].lineas[0]).toBe('1.5')
    expect(d({ monto_centavos: '[redactado]' })[0].lineas[0]).toBe('[redactado]')
  })
  it('sin detalle: nada', () => {
    expect(itemsDetalle(null)).toEqual([])
    expect(itemsDetalle(undefined)).toEqual([])
  })
})

function entrada(id: number, extra: Partial<EntradaAuditoria> = {}): EntradaAuditoria {
  return {
    id,
    fechaHora: '2026-12-16T10:05:03-03:00',
    accion: 'RETIRO_CAJA',
    usuario: { id: 2, nombre: 'Ana' },
    autorizante: null,
    dispositivo: { id: 1, nombre: 'Caja PC' },
    entidad: '',
    entidadId: null,
    detalle: {},
    ...extra,
  }
}

describe('filaDe y paginación', () => {
  it('fila: rótulo, «—» sin autorizante y detalle vacío', () => {
    // Reloj fijo: la fecha lleva el año cuando no es la del año en curso.
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date('2026-12-28T15:00:00Z'))
    const fila = filaDe(entrada(1))
    vi.useRealTimers()
    expect(fila).toEqual({ id: 1, fecha: '16/12 10:05', accion: 'Retiro', usuario: 'Ana', autorizo: '—', dispositivo: 'Caja PC', detalle: [] })
  })
  it('autorizante con nombre', () => {
    expect(filaDe(entrada(1, { autorizante: { id: 1, nombre: 'Dueño' } })).autorizo).toBe('Dueño')
  })
  it('nombre vacío (fila huérfana) → «—»', () => {
    expect(filaDe(entrada(1, { usuario: { id: 0, nombre: '' } })).usuario).toBe('—')
  })
  it('agregar una página no repite ids ya cargados y conserva el orden', () => {
    const r = agregarPagina([entrada(5), entrada(4)], [entrada(4), entrada(3), entrada(2)])
    expect(r.map((e) => e.id)).toEqual([5, 4, 3, 2])
  })
})

describe('precio bajo el costo desde el celular (T-AND1-02)', () => {
  it('tiene su nombre', () => {
    expect(rotuloAccion('PRECIO_BAJO_RECHAZADO')).toBe('Precio bajo el costo, no se guardó')
  })
})
