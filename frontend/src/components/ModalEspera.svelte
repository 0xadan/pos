<script lang="ts">
  // Tickets en espera (Q; RF-02, RF-27, RF-68, RN-15, CP-30, RNF-15; plan T-PC1-14), lienzo C-En-espera: una fila por
  // ticket (hora y cliente, «N artículos · …», «Descartar», total y «Retomar») y el pie «Guardar el ticket actual en
  // espera» (lo mismo que F3). ↑/↓ mueven la fila marcada, Enter la retoma, Esc / Alt+V cierran (teclado/caja.ts).
  // «Descartar» (N1) pregunta el motivo en una ventana encima (stores/descarteEspera).
  import { onMount } from 'svelte'
  import { formatearPantalla } from '../lib/dinero'
  import { detalleEspera, formatearHoraEspera } from '../lib/espera'
  import type { VentaTicket } from '../lib/ticket'
  import { MOTIVOS_CANCELAR } from '../lib/cancelarTicket'
  import { descarteEspera } from '../stores/descarteEspera.svelte'
  import Boton from './base/Boton.svelte'
  import Circulos from './base/Circulos.svelte'
  import Icono from './base/Icono.svelte'
  import Ventana from './base/Ventana.svelte'
  import ErrorCarga from './caja/ErrorCarga.svelte'

  let {
    tickets,
    seleccion,
    cargando,
    enviando,
    error,
    hayTicketActual = false,
    onGuardarActual,
    onReintentar,
    onSeleccionar,
    onRetomar,
    onCerrar,
  }: {
    tickets: VentaTicket[]
    seleccion: number
    cargando: boolean
    enviando: boolean
    error: string | null
    /** El ticket en curso tiene ítems: habilita «Guardar el actual en espera». */
    hayTicketActual?: boolean
    /** Pone el ticket en curso en espera (lo mismo que F3). */
    onGuardarActual?: () => void
    /** Vuelve a pedir la lista cuando falló la carga. */
    onReintentar?: () => void
    onSeleccionar: (indice: number) => void
    onRetomar: (id: number) => void
    /** Enter: retoma la fila marcada. */
    onConfirmar: () => void
    onCerrar: () => void
  } = $props()

  let lista: HTMLDivElement | undefined = $state()
  const fallaCarga = $derived(error !== null && !cargando && tickets.length === 0 && onReintentar !== undefined)

  // La pregunta no sobrevive al cierre de la ventana.
  onMount(() => () => descarteEspera.cancelar())

  $effect(() => {
    if (seleccion < 0 || !lista) return
    const el = lista.children[seleccion] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  function retenerFoco(ev: Event): void {
    ev.preventDefault()
  }
</script>

<Ventana
  titulo="Tickets en espera"
  tituloSufijo={tickets.length === 0 ? '' : tickets.length === 1 ? '1 guardado' : `${tickets.length} guardados`}
  {onCerrar}
  idTitulo="titulo-espera"
  tamano="max-w-170"
  testid="modal-espera"
>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="sin-aro outline-none flex min-h-0 flex-col gap-3" tabindex="-1" data-foco-inicial onmousedown={retenerFoco}>
    {#if error && !fallaCarga}
      <p class="m-0 flex items-center gap-1 text-minimo font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={13} />{error}</p>
    {/if}
    {#if cargando && tickets.length === 0}
      <p class="m-0 py-4 text-center text-control text-tinta-suave">Cargando…</p>
    {:else if fallaCarga && error !== null}
      <ErrorCarga mensaje={error} testid="espera-error-carga" onReintentar={() => onReintentar?.()} />
    {:else if tickets.length === 0}
      <p class="m-0 py-4 text-center text-control text-tinta-suave">No hay tickets en espera.</p>
    {:else}
      <div bind:this={lista} class="max-h-90 overflow-y-auto rounded-control border border-linea" role="listbox" aria-label="Tickets pausados">
        {#each tickets as t, i (t.id)}
          {@const marcada = i === seleccion}
          <div
            data-testid="espera-fila"
            role="option"
            aria-selected={marcada}
            tabindex="-1"
            class="flex cursor-pointer items-center gap-3 border-b border-linea-renglon px-3 py-2.5 last:border-b-0 {marcada
              ? 'bg-azul-claro shadow-[inset_4px_0_0_var(--color-azul)]'
              : 'hover:bg-azul-muy-claro'}"
            onclick={() => onSeleccionar(i)}
            onkeydown={() => {}}
          >
            <div class="min-w-0 flex-1">
              <p class="m-0 truncate text-texto font-bold">{formatearHoraEspera(t.fechaHora)} · {t.cliente?.nombre ?? 'Sin cliente'}</p>
              <p class="m-0 truncate text-detalle text-tinta-suave tabular-nums">{detalleEspera(t.items)}</p>
            </div>
            <Boton
              variante="peligro"
              sinFoco
              class="mr-4.5 h-8!"
              data-testid="espera-descartar"
              disabled={enviando}
              onclick={(ev: MouseEvent) => {
                ev.stopPropagation()
                onSeleccionar(i)
                descarteEspera.preguntar(t)
              }}>Descartar</Boton
            >
            <b class="min-w-20 shrink-0 text-right text-panel tabular-nums" data-testid="espera-importe">{formatearPantalla(t.totalFinalCentavos)}</b>
            <Boton
              sinFoco
              class="h-8!"
              disabled={enviando}
              onclick={(ev: MouseEvent) => {
                ev.stopPropagation()
                onSeleccionar(i)
                onRetomar(t.id)
              }}>Retomar</Boton
            >
          </div>
        {/each}
      </div>
    {/if}
    <p class="m-0 text-detalle text-tinta-suave">Al retomar uno, el ticket que tenés abierto pasa a espera solo.</p>
  </div>
  {#snippet pie()}
    <Boton sinFoco onclick={onCerrar}>Cerrar</Boton>
    <Boton
      variante="principal"
      sinFoco
      icono="reloj"
      disabled={enviando || !hayTicketActual || onGuardarActual === undefined}
      onclick={() => onGuardarActual?.()}>Guardar el ticket actual en espera</Boton
    >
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
