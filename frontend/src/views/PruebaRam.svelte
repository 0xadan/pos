<script lang="ts">
  // Pantalla de prueba #/prueba-ram: ticket simulado de 50 ítems con la
  // conexión en vivo abierta, para medir la RAM (RNF-02, hueco 1a) con
  // scripts/interfaz/medir-ram.sh. La tecla + agrega un ítem y muestra el
  // tiempo hasta pintar (dato orientativo de RNF-01, no un criterio).
  // T-PC1-08 (b).
  import { onMount, tick } from 'svelte'
  import IndicadorConexion from '../components/IndicadorConexion.svelte'
  import { agregarItem, ticketInicial } from '../lib/ticketSimulado'
  import { conexion } from '../stores/conexion.svelte'

  let ticket = $state.raw(ticketInicial())
  let tiempo = $state<number | null>(null)

  async function agregar(): Promise<void> {
    const inicio = performance.now()
    ticket = agregarItem(ticket)
    await tick()
    document.querySelector(`[data-item="${ticket.destacado}"]`)?.scrollIntoView({ block: 'nearest' })
    requestAnimationFrame(() => {
      tiempo = Math.round(performance.now() - inicio)
    })
  }

  onMount(() => {
    const alTeclear = (ev: KeyboardEvent) => {
      if (ev.key === '+' && !ev.ctrlKey && !ev.altKey && !ev.metaKey) void agregar()
    }
    window.addEventListener('keydown', alTeclear)
    return () => window.removeEventListener('keydown', alTeclear)
  })
</script>

<header class="flex items-center justify-between bg-white px-6 py-3 shadow">
  <h1 class="text-lg font-semibold">Prueba de memoria (ticket simulado)</h1>
  <IndicadorConexion estado={conexion.estado} />
</header>
<section class="mx-auto mt-4 max-w-4xl px-4">
  <p class="text-slate-600">
    Tocá <kbd class="rounded border px-1">+</kbd> para agregar un ítem.
    {#if tiempo !== null}
      Tiempo hasta pintar: <span data-testid="tiempo-pintado" class="font-semibold">{tiempo} ms</span>
    {/if}
  </p>
  <table class="mt-4 w-full border-collapse bg-white text-lg">
    <thead>
      <tr class="border-b text-left text-slate-500">
        <th class="px-3 py-1">#</th>
        <th class="px-3 py-1">Descripción</th>
        <th class="px-3 py-1 text-right">Cantidad</th>
        <th class="px-3 py-1 text-right">Importe</th>
      </tr>
    </thead>
    <tbody>
      {#each ticket.items as it (it.n)}
        <tr
          data-item={it.n}
          data-destacado={it.n === ticket.destacado ? 'true' : undefined}
          class="border-b {it.n === ticket.destacado ? 'bg-yellow-200 font-bold' : ''}"
        >
          <td class="px-3 py-1">{it.n}</td>
          <td class="px-3 py-1">{it.descripcion}</td>
          <td class="px-3 py-1 text-right">{it.cantidad}</td>
          <td class="px-3 py-1 text-right">{it.importe}</td>
        </tr>
      {/each}
    </tbody>
  </table>
  <p class="mt-4 mb-8 text-right text-3xl font-bold">
    Total: <span data-testid="total">{ticket.total}</span>
  </p>
</section>
