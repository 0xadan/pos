// T-DIS-06 carril B: presentación de Clientes y de la cuenta del cliente.
// RF-21, RF-44, RF-71, RN-22. Importes en centavos enteros.
import { describe, expect, it } from 'vitest'
import type { Antiguedad, Cliente, Deudor, MovimientoCC } from './clientesApi'
import { formatearPantalla } from './dinero'
import {
  celdaTramo,
  chipCliente,
  paraHacerHoy,
  subCliente,
  clienteIdDeRuta,
  columnasMovimiento,
  fechaHoraCorta,
  filtrarDeudores,
  indicacionPlazo,
  insigniaSaldo,
  insigniaVencidoFila,
  parsearPlazo,
  plazoGeneral,
  resumenClientes,
  resumenCorreccionDeuda,
  validarCorreccionDeuda,
  avisosAnulacion,
  resumenAnulacion,
  textoBloqueoAnulacion,
  validarMotivoAnulacion,
  tarjetasCuenta,
  textoAvisoVencido,
  textoLimite,
  textoVacioDeudores,
  textoMovimiento,
} from './clientesVista'

function cliente(p: Partial<Cliente>): Cliente {
  return {
    id: 1,
    nombre: 'María Gómez',
    telefono: null,
    docNro: null,
    limiteCentavos: 0,
    saldoCentavos: 0,
    estadoDeuda: 'sin_deuda',
    activo: true,
    createdAt: '',
    updatedAt: '',
    deletedAt: null,
    plazoDias: null,
    plazoEfectivoDias: 30,
    antiguedad: null,
    ...p,
  }
}

function mov(p: Partial<MovimientoCC>): MovimientoCC {
  return {
    id: 1,
    clienteId: 1,
    ventaId: null,
    turnoId: null,
    usuarioId: 1,
    tipo: 'CARGO',
    montoCentavos: 0,
    facturado: false,
    nota: null,
    fechaHora: '2026-12-12T16:41:00Z',
    createdAt: '',
    ...p,
  }
}

describe('resumenClientes (3.2: tarjetas sobre GET /api/clientes)', () => {
  it('suma la deuda de los activos y cuenta los que deben', () => {
    const r = resumenClientes([
      cliente({ id: 1, saldoCentavos: 1_250_000 }),
      cliente({ id: 2, saldoCentavos: 320_000 }),
      cliente({ id: 3, saldoCentavos: 0 }),
      cliente({ id: 4, saldoCentavos: 999_999, activo: false }),
      cliente({ id: 5, saldoCentavos: -5_000 }),
    ])
    expect(r).toEqual({ deudaCentavos: 1_570_000, conDeuda: 2, clientes: 4 })
  })
  it('sin clientes, todo en cero', () => {
    expect(resumenClientes([])).toEqual({ deudaCentavos: 0, conDeuda: 0, clientes: 0 })
  })
})

describe('insigniaSaldo (3.6 y decisión 4: «Debe $… · pasó el límite» en rojo)', () => {
  it('al día en verde, con símbolo', () => {
    expect(insigniaSaldo(cliente({}))).toEqual({ tono: 'exito', texto: '✓ Al día' })
  })
  it('deuda dentro del límite en ámbar', () => {
    expect(insigniaSaldo(cliente({ saldoCentavos: 1_250_000, estadoDeuda: 'dentro_limite' }))).toEqual({ tono: 'aviso', texto: 'Debe $12.500' })
  })
  it('límite superado en rojo con texto, no solo color', () => {
    expect(insigniaSaldo(cliente({ saldoCentavos: 6_000_050, estadoDeuda: 'limite_superado' }))).toEqual({
      tono: 'error',
      texto: 'Debe $60.000,50 · pasó el límite',
    })
  })
})

describe('textoLimite (3.7 [REGLA]: 0 es «Sin tope», no «Sin fiado»)', () => {
  it.each([
    [0, 'Sin tope'],
    [5_000_000, '$50.000'],
    [150, '$1,50'],
  ])('%i → %s', (c, t) => expect(textoLimite(c)).toBe(t))
})

