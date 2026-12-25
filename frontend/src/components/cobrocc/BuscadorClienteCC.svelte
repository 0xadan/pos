<script lang="ts">
  // Buscador de «Cambiar cliente» en el cobro de cuenta (Alt+W): una fila por deudor. Con algo escrito, Enter elige la
  // primera (lo resuelve el modal). El lienzo no lo dibuja: va con las piezas de la base.
  import type { Deudor } from '../../lib/clientesApi'
  import { formatearPantalla } from '../../lib/dinero'
  import Buscador from '../base/Buscador.svelte'
  import ItemLista from '../base/ItemLista.svelte'
  import Lista from '../base/Lista.svelte'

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

<div class="flex min-h-0 flex-col gap-2" data-testid="cc-buscador">
  <Buscador bind:value={texto} bind:elemento={campo} etiqueta="Buscar cliente" placeholder="Buscar cliente por nombre" data-texto-libre="true" />
  <div class="max-h-80 min-h-0 overflow-y-auto rounded-control border border-linea">
    <Lista etiqueta="Clientes con deuda">
      {#each lista as d, i (d.cliente.id)}
        <ItemLista
          titulo={d.cliente.nombre}
          importe={formatearPantalla(d.cliente.saldoCentavos)}
          elegido={d.cliente.id === elegidoId || (elegidoId === null && i === 0 && texto.trim() !== '')}
          testid="cc-deudor-{d.cliente.id}"
          onclick={() => onElegir(d.cliente.id)}
        />
      {:else}
        <li class="px-3 py-2.5 text-control text-tinta-suave">No hay clientes con deuda con ese nombre.</li>
      {/each}
    </Lista>
  </div>
</div>
