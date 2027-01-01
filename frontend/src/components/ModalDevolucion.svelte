<script lang="ts">
  // Devolución de una venta (RF-33, RF-38, RN-08, RN-21, RN-22, HU-17, CP-41; ADR 0044) como los lienzos
  // C-Devolucion y F-Devolver-fiado-y-anular: se abre desde «Deshacer esta venta…» y vuelve a Ventas con la ✕, Esc
  // o Alt+V. Tres formas de la misma ventana y del mismo pedido: devolver productos (− / + con tope «disponible»; los
  // pesables, un campo de kilos, RF-33; la lectura del lector en ese campo se deshace, RN-15), devolver una venta
  // fiada (casillas y lo que pasa a deber) y anular toda la venta (devolución total). Nunca afirma un reintegro
  // automático. El PIN del Dueño se escribe en la misma ventana (con el Dueño verificado no hace falta) y viaja en
  // el POST /api/ventas/{id}/devoluciones de siempre.
  import { onMount, untrack } from 'svelte'
  import { ErrorApi, mensajeError } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import type { ComprobanteVenta } from '../lib/comprobantesApi'
  import { centavosAEntrada, formatearPantalla, parsearCentavos, formatearRestado } from '../lib/dinero'
  import {
    esDevolucionTotal,
    esPesable,
    kilosAEntrada,
    leerKilos,
    montoDevolucion,
    montoItem,
    nada,
    pasoPorTecla,
    restarUno,
    sumarUno,
    textoCompro,
    todoAlMaximo,
    type Cantidades,
  } from '../lib/devolucionCantidades'
  import type { ClienteDevolucionesApi, DetalleVenta, PedidoDevolucionVenta, ResultadoDevolucion } from '../lib/devolucionesApi'
  import { usaPreviaDevolucion, vistaDevolucionMonto, type EstadoPreviaDevolucion } from '../lib/devolucionMonto'
  import { alternarFactura, alternarSinNC, eleccionesPorMedio, mediosConSaldo, nombreMedio, validarDevolucion } from '../lib/devolucionForm'
  import { renglonesResumen, seDevuelveRepite } from '../lib/devolucionResumen'
  import { avisoFacturas, bloqueoDeVenta, debeRecargarFacturas, type EstadoFacturas } from '../lib/notaCredito'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { esErrorDePin, pinDesdeTexto, pinDirecto } from '../lib/ventanaPin'
  import { numeroComprobante, numeroVentaCorto } from '../lib/ventasLista'
  import { operador } from '../stores/operador.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { idDeEvento, teclaDe } from '../teclado/mapa'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import CampoPin from './base/CampoPin.svelte'
  import Casilla from './base/Casilla.svelte'
  import Circulos from './base/Circulos.svelte'
  import Icono from './base/Icono.svelte'
  import Ventana from './base/Ventana.svelte'
  import ErrorCampo from './base/ErrorCampo.svelte'

  type Motivo = 'vencido' | 'equivoco' | 'otro'
  const MOTIVOS: { id: Motivo; nombre: string }[] = [
    { id: 'vencido', nombre: 'Vencido o en mal estado' },
    { id: 'equivoco', nombre: 'Se equivocó' },
    { id: 'otro', nombre: 'Otro' },
  ]

  let {
    detalle,
    comprobantes,
    estadoFacturas,
    devolucionesApi,
    anular = false,
    onReintentarFacturas,
    onRecargarFacturas,
    onEnviandoChange,
    onListo,
    onVolver,
  }: {
    detalle: DetalleVenta
    comprobantes: ComprobanteVenta[]
    estadoFacturas: EstadoFacturas
    devolucionesApi: Pick<ClienteDevolucionesApi, 'registrarDevolucion'> & Partial<Pick<ClienteDevolucionesApi, 'previaDevolucion'>>
    /** «Anular toda la venta»: todo al máximo (devolución total). */
    anular?: boolean
    onReintentarFacturas: () => void
    /** El backend pidió elegir factura y no hay tarjetas: recargar el listado. */
    onRecargarFacturas: () => void
    onEnviandoChange: (v: boolean) => void
    onListo: (res: ResultadoDevolucion) => void
    onVolver: () => void
  } = $props()

  const audio = crearAudioWeb()
  const MARCA_ELEGIDO = 'bg-azul-claro shadow-[inset_0.25rem_0_0_var(--color-azul)]'
  const items = $derived(detalle.itemsDevolvibles)

  // Estado inicial desde las props (la ventana se monta de nuevo en cada apertura).
  let cantidades = $state<Cantidades>({})
  let eleccionNC = $state<Record<string, { comprobanteId: number | null; sin: boolean }>>({})
  let tramosTexto = $state<Record<string, string>>({})
  // Campo de kilos de cada pesable (texto tal cual) y su error, si no se puede leer o pasa lo disponible.
  let kilosTexto = $state<Record<number, string>>({})
  let errorKilos = $state<Record<number, string>>({})
  let motivo = $state<Motivo | null>(null)
  let motivoOtro = $state('')
  let error = $state<string | null>(null)
  let enviando = $state(false)
  let campoOtro: HTMLInputElement | undefined = $state()
  let pin = $state('')
  let campoPin: HTMLInputElement | undefined = $state()
  const sinPin = $derived(pinDirecto(operador.operador))
  let dialogo: HTMLDivElement | undefined = $state()

  onMount(() => {
    cantidades = anular ? todoAlMaximo(detalle.itemsDevolvibles) : nada(detalle.itemsDevolvibles)
    const k: Record<number, string> = {}
    for (const it of detalle.itemsDevolvibles) if (esPesable(it)) k[it.itemId] = kilosAEntrada(cantidades[it.itemId] ?? 0)
    kilosTexto = k
    if (motivoLibre) campoOtro?.focus()
    else dialogo?.focus()
    return () => onEnviandoChange(false)
  })

  const mediosActivos = $derived(mediosConSaldo(detalle.mediosRemanentes))
  const esMixto = $derived(mediosActivos.length > 1)
  const elecciones = $derived(eleccionesPorMedio(mediosActivos, detalle.pagos, comprobantes))
  const soloFiado = $derived(!anular && mediosActivos.length === 1 && mediosActivos[0].medio === 'FIADO')
  /** Al anular o devolver un fiado, el motivo se escribe; en la devolución común se elige. */
  const motivoLibre = $derived(anular || soloFiado)
  const hayQueElegir = $derived(Object.values(elecciones).some((e) => e.modo === 'elegir'))
  const mostrarReparto = $derived(esMixto || hayQueElegir)
  const bloqueo = $derived(bloqueoDeVenta(comprobantes))
  const textoAviso = $derived(avisoFacturas(estadoFacturas))

  const total = $derived(esDevolucionTotal(items, cantidades))
  // T-NUE-160: con descuento por monto, lo que se devuelve en una parcial lo dice la previa del backend (RN-18).
  const elegidos = $derived(items.flatMap((it) => ((cantidades[it.itemId] ?? 0) > 0 ? [{ itemId: it.itemId, cantidadMilesimas: cantidades[it.itemId] }] : [])))
  const conPrevia = $derived(usaPreviaDevolucion(detalle.venta.items) && !total && elegidos.length > 0)
  let reintento = $state(0)
  const clavePrevia = $derived(conPrevia ? `${reintento}|${elegidos.map((e) => `${e.itemId}:${e.cantidadMilesimas}`).join(',')}` : null)
  let respuestaPrevia = $state<{ clave: string; estado: EstadoPreviaDevolucion } | null>(null)
  let pedidoPrevia = 0
  $effect(() => {
    const clave = clavePrevia
    if (clave === null) return
    const n = ++pedidoPrevia
    const llego = (estado: EstadoPreviaDevolucion): void => {
      if (n === pedidoPrevia) respuestaPrevia = { clave, estado }
    }
    const pedido = untrack(() => devolucionesApi.previaDevolucion?.(detalle.venta.id, { total: false, items: elegidos }))
    pedido?.then(
      (previa) => llego({ fase: 'lista', previa }),
      (error: unknown) => llego({ fase: 'error', error }),
    )
  })
  const estadoPrevia = $derived<EstadoPreviaDevolucion>(respuestaPrevia !== null && respuestaPrevia.clave === clavePrevia ? respuestaPrevia.estado : { fase: 'calculando' })
  const previa = $derived(conPrevia && estadoPrevia.fase === 'lista' ? estadoPrevia.previa : null)
  const vistaMonto = $derived(conPrevia ? vistaDevolucionMonto(estadoPrevia, detalle.venta.descuentoMonto?.montoMinimoCentavos ?? null) : null)
  /** Sin importe todavía (o sin plata): no hay reparto que mostrar ni nada que registrar. */
  const sinImporte = $derived(vistaMonto !== null && !vistaMonto.habilitado)

  const monto = $derived(total ? detalle.remanenteCentavos : conPrevia ? (previa?.montoCentavos ?? 0) : montoDevolucion(items, cantidades))

  // Con un solo medio, el tramo es todo lo que vuelve (no hay nada que repartir a mano). Con la previa, los medios
  // arrancan con su reparto hasta que el cajero escribe otro.
  const tramosEfectivos = $derived.by<Record<string, string>>(() => {
    if (esMixto && previa !== null && Object.keys(tramosTexto).length === 0) {
      return Object.fromEntries(previa.medios.filter((p) => p.montoCentavos > 0).map((p) => [p.medio, centavosAEntrada(p.montoCentavos)]))
    }
    if (esMixto) return tramosTexto
    const m = mediosActivos[0]
    return m ? { [m.medio]: centavosAEntrada(monto) } : {}
  })

  const porMedio = $derived.by(() => {
    if (!esMixto) return mediosActivos.slice(0, 1).map((m) => ({ medio: m.medio, montoCentavos: monto }))
    if (total) return mediosActivos.map((m) => ({ medio: m.medio, montoCentavos: m.disponible }))
    return mediosActivos.map((m) => ({ medio: m.medio, montoCentavos: parsearCentavos(tramosEfectivos[m.medio] ?? '') ?? 0 }))
  })
  const renglones = $derived(renglonesResumen({ montoCentavos: monto, porMedio, elecciones, eleccionNC, comprobantes, total }))
  const textoMotivo = $derived(
    motivoLibre || motivo === 'otro' ? motivoOtro : motivo === null ? '' : (MOTIVOS.find((m) => m.id === motivo)?.nombre ?? ''),
  )
  const notasCredito = $derived(renglones.filter((r) => r.negrita === 'Nota de Crédito C'))
  const cliente = $derived(detalle.venta.cliente ?? null)
  const facturasVigentes = $derived(
    comprobantes.filter((c) => c.tipoCbte === 11 && (c.estado === 'FacturadaCAE' || c.estado === 'ConNCParcial') && (c.saldoCentavos ?? 0) > 0).length,
  )
  const ROTULO_ANULAR: Record<string, string> = {
    EFECTIVO: 'Efectivo · sale del cajón',
    TRANSFERENCIA: 'Devolvele vos por transferencia',
    QR: 'Devolvele vos por QR',
    TARJETA: 'Tarjeta · anulala en la terminal',
    FIADO: 'Fiado · se descuenta de la cuenta del cliente',
  }
  const rotuloMedio = (m: string): string =>
    m === 'EFECTIVO' ? 'Devolvele en efectivo' : m === 'FIADO' ? 'Se descuenta de la cuenta del cliente' : (ROTULO_ANULAR[m] && m !== 'TARJETA' ? ROTULO_ANULAR[m] : `Devolvele por ${nombreMedio(m)}`)

  const guardaRafaga = crearGuardaRafaga<{ pin: string; motivoOtro: string; tramosTexto: Record<string, string>; kilosTexto: Record<number, string> }>({
    capturar: () => ({ pin, motivoOtro, tramosTexto: { ...tramosEfectivos }, kilosTexto: { ...kilosTexto } }),
    aplicar: (s) => {
      pin = s.pin
      motivoOtro = s.motivoOtro
      tramosTexto = { ...s.tramosTexto }
      for (const it of items) if (esPesable(it)) escribirKilos(it.itemId, it.disponibleMilesimas, s.kilosTexto[it.itemId] ?? '')
    },
    esDeRafaga,
  })

  function cambiar(itemId: number, valor: number): void {
    cantidades = { ...cantidades, [itemId]: valor }
    error = null
  }

  /** Campo de kilos: guarda el texto y, si se lee bien, la cantidad en gramos; si no, la marca con error. */
  function escribirKilos(itemId: number, disponible: number, texto: string): void {
    kilosTexto = { ...kilosTexto, [itemId]: texto }
    const r = leerKilos(texto, disponible)
    const { [itemId]: _, ...resto } = errorKilos
    errorKilos = 'mensaje' in r ? { ...resto, [itemId]: r.mensaje } : resto
    cantidades = { ...cantidades, [itemId]: 'mensaje' in r ? 0 : r.milesimas }
    error = null
  }

  // Renglón elegido con el teclado (propuesta 0161-35); null hasta usar ↑/↓, + o -: con el mouse no cambia nada.
  let elegido = $state<number | null>(null)

  /** + y - (las teclas del mapa) hacen lo de «Más» y «Menos»; en un campo escriben (RN-15). */
  function alTeclearPaso(ev: KeyboardEvent): void {
    if (anular || enviando || ev.ctrlKey || ev.altKey || ev.metaKey || esDeRafaga(ev)) return
    if (ev.target instanceof HTMLElement && ev.target.matches('input:not([type="checkbox"]):not([type="radio"]), textarea, select')) return
    const id = idDeEvento(ev)
    const mapa = teclado.estado.mapa
    const tecla = (accion: string, defecto: string): string => (mapa ? (teclaDe(mapa, accion) ?? defecto) : defecto)
    const paso =
      id === tecla('sumar_uno', '+') ? 'sumar' : id === tecla('restar_uno', '-') ? 'restar' : ev.key === 'ArrowUp' ? 'subir' : ev.key === 'ArrowDown' ? 'bajar' : null
    if (paso === null) return
    // En los círculos de «Motivo» las flechas eligen el motivo.
    if ((paso === 'subir' || paso === 'bajar') && ev.target instanceof HTMLElement && ev.target.matches('input[type="radio"], [role="radio"]')) return
    // En un fiado, el de una sola unidad va con casilla, sin botones.
    const conBotones = soloFiado ? items.filter((it) => it.disponibleMilesimas > 1000) : items
    const r = pasoPorTecla(conBotones, cantidades, elegido, paso)
    if (r === null) return
    ev.preventDefault()
    elegido = r.elegido
    if (r.cantidad !== undefined) cambiar(r.elegido, r.cantidad)
  }

  function elegirMotivo(m: Motivo): void {
    motivo = m
    error = null
    if (m === 'otro') queueMicrotask(() => campoOtro?.focus())
  }

  function fijarEnviando(v: boolean): void {
    enviando = v
    onEnviandoChange(v)
  }

  /** Enter o el botón del pie: valida y registra. */
  export function confirmar(): void {
    if (enviando) return
    if (sinImporte) {
      audio.error()
      return
    }
    const conError = items.find((it) => errorKilos[it.itemId])
    if (conError) {
      audio.error()
      error = errorKilos[conError.itemId]
      document.querySelector<HTMLInputElement>(`[data-testid="devolucion-item-kilos"][data-item-id="${conError.itemId}"]`)?.focus()
      return
    }
    const r = validarDevolucion({
      itemsDevolvibles: items,
      devolucionTotal: total,
      cantidadesTexto: {},
      cantidades,
      mostrarReparto,
      mediosActivos,
      tramosTexto: tramosEfectivos,
      elecciones,
      eleccionNC,
      bloqueo,
      motivo: textoMotivo,
    })
    if (!r.ok) {
      audio.error()
      const sinEscribir = motivoLibre && motivoOtro.trim() === ''
      error = r.foco !== 'motivo' ? r.mensaje : sinEscribir ? 'Escribí el motivo.' : !motivoLibre && motivo === null ? 'Elegí el motivo de la devolución.' : r.mensaje
      if (r.foco === 'motivo' && (motivoLibre || motivo === 'otro')) campoOtro?.focus()
      return
    }
    error = null
    void registrar(r.pedido)
  }

  async function registrar(pedido: PedidoDevolucionVenta): Promise<void> {
    fijarEnviando(true)
    try {
      const res = await devolucionesApi.registrarDevolucion(detalle.venta.id, { ...pedido, pin: sinPin ? '' : pin })
      onListo(res)
    } catch (e) {
      audio.error()
      error = mensajeError(e)
      if (e instanceof ErrorApi && esErrorDePin(e.codigo)) {
        pin = ''
        if (e.codigo === 'pin_requerido') await operador.alPinRequerido()
        campoPin?.focus()
      } else if (e instanceof ErrorApi && debeRecargarFacturas(e.codigo, comprobantes.length)) onRecargarFacturas()
    } finally {
      fijarEnviando(false)
    }
  }

  /** Esc o Alt+V: vuelve a Ventas (salvo con el pedido en vuelo). */
  export function volver(): boolean {
    if (enviando) return true
    onVolver()
    return true
  }
