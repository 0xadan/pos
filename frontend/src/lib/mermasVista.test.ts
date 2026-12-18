// Mermas y consumo interno: lógica pura de las pantallas (RF-51, CP-15, T-PC5-07). Datos del dibujo Mermas (Almacén).
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import fixture from './fixtures/mermas.json'
import { crearClienteMermas, type BajaMerma, type ResumenMermas } from './mermasApi'
import {
  aplicarTeclaCantidad,
  cantidadMilesimas,
  crearBusquedaBaja,
  crearCargaMermas,
  entradaCantidad,
  filasBajas,
  filasPorProducto,
  formatearCantidadEntrada,
  motivoElegido,
  MOTIVOS_RAPIDOS,
  puedeDarDeBaja,
  resultadosBaja,
  textoBotonBaja,
  textoCantidad,
  textoTipo,
  tarjetasMermas,
  ubicarError,
  type EstadoMermas,
} from './mermasVista'

function baja(o: Partial<BajaMerma>): BajaMerma {
  return {
    id: 1,
    productoId: 10,
    producto: 'Yogur',
    pesable: false,
    tipo: 'MERMA',
    cantidadMilesimas: 3000,
    costoUnitarioCentavos: 85_000,
    costoCentavos: 255_000,
    costoReal: true,
    motivo: 'Vencido',
    usuario: 'Dueño',
    fechaHora: '2026-12-16T12:40:00Z',
    ...o,
  }
}

async function resumen(): Promise<ResumenMermas> {
  return crearClienteMermas({ pedir: async () => fixture } as never).listar({ desde: '2026-12-01', hasta: '2026-12-17' })
}

const PERIODO = { desde: '2026-12-01', hasta: '2026-12-17' }

describe('mermasVista: textos (RF-51, CP-15)', () => {
  it('textoCantidad: unidades enteras y kilos con tres decimales', () => {
    expect(textoCantidad(3000, false)).toBe('3')
    expect(textoCantidad(1000, false)).toBe('1')
    expect(textoCantidad(350, true)).toBe('0,350 kg')
    expect(textoCantidad(2400, true)).toBe('2,400 kg')
    expect(textoCantidad(1250, true)).toBe('1,250 kg')
    // Gramos redondos: sigue siendo kilos (no «2» ni «1»).
    expect(textoCantidad(2000, true)).toBe('2,000 kg')
    expect(textoCantidad(1000, true)).toBe('1,000 kg')
  })

  it('textoTipo', () => {
    expect(textoTipo('MERMA')).toBe('Merma')
    expect(textoTipo('CONSUMO_INTERNO')).toBe('Consumo interno')
  })

  it('textoBotonBaja: del dibujo', () => {
    expect(textoBotonBaja(null, false)).toBe('Dar de baja')
    expect(textoBotonBaja(null, true)).toBe('Dar de baja')
    expect(textoBotonBaja(1000, false)).toBe('Dar de baja 1 unidad')
    expect(textoBotonBaja(3000, false)).toBe('Dar de baja 3 unidades')
    expect(textoBotonBaja(1250, true)).toBe('Dar de baja 1,250 kg')
    expect(textoBotonBaja(350, true)).toBe('Dar de baja 0,350 kg')
  })
})

describe('mermasVista: tarjetas (RF-51, CP-15)', () => {
  it('con el resumen: costo total, mermas y consumo con formato de pesos; insignia solo en el total y solo si es estimado', async () => {
    const r = await resumen()
    expect(tarjetasMermas(r)).toEqual([
      { id: 'total', rotulo: 'Costo total', importe: '$5.490', estimado: true },
      { id: 'merma', rotulo: 'Mermas', importe: '$2.940', estimado: false },
      { id: 'consumo', rotulo: 'Consumo interno', importe: '$2.550', estimado: false },
    ])
    expect(tarjetasMermas({ ...r, costoEstimado: false })[0].estimado).toBe(false)
  })

  it('cargando o con error: «—» en las tres', () => {
    expect(tarjetasMermas(null).map((t) => t.importe)).toEqual(['—', '—', '—'])
    expect(tarjetasMermas(null).some((t) => t.estimado)).toBe(false)
  })

  it('período sin bajas: $0', () => {
    const vacio = { desde: '', hasta: '', mermas: [], porProducto: [], costoMermaCentavos: 0, costoConsumoCentavos: 0, costoTotalCentavos: 0, costoEstimado: false }
    expect(tarjetasMermas(vacio).map((t) => t.importe)).toEqual(['$0', '$0', '$0'])
  })
})

