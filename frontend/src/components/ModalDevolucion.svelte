<script lang="ts">
  // Devolución de una venta (RF-33, RF-38, RN-08, RN-21, RN-22, HU-17, CP-41; ADR 0044) como el lienzo Devolución
  // (T-DIS-04 carril D): ventana propia de 900×620 que se abre desde Consultar ventas y vuelve a ella con la ✕, Esc o
  // Alt+V. − / + por línea con tope «disponible» (los pesables, un campo de kilos con el mismo tope: decisión 10,
  // RF-33; la lectura del lector en ese campo se deshace con error, RN-15), motivo obligatorio en píldoras
  // («Otro» se escribe), recuadro «Devolvele $X por <medio>» (nunca afirma un reintegro automático) y la NC contra
  // la factura que corresponde, con la elección de factura cuando hay varias. El PIN del Dueño se pide en la
  // ventanita (stores/ventanaPin) y viaja en el mismo POST /api/ventas/{id}/devoluciones de siempre. «Anular venta»
  // abre esta misma ventana con todo al máximo: el pedido sale como devolución total.
  import Candado from './configuracion/Candado.svelte'
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import type { ComprobanteVenta } from '../lib/comprobantesApi'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import {
    esDevolucionTotal,
    esPesable,
    kilosAEntrada,
    leerKilos,
    montoDevolucion,
    montoItem,
    nada,
    restarUno,
    sumarUno,
    textoCompro,
    todoAlMaximo,
    type Cantidades,
  } from '../lib/devolucionCantidades'
  import type { ClienteDevolucionesApi, DetalleVenta, ResultadoDevolucion } from '../lib/devolucionesApi'
  import { alternarFactura, alternarSinNC, eleccionesPorMedio, mediosConSaldo, nombreMedio, validarDevolucion } from '../lib/devolucionForm'
  import { renglonesResumen } from '../lib/devolucionResumen'
  import { avisoFacturas, bloqueoDeVenta, debeRecargarFacturas, type EstadoFacturas } from '../lib/notaCredito'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { esErrorDePin, lineaPinDevolucion, resultadoErrorPin } from '../lib/ventanaPin'
  import { numeroComprobante, numeroVenta } from '../lib/ventasLista'
  import { ventanaPin } from '../stores/ventanaPin.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import MarcoModal from './marco/MarcoModal.svelte'
  import Pildoras from './marco/Pildoras.svelte'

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
    ncInicial = null,
    onReintentarFacturas,
    onRecargarFacturas,
    onEnviandoChange,
    onListo,
    onVolver,
  }: {
    detalle: DetalleVenta
    comprobantes: ComprobanteVenta[]
    estadoFacturas: EstadoFacturas
    devolucionesApi: Pick<ClienteDevolucionesApi, 'registrarDevolucion'>
    /** «Anular venta»: todo al máximo (devolución total). */
    anular?: boolean
    /** «Hacer nota de crédito» sobre una factura: queda elegida para su medio. */
    ncInicial?: { medio: string; comprobanteId: number; montoCentavos: number } | null
    onReintentarFacturas: () => void
    /** El backend pidió elegir factura y no hay tarjetas: recargar el listado. */
    onRecargarFacturas: () => void
    onEnviandoChange: (v: boolean) => void
    onListo: (res: ResultadoDevolucion) => void
    onVolver: () => void
  } = $props()

  const audio = crearAudioWeb()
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
  let dialogo: HTMLDivElement | undefined = $state()

  onMount(() => {
    cantidades = anular ? todoAlMaximo(detalle.itemsDevolvibles) : nada(detalle.itemsDevolvibles)
    const k: Record<number, string> = {}
    for (const it of detalle.itemsDevolvibles) if (esPesable(it)) k[it.itemId] = kilosAEntrada(cantidades[it.itemId] ?? 0)
    kilosTexto = k
    if (ncInicial) {
      eleccionNC = { [ncInicial.medio]: { comprobanteId: ncInicial.comprobanteId, sin: false } }
      tramosTexto = { [ncInicial.medio]: centavosAEntrada(ncInicial.montoCentavos) }
    }
    dialogo?.focus()
    return () => onEnviandoChange(false)
  })

  const mediosActivos = $derived(mediosConSaldo(detalle.mediosRemanentes))
  const esMixto = $derived(mediosActivos.length > 1)
  const elecciones = $derived(eleccionesPorMedio(mediosActivos, detalle.pagos, comprobantes))
  const hayQueElegir = $derived(Object.values(elecciones).some((e) => e.modo === 'elegir'))
  const mostrarReparto = $derived(esMixto || hayQueElegir)
  const bloqueo = $derived(bloqueoDeVenta(comprobantes))
  const textoAviso = $derived(avisoFacturas(estadoFacturas))

  const total = $derived(esDevolucionTotal(items, cantidades))
  const monto = $derived(total ? detalle.remanenteCentavos : montoDevolucion(items, cantidades))

  // Con un solo medio, el tramo es todo lo que vuelve (no hay nada que repartir a mano).
  const tramosEfectivos = $derived.by<Record<string, string>>(() => {
    if (esMixto) return tramosTexto
    const m = mediosActivos[0]
    return m ? { [m.medio]: centavosAEntrada(monto) } : {}
  })

  const porMedio = $derived.by(() => {
    if (!esMixto) return mediosActivos.slice(0, 1).map((m) => ({ medio: m.medio, montoCentavos: monto }))
    if (total) return mediosActivos.map((m) => ({ medio: m.medio, montoCentavos: m.disponible }))
    return mediosActivos.map((m) => ({ medio: m.medio, montoCentavos: parsearCentavos(tramosTexto[m.medio] ?? '') ?? 0 }))
  })
  const renglones = $derived(renglonesResumen({ montoCentavos: monto, porMedio, elecciones, eleccionNC, comprobantes, total }))
  const textoMotivo = $derived(motivo === null ? '' : motivo === 'otro' ? motivoOtro : (MOTIVOS.find((m) => m.id === motivo)?.nombre ?? ''))

  const guardaRafaga = crearGuardaRafaga<{ motivoOtro: string; tramosTexto: Record<string, string>; kilosTexto: Record<number, string> }>({
    capturar: () => ({ motivoOtro, tramosTexto: { ...tramosTexto }, kilosTexto: { ...kilosTexto } }),
    aplicar: (s) => {
      motivoOtro = s.motivoOtro
      tramosTexto = { ...s.tramosTexto }
      for (const it of items) if (esPesable(it)) escribirKilos(it.itemId, it.disponibleMilesimas, s.kilosTexto[it.itemId] ?? '')
    },
    esDeRafaga,
  })

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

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

  function elegirMotivo(m: Motivo): void {
    motivo = m
    error = null
    if (m === 'otro') queueMicrotask(() => campoOtro?.focus())
  }

  function fijarEnviando(v: boolean): void {
    enviando = v
    onEnviandoChange(v)
  }

  /** Enter o el botón del pie: valida y abre la ventanita del PIN. */
  export function confirmar(): void {
    if (enviando || ventanaPin.abierta) return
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
      error = r.foco === 'motivo' && motivo === null ? 'Elegí el motivo de la devolución.' : r.mensaje
      if (r.foco === 'motivo' && motivo === 'otro') campoOtro?.focus()
      return
    }
    error = null
    const pedido = r.pedido
    ventanaPin.pedir({
      para: 'Para devolver',
      que: formatearPantalla(monto),
      linea: lineaPinDevolucion(monto),
      enviar: async (pin) => {
        fijarEnviando(true)
        try {
          const res = await devolucionesApi.registrarDevolucion(detalle.venta.id, { ...pedido, pin })
          onListo(res)
          return { listo: true }
        } catch (e) {
          if (e instanceof ErrorApi && esErrorDePin(e.codigo)) return resultadoErrorPin(e.codigo, e.message)
          audio.error()
          error = mensajeError(e)
          if (e instanceof ErrorApi && debeRecargarFacturas(e.codigo, comprobantes.length)) onRecargarFacturas()
          return { listo: true }
        } finally {
          fijarEnviando(false)
        }
      },
    })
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
    <div data-testid="nc-eleccion-{medio}" class="flex flex-wrap items-center gap-[0.5em]">
      <span class="text-[0.9375em] text-tinta-2">¿Qué factura anula?</span>
      {#each el.candidatos as k (k.comprobanteId)}
        {@const f = comprobantes.find((x) => x.id === k.comprobanteId)}
        <button
          type="button"
          tabindex="-1"
          data-testid="nc-factura-{medio}-{k.comprobanteId}"
          aria-pressed={sel?.comprobanteId === k.comprobanteId}
          disabled={enviando}
          class="min-h-[3em] rounded-[0.75em] px-[0.875em] text-left text-[0.875em] font-semibold {sel?.comprobanteId === k.comprobanteId
            ? 'border-2 border-foco bg-seleccion text-info-texto'
            : 'border border-borde bg-white'}"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={() => {
            eleccionNC = alternarFactura(eleccionNC, medio, k.comprobanteId)
            error = null
          }}
        >
          Factura C {f?.numero != null ? numeroComprobante(f.puntoVenta, f.numero) : ''}
          <span class="block font-normal">Pago {formatearPantalla(k.montoCentavos)} · Saldo {formatearPantalla(k.saldoCentavos)}</span>
        </button>
      {/each}
      {#if el.puedeSinNotaCredito}
        <button
          type="button"
          tabindex="-1"
          data-testid="nc-sin-{medio}"
          aria-pressed={sel?.sin === true}
          disabled={enviando}
          class="min-h-[3em] rounded-[0.75em] px-[0.875em] text-left text-[0.875em] font-semibold {sel?.sin
            ? 'border-2 border-foco bg-seleccion text-info-texto'
            : 'border border-borde bg-white'}"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={() => {
            eleccionNC = alternarSinNC(eleccionNC, medio)
            error = null
          }}
        >
          Sin nota de crédito
          <span class="block font-normal">Pago sin factura (hasta {formatearPantalla(el.maxSinNotaCreditoCentavos)})</span>
        </button>
      {/if}
    </div>
  {/if}
{/snippet}