describe('tarjetasCuenta (4.2)', () => {
  it('con límite: Debe (ámbar), Límite y Le quedan (verde)', () => {
    expect(tarjetasCuenta(cliente({ saldoCentavos: 1_250_000, limiteCentavos: 5_000_000, estadoDeuda: 'dentro_limite' }))).toEqual([
      { rotulo: 'Debe', cifra: '$12.500', tono: 'aviso' },
      { rotulo: 'Límite de fiado', cifra: '$50.000', tono: 'neutro' },
      { rotulo: 'Le quedan', cifra: '$37.500', tono: 'exito' },
    ])
  })
  it('al día: la primera en blanco con «Al día»', () => {
    expect(tarjetasCuenta(cliente({ limiteCentavos: 5_000_000 }))[0]).toEqual({ rotulo: 'Saldo', cifra: 'Al día', tono: 'neutro' })
  })
  it('sin tope: «Sin tope» y no va la tercera', () => {
    const t = tarjetasCuenta(cliente({ saldoCentavos: 100 }))
    expect(t).toHaveLength(2)
    expect(t[1]).toEqual({ rotulo: 'Límite de fiado', cifra: 'Sin tope', tono: 'neutro' })
  })
  it('pasó el límite: dice por cuánto, en ámbar', () => {
    expect(tarjetasCuenta(cliente({ saldoCentavos: 6_000_000, limiteCentavos: 5_000_000, estadoDeuda: 'limite_superado' }))[2]).toEqual({
      rotulo: 'Pasó el límite por',
      cifra: '$10.000',
      tono: 'aviso',
    })
  })
  it('justo en el límite: le quedan $0, sin verde', () => {
    expect(tarjetasCuenta(cliente({ saldoCentavos: 5_000_000, limiteCentavos: 5_000_000 }))[2]).toEqual({ rotulo: 'Le quedan', cifra: '$0', tono: 'neutro' })
  })
  it('saldo a favor: verde', () => {
    expect(tarjetasCuenta(cliente({ saldoCentavos: -50_000 }))[0]).toEqual({ rotulo: 'A favor', cifra: '$500', tono: 'exito' })
  })
})

describe('movimientos (4.6 y 4.7)', () => {
  it('cargo con ticket del backend: «Compra · venta 1.284»', () => {
    expect(textoMovimiento(mov({ tipo: 'CARGO', ventaId: 40, ventaNumeroTicket: 1284 }))).toBe('Compra · venta 1.284')
  })
  it('cargo sin número de ticket: la venta', () => {
    expect(textoMovimiento(mov({ tipo: 'CARGO', ventaId: 2, ventaNumeroTicket: null }))).toBe('Compra · venta 2')
  })
  it('pago, saldo inicial y ajuste conservan la nota', () => {
    expect(textoMovimiento(mov({ tipo: 'PAGO' }))).toBe('Pagó')
    expect(textoMovimiento(mov({ tipo: 'PAGO', nota: 'a cuenta' }))).toBe('Pagó · a cuenta')
    expect(textoMovimiento(mov({ tipo: 'SALDO_INICIAL' }))).toBe('Deuda inicial')
    expect(textoMovimiento(mov({ tipo: 'AJUSTE', nota: 'devolución' }))).toBe('Ajuste · devolución')
  })
  // RF-21, propuesta 0123: el AJUSTE que corrige la deuda inicial se distingue de cualquier otro.
  it('la corrección de la deuda inicial lleva su nombre y el motivo', () => {
    const correccionDeudaInicial = { anteriorCentavos: 5_000_000, nuevaCentavos: 500_000 }
    expect(textoMovimiento(mov({ tipo: 'AJUSTE', montoCentavos: -4_500_000, nota: 'Error al pasar el cuaderno', correccionDeudaInicial }))).toBe('Corrección de la deuda inicial · Error al pasar el cuaderno')
    expect(textoMovimiento(mov({ tipo: 'AJUSTE', nota: 'otro', correccionDeudaInicial: null }))).toBe('Ajuste · otro')
  })
  it('columnas Compra / Pago / Saldo según el signo y el saldo del backend', () => {
    expect(columnasMovimiento(mov({ montoCentavos: 420_000, saldoDespuesCentavos: 1_250_000 }))).toEqual({
      compra: '$4.200',
      pago: '',
      saldo: '$12.500',
    })
    expect(columnasMovimiento(mov({ tipo: 'PAGO', montoCentavos: -500_000, saldoDespuesCentavos: 830_000 }))).toEqual({
      compra: '',
      pago: '$5.000',
      saldo: '$8.300',
    })
    expect(columnasMovimiento(mov({ montoCentavos: 100 })).saldo).toBe('')
  })
  it('fecha corta en hora de Buenos Aires (4.8)', () => {
    expect(fechaHoraCorta('2026-12-12T16:41:00Z')).toBe('12/12 13:41')
    expect(fechaHoraCorta('2026-12-13T01:05:00Z')).toBe('12/12 22:05')
    expect(fechaHoraCorta('2026-12-08T13:12:00Z')).toBe('08/12 10:12')
    expect(fechaHoraCorta('no es fecha')).toBe('no es fecha')
  })
})

