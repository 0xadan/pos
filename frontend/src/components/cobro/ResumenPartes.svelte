<script lang="ts">
  // Columna derecha del cobro en partes (lienzo K-Mixto): total del ticket y cuánto va con cada medio; abajo lo que
  // falta cobrar (o lo que espera a Mercado Pago). Solo presentación.
  import Icono from '../base/Icono.svelte'
  // El espacio antes de un bloque se pierde al compilar: va como expresión.
  const ESPACIO = ' '

  interface Props {
    total: string
    partes: { etiqueta: string; monto: string; estado: 'ok' | 'ahora' | 'espera'; cobrada: boolean }[]
    estado: { tipo: 'falta' | 'espera' | 'completo'; monto: string } | null
  }
  const { total, partes, estado }: Props = $props()
  const resumen = $derived(
    `Total del ticket ${total}. ${partes.map((p) => `${p.etiqueta} ${p.monto}`).join(', ')}` +
      (estado && estado.tipo !== 'completo' ? `. Falta cobrar ${estado.monto}` : ''),
  )
</script>

<div role="status" aria-label={resumen} data-testid="cobro-total-ticket" class="flex shrink-0 flex-col gap-2.5">
  <div class="rounded-bloque border border-linea bg-superficie px-3.5 py-2.5">
    <div class="text-detalle font-bold text-tinta-suave">Total del ticket</div>
    <div class="text-cifra leading-[1.15] font-black tracking-[-0.02em]" data-testid="cobro-total">{total}</div>
  </div>
  <div class="rounded-bloque border border-linea bg-superficie px-3.5 py-0.5">
    {#each partes as p, i (i)}
      <div class="flex h-9 items-center gap-2 border-b border-linea-renglon" data-testid="cobro-parte" data-estado={p.estado}>
        <span class="min-w-0 flex-1 truncate">{p.etiqueta}{#if p.cobrada}{ESPACIO}· ya cobrado{/if}</span>
        <b>{p.monto}</b>
      </div>
    {/each}
    {#if estado}
      <div class="flex h-9 items-center gap-2" data-testid="cobro-estado-total" data-estado={estado.tipo}>
        <span class="min-w-0 flex-1 truncate">{estado.tipo === 'espera' ? 'Esperando' : 'Falta cobrar'}</span>
        {#if estado.tipo === 'completo'}
          <b>$0</b>
        {:else}
          <span class="flex items-center gap-1.5 text-control font-bold text-atencion">
            {#if estado.tipo === 'falta'}<Icono nombre="atencion" tamano={15} />{:else}<Icono nombre="reloj" tamano={15} />{/if}
            <span data-testid="cobro-restante">{estado.monto}</span>
          </span>
        {/if}
      </div>
    {/if}
  </div>
</div>