describe('mermasVista: filas (RF-51, CP-15)', () => {
  it('filasBajas: fecha en Buenos Aires, cantidad por unidad o en kg, «Estimado» solo con costo_real=false', async () => {
    const f = filasBajas(await resumen())
    expect(f.map((x) => [x.fecha, x.producto, x.tipo, x.cantidad, x.costo, x.estimado, x.motivo, x.usuario])).toEqual([
      ['15/12 18:05', 'Jamón cocido', 'Merma', '0,350 kg', '$2.940', true, 'En mal estado', 'Dueño'],
      ['16/12 09:40', 'Yogur La Serenísima frutilla 190 g', 'Consumo interno', '3', '$2.550', false, 'Vencido', 'Dueño'],
    ])
    expect(f.map((x) => x.clave)).toEqual([2, 1])
  })

  it('la fila de destacadoId va marcada; sin destacado, ninguna', async () => {
    const r = await resumen()
    expect(filasBajas(r, 1).map((x) => x.destacado)).toEqual([false, true])
    expect(filasBajas(r, null).some((x) => x.destacado)).toBe(false)
    expect(filasBajas(r, 99).some((x) => x.destacado)).toBe(false)
  })

  it('la barra es la parte del costo más alto, de a 5 %', () => {
    const r = { mermas: [baja({ id: 1, costoCentavos: 480_000 }), baja({ id: 2, costoCentavos: 255_000 }), baja({ id: 3, costoCentavos: 0 })] } as ResumenMermas
    expect(filasBajas(r).map((x) => x.paso)).toEqual([20, 11, 0])
  })

  it('motivo o usuario vacíos se ven «—»', () => {
    const r = { mermas: [baja({ motivo: '', usuario: ' ' })] } as ResumenMermas
    const f = filasBajas(r)[0]
    expect([f.motivo, f.usuario]).toEqual(['—', '—'])
  })

  it('filasPorProducto: en el orden de la API, con tipo, cantidad y costo', async () => {
    const f = filasPorProducto(await resumen())
    expect(f.map((x) => [x.producto, x.tipo, x.cantidad, x.costo])).toEqual([
      ['Jamón cocido', 'Merma', '0,350 kg', '$2.940'],
      ['Yogur La Serenísima frutilla 190 g', 'Consumo interno', '3', '$2.550'],
    ])
    expect(f[0].paso).toBe(20)
  })

  it('el mismo producto como merma y como consumo son filas distintas', () => {
    const r = {
      porProducto: [
        { productoId: 1, producto: 'A', pesable: false, tipo: 'MERMA', cantidadMilesimas: 1000, costoCentavos: 100 },
        { productoId: 1, producto: 'A', pesable: false, tipo: 'CONSUMO_INTERNO', cantidadMilesimas: 1000, costoCentavos: 100 },
      ],
    } as ResumenMermas
    expect(new Set(filasPorProducto(r).map((x) => x.clave)).size).toBe(2)
  })
})

describe('mermasVista: carga del listado (RF-51)', () => {
  function armar(pedir: (p: { desde: string; hasta: string }) => Promise<ResumenMermas>) {
    const estados: EstadoMermas[] = []
    const carga = crearCargaMermas({ pedir, alCambiar: (e) => estados.push(e) })
    return { estados, carga }
  }

  it('cargando y después listo con el período pedido', async () => {
    const r = await resumen()
    const { estados, carga } = armar(async () => r)
    await carga.cargar(PERIODO)
    expect(estados.map((e) => e.tipo)).toEqual(['cargando', 'listo'])
    expect(estados[1]).toEqual({ tipo: 'listo', resumen: r, periodo: PERIODO })
  })

  it('cualquier error es un solo estado de error y «Reintentar» hace un solo pedido', async () => {
    const r = await resumen()
    const pedir = vi.fn().mockRejectedValueOnce(new ErrorApi('sin_permiso', 'No', 403)).mockResolvedValue(r)
    const { estados, carga } = armar(pedir)
    await carga.cargar(PERIODO)
    expect(estados.at(-1)).toEqual({ tipo: 'error' })
    await carga.reintentar()
    expect(pedir).toHaveBeenCalledTimes(2)
    expect(estados.at(-1)?.tipo).toBe('listo')
  })

  it('descarta la respuesta de un pedido viejo', async () => {
    const r = await resumen()
    let soltar: (v: ResumenMermas) => void = () => {}
    const lento = new Promise<ResumenMermas>((ok) => (soltar = ok))
    const pedir = vi.fn().mockReturnValueOnce(lento).mockResolvedValueOnce({ ...r, costoTotalCentavos: 1 })
    const { estados, carga } = armar(pedir)
    const primero = carga.cargar(PERIODO)
    await carga.cargar({ desde: '2026-11-01', hasta: '2026-11-30' })
    soltar(r)
    await primero
    const listos = estados.filter((e): e is Extract<EstadoMermas, { tipo: 'listo' }> => e.tipo === 'listo')
    expect(listos).toHaveLength(1)
    expect(listos[0].resumen.costoTotalCentavos).toBe(1)
  })

  it('período incompleto o invertido: no pide', async () => {
    const pedir = vi.fn()
    const { estados, carga } = armar(pedir)
    await carga.cargar({ desde: '0002-12-01', hasta: '2026-12-17' })
    await carga.cargar({ desde: '2026-12-18', hasta: '2026-12-17' })
    expect(pedir).not.toHaveBeenCalled()
    expect(estados.map((e) => e.tipo)).toEqual(['incompleto', 'invertido'])
  })
})