describe('deudores', () => {
  const d = (nombre: string, telefono: string | null, docNro: string | null = null): Deudor => ({
    cliente: cliente({ nombre, telefono, docNro, saldoCentavos: 100 }),
    ultimoMovimiento: '2026-12-12T16:41:00Z',
    diasDeuda: 3,
  })
  it('filtra por nombre, teléfono o DNI sin distinguir acentos ni mayúsculas', () => {
    const lista = [d('María Gómez', '11 5555-1234'), d('Rosa Pérez', null, '30111222')]
    expect(filtrarDeudores(lista, 'maria').map((x) => x.cliente.nombre)).toEqual(['María Gómez'])
    expect(filtrarDeudores(lista, '5555').map((x) => x.cliente.nombre)).toEqual(['María Gómez'])
    expect(filtrarDeudores(lista, '30111').map((x) => x.cliente.nombre)).toEqual(['Rosa Pérez'])
    expect(filtrarDeudores(lista, '  ')).toHaveLength(2)
  })
})

describe('clienteIdDeRuta (#/clientes/<id>)', () => {
  it.each([
    [[], null],
    [['12'], 12],
    [['0'], null],
    [['abc'], null],
    [['12x'], null],
  ])('%j → %s', (partes, id) => expect(clienteIdDeRuta(partes as string[])).toBe(id))
})

// HU-07 @PC-4, CP-62, RF-86 (T-PC4-07): antigüedad y plazo en la lista de deudores, el aviso y el modal.
describe('antigüedad de la deuda (CP-62)', () => {
  const ant = (t0: number, t31: number, t61: number, vencido: number): Antiguedad => ({
    tramo0a30Centavos: t0,
    tramo31a60Centavos: t31,
    tramoMas60Centavos: t61,
    vencidoCentavos: vencido,
    diasDeudaMasVieja: 40,
    deudaMasViejaDesde: '2026-11-01T12:00:00.000Z',
  })
  const juan = cliente({ nombre: 'Juan Pérez', saldoCentavos: 600_000, antiguedad: ant(300_000, 300_000, 0, 300_000) })

  it('la fila de Juan da $6.000, $3.000, $3.000, —, ! $3.000', () => {
    const a = juan.antiguedad as Antiguedad
    expect(formatearPantalla(juan.saldoCentavos)).toBe('$6.000')
    expect(celdaTramo(a.tramo0a30Centavos)).toBe('$3.000')
    expect(celdaTramo(a.tramo31a60Centavos)).toBe('$3.000')
    expect(celdaTramo(a.tramoMas60Centavos)).toBe('—')
    expect(insigniaVencidoFila(a)).toBe('! $3.000')
  })
  it('sin antigüedad (null) las celdas dan —, —, — y no hay insignia', () => {
    expect(celdaTramo(null)).toBe('—')
    expect(insigniaVencidoFila(null)).toBeNull()
  })
  it('vencido 0 no tiene insignia', () => {
    expect(insigniaVencidoFila(ant(600_000, 0, 0, 0))).toBeNull()
  })

  it('textoAvisoVencido: «! Tiene $3.000 vencidos»; null con 0, sin antigüedad o con vencido mayor que el saldo dado', () => {
    expect(textoAvisoVencido(ant(300_000, 300_000, 0, 300_000))).toBe('! Tiene $3.000 vencidos')
    expect(textoAvisoVencido(ant(300_000, 300_000, 0, 300_000), 600_000)).toBe('! Tiene $3.000 vencidos')
    expect(textoAvisoVencido(ant(600_000, 0, 0, 0))).toBeNull()
    expect(textoAvisoVencido(null)).toBeNull()
    expect(textoAvisoVencido(ant(300_000, 300_000, 0, 600_000), 600_000)).toBe('! Tiene $6.000 vencidos')
    expect(textoAvisoVencido(ant(300_000, 300_000, 0, 300_000), 200_000)).toBeNull()
  })

  it('textos de lista vacía', () => {
    expect(textoVacioDeudores(0, '')).toBe('Nadie debe nada.')
    expect(textoVacioDeudores(31, '')).toBe('Nadie debe hace más de 30 días.')
    expect(textoVacioDeudores(61, '')).toBe('Nadie debe hace más de 60 días.')
    expect(textoVacioDeudores(0, 'zzz')).toBe('Ningún deudor coincide con la búsqueda.')
  })
})

