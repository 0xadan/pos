<script lang="ts">
  // Cargar compra (RF-65, CP-32, RN-15; T-DIS-06 carril B, lienzo CompraNueva y bocetos CompraCodigoInexistente,
  // CompraNuevoProducto y CompraNumeroRepetido). Sin la casilla «Actualizar el costo»: RF-65 lo actualiza siempre (6.7). El borrador vive en stores/compra para
  // no perderse al cambiar de pestaña ni al salir a la caja. Los importes son vista previa: el backend
  // calcula al guardar. Plan T-PC1-21, tanda C. T-PC5-09, tanda 4 (CompraNuevaAlertas, CompraGuardadaAlertas): vista
  // previa de las alertas de costo por línea (`revisar-costos`, sin «Cambiar precio») y, al guardar, la compra
  // guardada con sus alertas en el detalle.
  import { onMount, tick } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { esErrorDePedidoElegido } from '../../lib/agendaVista'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import SelectorPedido from './SelectorPedido.svelte'
  import {
    agregarLinea,
    aplicarFinales,
    aplicarPrecioFinal,
    armarLinea,
    cambiarIvaLinea,
    esLaMismaCompra,
    ivaDeLinea,
    lineaConPrecioProveedor,
    lineasRevision,
    pedidoCompra,
    pedidoImpuestos,
    precioProveedorDe,
    quitarLinea,
    totalBorrador,
    type Borrador,
    type CamposLinea,
    type LineaBorrador,
  } from '../../lib/compra'
  import { crearClienteCostoImpuestos, OPCIONES_IVA } from '../../lib/costoImpuestos'
  import { puedeSumarImpuestos } from '../../lib/formProducto'
  import {
    impuestosDesdePreferencia,
    lineaDeImpuestos,
    MENSAJE_NO_RECORDO,
    MENSAJE_OTROS,
    preferenciaDeImpuestos,
    type ImpuestosBoleta,
  } from '../../lib/impuestosBoleta'
  import { textoVariacion } from '../../lib/boletaVista'
  import type { ClienteCompras, RevisionCosto } from '../../lib/comprasApi'
  import { alertaVisible, alertasDesdeRevisiones, textoPreciosVistaPrevia } from '../../lib/costoVista'
  import { costoUnitarioDePack, centavosAEntrada, formatearCantidadEntera, formatearPantalla, importeLinea, parsearCentavos } from '../../lib/dinero'
  import type { ClienteEAN } from '../../lib/ean'
  import type { Categoria, ClienteProductos, Producto } from '../../lib/productosApi'
  import { crearClienteProveedores, type FichaProveedor } from '../../lib/proveedores'
  import { hrefGestion } from '../../lib/gestion'
  import { textoCantidadCampo } from '../../lib/reposicionVista'
  import { compraPrecargada, recordarCompraGuardada, reiniciarCompra } from '../../stores/compra.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import FranjaImpuestos from '../costo/FranjaImpuestos.svelte'
  import PagoDeCompra from './PagoDeCompra.svelte'
  import { hoyAR } from './fecha'
  import ComoCargarla from './ComoCargarla.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import FormProducto from '../productos/FormProducto.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import ModalNumeroRepetido from './ModalNumeroRepetido.svelte'
  import { mensajeError } from './errores'

  interface Props {
    borrador: Borrador
    /** Hay un modal: la vista deja inerte el fondo. */
    modalAbierto?: boolean
    proveedores: FichaProveedor[]
    categorias: Categoria[]
    comprasApi: ClienteCompras
    reposicionApi: Pick<ClienteReposicion, 'pedidos'>
    productosApi: ClienteProductos
    eanApi: ClienteEAN
    /** Arranca un borrador nuevo (compra guardada o descartada). */
    alGuardar: () => void
    alAbrirAlta: () => void
  }
  let {
    borrador = $bindable(),
    modalAbierto = $bindable(false),
    proveedores,
    categorias,
    comprasApi,
    reposicionApi,
    productosApi,
    eanApi,
    alGuardar,
    alAbrirAlta,
  }: Props = $props()

  const CAMPOS_VACIOS: CamposLinea = { modo: 'UNIDAD', cantidad: '', costo: '', unidadesPorPack: '' }

  let busqueda = $state('')
  let resultados = $state<Producto[]>([])
  let elegido = $state<Producto | null>(null)
  let campos = $state<CamposLinea>({ ...CAMPOS_VACIOS })
  let codigoDesconocido = $state<string | null>(null)
  let sinResultados = $state(false)
  let codigoAlta = $state<string | null>(null)
  let repetido = $state<string | null>(null)
  let guardando = $state(false)
  // La clave ya se usó para otra compra: decide la persona.
  let conflicto = $state(false)
  // Producto creado en el alta cuyo código falló: se elige al cerrar.
  let creado: Producto | null = null
  let error = $state<string | null>(null)
  // Sube cuando el backend rechaza el pedido elegido: el selector recarga y vuelve a «Sin pedido».
  let fallaPedido = $state(0)
  let consulta = 0
  // Vista previa de las alertas de costo (HU-20): la revisión de cada producto de las líneas, por `producto_id`.
  let revisiones = $state<Record<number, RevisionCosto>>({})
  let pedidoRevision = 0
  // Un intento de guardar terminó sin respuesta: el próximo 200 puede ser la repetición de ese envío (AdD 2).
  let envioIncierto = false

  // Impuestos de la boleta (RF-92): el cálculo es del backend; el estado de «calculando» apaga Guardar y Agregar.
  const costoApi = crearClienteCostoImpuestos(api)
  const proveedoresApi = crearClienteProveedores(api)
  const puedeSumar = $derived(puedeSumarImpuestos(operador.estado.rol))
  let calculo = $state<{ fase: 'inactivo' | 'calculando' | 'error'; mensaje: string | null }>({ fase: 'inactivo', mensaje: null })
  let pedidoCalculo = 0
  let agregando = $state(false)

  let campoBusqueda = $state<HTMLInputElement>()
  let campoCantidad = $state<HTMLInputElement>()
  let form = $state<ReturnType<typeof FormProducto>>()

  const total = $derived(totalBorrador(borrador))
  const pesable = $derived(elegido?.tipo === 'PESABLE')
  const unitarioPack = $derived.by(() => {
    const costo = parsearCentavos(campos.costo)
    const unidades = /^[0-9]{1,4}$/.test(campos.unidadesPorPack.trim()) ? Number(campos.unidadesPorPack.trim()) : 0
    return costo === null || unidades < 2 ? null : costoUnitarioDePack(costo, unidades)
  })

  // Cuando cambian las líneas (productos o costos) se pide la revisión; las respuestas viejas se descartan y, si
  // falla, no se muestra nada (el backend vuelve a calcular las alertas al guardar).
  $effect(() => {
    const cuerpo = lineasRevision(borrador)
    const mia = ++pedidoRevision
    if (cuerpo === null) {
      revisiones = {}
      return
    }
    comprasApi.revisarCostos(cuerpo).then(
      (r) => {
        if (mia === pedidoRevision) revisiones = Object.fromEntries(r.revisiones.map((x) => [x.productoId, x]))
      },
      () => {
        if (mia === pedidoRevision) revisiones = {}
      },
    )
  })

  $effect(() => {
    modalAbierto = codigoAlta !== null || repetido !== null || confirmandoPrecarga
    return () => (modalAbierto = false)
  })

  const sumando = $derived(puedeSumar && borrador.impuestos.modo === 'SUMAR')
  /** Lo que la franja de impuestos todavía no llevó a la compra (o no se entiende): no se guarda ni se agrega con eso. */
  let bloqueoImpuestos = $state<string | null>(null)
  const conDatos = $derived(borrador.lineas.length > 0 || borrador.numero !== '' || borrador.proveedorId !== null)
  let confirmandoDescartar = $state(false)
  const calculoPendiente = $derived(calculo.fase !== 'inactivo' || agregando)

  /**
   * Recalcula el costo final de todas las líneas desde el precio que pasó el proveedor (nunca desde el final), con el
   * IVA de la boleta o el de cada producto. Cada pedido lleva un número: una respuesta vieja se descarta.
   */
  async function recalcular(): Promise<void> {
    const mio = ++pedidoCalculo
    const b = $state.snapshot(borrador)
    if (b.impuestos.modo === 'FINAL') {
      borrador = aplicarPrecioFinal(b)
      calculo = { fase: 'inactivo', mensaje: null }
      return
    }
    const p = pedidoImpuestos(b)
    if (p === null) {
      calculo = { fase: 'inactivo', mensaje: null }
      return
    }
    calculo = { fase: 'calculando', mensaje: null }
    try {
      const r = await costoApi.calcular(p.lineas)
      if (mio !== pedidoCalculo) return
      borrador = aplicarFinales($state.snapshot(borrador), p.productoIds, r)
      calculo = { fase: 'inactivo', mensaje: null }
    } catch (e) {
      if (mio !== pedidoCalculo) return
      calculo = { fase: 'error', mensaje: mensajeError(e) }
    }
  }

  function elegirProveedor(v: string): void {
    borrador.proveedorId = v === '' ? null : Number(v)
    if (!puedeSumar) return
    const f = proveedores.find((p) => p.id === borrador.proveedorId) ?? null
    borrador.impuestos = impuestosDesdePreferencia(f === null ? null : { costoSinImpuestos: f.costoSinImpuestos, ivaPb: f.ivaPb, otrosImpuestosPb: f.otrosImpuestosPb })
    void recalcular()
  }

  function aplicarImpuestos(i: ImpuestosBoleta): void {
    borrador.impuestos = i
    void recalcular()
  }

  function elegirIva(productoId: number, v: string): void {
    borrador = cambiarIvaLinea($state.snapshot(borrador), productoId, Number(v))
    void recalcular()
  }

  async function enfocarBusqueda(): Promise<void> {
    await tick()
    campoBusqueda?.focus()
  }

  /** Línea que se está cambiando: sigue en la compra hasta tocar «Guardar cambio». */
  let editandoId = $state<number | null>(null)

  async function editarLinea(l: LineaBorrador): Promise<void> {
    if (guardando || agregando) return
    error = null
    try {
      await elegir(await productosApi.ver(l.productoId))
    } catch (e) {
      error = mensajeError(e)
      return
    }
    editandoId = l.productoId
    campos = {
      modo: l.modo,
      cantidad: l.modo === 'PACK' ? String(l.packs ?? 1) : textoCantidadCampo(l.cantidadMilesimas, l.pesable ? 'PESABLE' : 'NORMAL'),
      costo: centavosAEntrada(precioProveedorDe(l)),
      unidadesPorPack: l.modo === 'PACK' ? String(l.unidadesPorPack) : '',
    }
  }

  function cancelarEdicion(): void {
    elegido = null
    editandoId = null
  }

  // Compra con datos ya puestos (pedido que llegó, corrección, ficha del proveedor). Si hay otra a medio cargar, se pregunta.
  let avisoPrecarga = $state<string | null>(null)
  let confirmandoPrecarga = $state(false)

  async function tomarPrecarga(): Promise<void> {
    const c = compraPrecargada.actual
    compraPrecargada.actual = null
    confirmandoPrecarga = false
    if (c === null) return
    const pedidoId = c.borrador.pedidoId
    borrador = c.borrador
    avisoPrecarga = c.aviso
    // El selector de pedido se vacía al cambiar de proveedor: el pedido se pone después.
    await tick()
    borrador.pedidoId = pedidoId
  }

  async function elegir(p: Producto): Promise<void> {
    editandoId = null
    elegido = p
    campos = { ...CAMPOS_VACIOS }
    resultados = []
    busqueda = ''
    await tick()
    campoCantidad?.focus()
  }

  async function buscar(): Promise<void> {
    const t = busqueda.trim()
    if (t === '') return
    const mia = ++consulta
    error = null
    codigoDesconocido = null
    sinResultados = false
    resultados = []
    elegido = null
    editandoId = null
    try {
      const r = await productosApi.listar({ texto: t })
      if (mia !== consulta) return
      if (r.length === 1) await elegir(r[0])
      else if (r.length > 1) resultados = r.slice(0, 20)
      else if (/^[0-9]{4,}$/.test(t)) codigoDesconocido = t
      else sinResultados = true
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    }
  }

  export function recibirLectura(codigo: string): void {
    busqueda = codigo
    void buscar()
  }

  export function recibirLecturaAlta(codigo: string): void {
    form?.recibirLectura(codigo)
  }

  export function altaAbierta(): boolean {
    return codigoAlta !== null
  }

  export function confirmacionAbierta(): boolean {
    return repetido !== null
  }

  function abrirAlta(): void {
    alAbrirAlta()
    codigoAlta = codigoDesconocido
  }

  async function cerrarAlta(): Promise<void> {
    const p = creado
    if (p !== null) {
      productoCreado(p)
      return
    }
    codigoAlta = null
    await enfocarBusqueda()
  }

  function productoCreado(p: Producto): void {
    creado = null
    codigoAlta = null
    codigoDesconocido = null
    void elegir(p)
  }

  /** Sin código, el alta queda abierta para mostrar el error. */
  function alCrearEnAlta(p: Producto, conCodigo: boolean): void {
    if (conCodigo) productoCreado(p)
    else creado = p
  }

  async function volverDelRepetido(): Promise<void> {
    repetido = null
    await enfocarBusqueda()
  }

  async function agregar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (elegido === null || guardando) return
    if (bloqueoImpuestos !== null) {
      error = bloqueoImpuestos
      return
    }
    error = null
    const l = armarLinea(elegido, campos)
    if (!l.ok) {
      error = l.error
      return
    }
    // Lo tipeado es el precio que pasó el proveedor; la línea guarda el final que calcula el backend (RF-92).
    const tipeado = parsearCentavos(campos.costo) ?? 0
    const editada = borrador.lineas.find((x) => x.productoId === editandoId) ?? null
    const ivaPropioPb = editada?.ivaPropioPb ?? null
    let linea = { ...lineaConPrecioProveedor(l.linea, tipeado, tipeado), ivaPropioPb }
    if (puedeSumar && borrador.impuestos.modo === 'SUMAR') {
      const pedido = lineaDeImpuestos(borrador.impuestos, tipeado, ivaPropioPb)
      if (pedido === null) {
        error = MENSAJE_OTROS
        return
      }
      agregando = true
      try {
        const [res] = await costoApi.calcular([pedido])
        linea = { ...lineaConPrecioProveedor(l.linea, tipeado, res.finalCentavos), ivaPropioPb }
      } catch (e) {
        error = mensajeError(e)
        return
      } finally {
        agregando = false
      }
    }
    const lugar = borrador.lineas.findIndex((x) => x.productoId === editandoId)
    const r = agregarLinea(lugar < 0 ? borrador : quitarLinea(borrador, linea.productoId), linea)
    if (!r.ok) {
      error = r.error
      return
    }
    // La línea cambiada vuelve a su lugar.
    borrador = lugar < 0 ? r.borrador : { ...r.borrador, lineas: borrador.lineas.map((x, i) => (i === lugar ? linea : x)) }
    elegido = null
    editandoId = null
    await enfocarBusqueda()
  }

  function detalleLinea(l: LineaBorrador): string {
    if (l.modo === 'PACK') return `${l.packs} packs de ${l.unidadesPorPack}`
    const cantidad = formatearCantidadEntera(l.cantidadMilesimas)
    return l.pesable && !cantidad.endsWith('kg') ? `${cantidad} kg` : cantidad
  }

  async function guardar(aceptarRepetido = false): Promise<void> {
    if (guardando || calculoPendiente) return
    if (bloqueoImpuestos !== null) {
      error = bloqueoImpuestos
      return
    }
    error = null
    repetido = null
    conflicto = false
    const p = pedidoCompra(borrador, aceptarRepetido)
    if (!p.ok) {
      error = p.error
      return
    }
    guardando = true
    try {
      const enviado = $state.snapshot(borrador)
      const vistaPrevia = $state.snapshot(revisiones)
      const c = await comprasApi.registrar(p.pedido)
      // Comparar antes de reiniciar: si es otra, no se pierde nada.
      if (!esLaMismaCompra(enviado, c)) {
        conflicto = true
        return
      }
      // Un 200 de repetición trae `alertas_costo: []`: con un envío anterior sin respuesta, se arman con la vista previa.
      let alertasCosto = c.alertasCosto
      let alertasNoDisponibles = false
      if (alertasCosto.length === 0 && envioIncierto) {
        const d = alertasDesdeRevisiones(enviado.lineas.map((l) => vistaPrevia[l.productoId] ?? null))
        alertasCosto = d.alertas
        alertasNoDisponibles = d.noDisponibles
      }
      // «Recordarlo para <proveedor>» (RF-92): con la compra ya guardada; si falla, aviso suave y la compra no se toca.
      let avisoRecordar: string | null = null
      const pref = preferenciaDeImpuestos(enviado.impuestos)
      if (puedeSumar && enviado.impuestos.recordar && enviado.proveedorId !== null && pref !== null) {
        try {
          await proveedoresApi.guardarImpuestos(enviado.proveedorId, pref)
        } catch {
          avisoRecordar = MENSAJE_NO_RECORDO
        }
      }
      recordarCompraGuardada({
        id: c.id,
        origen: 'mano',
        alertasCosto,
        avisoFoto: null,
        pesables: enviado.lineas.filter((l) => l.pesable === true).map((l) => l.productoId),
        alertasNoDisponibles,
        avisoRecordar,
      })
      limpiar()
      irA(hrefGestion('compras', c.id))
    } catch (e) {
      if (!(e instanceof ErrorApi) || e.codigo === 'sin_conexion' || e.estado >= 500) envioIncierto = true
      if (e instanceof ErrorApi && e.codigo === 'numero_repetido') {
        repetido = e.message
      } else if (e instanceof ErrorApi && esErrorDePedidoElegido(e.codigo, e.estado)) {
        error = e.message
        fallaPedido++
      } else error = mensajeError(e)
    } finally {
      guardando = false
    }
  }

  function limpiar(): void {
    alGuardar()
    avisoPrecarga = null
    elegido = null
    editandoId = null
    resultados = []
    codigoDesconocido = null
    conflicto = false
  }

  async function guardarComoNueva(): Promise<void> {
    borrador.claveSolicitud = crypto.randomUUID()
    envioIncierto = false
    await guardar()
  }

  async function descartar(): Promise<void> {
    limpiar()
    await enfocarBusqueda()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Escape' || ev.defaultPrevented) return
    if (codigoAlta !== null) void cerrarAlta()
    else if (repetido !== null) void volverDelRepetido()
    else return
    ev.preventDefault()
  }

  onMount(() => {
    campoBusqueda?.focus()
    if (compraPrecargada.actual === null) return
    if (borrador.lineas.length > 0) confirmandoPrecarga = true
    else void tomarPrecarga()
  })

  const nombreProveedor = $derived(proveedores.find((p) => p.id === borrador.proveedorId)?.nombre ?? '')
  // Lienzo CompraNueva: 1fr/120/150/150, más la ✕ de 44 para quitar la línea (6.5 [CONSERVAR]).
  const COLUMNAS_BASE = 'grid-cols-[minmax(0,1fr)_7.5em_9.375em_9.375em_9em]'
  // Con «Falta sumar impuestos» (CompraImpuestosAplicados): Costo boleta, IVA por producto y Costo final.
  const COLUMNAS_IMPUESTOS = 'grid-cols-[minmax(0,1fr)_5.5em_7em_7em_7em_7em_9em]'
  const COLUMNAS = $derived(sumando ? COLUMNAS_IMPUESTOS : COLUMNAS_BASE)
  const ENCABEZADOS = $derived(
    sumando
      ? [{ texto: 'Producto' }, { texto: 'Cantidad', alinear: 'derecha' as const }, { texto: 'Costo boleta', alinear: 'derecha' as const }, { texto: 'IVA', alinear: 'derecha' as const }, { texto: 'Costo final', alinear: 'derecha' as const }, { texto: 'Subtotal', alinear: 'derecha' as const }, { texto: '' }]
      : [{ texto: 'Producto' }, { texto: 'Cantidad', alinear: 'derecha' as const }, { texto: 'Costo unitario', alinear: 'derecha' as const }, { texto: 'Subtotal', alinear: 'derecha' as const }, { texto: '' }],
  )
  const CHIP_ALERTA = 'inline-flex flex-none rounded-[0.5714em] bg-aviso-fondo px-[0.7143em] py-[0.2857em] text-[1em] leading-[normal] font-bold whitespace-nowrap text-aviso-texto tabular-nums'
  const MODOS = [
    { id: 'UNIDAD', nombre: 'Por unidad' },
    { id: 'PACK', nombre: 'Por pack' },
  ] as const
