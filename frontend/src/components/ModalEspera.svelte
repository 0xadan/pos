<script lang="ts">
  // Tickets en espera (Q; RF-02, RF-27, RF-68, RN-15, CP-30, CP-98, RNF-15; propuesta 0138, láminas 0138-1 a -3). Con
  // productos en el ticket abierto, la primera fila es «Este ticket», ya marcada; las demás llevan su número (1 a 9), la
  // seña, «Descartar» y «Retomar». El botón azul dice siempre lo que hace Enter. Las teclas las resuelve teclado/caja.ts.
  // «Descartar» (N1) pregunta el motivo en una ventana encima (stores/descarteEspera).
  import { onMount } from 'svelte'
  import { formatearPantalla } from '../lib/dinero'
  import { detalleEspera, formatearHoraEspera, quienEspera } from '../lib/espera'
  import type { VentaTicket } from '../lib/ticket'
  import { MAX_SENA_TICKET } from '../lib/ventaExtraApi'
  import { MOTIVOS_CANCELAR } from '../lib/cancelarTicket'
  import { descarteEspera } from '../stores/descarteEspera.svelte'
  import Boton from './base/Boton.svelte'
  import Circulos from './base/Circulos.svelte'
  import Icono from './base/Icono.svelte'
  import Tecla from './base/Tecla.svelte'
  import Ventana from './base/Ventana.svelte'
  import ErrorCarga from './caja/ErrorCarga.svelte'

  let {
    tickets,
    actual,
    enActual,
    seleccion,
    editando,
    senaActual,
    textoFila,
    listaCargada,
    cargando,
    enviando,
    error,
    onReintentar,
    onSeleccionar,
    onSeleccionarActual,
    onEditarSena,
    onEscribirSena,
    onRetomar,
    onConfirmar,
    onCerrar,
  }: {
    tickets: VentaTicket[]
    /** El ticket abierto, si tiene productos: la fila «Este ticket». */
    actual: VentaTicket | null
    /** «Este ticket» es la fila marcada. */
    enActual: boolean
    seleccion: number
    /** La seña que se está escribiendo: la de «Este ticket» o la del ticket con ese id. */
    editando: 'actual' | number | null
    senaActual: string
    textoFila: string
    listaCargada: boolean
    cargando: boolean
    enviando: boolean
    error: string | null
    /** Vuelve a pedir la lista cuando falló la carga. */
    onReintentar: () => void
    onSeleccionar: (indice: number) => void
    onSeleccionarActual: () => void
    onEditarSena: (cual: 'actual' | number) => void
    onEscribirSena: (texto: string) => void
    onRetomar: (id: number) => void
    /** Lo mismo que Enter. */
    onConfirmar: () => void
    onCerrar: () => void
  } = $props()

  let cuerpo: HTMLDivElement | undefined = $state()
  let lista: HTMLDivElement | undefined = $state()
  let campoActual: HTMLInputElement | undefined = $state()
  let campoFila: HTMLInputElement | undefined = $state()
  const fallaCarga = $derived(error !== null && !cargando && !listaCargada)
  const marcado = $derived(enActual ? null : (tickets[seleccion] ?? null))
  const editandoFila = $derived(typeof editando === 'number')

  // La pregunta no sobrevive al cierre de la ventana.
  onMount(() => () => descarteEspera.cancelar())

  $effect(() => {
    const i = enActual ? 0 : seleccion + (actual === null ? 0 : 1)
    if (i < 0 || !lista) return
    const el = lista.children[i] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  // El foco va al campo que se abre y vuelve a la lista al dejarlo.
  let editabaAntes = false
  $effect(() => {
    const campo = editando === 'actual' ? campoActual : editando === null ? undefined : campoFila
    if (campo !== undefined && document.activeElement !== campo) {
      campo.focus()
      campo.select()
    } else if (editando === null && editabaAntes) cuerpo?.focus()
    editabaAntes = editando !== null
  })

  const FILA = 'flex cursor-pointer items-center gap-3 border-b border-linea-renglon px-3 py-2.5 last:border-b-0'
  const MARCADA = 'bg-azul-claro shadow-[inset_4px_0_0_var(--color-azul)]'
  const SIN_MARCAR = 'hover:bg-azul-muy-claro'
  const ACCIONES = 'flex w-76.5 shrink-0 items-center justify-end gap-2'
  const ATRIBUTOS = $derived({
    type: 'text' as const,
    tabindex: -1,
    maxlength: MAX_SENA_TICKET,
    readonly: enviando,
    autocomplete: 'off' as const,
    spellcheck: false,
    'aria-label': 'Seña del ticket',
    class: 'sin-aro w-full min-w-0 border-0 bg-transparent p-0 text-control font-medium outline-none placeholder:font-normal placeholder:text-tinta-suave',
  })

  /** Botón de una fila: actúa sin marcar la fila por el clic de abajo. */
  function alTocar(hacer: () => void): (ev: MouseEvent) => void {
    return (ev) => {
      ev.stopPropagation()
      hacer()
    }
  }

  function retenerFoco(ev: Event): void {
    if (!(ev.target instanceof HTMLInputElement)) ev.preventDefault()
  }
</script>

{#snippet campoSena(valor: string, deActual: boolean)}
  <label class="flex h-8 min-w-0 flex-1 cursor-text items-center gap-1.5 rounded-control border border-borde-control bg-superficie px-2.5 text-control focus-within:border-azul focus-within:shadow-[inset_0_0_0_1px_var(--color-azul)]">
    <span class="shrink-0 text-minimo font-semibold text-tinta-suave">Seña</span>
    {#if deActual}
      <!-- Fuera del orden de Tab: la tecla la maneja la caja y Esc vuelve a la lista. -->
      <input bind:this={campoActual} {...ATRIBUTOS} value={valor} data-testid="sena-actual" placeholder="campera roja, fue a buscar pan…" onfocus={() => onEditarSena('actual')} oninput={(ev) => onEscribirSena(ev.currentTarget.value)} />
    {:else}
      <input bind:this={campoFila} {...ATRIBUTOS} value={valor} data-testid="sena-fila" oninput={(ev) => onEscribirSena(ev.currentTarget.value)} />
    {/if}
  </label>
{/snippet}

{#snippet ayudaTecla(teclas: string[], accion: string, union = ' ')}
  <span class="whitespace-nowrap">{#each teclas as k, i (k)}{i > 0 ? union : ''}<Tecla tecla={k} />{/each}{` ${accion}`}</span>
{/snippet}

<Ventana
  titulo="Tickets en espera"
  tituloSufijo={tickets.length === 0 ? '' : tickets.length === 1 ? '1 guardado' : `${tickets.length} guardados`}
  {onCerrar}
  idTitulo="titulo-espera"
  tamano="max-w-225"
  testid="modal-espera"
>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div bind:this={cuerpo} class="sin-aro outline-none flex min-h-0 flex-col gap-3" tabindex="-1" data-foco-inicial onmousedown={retenerFoco}>
    {#if error && !fallaCarga}
      <p class="m-0 flex items-center gap-1 text-minimo font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={13} />{error}</p>
    {/if}
    {#if actual !== null || tickets.length > 0}
      <div bind:this={lista} class="max-h-90 overflow-y-auto rounded-control border border-linea" role="listbox" aria-label="Tickets pausados">
        {#if actual !== null}
          <div data-testid="espera-actual" role="option" aria-selected={enActual} tabindex="-1" class="{FILA} {enActual ? MARCADA : SIN_MARCAR}" onclick={onSeleccionarActual} onkeydown={() => {}}>
            <span class="w-5.5 shrink-0"></span>
            <div class="min-w-0 flex-1">
              <p class="m-0 truncate text-texto font-bold">Este ticket{actual.cliente ? ` · ${actual.cliente.nombre}` : ''}</p>
              <p class="m-0 truncate text-detalle text-tinta-suave tabular-nums">{detalleEspera(actual.items)}</p>
            </div>
            <b class="min-w-24 shrink-0 text-right text-panel tabular-nums">{formatearPantalla(actual.totalFinalCentavos)}</b>
            <span class={ACCIONES}>{@render campoSena(senaActual, true)}</span>
          </div>
        {/if}
        {#each tickets as t, i (t.id)}
          {@const marcada = !enActual && i === seleccion}
          <div data-testid="espera-fila" role="option" aria-selected={marcada} tabindex="-1" class="{FILA} {marcada ? MARCADA : SIN_MARCAR}" onclick={() => onSeleccionar(i)} onkeydown={() => {}}>
            {#if i < 9}
              <span class="flex size-5.5 shrink-0 items-center justify-center rounded-etiqueta border border-borde-control bg-superficie text-minimo font-bold" data-testid="espera-numero">{i + 1}</span>
            {:else}
              <span class="w-5.5 shrink-0"></span>
            {/if}
            <div class="min-w-0 flex-1">
              {#if t.cliente && t.sena}
                <!-- Si no entran los dos se corta el nombre: la seña es lo que sirve para reconocer el ticket. Un nombre corto no se corta. -->
                <p class="m-0 grid w-fit max-w-full text-texto font-bold whitespace-pre {t.cliente.nombre.length > 6 ? 'grid-cols-[max-content_minmax(3rem,1fr)_auto]' : 'grid-cols-[max-content_max-content_auto]'}">
                  <span>{`${formatearHoraEspera(t.fechaHora)} · `}</span>
                  <span class="overflow-hidden text-ellipsis" data-testid="espera-cliente">{t.cliente.nombre}</span>
                  <span class="overflow-hidden text-ellipsis" data-testid="espera-sena">{` · ${t.sena}`}</span>
                </p>
              {:else}
                <p class="m-0 truncate text-texto font-bold">{formatearHoraEspera(t.fechaHora)} · {quienEspera(t)}</p>
              {/if}
              <p class="m-0 truncate text-detalle text-tinta-suave tabular-nums">{detalleEspera(t.items)}</p>
            </div>
            <b class="min-w-24 shrink-0 text-right text-panel tabular-nums" data-testid="espera-importe">{formatearPantalla(t.totalFinalCentavos)}</b>
            <span class={ACCIONES}>
              {#if editando === t.id}
                {@render campoSena(textoFila, false)}
                <Boton sinFoco class="h-8!" data-testid="guardar-sena" disabled={enviando} onclick={alTocar(onConfirmar)}>Guardar la seña</Boton>
              {:else}
                <Boton variante="fantasma" sinFoco class="h-8! px-2!" data-testid="poner-sena" disabled={enviando} onclick={alTocar(() => onEditarSena(t.id))}>{t.sena ? 'Cambiar la seña' : 'Poner una seña'}</Boton>
                <Boton
                  variante="peligro"
                  sinFoco
                  class="h-8!"
                  data-testid="espera-descartar"
                  disabled={enviando}
                  onclick={alTocar(() => {
                    onSeleccionar(i)
                    descarteEspera.preguntar(t)
                  })}>Descartar</Boton
                >
                <Boton
                  sinFoco
                  class="h-8!"
                  disabled={enviando}
                  onclick={alTocar(() => {
                    onSeleccionar(i)
                    onRetomar(t.id)
                  })}>Retomar</Boton
                >
              {/if}
            </span>
          </div>
        {/each}
      </div>
    {/if}
    {#if fallaCarga && error !== null}
      <ErrorCarga mensaje={error} testid="espera-error-carga" {onReintentar} />
    {:else if tickets.length === 0}
      <p class="m-0 text-center text-control text-tinta-suave {actual === null ? 'py-4' : ''}">{listaCargada ? 'No hay tickets en espera.' : 'Cargando…'}</p>
    {/if}
    <p class="con-teclas m-0 flex flex-wrap items-center gap-x-3.5 gap-y-1 text-detalle text-tinta-suave" data-testid="espera-teclas">
      {#if editando !== null}
        {@render ayudaTecla(['Enter'], editandoFila ? 'guardar la seña' : 'guardar este ticket')}
        {@render ayudaTecla(['Esc'], 'dejarla como estaba')}
      {:else}
        {#if tickets.length > 0}{@render ayudaTecla(['↑', '↓'], 'elegir')}{/if}
        {#if enActual}{@render ayudaTecla(['Enter'], 'guardar este ticket')}{:else if marcado !== null}{@render ayudaTecla(['Enter'], 'retomar el marcado')}{/if}
        {#if tickets.length > 0}{@render ayudaTecla(['1', '9'], 'retomar ese ticket', ' a ')}{/if}
        {#if enActual || marcado !== null}{@render ayudaTecla(['Tab'], 'escribir la seña')}{/if}
        {@render ayudaTecla(['Esc'], 'cerrar')}
      {/if}
    </p>
    <p class="m-0 text-detalle text-tinta-suave">
      La seña es para reconocer el ticket. No sale en el ticket impreso.{actual !== null ? ' Al retomar uno, el que tenés abierto pasa a espera solo.' : ''}
    </p>
  </div>
  {#snippet pie()}
    <Boton sinFoco onclick={onCerrar}>Cerrar</Boton>
    {#if editandoFila}
      <Boton variante="principal" sinFoco icono="listo" data-testid="espera-confirmar" disabled={enviando} onclick={onConfirmar}>Guardar la seña</Boton>
    {:else if enActual}
      <Boton variante="principal" sinFoco icono="reloj" data-testid="espera-confirmar" disabled={enviando} onclick={onConfirmar}>Guardar este ticket en espera</Boton>
    {:else if marcado !== null}
      <Boton variante="principal" sinFoco icono="listo" data-testid="espera-confirmar" disabled={enviando} onclick={onConfirmar}>Retomar el de las {formatearHoraEspera(marcado.fechaHora)}</Boton>
    {/if}
  {/snippet}
</Ventana>

{#if descarteEspera.pendiente !== null}
  {@const t = descarteEspera.pendiente}
  <Ventana titulo="Descartar el ticket" onCerrar={descarteEspera.cancelar} tamano="max-w-105" capa="encima" testid="modal-descartar-espera">
    <p class="sin-aro outline-none m-0 text-control tabular-nums" tabindex="-1" data-foco-inicial>
      Se descarta el ticket de las {formatearHoraEspera(t.fechaHora)} <b>({formatearPantalla(t.totalFinalCentavos)})</b>. Se puede deshacer hasta el próximo producto.
    </p>
    <Circulos opciones={MOTIVOS_CANCELAR} elegido={descarteEspera.motivo} onElegir={descarteEspera.elegir} rotulo="¿Por qué?" testid="motivo-descartar" />
    {#if descarteEspera.error}
      <p class="m-0 flex items-center gap-1 text-minimo font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={13} />{descarteEspera.error}</p>
    {/if}
    {#snippet pie()}
      <Boton sinFoco disabled={descarteEspera.enviando} onclick={descarteEspera.cancelar}>Volver</Boton>
      <Boton
        variante={descarteEspera.motivo === null ? 'peligro' : 'peligro-lleno'}
        sinFoco
        data-testid="confirmar-descartar"
        disabled={descarteEspera.enviando || descarteEspera.motivo === null}
        onclick={() => void descarteEspera.confirmar()}>{descarteEspera.enviando ? 'Descartando…' : 'Descartar el ticket'}</Boton
      >
    {/snippet}
  </Ventana>
{/if}