describe('plazo de pago (RF-86)', () => {
  it('parsearPlazo: vacío es null y 45 es 45', () => {
    expect(parsearPlazo('')).toEqual({ ok: true, valor: null })
    expect(parsearPlazo('  ')).toEqual({ ok: true, valor: null })
    expect(parsearPlazo('45')).toEqual({ ok: true, valor: 45 })
    expect(parsearPlazo('1')).toEqual({ ok: true, valor: 1 })
    expect(parsearPlazo('365')).toEqual({ ok: true, valor: 365 })
  })
  it.each(['0', '366', '1,5', 'abc', '-3'])('parsearPlazo(%s) da el error del rango', (txt) => {
    expect(parsearPlazo(txt)).toEqual({ ok: false, error: 'El plazo de pago tiene que estar entre 1 y 365 días.' })
  })
  it('indicacionPlazo: «30 (general)» y «General» sin dato', () => {
    expect(indicacionPlazo(30)).toBe('30 (general)')
    expect(indicacionPlazo(null)).toBe('General')
  })
  it('plazoGeneral toma el plazo efectivo de un cliente sin plazo propio; null si no hay', () => {
    expect(plazoGeneral([cliente({ plazoDias: 45, plazoEfectivoDias: 45 }), cliente({ plazoDias: null, plazoEfectivoDias: 30 })])).toBe(30)
    expect(plazoGeneral([cliente({ plazoDias: 45, plazoEfectivoDias: 45 })])).toBeNull()
    expect(plazoGeneral([])).toBeNull()
  })
})

describe('lista con panel (lienzo 00f4)', () => {
  const base = { id: 1, nombre: 'Rosa Gómez', telefono: '11 5555-8811', docNro: null, limiteCentavos: 2_000_000, saldoCentavos: 2_140_000, estadoDeuda: 'limite_superado', activo: true, antiguedad: null } as unknown as Cliente
  it('detalle y chip de la fila', () => {
    expect(subCliente(base, false)).toEqual({ texto: '! Pasó el límite de $20.000', aviso: true })
    expect(subCliente({ ...base, estadoDeuda: 'dentro_limite' }, false).texto).toBe('11 5555-8811')
    expect(subCliente({ ...base, estadoDeuda: 'dentro_limite' }, true).texto).toBe('Nada vencido')
    expect(chipCliente(base)).toEqual({ texto: 'Debe $21.400', debe: true })
    expect(chipCliente({ saldoCentavos: 0 }).texto).toBe('✓ Al día')
  })
  it('«Para hacer hoy» pone primero a los que pasaron el límite', () => {
    const otro = { ...base, id: 2, nombre: 'María', estadoDeuda: 'dentro_limite', saldoCentavos: 1_250_000 } as Cliente
    const h = paraHacerHoy([otro, base])
    expect(h.map((x) => x.clienteId)).toEqual([1, 2])
    expect(h[1].texto).toBe('María debe $12.500 (nada vencido)')
    expect(h[1].boton).toBe('cuenta')
  })
})