describe('mermasVista: formulario de baja (RF-51, CP-15)', () => {
  it('los cinco motivos rápidos, fijos y en orden', () => {
    expect(MOTIVOS_RAPIDOS.map((m) => m.nombre)).toEqual(['Vencido', 'Roto', 'En mal estado', 'Uso del local', 'Otro'])
  })

  it('motivoElegido: el chip manda su texto; «Otro» manda lo escrito sin espacios; sin elegir, vacío', () => {
    expect(motivoElegido('vencido', 'ignorado')).toBe('Vencido')
    expect(motivoElegido('mal_estado', '')).toBe('En mal estado')
    expect(motivoElegido('otro', '  Se cortó la luz  ')).toBe('Se cortó la luz')
    expect(motivoElegido('otro', '  ')).toBe('')
    expect(motivoElegido(null, 'algo')).toBe('')
  })

  it('cantidadMilesimas por unidad: entero × 1000; cero, vacío y ceros solos no sirven', () => {
    expect(cantidadMilesimas('3', false)).toBe(3000)
    expect(cantidadMilesimas('12', false)).toBe(12_000)
    expect(cantidadMilesimas('', false)).toBeNull()
    expect(cantidadMilesimas('0', false)).toBeNull()
    expect(cantidadMilesimas('00', false)).toBeNull()
  })

  it('cantidadMilesimas pesable: gramos = milésimas de kg, de 1 a 1.000.000', () => {
    expect(cantidadMilesimas('350', true)).toBe(350)
    expect(cantidadMilesimas('1.250', true)).toBe(1250)
    expect(cantidadMilesimas('1000000', true)).toBe(1_000_000)
    expect(cantidadMilesimas('1000001', true)).toBeNull()
    expect(cantidadMilesimas('0', true)).toBeNull()
    expect(cantidadMilesimas('', true)).toBeNull()
  })

  it('entrada y teclado: solo dígitos, sin ceros a la izquierda, sin coma; ⌫ borra el último', () => {
    expect(entradaCantidad('0,5a', false)).toBe('5')
    expect(entradaCantidad('0007', false)).toBe('7')
    expect(entradaCantidad('12345678', false)).toBe('123456')
    expect(aplicarTeclaCantidad('1', '2', false)).toBe('12')
    expect(aplicarTeclaCantidad('1', '00', false)).toBe('100')
    expect(aplicarTeclaCantidad('', '0', false)).toBe('0')
    expect(aplicarTeclaCantidad('125', '⌫', true)).toBe('12')
    expect(aplicarTeclaCantidad('', '⌫', true)).toBe('')
  })

  it('formatearCantidadEntrada: gramos con punto de miles («1.250»), unidades sin', () => {
    expect(formatearCantidadEntrada('1250', true)).toBe('1.250')
    expect(formatearCantidadEntrada('350', true)).toBe('350')
    expect(formatearCantidadEntrada('1250', false)).toBe('1250')
  })

  it('puedeDarDeBaja: pide producto, cantidad y un motivo elegido', () => {
    expect(puedeDarDeBaja({ productoId: 1, milesimas: 3000, motivoId: 'roto' })).toBe(true)
    expect(puedeDarDeBaja({ productoId: null, milesimas: 3000, motivoId: 'roto' })).toBe(false)
    expect(puedeDarDeBaja({ productoId: 1, milesimas: null, motivoId: 'roto' })).toBe(false)
    expect(puedeDarDeBaja({ productoId: 1, milesimas: 3000, motivoId: null })).toBe(false)
    // «Otro» sin texto enciende el botón: el formulario avisa al apretar.
    expect(puedeDarDeBaja({ productoId: 1, milesimas: 3000, motivoId: 'otro' })).toBe(true)
  })

  it('resultadosBaja saca los de precio libre y los marcados como dados de baja', () => {
    const filas = [
      { nombre: 'A', tipo: 'NORMAL' as const },
      { nombre: 'B', tipo: 'PRECIO_LIBRE' as const },
      { nombre: 'C', tipo: 'PESABLE' as const },
      { nombre: 'D', tipo: 'NORMAL' as const, activo: false },
      { nombre: 'E', tipo: 'NORMAL' as const, inactivo: true },
      { nombre: 'F', tipo: 'NORMAL' as const, activo: true },
    ]
    expect(resultadosBaja(filas).map((f) => f.nombre)).toEqual(['A', 'C', 'F'])
  })
})