</script>

{#snippet eleccionFactura(medio: string)}
  {@const el = elecciones[medio]}
  {@const sel = eleccionNC[medio]}
  {#if el && el.modo === 'elegir'}
    <div data-testid="nc-eleccion-{medio}" class="flex flex-col gap-1.5">
      <span class="text-minimo font-semibold text-tinta-suave">¿De qué factura?</span>
      {#each el.candidatos as k (k.comprobanteId)}
        {@const f = comprobantes.find((x) => x.id === k.comprobanteId)}
        <button
          type="button"
          tabindex="-1"
          data-testid="nc-factura-{medio}-{k.comprobanteId}"
          aria-pressed={sel?.comprobanteId === k.comprobanteId}
          disabled={enviando}
          class="cursor-pointer rounded-control border px-2.5 py-1.5 text-left text-control {sel?.comprobanteId === k.comprobanteId
            ? 'border-azul bg-azul-claro font-bold'
            : 'border-borde-control bg-superficie hover:bg-azul-muy-claro'}"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={() => {
            eleccionNC = alternarFactura(eleccionNC, medio, k.comprobanteId)
            error = null
          }}
        >
          Factura C {f?.numero != null ? numeroComprobante(f.puntoVenta, f.numero) : ''}
          <span class="block text-detalle font-normal text-tinta-suave">Pago {formatearPantalla(k.montoCentavos)} · Saldo {formatearPantalla(k.saldoCentavos)}</span>
        </button>
      {/each}
      {#if el.puedeSinNotaCredito}
        <button
          type="button"
          tabindex="-1"
          data-testid="nc-sin-{medio}"
          aria-pressed={sel?.sin === true}
          disabled={enviando}
          class="cursor-pointer rounded-control border px-2.5 py-1.5 text-left text-control {sel?.sin ? 'border-azul bg-azul-claro font-bold' : 'border-borde-control bg-superficie hover:bg-azul-muy-claro'}"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={() => {
            eleccionNC = alternarSinNC(eleccionNC, medio)
            error = null
          }}
        >
          Sin nota de crédito
          <span class="block text-detalle font-normal text-tinta-suave">Pago sin factura (hasta {formatearPantalla(el.maxSinNotaCreditoCentavos)})</span>
        </button>
      {/if}
    </div>
  {/if}
{/snippet}

{#snippet avisos()}
  {#if textoAviso}
    <div data-testid="aviso-facturas">
      <Aviso tipo="atencion" texto={textoAviso}>
        {#snippet acciones()}
          {#if estadoFacturas === 'error'}
            <Boton tamano="chico" sinFoco data-testid="btn-reintentar-facturas" onclick={onReintentarFacturas}>Reintentar</Boton>
          {/if}
        {/snippet}
      </Aviso>
    </div>
  {/if}
  {#if bloqueo}
    <Aviso tipo="atencion" titulo={bloqueo.mensaje} rol="alert" testid="nc-bloqueo" />
  {/if}
{/snippet}

{#snippet lineaError()}
  {#if error}
    <ErrorCampo como="p" detalle icono={14}>{error}</ErrorCampo>
  {/if}
{/snippet}

{#snippet candado(texto: string)}
  {#if !sinPin}
  <div class="flex items-center gap-2.5 rounded-control border border-linea bg-fondo px-2.5 py-2">
    <Icono nombre="candado" tamano={17} class="text-tinta-suave" />
    <span class="min-w-0 flex-1 text-detalle text-tinta-suave">{texto}</span>
      <CampoPin
        value={pin}
        disabled={enviando}
        bind:elemento={campoPin}
        oninput={(ev) => {
          const c = ev.currentTarget as HTMLInputElement
          const v = pinDesdeTexto(c.value)
          if (!guardaRafaga.restaurarSi(ev, (s) => v === s.pin)) {
            pin = v
            error = null
          }
          c.value = pin
        }}
      />
  </div>
  {/if}
{/snippet}

<!-- T-NUE-160: «Se devuelve» según la previa (láminas C-Devolucion-*). -->
{#snippet seDevuelveMonto()}
  {#if vistaMonto}
    <div class="flex flex-col gap-2.5" data-testid="devolucion-monto">
      <div class="rounded-control border border-linea px-3 py-2">
        <div class="text-minimo font-bold text-tinta-suave">Se devuelve</div>
        <div class="text-precio leading-tight font-black tracking-[-0.03em] {vistaMonto.habilitado ? '' : 'text-tinta-suave'}">{vistaMonto.seDevuelve}</div>
      </div>
      {#if vistaMonto.renglones.length > 0}
        <div class="rounded-control border border-linea text-control">
          {#each vistaMonto.renglones as r (r.rotulo)}
            <div class="flex min-h-9 items-center gap-2 border-b border-linea-renglon px-3 py-1 last:border-b-0">
              <span class="min-w-0 flex-1">{r.rotulo}{#if r.nota}<span class="block text-detalle text-tinta-suave">{r.nota}</span>{/if}</span>
              <b class="whitespace-nowrap">{r.valor}</b>
            </div>
          {/each}
        </div>
      {/if}
      {#if vistaMonto.aviso}
        <Aviso tipo="error" rol="alert" titulo={vistaMonto.aviso}>
          {#snippet acciones()}
            {#if vistaMonto.reintentar}<Boton tamano="chico" sinFoco data-testid="devolucion-reintentar" onclick={() => (reintento += 1)}>Probar de nuevo</Boton>{/if}
          {/snippet}
        </Aviso>
      {/if}
    </div>
  {/if}
{/snippet}

{#snippet campoMotivo()}
  <Campo
    bind:elemento={campoOtro}
    rotulo="Motivo"
    maxlength={500}
    data-testid="devolucion-motivo-otro"
    value={motivoOtro}
    oninput={(ev) => {
      const v = (ev.currentTarget as HTMLInputElement).value
      if (guardaRafaga.restaurarSi(ev, (s) => v === s.motivoOtro)) return
      motivoOtro = v
      error = null
    }}
  />
{/snippet}

<!-- − cantidad +, o los kilos de un pesable. -->
{#snippet cantidad(it: (typeof items)[number])}
  {@const cant = cantidades[it.itemId] ?? 0}
  {#if esPesable(it)}
    <span class="flex items-center gap-1">
      <input
        type="text"
        inputmode="decimal"
        autocomplete="off"
        aria-label="Kilos de {it.descripcion}"
        aria-invalid={errorKilos[it.itemId] ? 'true' : undefined}
        data-testid="devolucion-item-kilos"
        data-item-id={it.itemId}
        disabled={enviando || it.disponibleMilesimas <= 0}
        class="h-8.5 w-20 rounded-control border bg-superficie px-2 text-right font-bold {errorKilos[it.itemId] ? 'border-2 border-error' : 'border-borde-control'}"
        placeholder="0,000"
        value={kilosTexto[it.itemId] ?? ''}
        oninput={(ev) => {
          const v = (ev.currentTarget as HTMLInputElement).value
          if (guardaRafaga.restaurarSi(ev, (s) => v === (s.kilosTexto[it.itemId] ?? ''))) return
          escribirKilos(it.itemId, it.disponibleMilesimas, v)
        }}
      />
      <span class="text-detalle text-tinta-suave">kg</span>
    </span>
  {:else}
    <span class="flex items-center gap-1">
      <Boton tamano="renglon" sinFoco soloIcono icono="menos" nombre="Menos" class="size-6.5!" data-testid="devolucion-menos" disabled={enviando || cant <= 0} onclick={() => cambiar(it.itemId, restarUno(it, cant))} />
      <b data-testid="devolucion-item-cantidad" class="w-7 text-center">{String(cant / 1000)}</b>
      <Boton tamano="renglon" sinFoco soloIcono icono="mas" nombre="Más" class="size-6.5!" data-testid="devolucion-mas" disabled={enviando || cant >= it.disponibleMilesimas} onclick={() => cambiar(it.itemId, sumarUno(it, cant))} />
    </span>
  {/if}
{/snippet}

<Ventana
  bind:dialogo
  titulo={anular
    ? `¿Anular la venta ${numeroVentaCorto(detalle.venta.numeroTicket)}?`
    : soloFiado
      ? `Devolver · venta ${numeroVentaCorto(detalle.venta.numeroTicket)} fiada`
      : `Devolver productos de la venta ${numeroVentaCorto(detalle.venta.numeroTicket)}`}
  idTitulo="titulo-devolucion"
  onCerrar={() => volver()}
  ariaCerrar="Volver a Ventas"
  cerrarDeshabilitado={enviando}
  tamano={anular ? 'max-w-130' : soloFiado ? 'max-w-135' : 'max-w-225'}
  testid="panel-devolucion"
  cuidaFoco="gestion"
  onkeydown={(ev) => {
    guardaRafaga.alTeclear(ev)
    alTeclearPaso(ev)
  }}
>
  {@render avisos()}
  {#if anular}
    <p class="m-0 text-control">Se devuelve <b>toda</b> la venta: <b>{formatearPantalla(monto)}</b>.</p>
    <div class="rounded-control border border-linea text-control" data-testid="devolucion-resumen">
      {#each porMedio as p (p.medio)}
        <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5 last:border-b-0">
          <span class="min-w-0 flex-1">{ROTULO_ANULAR[p.medio] ?? nombreMedio(p.medio)}</span>
          <b>{formatearPantalla(p.montoCentavos)}</b>
        </div>
      {/each}
    </div>
    {#if facturasVigentes > 0}
      <Aviso
        tipo="atencion"
        titulo={facturasVigentes === 1 ? 'Tiene 1 factura.' : `Tiene ${facturasVigentes} facturas.`}
        texto={facturasVigentes === 1 ? 'Se hace su nota de crédito.' : 'Se hace una nota de crédito por cada una.'}
      />
    {/if}
    {@render campoMotivo()}
    {@render lineaError()}
    {@render candado('Anular una venta pide el PIN del Dueño.')}
  {:else if soloFiado}
    <div class="overflow-hidden rounded-control border border-linea text-control">
      <div class="flex h-6.5 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white">
        <span class="w-6"></span><span class="min-w-0 flex-1">Producto</span><span class="w-28 text-right">Devuelve</span><span class="w-22 text-right">Importe</span>
      </div>
      {#each items as it (it.itemId)}
        {@const cant = cantidades[it.itemId] ?? 0}
        {@const sub = montoItem(it, cant)}
        <div data-testid="devolucion-item" data-item-id={it.itemId} data-seleccionado={elegido === it.itemId ? 'true' : undefined} class="flex min-h-9 items-center gap-2.5 border-b border-linea-renglon px-3 last:border-b-0 {elegido === it.itemId ? MARCA_ELEGIDO : ''}">
          <span class="w-6">
            <Casilla
              etiqueta="Devolver {it.descripcion}"
              checked={cant > 0}
              disabled={enviando || it.disponibleMilesimas <= 0}
              onchange={(marcada) => {
                if (esPesable(it)) escribirKilos(it.itemId, it.disponibleMilesimas, kilosAEntrada(marcada ? it.disponibleMilesimas : 0))
                else cambiar(it.itemId, marcada ? it.disponibleMilesimas : 0)
              }}
            />
          </span>
          <span class="line-clamp-2 min-w-0 flex-1 leading-tight wrap-anywhere">{it.descripcion}</span>
          <span class="flex w-28 justify-end">
            {#if esPesable(it) || it.disponibleMilesimas > 1000}
              {@render cantidad(it)}
            {:else}
              <span><span data-testid="devolucion-item-cantidad">{cant / 1000}</span> de {it.disponibleMilesimas / 1000}</span>
            {/if}
          </span>
          <span class="w-22 text-right" data-testid="devolucion-item-subtotal">{sub > 0 ? formatearPantalla(sub) : '—'}</span>
        </div>
      {/each}
    </div>
    <Aviso tipo="info" titulo={cliente ? `La venta fue fiada a ${cliente.nombre}.` : 'La venta fue fiada.'} texto="No sale plata de la caja: se le descuenta de lo que debe." />
    {@render seDevuelveMonto()}
    {#if !sinImporte}
    <div class="rounded-control border border-linea text-control" data-testid="devolucion-resumen">
      {#if cliente}
        <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5">
          <span class="flex-1">Debe ahora</span><b>{formatearPantalla(cliente.saldoCentavos)}</b>
        </div>
      {/if}
      <div class="flex min-h-7.5 items-center gap-2 px-2.5 {cliente ? 'border-b border-linea-renglon' : ''}">
        <span class="flex-1">Se le descuenta</span><b>{monto > 0 ? formatearRestado(monto) : formatearPantalla(monto)}</b>
      </div>
      {#if cliente}
        {@const queda = cliente.saldoCentavos - monto}
        <div class="flex min-h-7.5 items-center gap-2 px-2.5 font-bold">
          <span class="flex-1">{queda < 0 ? 'Le queda a favor' : 'Va a deber'}</span><b>{formatearPantalla(Math.abs(queda))}</b>
        </div>
      {/if}
    </div>
    {#each notasCredito as r, i (i)}
      <Aviso tipo="info" titulo="Sale la Nota de Crédito C" texto={r.despues.trim()} />
    {/each}
    {/if}
    {@render campoMotivo()}
    {@render lineaError()}
    {@render candado('La devolución pide el PIN del Dueño.')}
    <p class="m-0 text-detalle text-tinta-suave">El descuento se aplica primero a esta misma compra. Si ya la había pagado, le queda saldo a favor.</p>
  {:else}
    <div class="flex items-start gap-4">
      <div class="flex min-w-0 flex-[1.8] flex-col gap-2.5">
        <div class="rounded-control border border-linea">
          {#each items as it (it.itemId)}
            {@const cant = cantidades[it.itemId] ?? 0}
            <div
              data-testid="devolucion-item"
              data-item-id={it.itemId}
              data-seleccionado={elegido === it.itemId ? 'true' : undefined}
              class="flex min-h-9.5 items-center gap-2.5 border-b border-linea-renglon px-3 last:border-b-0 {cant > 0 ? '' : 'text-tinta-suave'} {elegido === it.itemId ? MARCA_ELEGIDO : ''}"
            >
              <span class="line-clamp-2 min-w-0 flex-1 leading-tight wrap-anywhere {cant > 0 ? 'font-semibold' : ''}">{it.descripcion}</span>
              <span class="text-detalle whitespace-nowrap text-tinta-suave">{textoCompro(it)}</span>
              {@render cantidad(it)}
              <b class="w-20 shrink-0 text-right" data-testid="devolucion-item-subtotal">{formatearPantalla(montoItem(it, cant))}</b>
            </div>
          {/each}
        </div>
        <div>
          <Circulos rotulo="Motivo" horizontal opciones={MOTIVOS} elegido={motivo} onElegir={elegirMotivo} testid="devolucion-motivo" deshabilitado={enviando} />
          {#if motivo === 'otro'}
            <Campo
              bind:elemento={campoOtro}
              rotulo="Otro motivo"
              rotuloOculto
              class="mt-1.5"
              maxlength={500}
              placeholder="Escribí el motivo"
              data-testid="devolucion-motivo-otro"
              value={motivoOtro}
              oninput={(ev) => {
                const v = (ev.currentTarget as HTMLInputElement).value
                if (guardaRafaga.restaurarSi(ev, (s) => v === s.motivoOtro)) return
                motivoOtro = v
                error = null
              }}
            />
          {/if}
        </div>
        {@render candado('Pide el PIN del Dueño y queda registrado.')}
        {@render lineaError()}
        {#if !error && motivo === null}
          <p class="m-0 text-detalle text-tinta-suave">Falta elegir el motivo para poder devolver.</p>
        {/if}
      </div>
      <div class="flex min-w-0 flex-1 flex-col gap-2.5">
        {#if vistaMonto}
          {@render seDevuelveMonto()}
        {:else if !seDevuelveRepite(porMedio, monto)}
          <div class="rounded-control border border-linea px-3 py-2">
            <div class="text-minimo font-bold text-tinta-suave">Se devuelve</div>
            <div class="text-precio leading-tight font-black tracking-[-0.03em]">{formatearPantalla(monto)}</div>
          </div>
        {/if}
        {#if !sinImporte}
        <div class="rounded-control border border-linea text-control" data-testid="devolucion-resumen">
          {#each porMedio as p (p.medio)}
            <div class="flex min-h-9 items-center gap-2 border-b border-linea-renglon px-3 last:border-b-0">
              <span class="min-w-0 flex-1">{rotuloMedio(p.medio)}</span>
              <b>{formatearPantalla(p.montoCentavos)}</b>
            </div>
          {/each}
          {#each notasCredito as r, i (i)}
            <p class="m-0 border-t border-linea-renglon px-3 py-2">{r.antes}<b>{r.negrita}</b>{r.despues}</p>
          {/each}
        </div>
        {#if monto > 0 && notasCredito.length === 0 && !bloqueo && estadoFacturas === 'listo' && !hayQueElegir && !previa?.notaCredito}
          <Aviso tipo="info" titulo="No sale nota de crédito." texto="Lo devuelto no tiene una factura para anular." />
        {/if}
        {#if mostrarReparto && !total}
          {#each mediosActivos as m (m.medio)}
            {#if esMixto}
              <Campo
                rotulo="{nombreMedio(m.medio)} (máx. {formatearPantalla(m.disponible)})"
                id="tramo-{m.medio}"
                inputmode="decimal"
                derecha
                placeholder="0"
                value={tramosEfectivos[m.medio] ?? ''}
                oninput={(ev) => {
                  const v = (ev.currentTarget as HTMLInputElement).value
                  if (guardaRafaga.restaurarSi(ev, (s) => v === (s.tramosTexto[m.medio] ?? ''))) return
                  tramosTexto = { ...tramosEfectivos, [m.medio]: v }
                  error = null
                }}
              />
            {/if}
            {@render eleccionFactura(m.medio)}
          {/each}
        {/if}
        {/if}
      </div>
    </div>
  {/if}

  {#snippet pie()}
    <Boton sinFoco data-testid="devolucion-volver" disabled={enviando} onclick={() => volver()}>Volver</Boton>
    <Boton
      variante="peligro-lleno"
      sinFoco
      data-testid="btn-confirmar-devolucion"
      disabled={enviando || bloqueo !== null || sinImporte}
      aria-label={enviando || sinPin || sinImporte ? undefined : anular ? 'Anular la venta · PIN' : `Devolver ${formatearPantalla(monto)} · PIN`}
      onclick={() => confirmar()}>{enviando ? 'Registrando…' : anular ? 'Anular la venta' : (vistaMonto?.boton ?? `Devolver ${formatearPantalla(monto)}`)}</Boton
    >
  {/snippet}
</Ventana>