<MarcoModal
  bind:dialogo
  titulo="Devolver de la venta {numeroVenta(detalle.venta.numeroTicket)}"
  idTitulo="titulo-devolucion"
  onCerrar={() => volver()}
  ariaCerrar="Volver a Consultar ventas"
  cerrarDeshabilitado={enviando}
  tamano="h-[38.75em] max-w-[56.25em]"
  testid="panel-devolucion"
  onkeydown={(ev) => guardaRafaga.alTeclear(ev)}
>
  <p class="text-tinta-suave">Elegí cuántas unidades vuelven de cada producto.</p>
  {#if textoAviso}
    <div data-testid="aviso-facturas" class="flex flex-wrap items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[1em] py-[0.625em] font-semibold text-aviso-texto" role="status">
      <span>! {textoAviso}</span>
      {#if estadoFacturas === 'error'}
        <button type="button" tabindex="-1" data-testid="btn-reintentar-facturas" class="boton-secundario h-[3em]" onclick={onReintentarFacturas}>Reintentar</button>
      {/if}
    </div>
  {/if}
  {#if bloqueo}
    <p data-testid="nc-bloqueo" class="rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[1em] py-[0.625em] font-semibold text-aviso-texto" role="alert">{bloqueo.mensaje}</p>
  {/if}

  <div class="min-h-[8em] flex-1 overflow-y-auto rounded-[0.75em] border border-borde">
    {#each items as it (it.itemId)}
      {@const cant = cantidades[it.itemId] ?? 0}
      {@const sub = montoItem(it, cant)}
      <div
        data-testid="devolucion-item"
        data-item-id={it.itemId}
        class="grid min-h-[calc(4em+1px)] grid-cols-[minmax(0,1fr)_11em_6.875em] items-center gap-[0.875em] border-b border-superficie-2 bg-seleccion px-[1em]"
      >
        <span class="text-[1.0625em] leading-[1.2]">
          {it.descripcion}
          <span class="num block text-[0.8235em] text-tinta-2">{textoCompro(it)}</span>
        </span>
        {#if esPesable(it)}
          <span class="flex items-center gap-[0.5em]">
            <input
              type="text"
              inputmode="decimal"
              autocomplete="off"
              aria-label="Kilos de {it.descripcion}"
              aria-invalid={errorKilos[it.itemId] ? 'true' : undefined}
              data-testid="devolucion-item-kilos"
              data-item-id={it.itemId}
              disabled={enviando || it.disponibleMilesimas <= 0}
              class="campo-chico num text-right font-extrabold {errorKilos[it.itemId] ? 'border-2 border-error-texto' : ''}"
              placeholder="0,000"
              value={kilosTexto[it.itemId] ?? ''}
              oninput={(ev) => {
                const v = (ev.currentTarget as HTMLInputElement).value
                if (guardaRafaga.restaurarSi(ev, (s) => v === (s.kilosTexto[it.itemId] ?? ''))) return
                escribirKilos(it.itemId, it.disponibleMilesimas, v)
              }}
            />
            <span class="text-[1.0625em] font-semibold text-tinta-2">kg</span>
          </span>
        {:else}
          <span class="flex items-center gap-[0.375em]">
            <button
              type="button"
              tabindex="-1"
              aria-label="Menos"
              data-testid="devolucion-menos"
              disabled={enviando || cant <= 0}
              class="h-[2.1818em] w-[2.1818em] rounded-[0.4545em] border border-borde bg-white text-[1.375em] disabled:opacity-40"
              onmousedown={(ev) => ev.preventDefault()}
              onclick={() => cambiar(it.itemId, restarUno(it, cant))}>−</button
            >
            <span data-testid="devolucion-item-cantidad" class="num w-[2.8em] text-center text-[1.25em] font-extrabold"
              >{String(cant / 1000)}</span
            >
            <button
              type="button"
              tabindex="-1"
              aria-label="Más"
              data-testid="devolucion-mas"
              disabled={enviando || cant >= it.disponibleMilesimas}
              class="h-[2.1818em] w-[2.1818em] rounded-[0.4545em] border border-borde bg-white text-[1.375em] disabled:opacity-40"
              onmousedown={(ev) => ev.preventDefault()}
              onclick={() => cambiar(it.itemId, sumarUno(it, cant))}>+</button
            >
          </span>
        {/if}
        <span class="num text-right text-[1.0625em] font-bold" data-testid="devolucion-item-subtotal">{sub > 0 ? formatearPantalla(sub) : ''}</span>
      </div>
    {/each}
  </div>

  {#if error}
    <div class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[0.75em] py-[0.625em] text-error-texto" role="alert">
      <!-- El ✕ va como contenido CSS: no entra en el texto del aviso (los lectores de pantalla y las pruebas leen solo el mensaje). -->
      <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-error text-[0.9375em] font-black text-white before:content-['✕']"></span>
      <b class="text-[0.9375em]">{error}</b>
    </div>
  {/if}

  <div class="num flex shrink-0 flex-col gap-[0.25em] rounded-[0.75em] bg-fondo px-[1.125em] py-[0.875em]" data-testid="devolucion-resumen">
    {#each renglones as r, i (i)}
      <span>{r.antes}<b>{r.negrita}</b>{r.despues}</span>
    {/each}
    {#if mostrarReparto && !total}
      {#each mediosActivos as m (m.medio)}
        <div class="mt-[0.5em] flex flex-wrap items-center gap-[0.75em]">
          {#if esMixto}
            <label class="text-[0.9375em] font-semibold" for="tramo-{m.medio}">{nombreMedio(m.medio)} (máx. {formatearPantalla(m.disponible)})</label>
            <input
              id="tramo-{m.medio}"
              type="text"
              inputmode="decimal"
              autocomplete="off"
              class="num h-[2.5em] w-[8em] rounded-[0.625em] border border-borde-fuerte bg-white px-[0.75em] text-right"
              placeholder="0"
              value={tramosTexto[m.medio] ?? ''}
              oninput={(ev) => {
                const v = (ev.currentTarget as HTMLInputElement).value
                if (guardaRafaga.restaurarSi(ev, (s) => v === (s.tramosTexto[m.medio] ?? ''))) return
                tramosTexto = { ...tramosTexto, [m.medio]: v }
                error = null
              }}
            />
          {/if}
          {@render eleccionFactura(m.medio)}
        </div>
      {/each}
    {/if}
  </div>

  <div class="flex shrink-0 flex-wrap items-center gap-[0.5em]">
    <span class="etiqueta-campo mb-0 mr-[0.25em]">Motivo</span>
    <Pildoras opciones={MOTIVOS} elegido={motivo} onElegir={elegirMotivo} etiqueta="Motivo" testid="devolucion-motivo" deshabilitado={enviando} />
    {#if motivo === 'otro'}
      <input
        bind:this={campoOtro}
        aria-label="Otro motivo"
        data-testid="devolucion-motivo-otro"
        class="h-[3em] min-w-[14em] flex-1 rounded-[0.75em] border border-borde-fuerte bg-white px-[0.875em]"
        type="text"
        maxlength="500"
        autocomplete="off"
        placeholder="Escribí el motivo"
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

  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      data-testid="btn-confirmar-devolucion"
      class="boton-primario"
      disabled={enviando || bloqueo !== null}
      onmousedown={(ev) => ev.preventDefault()}
      aria-label={enviando ? undefined : `Devolver ${formatearPantalla(monto)} · PIN`}
      onclick={() => confirmar()}>{#if !enviando}<Candado />{/if}{enviando ? 'Registrando…' : `Devolver ${formatearPantalla(monto)}`}</button
    >
  {/snippet}
</MarcoModal>