describe('mermasVista: ubicar errores del contrato (RF-51)', () => {
  const e = (codigo: string, m: string, estado = 400) => new ErrorApi(codigo, m, estado)

  it.each([
    [e('no_existe', 'Ese producto no existe.', 404), 'producto'],
    [e('producto_inactivo', 'Ese producto está dado de baja.', 409), 'producto'],
    [e('producto_no_aplica', 'Ese producto no se puede dar de baja: es de precio libre.', 409), 'producto'],
    [e('datos_invalidos', 'Elegí un producto.'), 'producto'],
    [e('datos_invalidos', 'La cantidad tiene que ser mayor a cero.'), 'cantidad'],
    [e('datos_invalidos', 'Este producto se cuenta por unidad: poné una cantidad entera.'), 'cantidad'],
    [e('datos_invalidos', 'Escribí el motivo.'), 'motivo'],
    [e('datos_invalidos', 'El motivo puede tener hasta 120 caracteres.'), 'motivo'],
    [e('datos_invalidos', 'El tipo tiene que ser merma o consumo interno.'), 'general'],
  ] as const)('%s → %s con el texto del backend', (err, campo) => {
    expect(ubicarError(err)).toEqual({ campo, mensaje: err.message })
  })

  it('lo demás (500, sin conexión, no ErrorApi) → «No se pudo dar de baja.»', () => {
    expect(ubicarError(e('error_interno', 'Algo falló. Probá de nuevo.', 500))).toEqual({ campo: 'general', mensaje: 'No se pudo dar de baja.' })
    expect(ubicarError(new Error('x'))).toEqual({ campo: 'general', mensaje: 'No se pudo dar de baja.' })
  })
})

describe('mermasVista: buscador de «Dar de baja» (RF-51)', () => {
  it('espera 250 ms desde la última tecla y pide una sola vez con el texto recortado', async () => {
    vi.useFakeTimers()
    try {
      const buscar = vi.fn().mockResolvedValue(['x'])
      const vistos: string[][] = []
      const b = crearBusquedaBaja<string>({ buscar, alCambiar: (r) => vistos.push(r) })
      b.escribir('y')
      await vi.advanceTimersByTimeAsync(200)
      b.escribir(' yog ')
      await vi.advanceTimersByTimeAsync(249)
      expect(buscar).not.toHaveBeenCalled()
      await vi.advanceTimersByTimeAsync(1)
      expect(buscar).toHaveBeenCalledTimes(1)
      expect(buscar).toHaveBeenCalledWith('yog')
      expect(vistos.at(-1)).toEqual(['x'])
    } finally {
      vi.useRealTimers()
    }
  })

  it('descarta la respuesta vieja y no pide con el texto vacío', async () => {
    vi.useFakeTimers()
    try {
      let soltar: (v: string[]) => void = () => {}
      const buscar = vi.fn().mockReturnValueOnce(new Promise<string[]>((ok) => (soltar = ok))).mockResolvedValueOnce(['nuevo'])
      const vistos: string[][] = []
      const b = crearBusquedaBaja<string>({ buscar, alCambiar: (r) => vistos.push(r) })
      b.escribir('yo')
      await vi.advanceTimersByTimeAsync(250)
      b.escribir('yog')
      await vi.advanceTimersByTimeAsync(250)
      soltar(['viejo'])
      await vi.advanceTimersByTimeAsync(0)
      expect(vistos).toEqual([['nuevo']])
      b.escribir('   ')
      expect(vistos.at(-1)).toEqual([])
      await vi.advanceTimersByTimeAsync(500)
      expect(buscar).toHaveBeenCalledTimes(2)
    } finally {
      vi.useRealTimers()
    }
  })

  it('un error del buscador deja la lista vacía', async () => {
    vi.useFakeTimers()
    try {
      const vistos: string[][] = []
      const b = crearBusquedaBaja<string>({ buscar: vi.fn().mockRejectedValue(new Error('x')), alCambiar: (r) => vistos.push(r) })
      b.escribir('yog')
      await vi.advanceTimersByTimeAsync(260)
      expect(vistos.at(-1)).toEqual([])
    } finally {
      vi.useRealTimers()
    }
  })
})