// RF-21, RN-01, HU-07, CP-81 (propuesta 0123): lo que se ve antes de guardar.
describe('corregir la deuda inicial', () => {
  const r = (saldoCentavos: number, anterior: number, nueva: number, pagada = 0) => resumenCorreccionDeuda({ nombre: 'Juan', saldoCentavos }, anterior, nueva, pagada)

  it('baja: cuánto se descuenta y cuánto va a deber', () => {
    expect(r(5_000_000, 5_000_000, 500_000)).toEqual({ texto: 'Se descuentan $45.000. Juan va a deber $5.000.', aviso: null })
  })
  it('sube, o se carga por primera vez: se suma a lo que compró', () => {
    expect(r(300_000, 0, 800_000).texto).toBe('Se agregan $8.000. Juan va a deber $11.000.')
  })
  it('queda en cero o a favor', () => {
    expect(r(5_000_000, 5_000_000, 0).texto).toBe('Se descuentan $50.000. Juan va a quedar al día.')
    expect(r(-100_000, 200_000, 100_000).texto).toBe('Se descuentan $1.000. Juan va a quedar con $2.000 a favor.')
  })
  it('ya había pagado más que la deuda corregida: avisa cuánto queda a favor', () => {
    expect(r(4_000_000, 5_000_000, 500_000, 1_000_000)).toEqual({
      texto: 'Se descuentan $45.000. Juan va a quedar con $5.000 a favor.',
      aviso: { titulo: 'Ya pagó $10.000 de esta deuda: le quedan $5.000 a favor.' },
    })
    expect(r(4_000_000, 5_000_000, 1_000_000, 1_000_000).aviso).toBeNull()
  })
  it('con compras sin pagar, lo que queda a favor se descuenta de ellas', () => {
    expect(r(4_800_000, 5_000_000, 500_000, 1_000_000)).toEqual({
      texto: 'Se descuentan $45.000. Juan va a deber $3.000.',
      aviso: { titulo: 'Ya pagó $10.000 de esta deuda: le quedan $5.000 a favor.', texto: 'Se descuentan de lo que compró.' },
    })
  })

  const v = (monto: string, motivo = 'Error', anterior = 5_000_000, fiado = true) => validarCorreccionDeuda(monto, motivo, anterior, fiado)
  it('el monto: puede ser $0, no puede faltar, ser el mismo ni pasar el tope', () => {
    expect(v('5000', '  Error al pasar  ')).toEqual({ ok: true, nuevaCentavos: 500_000, motivo: 'Error al pasar' })
    expect(v('0')).toMatchObject({ ok: true, nuevaCentavos: 0 })
    expect(v('5000,')).toMatchObject({ ok: true, nuevaCentavos: 500_000 })
    expect(v('')).toEqual({ ok: false, campo: 'monto', error: 'Escribí cuánto debía de verdad.' })
    expect(v('50000')).toEqual({ ok: false, campo: 'monto', error: 'Ese es el monto que ya figura.' })
    expect(v('100000000,01')).toEqual({ ok: false, campo: 'monto', error: 'La deuda inicial tiene que estar entre $0 y $100.000.000.' })
  })
  it('el motivo es obligatorio', () => {
    expect(v('5000', '   ')).toEqual({ ok: false, campo: 'motivo', error: 'Escribí el motivo.' })
  })
  it('con el fiado apagado solo se corrige para abajo', () => {
    expect(v('60000', 'Error', 5_000_000, false)).toEqual({ ok: false, campo: 'monto', error: 'Con el fiado apagado solo se puede bajar.' })
    expect(v('5000', 'Error', 5_000_000, false)).toMatchObject({ ok: true })
  })
})

