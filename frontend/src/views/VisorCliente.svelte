<script lang="ts">
  // Visor del cliente, `#/visor-cliente` (RF-52, HU-13, CP-16): segunda pantalla de solo lectura con los
  // ítems y el total en vivo, el aviso «Escaneá el QR de la caja» y el «¡Gracias!». Sin teclas, sin
  // botones y sin sonidos; no captura el teclado. Estilo Almacén, copia de los dibujos Visor*.dc.html. T-PC5-05.
  import { onMount } from 'svelte'
  import FilaVisor from '../components/visor/FilaVisor.svelte'
  import { formatearPantalla } from '../lib/dinero'
  import {
    avisoQR,
    capacidadFilas,
    contarArticulos,
    filasVisibles,
    hayTicketVisible,
    textoArticulos,
    textoDescuento,
    textoPagaste,
    textoRecargo,
  } from '../lib/visor'
  import { conexion } from '../stores/conexion.svelte'
  import { basePx, leerDensidad, topeBasePx } from '../lib/densidad'
  import { visor } from '../stores/visor.svelte'

  const est = visor.estado
  let anchoVentana = $state(0)
  let altoVentana = $state(0)
  let altoLista = $state(0)

  onMount(() => {
    visor.iniciar(conexion.estado)
    return () => visor.detener()
  })

  // La misma letra base que calcula app.css para `.caja` (lib/densidad): el visor es zona caja.
  const base = $derived(anchoVentana > 0 && altoVentana > 0 ? basePx(anchoVentana, altoVentana, topeBasePx(leerDensidad(), 'caja')) : 16)
  const capacidad = $derived(altoLista > 0 ? capacidadFilas(altoLista, base) : Number.POSITIVE_INFINITY)
  const filas = $derived(filasVisibles(est.ticket.items, capacidad))
  const estirar = $derived(est.ticket.items.length >= capacidad)
  const aviso = $derived(avisoQR(est.ticket))
  // Una venta abierta sin ítems (por ejemplo, después de quitarlos todos) se ve como el visor vacío.
  const hayTicket = $derived(hayTicketVisible(est.ticket))
</script>

<svelte:window bind:innerWidth={anchoVentana} bind:innerHeight={altoVentana} />

<div
  class="caja relative box-border flex h-screen w-screen cursor-default gap-[0.75em] overflow-hidden bg-fondo p-[0.75em] leading-[normal] text-tinta"
  data-testid="visor-cliente"
>
  {#if est.sinConexion}
    <section class="flex flex-1 flex-col items-center justify-center gap-[1.5em] rounded-[12px] border border-borde bg-superficie text-center" data-testid="visor-sin-conexion">
      <div aria-hidden="true" class="flex h-[2.3em] w-[2.3em] items-center justify-center rounded-full bg-aviso text-[2.5em] font-black text-white">!</div>
      <div class="text-[4em] leading-none font-extrabold tracking-[-0.02em]">Sin conexión</div>
      <div class="text-[2em] text-tinta-2">Reconectando…</div>
    </section>
  {:else if est.apagado}
    <section class="flex flex-1 flex-col items-center justify-center gap-[1.5em] rounded-[12px] border border-borde bg-superficie px-[2em] text-center" data-testid="visor-apagado">
      <div aria-hidden="true" class="flex h-[2.3em] w-[2.3em] items-center justify-center rounded-full bg-aviso text-[2.5em] font-black text-white">!</div>
      <div class="text-[3em] leading-[1.1] font-extrabold tracking-[-0.02em] text-balance">El visor del cliente está apagado.</div>
    </section>
  {:else if est.pagadoCentavos !== null}
    <section class="flex flex-1 flex-col items-center justify-center gap-[1.5em] rounded-[12px] border border-borde bg-superficie text-center" data-testid="visor-gracias">
      <div class="flex flex-col items-center gap-[1.5em] rounded-[16px] bg-exito-fondo px-[5em] py-[3em] text-exito-texto">
        <div aria-hidden="true" class="flex h-[2.3em] w-[2.3em] items-center justify-center rounded-full bg-exito text-[2.5em] font-black text-white">✓</div>
        <div class="text-[6em] leading-none font-extrabold tracking-[-0.02em]">¡Gracias!</div>
        <div class="text-[2.5em] font-bold tabular-nums" data-testid="visor-pagaste">{textoPagaste(est.pagadoCentavos)}</div>
      </div>
    </section>
  {:else if !hayTicket}
    <section class="flex flex-1 flex-col items-center justify-center gap-[1.5em] rounded-[12px] border border-borde bg-superficie text-center" data-testid="visor-vacio">
      <div class="text-[6em] leading-none font-extrabold tracking-[-0.02em]">¡Bienvenido!</div>
    </section>
  {:else}
    <section aria-label="Ticket" class="flex min-w-0 flex-1 flex-col overflow-hidden rounded-[12px] border border-borde bg-superficie">
      <div class="flex flex-none justify-between border-b border-borde bg-suave px-[1.5em] py-[0.7em] text-[1em] font-bold tracking-[0.04em] text-tinta-2 uppercase">
        <span data-testid="visor-articulos">{textoArticulos(contarArticulos(est.ticket.items))}</span><span>Importe</span>
      </div>
      <div class="flex min-h-0 flex-1 flex-col overflow-hidden" bind:clientHeight={altoLista} data-testid="visor-lista">
        {#each filas as it, i (est.ticket.items.length - filas.length + i)}
          <FilaVisor item={it} ultimo={i === filas.length - 1} estirada={estirar} />
        {/each}
      </div>
    </section>
    <aside aria-label="Total" class="box-border flex w-[34em] flex-none flex-col gap-[1.5em] rounded-[12px] border border-borde bg-superficie p-[1.5em]">
      <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em]">
        {#if est.ticket.descuentoCentavos !== 0}
          <span class="text-[1.5em] font-semibold text-tinta-2 tabular-nums" data-testid="visor-descuento">{textoDescuento(est.ticket.descuentoCentavos)}</span>
        {/if}
        {#if est.ticket.recargoCentavos !== 0}
          <span class="text-[1.5em] font-semibold text-tinta-2 tabular-nums" data-testid="visor-recargo">{textoRecargo(est.ticket.recargoCentavos)}</span>
        {/if}
        <span class="text-[2em] font-semibold text-tinta-2">Total</span>
        <span class="text-[6em] leading-none font-extrabold tracking-[-0.02em] tabular-nums" data-testid="visor-total">{formatearPantalla(est.ticket.totalCentavos)}</span>
      </div>
      {#if aviso !== null}
        <div role="status" class="flex flex-none flex-col items-center justify-center gap-[1em] rounded-[14px] border border-info-borde bg-info-fondo px-[1.5em] py-[2em] text-center text-info-texto" data-testid="visor-aviso-qr">
          <div aria-hidden="true" class="flex h-[2.3em] w-[2.3em] items-center justify-center rounded-full bg-foco text-[1.75em] font-black text-white">…</div>
          <div class="text-[3em] leading-[1.15] font-bold text-balance">Escaneá el QR de la caja</div>
          {#if aviso.monto !== null}
            <div class="text-[3.5em] leading-none font-extrabold tracking-[-0.02em] tabular-nums" data-testid="visor-aviso-monto">{aviso.monto}</div>
          {/if}
        </div>
      {/if}
    </aside>
  {/if}
</div>
