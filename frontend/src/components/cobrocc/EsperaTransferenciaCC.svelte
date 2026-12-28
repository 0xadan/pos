<script lang="ts">
  // La espera de la transferencia en el cobro de cuenta (T-NUE-45, RF-08; como la del cobro de una venta, lámina
  // K-Espera-transferencia): cuánto, las candidatas para elegir (nunca se elige sola entre varias), hasta cuándo se
  // busca, «Revisar ahora» y «Ya pagó: cargar a mano». Solo vista; los botones no toman el foco (RN-15).
  import type { EsperaCC } from '../../lib/clientesApi'
  import { formatearPantalla } from '../../lib/dinero'
  import type { VisualEspera } from '../../lib/estadoVisualEspera'
  import Aviso from '../base/Aviso.svelte'
  import BandaEspera from '../cobro/BandaEspera.svelte'
  import EstadoEspera from '../cobro/EstadoEspera.svelte'
  import { horaAR } from '../../lib/fechaAR'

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

  const monto = $derived(formatearPantalla(espera.montoCentavos))
  const n = $derived(espera.candidatas.length)
  const visual = $derived.by((): VisualEspera => {
    if (n > 0) {
      return {
        tono: 'espera',
        titulo: n === 1 ? `Encontramos 1 transferencia de ${monto}` : `Encontramos ${n} transferencias de ${monto}`,
        texto: n === 1 ? 'Confirmala si es la de este cliente.' : 'Elegí cuál es la de este cliente. Nunca se elige sola.',
        destacado: '',
      }
    }
    if (!espera.buscando) return { tono: 'aviso', titulo: 'No apareció', texto: 'Podés buscar de nuevo o cargarla a mano.', destacado: '' }
    return { tono: 'espera', titulo: 'Todavía no llegó', texto: destino === '' ? `Que transfiera ${monto}.` : `Que transfiera ${monto} a `, destacado: destino }
  })
</script>

<div class="flex min-w-0 flex-col gap-3" data-testid="cc-espera">
  <!-- El alias va una sola vez: en el recuadro de abajo si se muestra ahí; si no, en la franja. -->
  <BandaEspera banda="A cobrar por transferencia" detalle={destino === '' || visual.destacado !== '' ? [] : [destino]} {monto} idMonto="cc-espera-monto" />
  {#if espera.aviso === 'sin_conexion'}
    <Aviso tipo="sin-internet" titulo="Sin internet: no podemos buscar la transferencia." />
  {:else if espera.aviso === 'limite'}
    <Aviso tipo="atencion" titulo="Mercado Pago pide esperar. Buscamos de nuevo en un momento." />
  {/if}
  <EstadoEspera
    {visual}
    iconoMedio="transferencia"
    deTiempo
    mensaje={visual.titulo}
    idMensaje="cc-espera-mensaje"
    lista={n > 0 ? candidatas : undefined}
    encabezado={visual}
    botones={[
      { id: 'verificar', texto: espera.buscando ? 'Revisar ahora' : 'Buscar de nuevo' },
      { id: 'manual', texto: 'Ya pagó: cargar a mano' },
    ]}
    accionesAbajo
    {enviando}
    onBoton={(id) => (id === 'manual' ? onAMano() : onRevisar())}
    linea={espera.buscando ? hasta : undefined}
  />
</div>

{#snippet hasta()}
  <span>Buscamos hasta las {horaAR(new Date(espera.venceEn))}</span>
{/snippet}

{#snippet candidatas()}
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
        <span class="min-w-0 flex-1 text-control text-tinta-suave tabular-nums">{horaAR(new Date(c.creado))} · operación {c.id}</span>
      </button>
    {/each}
  </div>
{/snippet}
