<script lang="ts">
  // La espera de la transferencia en el cobro de cuenta (T-NUE-45, RF-08; como la del cobro de una venta, lámina
  // K-Espera-transferencia): cuánto, las candidatas para elegir (nunca se elige sola entre varias), hasta cuándo se
  // busca, «Revisar ahora» y «Ya pagó: cargar a mano». Solo vista; los botones no toman el foco (RN-15).
  import type { EsperaCC } from '../../lib/clientesApi'
  import { formatearPantalla } from '../../lib/dinero'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    espera: EsperaCC
    elegida: number | null
    /** Alias o CVU de la cuenta que recibe. */
    destino: string
    enviando: boolean
    onElegir: (id: number) => void
    onRevisar: () => void
    onAMano: () => void
  }
  const { espera, elegida, destino, enviando, onElegir, onRevisar, onAMano }: Props = $props()

  const hora = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
  const monto = $derived(formatearPantalla(espera.montoCentavos))
  const n = $derived(espera.candidatas.length)
  const titulo = $derived(
    n === 0
      ? espera.buscando
        ? 'Todavía no llegó'
        : 'No apareció'
      : n === 1
        ? `Encontramos 1 transferencia de ${monto}`
        : `Encontramos ${n} transferencias de ${monto}`,
  )
  const texto = $derived(
    n === 0
      ? espera.buscando
        ? `Que transfiera ${monto}${destino === '' ? '' : ` a ${destino}`}.`
        : 'Podés buscar de nuevo o cargarla a mano.'
      : n === 1
        ? 'Confirmala si es la de este cliente.'
        : 'Elegí cuál es la de este cliente. Nunca se elige sola.',
  )
</script>

<div class="flex min-w-0 flex-col gap-3" data-testid="cc-espera">
  <div class="flex min-h-15 items-center gap-3 rounded-bloque bg-amarillo px-4 text-azul">
    <span class="min-w-0 flex-1 text-control font-bold">A cobrar por transferencia</span>
    {#if destino !== ''}<span class="text-control font-bold">{destino}</span>{/if}
    <b class="text-total leading-none font-black tracking-[-0.03em]">{monto}</b>
  </div>
  <div role="status">
    <h3 class="m-0 text-panel font-bold" data-testid="cc-espera-titulo">{titulo}</h3>
    <p class="m-0 text-control text-tinta-suave">{texto}</p>
  </div>
  {#if espera.aviso === 'sin_conexion'}
    <Aviso tipo="sin-internet" titulo="Sin internet: no podemos buscar la transferencia." />
  {:else if espera.aviso === 'limite'}
    <Aviso tipo="atencion" titulo="Mercado Pago pide esperar. Buscamos de nuevo en un momento." />
  {/if}
  {#if n > 0}
    <div class="shrink-0 overflow-hidden rounded-control border border-linea" role="radiogroup" aria-label="Transferencias encontradas">
      {#each espera.candidatas as c (c.id)}
        {@const si = c.id === elegida}
        <button
          type="button"
          role="radio"
          aria-checked={si}
          tabindex="-1"
          disabled={enviando}
          data-testid="cc-espera-candidata"
          class="flex min-h-11.5 w-full cursor-pointer items-center gap-3 border-0 border-b border-linea-renglon px-3 text-left last:border-b-0 disabled:cursor-default {si
            ? 'bg-azul-claro shadow-[inset_0.25rem_0_0_var(--color-azul)]'
            : 'bg-superficie enabled:hover:bg-azul-muy-claro'}"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={() => onElegir(c.id)}
        >
          <span aria-hidden="true" class="size-4 shrink-0 rounded-full {si ? 'border-[0.3125rem] border-azul' : 'border-[1.5px] border-borde-control'}"></span>
          <b class="w-27.5 shrink-0 text-panel tabular-nums">{formatearPantalla(c.montoCentavos)}</b>
          <span class="min-w-0 flex-1 text-control text-tinta-suave tabular-nums">{hora.format(new Date(c.creado))} · operación {c.id}</span>
        </button>
      {/each}
    </div>
  {/if}
  <div class="flex flex-wrap items-center gap-2.5">
    {#if espera.buscando}
      <span class="inline-flex h-7.5 items-center gap-1.5 rounded-full bg-azul-claro px-3 text-control font-bold text-azul">
        <Icono nombre="reloj" tamano={15} />Buscamos hasta las {hora.format(new Date(espera.venceEn))}
      </span>
    {/if}
    <Boton class="h-8!" sinFoco disabled={enviando} data-testid="cc-espera-revisar" onclick={onRevisar}>{espera.buscando ? 'Revisar ahora' : 'Buscar de nuevo'}</Boton>
    <Boton class="ml-auto h-8!" icono="candado" sinFoco disabled={enviando} data-testid="cc-espera-a-mano" onclick={onAMano}>Ya pagó: cargar a mano</Boton>
  </div>
</div>
