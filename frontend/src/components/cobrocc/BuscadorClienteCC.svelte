<script lang="ts">
  // Buscador de «Cambiar» en el cobro de cuenta (T-DIS-05, tanda 6): ocupa el lugar del formulario debajo de la
  // tarjeta; una fila por deudor (nombre y deuda), ≥ 48 px. Enter elige la primera (lo resuelve el modal). El lienzo
  // no lo dibuja: va con el estilo de la búsqueda de la caja (nombre + precio, primera resaltada).
  import type { Deudor } from '../../lib/clientesApi'
  import { formatearPantalla } from '../../lib/dinero'

  let {
    texto = $bindable(''),
    campo = $bindable(),
    lista,
    elegidoId,
    onElegir,
  }: {
    texto?: string
    campo?: HTMLInputElement
    lista: Deudor[]
    elegidoId: number | null
    onElegir: (id: number) => void
  } = $props()
</script>

<div class="flex min-h-0 flex-1 flex-col gap-[0.5em]" data-testid="cc-buscador">
  <input
    bind:this={campo}
    bind:value={texto}
    aria-label="Buscar cliente"
    placeholder="Buscar cliente por nombre"
    class="sin-aro h-[2.8235em] w-full shrink-0 rounded-[0.7059em] border-[0.1471em] border-foco bg-white px-[0.875em] text-[1.0625em] text-tinta shadow-[0_0_0_0.2353em_var(--color-foco-halo)] outline-none"
    type="text"
    autocomplete="off"
    spellcheck="false"
    data-texto-libre="true"
  />
  <ul class="min-h-0 flex-1 overflow-y-auto rounded-[0.75em] border border-borde bg-white">
    {#each lista as d, i (d.cliente.id)}
      <li>
        <button
          type="button"
          tabindex="-1"
          data-testid="cc-deudor-{d.cliente.id}"
          class="flex min-h-[3em] w-full items-center gap-[0.75em] border-b border-superficie-2 px-[1em] text-left hover:bg-seleccion {i === 0 ? 'bg-seleccion' : ''}"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={() => onElegir(d.cliente.id)}
        >
          <span class="min-w-0 flex-1 truncate font-semibold text-tinta">{d.cliente.nombre}{d.cliente.id === elegidoId ? ' ✓' : ''}</span>
          <span class="shrink-0 font-bold tabular-nums text-aviso-texto">{formatearPantalla(d.cliente.saldoCentavos)}</span>
        </button>
      </li>
    {:else}
      <li class="px-[1em] py-[0.75em] text-tinta-2">No hay clientes con deuda con ese nombre.</li>
    {/each}
  </ul>
</div>