// RF-21, RN-21, RN-22, HU-07, CP-80 (propuesta 0122, ADR 0126).
describe('anular un cobro de cuenta', () => {
  const anulacion = {
    pagoId: 5,
    montoCentavos: 800_000,
    motivo: 'Cliente equivocado',
    usuarioNombre: 'Marta',
    autorizoNombre: 'Dueño',
    fechaHora: '2026-12-25T15:00:00.000Z',
    cobroFechaHora: '2026-12-24T15:00:00.000Z',
  }

  it('el movimiento que lo anula dice qué cobro, por qué y quién; el cobro anulado conserva su texto', () => {
    const ajuste = mov({ tipo: 'AJUSTE', montoCentavos: 800_000, nota: 'Cliente equivocado', anulacion })
    expect(textoMovimiento(ajuste)).toBe('Se anuló el cobro del 24/12 · Cliente equivocado · Marta, con el PIN de Dueño')
    expect(textoMovimiento({ ...ajuste, anulacion: { ...anulacion, usuarioNombre: 'Dueño' } })).toBe('Se anuló el cobro del 24/12 · Cliente equivocado · Dueño')
    expect(textoMovimiento(mov({ tipo: 'PAGO', medio: 'EFECTIVO', montoCentavos: -800_000, anulacion }))).toBe('Pagó · efectivo')
    expect(textoMovimiento(mov({ tipo: 'AJUSTE', nota: 'otro', anulacion: null }))).toBe('Ajuste · otro')
  })

  it('cuánto debe ahora y cuánto va a deber, también con saldo a favor', () => {
    expect(resumenAnulacion(1_200_000, 800_000)).toEqual([
      ['Debe ahora', '$12.000'],
      ['Va a deber', '$20.000'],
    ])
    expect(resumenAnulacion(-300_000, 800_000)).toEqual([
      ['Ahora tiene a favor', '$3.000'],
      ['Va a deber', '$5.000'],
    ])
    expect(resumenAnulacion(-300_000, 100_000)).toEqual([
      ['Ahora tiene a favor', '$3.000'],
      ['Le van a quedar a favor', '$2.000'],
    ])
    expect(resumenAnulacion(-100_000, 100_000)[1]).toEqual(['Va a deber', '$0'])
  })

  it('avisa según el medio y el turno', () => {
    const efectivo = { tono: 'info', titulo: 'La caja va a esperar $8.000 menos.' }
    const cerrado = { tono: 'atencion', titulo: 'Ese cobro es de un turno cerrado.', texto: 'El descuento va a la caja de hoy.' }
    const digital = { tono: 'atencion', titulo: 'Esto no devuelve la plata.', texto: 'Si entró, cargala de nuevo al cliente correcto.' }
    const cobro = (medio: string, turnoCerrado: boolean) => avisosAnulacion(mov({ tipo: 'PAGO', montoCentavos: -800_000, medio, turnoCerrado }))
    expect(cobro('EFECTIVO', false)).toEqual([efectivo])
    expect(cobro('EFECTIVO', true)).toEqual([cerrado, efectivo])
    for (const m of ['TRANSFERENCIA', 'QR', 'TARJETA']) expect(cobro(m, false)).toEqual([digital])
    expect(cobro('TARJETA', true)).toEqual([cerrado, digital])
  })

  it('cada bloqueo de la factura dice qué falta y adónde ir', () => {
    expect(textoBloqueoAnulacion('requiere_nota_credito')).toEqual({ texto: 'Ese cobro tiene factura.', detalle: 'Primero hacé la nota de crédito por el total.', enFacturas: false })
    expect(textoBloqueoAnulacion('nota_credito_en_tramite')?.enFacturas).toBe(false)
    expect(textoBloqueoAnulacion('factura_en_tramite')?.enFacturas).toBe(false)
    for (const c of ['nota_credito_rechazada', 'factura_rechazada', 'transferencia_a_elegir']) expect(textoBloqueoAnulacion(c)?.enFacturas, c).toBe(true)
    // Otro error del servidor no es un bloqueo: se muestra su mensaje.
    expect(textoBloqueoAnulacion('cobro_anulado')).toBeNull()
    expect(textoBloqueoAnulacion(null)).toBeNull()
  })

  it('el motivo es uno de los rápidos o el que se escribe', () => {
    expect(validarMotivoAnulacion(null, '')).toEqual({ ok: false, error: 'Elegí el motivo.' })
    expect(validarMotivoAnulacion('cliente', 'x')).toEqual({ ok: true, motivo: 'Cliente equivocado' })
    expect(validarMotivoAnulacion('monto', '')).toEqual({ ok: true, motivo: 'Monto equivocado' })
    expect(validarMotivoAnulacion('otro', '  ')).toEqual({ ok: false, error: 'Escribí el motivo.' })
    expect(validarMotivoAnulacion('otro', ' lo cargué dos veces ')).toEqual({ ok: true, motivo: 'lo cargué dos veces' })
  })
})

// Revisión de caja de la Tanda 8 (U-025): con fiado sin cliente, Enter abre el buscador. Si ya trae marcada la primera
// fila, tres Enter seguidos le fían al primero de la lista sin haberlo elegido.
describe('filaInicial: qué fila trae marcada el buscador de clientes', () => {
  it('abierto desde el cobro y sin texto, ninguna: hay que elegir', async () => {
    const { filaInicial } = await import('./clientesVista')
    expect(filaInicial({ cantidad: 5, preferida: -1, buscando: false, sinMarcar: true })).toBe(-1)
  })

  it('al escribir se marca la primera, como siempre', async () => {
    const { filaInicial } = await import('./clientesVista')
    expect(filaInicial({ cantidad: 5, preferida: -1, buscando: true, sinMarcar: true })).toBe(0)
  })

  it('con W queda como estaba: la primera, o el cliente que ya tiene el ticket', async () => {
    const { filaInicial } = await import('./clientesVista')
    expect(filaInicial({ cantidad: 5, preferida: -1, buscando: false, sinMarcar: false })).toBe(0)
    expect(filaInicial({ cantidad: 5, preferida: 3, buscando: false, sinMarcar: false })).toBe(3)
    expect(filaInicial({ cantidad: 5, preferida: 3, buscando: false, sinMarcar: true })).toBe(3)
    expect(filaInicial({ cantidad: 0, preferida: -1, buscando: false, sinMarcar: false })).toBe(-1)
  })
})