</script>

<svelte:window onkeydown={alTeclear} />

<CabeceraGestion titulo="Cargar compra">
  {#snippet acciones()}
    <ComoCargarla activa="mano" />
    <!-- «Volver» no tira nada: lo cargado queda para seguir después. Tirarlo es «Descartar», que se confirma. -->
    <a class="boton-gestion" href={hrefGestion('compras')} data-testid="cancelar-compra">{conDatos ? 'Volver' : 'Cancelar'}</a>
    {#if conDatos}<button type="button" class="boton-gestion" data-testid="descartar-compra" disabled={guardando} onclick={() => (confirmandoDescartar = true)}>Descartar</button>{/if}
    <button
      type="button"
      class="boton-gestion-primario"
      data-testid="guardar-compra"
      disabled={guardando || borrador.lineas.length === 0 || calculoPendiente}
      onclick={() => void guardar()}>{guardando ? 'Guardando…' : 'Guardar compra'}</button
    >
  {/snippet}
</CabeceraGestion>

<div inert={modalAbierto} class="contents">
  {#if conflicto}
    <AvisoGestion tono="error" titulo="Esa compra ya estaba guardada con otros datos. Revisala en Compras." texto="Si es otra compra, guardala como nueva; si no, descartá este borrador.">
      {#snippet accion()}
        <button type="button" class="boton-fila border-current bg-transparent font-bold text-current" disabled={guardando} onclick={() => void guardarComoNueva()}
          >Es otra compra: guardar como nueva</button
        >
        <button type="button" class="boton-fila border-current bg-transparent font-bold text-current" disabled={guardando} onclick={() => void descartar()}
          >Descartar este borrador</button
        >
      {/snippet}
    </AvisoGestion>
  {/if}
  {#if error}
    <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
  {/if}
  {#if avisoPrecarga}
    <AvisoGestion tono="info" texto={avisoPrecarga} testid="compra-precargada" onCerrar={() => (avisoPrecarga = null)} />
  {/if}

  <div class="grid shrink-0 grid-cols-[1.25fr_1fr_0.75fr_1.4fr] gap-[0.875em]">
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="compra-proveedor">Proveedor</label>
      <Desplegable
        id="compra-proveedor"
        valor={borrador.proveedorId === null ? '' : String(borrador.proveedorId)}
        onchange={elegirProveedor}
      >
        <option value="">Elegí uno</option>
        {#each proveedores as p (p.id)}
          <option value={String(p.id)}>{p.nombre}</option>
        {/each}
      </Desplegable>
    </div>
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="compra-numero">Factura (opcional)</label>
      <input id="compra-numero" class="campo-gestion" type="text" autocomplete="off" maxlength="40" bind:value={borrador.numero} />
    </div>
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="compra-fecha">Fecha</label>
      <!-- Campo liso como el lienzo: sin el ícono nativo; el calendario se abre al tocarlo y se escribe con el teclado. -->
      <input
        id="compra-fecha"
        class="campo-gestion [&::-webkit-calendar-picker-indicator]:hidden"
        type="date"
        bind:value={borrador.fecha}
        onclick={(ev) => {
          try {
            ev.currentTarget.showPicker()
          } catch {
            // Sin calendario (navegador viejo o sin gesto): se escribe la fecha igual.
          }
        }}
      />
    </div>
    <SelectorPedido proveedorId={borrador.proveedorId} bind:valor={borrador.pedidoId} {reposicionApi} recargar={fallaPedido} />
  </div>

  {#if puedeSumar}
    <FranjaImpuestos impuestos={borrador.impuestos} proveedor={nombreProveedor === '' ? null : nombreProveedor} {calculo} alAplicar={aplicarImpuestos} alReintentar={() => void recalcular()} bind:bloqueo={bloqueoImpuestos} />
  {/if}

  <form
    class="flex shrink-0"
    onsubmit={(ev) => {
      ev.preventDefault()
      void buscar()
    }}
  >
    <Buscador
      bind:valor={busqueda}
      bind:campo={campoBusqueda}
      etiqueta="Código o nombre"
      indicacion="Escaneá o buscá el producto para sumarlo"
      testid="buscar-producto-compra"
      invalido={codigoDesconocido !== null}
    />
  </form>

  {#if resultados.length > 0}
    <ul class="m-0 flex max-h-[15em] shrink-0 list-none flex-col overflow-y-auto rounded-[0.75em] border border-borde bg-superficie p-0" aria-label="Productos encontrados">
      {#each resultados as p (p.id)}
        <li class="border-b border-superficie-2">
          <button type="button" class="flex min-h-[3em] w-full items-center px-[1.125em] text-left hover:bg-suave" onclick={() => void elegir(p)}>{p.nombre}</button>
        </li>
      {/each}
    </ul>
  {/if}
  {#if sinResultados}
    <AvisoGestion tono="aviso" texto="No encontramos ese producto." onCerrar={() => (sinResultados = false)} />
  {/if}
  {#if codigoDesconocido !== null}
    <AvisoGestion tono="error" texto="Ese código no existe." onCerrar={() => (codigoDesconocido = null)} testid="aviso-codigo-inexistente">
      {#snippet accion()}
        <button type="button" class="boton-fila border-current font-bold text-current" onclick={abrirAlta}>Crear producto</button>
      {/snippet}
    </AvisoGestion>
  {/if}

  {#if elegido !== null}
    <form class="tarjeta-gestion shrink-0" data-testid="linea-compra" onsubmit={(ev) => void agregar(ev)}>
      <div class="flex items-center gap-[1em]">
        <p class="m-0 min-w-0 flex-1 truncate text-[1.125em] font-bold" data-testid="linea-nombre">{elegido.nombre}</p>
        {#if elegido.tipo === 'NORMAL'}
          <div class="w-[22em]">
            <Segmentado opciones={MODOS} elegido={campos.modo} onElegir={(m) => (campos.modo = m)} etiqueta="Cómo viene" testid="modo-linea" />
          </div>
        {/if}
      </div>
      <div class="flex items-end gap-[0.875em]">
        <div class="flex min-w-0 flex-1 flex-col">
          <label class="etiqueta-campo" for="linea-cantidad">{campos.modo === 'PACK' ? 'Packs' : pesable ? 'Cantidad (kg)' : 'Cantidad'}</label>
          <input
            id="linea-cantidad"
            bind:this={campoCantidad}
            bind:value={campos.cantidad}
            class="campo-gestion text-right"
            type="text"
            inputmode="decimal"
            autocomplete="off"
          />
        </div>
        {#if campos.modo === 'PACK'}
          <div class="flex min-w-0 flex-1 flex-col">
            <label class="etiqueta-campo" for="linea-unidades">Unidades por pack</label>
            <input id="linea-unidades" bind:value={campos.unidadesPorPack} class="campo-gestion text-right" type="text" inputmode="numeric" autocomplete="off" />
          </div>
        {/if}
        <div class="flex min-w-0 flex-1 flex-col">
          <label class="etiqueta-campo" for="linea-costo"
            >{campos.modo === 'PACK' ? 'Costo del pack ($)' : pesable ? 'Costo por kg ($)' : 'Costo unitario ($)'}</label
          >
          <input id="linea-costo" bind:value={campos.costo} class="campo-gestion text-right" type="text" inputmode="decimal" autocomplete="off" />
        </div>
        <!-- Mismo alto que los campos (52) para que la base quede alineada. -->
        <button type="submit" class="boton-gestion h-[3.4667em]" data-testid="agregar-linea" disabled={calculoPendiente}>{agregando ? 'Calculando…' : editandoId !== null ? 'Guardar cambio' : 'Agregar'}</button>
        {#if editandoId !== null}<button type="button" class="boton-gestion h-[3.4667em]" data-testid="cancelar-linea" onclick={cancelarEdicion}>Cancelar</button>{/if}
      </div>
      {#if campos.modo === 'PACK' && unitarioPack !== null && !sumando}
        <p class="nota-gestion m-0" data-testid="costo-unitario">Cada unidad: {formatearPantalla(unitarioPack)}</p>
      {/if}
    </form>
  {/if}

  <TablaGestion
    columnas={COLUMNAS}
    encabezados={ENCABEZADOS}
    etiqueta="Productos de la compra"
    testid="tabla-compra-nueva"
    vacia={borrador.lineas.length === 0}
  >
    {#each borrador.lineas as l (l.productoId)}
      <FilaGestion columnas={COLUMNAS} testid="compra-linea">
        {@const rev = revisiones[l.productoId]}
        {#if rev !== undefined && alertaVisible(rev)}
          {@const variacion = rev.alertaCosto ? textoVariacion(rev.variacionPb) : null}
          {@const precios = textoPreciosVistaPrevia(rev, l.pesable === true)}
          <span role="cell" class="flex min-w-0 flex-col gap-[0.25em] py-[0.125em]">
            <span class="truncate">{l.descripcion}</span>
            <span class="flex min-w-0 items-center gap-[0.5em] text-[0.875em] text-tinta-2">
              {#if variacion !== null}
                <span class={CHIP_ALERTA} data-testid="linea-alerta-variacion">{variacion}</span>
              {/if}
              {#if rev.margenBajo}
                <span class={CHIP_ALERTA} data-testid="linea-margen-bajo">! Margen bajo</span>
              {/if}
              {#if precios !== null}
                <span class="truncate tabular-nums" data-testid="linea-precios">{precios}</span>
              {/if}
            </span>
          </span>
        {:else}
          <span role="cell" class="celda-gestion">{l.descripcion}</span>
        {/if}
        <span role="cell" class="celda-gestion text-right">{detalleLinea(l)}</span>
        {#if sumando}
          {@const propio = (l.ivaPropioPb ?? null) !== null}
          <span role="cell" class="flex min-w-0 flex-col justify-center text-right text-tinta-2 tabular-nums" data-testid="linea-costo-boleta">
            <span class="truncate">{formatearPantalla(precioProveedorDe(l))}{l.pesable ? '/kg' : ''}</span>
            {#if l.modo === 'PACK'}<span class="truncate text-[0.75em]">por pack</span>{/if}
          </span>
          <span role="cell" class="flex items-center justify-end">
            <select
              class="h-[2.75em] w-full cursor-pointer appearance-none rounded-[0.75em] px-[0.5em] text-center text-[1em] font-semibold {propio ? 'border-2 border-foco bg-seleccion text-info-texto' : 'border border-borde bg-white'}"
              aria-label="IVA de {l.descripcion}"
              data-testid="linea-iva"
              value={String(ivaDeLinea(borrador, l))}
              onchange={(ev) => elegirIva(l.productoId, ev.currentTarget.value)}
            >
              {#each OPCIONES_IVA as o (o.pb)}
                <option value={String(o.pb)}>{o.etiqueta}</option>
              {/each}
            </select>
          </span>
          <span role="cell" class="flex min-w-0 flex-col justify-center text-right font-bold tabular-nums" data-testid="linea-costo-final">
            <span class="truncate">{formatearPantalla(l.costoUnitarioCentavos)}{l.pesable ? '/kg' : ''}</span>
            {#if l.modo === 'PACK'}<span class="truncate text-[0.75em] font-normal text-tinta-2">pack {formatearPantalla(l.costoPackCentavos ?? 0)}</span>{/if}
          </span>
        {:else}
          <span role="cell" class="celda-gestion text-right">{formatearPantalla(l.costoUnitarioCentavos)}{l.pesable ? '/kg' : ''}</span>
        {/if}
        <span role="cell" class="celda-gestion text-right">{formatearPantalla(importeLinea(l.costoUnitarioCentavos, l.cantidadMilesimas))}</span>
        <span role="cell" class="flex items-center justify-end gap-[0.5em]">
          <button type="button" class="boton-fila" data-testid="linea-cambiar" aria-label="Cambiar {l.descripcion}" onclick={() => void editarLinea(l)}>Cambiar</button>
          <button
            type="button"
            class="size-[2.75em] self-center cursor-pointer rounded-[0.5714em] border-0 bg-error-fondo p-0 text-[1em] text-error-texto"
            aria-label="Quitar {l.descripcion}"
            onclick={() => {
              if (editandoId === l.productoId) cancelarEdicion()
              borrador = quitarLinea(borrador, l.productoId)
            }}>✕</button
          >
        </span>
      </FilaGestion>
    {/each}
    {#snippet vacio()}<EstadoVacio texto="Escaneá o buscá un producto para sumarlo a la compra." />{/snippet}
  </TablaGestion>

  <div class="flex shrink-0 flex-wrap items-center justify-between gap-x-[1em] gap-y-[0.5em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[0.625em] leading-[normal]">
    <PagoDeCompra bind:pago={borrador.pago} hoy={hoyAR()} />
    <span class="flex items-baseline gap-[0.75em]" data-testid="compra-total">
      <span class="text-[1.0625em] text-tinta-2">Total</span>
      <span class="text-[1.875em] font-extrabold tabular-nums">{formatearPantalla(total)}</span>
    </span>
  </div>
</div>

{#if codigoAlta !== null}
  <FormProducto
    bind:this={form}
    variante="modal"
    testid="modal-nuevo-producto"
    productoId={null}
    codigoInicial={codigoAlta}
    {categorias}
    {proveedores}
    {productosApi}
    {eanApi}
    textoVolver="Volver a la compra"
    alCrear={alCrearEnAlta}
    alAbrir={(id) =>
      void productosApi.ver(id).then(productoCreado, (e) => {
        codigoAlta = null
        error = mensajeError(e)
      })}
    alCerrar={() => void cerrarAlta()}
  />
{/if}

{#if repetido !== null}
  <ModalNumeroRepetido
    mensaje={repetido}
    proveedor={nombreProveedor}
    numero={borrador.numero}
    alVolver={() => void volverDelRepetido()}
    alGuardarIgual={() => void guardar(true)}
  />
{/if}

{#if confirmandoPrecarga}
  <ModalConfirmarSimple
    titulo="Tenés otra compra a medio cargar"
    texto="Si seguís, se borra lo que habías cargado en ella."
    detalle="Con «Volver» seguís con la que estaba y la nueva no se abre."
    verbo="Reemplazarla"
    peligro
    alConfirmar={() => void tomarPrecarga()}
    alCerrar={() => {
      compraPrecargada.actual = null
      confirmandoPrecarga = false
    }}
    testid="compra-reemplazar"
  />
{/if}

{#if confirmandoDescartar}
  <MarcoModal titulo="¿Descartar esta compra?" onCerrar={() => (confirmandoDescartar = false)} tamano="h-auto max-w-[35em]" ariaCerrar="Volver a la compra" testid="descartar-compra-confirmar">
    <p class="m-0 text-[1.0625em]">Se borra todo lo que cargaste y no se guarda nada.</p>
    {#snippet pie()}
      <button type="button" class="boton-secundario boton-60" data-foco-inicial onclick={() => (confirmandoDescartar = false)}>Volver</button>
      <button
        type="button"
        class="boton-peligro boton-18"
        data-testid="descartar-compra-aceptar"
        onclick={() => {
          confirmandoDescartar = false
          reiniciarCompra()
          irA(hrefGestion('compras'))
        }}>Descartar</button
      >
    {/snippet}
  </MarcoModal>
{/if}
