<script lang="ts">
  // Elegir el producto con que se prueba un modelo de etiqueta (RF-15, T-PC6-21 tanda 4; boceto
  // EtiquetaModeloProbarElegirProducto): busca por nombre o código y lista hasta 8 con precio.
  import { onMount } from 'svelte'
  import { lineaProducto, tienePrecio } from '../../lib/etiquetaModeloMuestra'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'

  interface Props {
    productosApi: ClienteProductos
    onElegir: (p: Producto) => void
    onCancelar: () => void
  }
  let { productosApi, onElegir, onCancelar }: Props = $props()

  let texto = $state('')
  let lista = $state<Producto[]>([])
  let cargando = $state(true)
  let error = $state(false)
  let campo = $state<HTMLInputElement>()
  let vuelta = 0

  async function buscar(t: string): Promise<void> {
    const mia = ++vuelta
    cargando = true
    error = false
    try {
      const r = await productosApi.listar(t.trim() === '' ? {} : { texto: t.trim() })
      if (mia !== vuelta) return
      lista = r.filter(tienePrecio).slice(0, 8)
    } catch {
      if (mia === vuelta) error = true
    } finally {
      if (mia === vuelta) cargando = false
    }
  }

  onMount(() => {
    void buscar('')
    campo?.focus()
  })
</script>

<div class="flex flex-col gap-[0.75em]" data-testid="elegir-producto-modelo">
  <label class="font-bold" for="elegir-producto-texto">Producto</label>
  <input
    id="elegir-producto-texto"
    bind:this={campo}
    bind:value={texto}
    oninput={() => void buscar(texto)}
    class="h-[3.5em] w-full rounded-[0.75em] border-[2.5px] border-foco bg-white px-[1em] text-tinta shadow-[0_0_0_4px_var(--color-foco-halo)]"
    type="text"
    autocomplete="off"
    spellcheck="false"
    placeholder="Buscá por nombre o código"
    onkeydown={(ev) => {
      // Enter elige la primera fila (o no hace nada); nunca llega al botón primario del modal.
      if (ev.key !== 'Enter') return
      ev.preventDefault()
      ev.stopPropagation()
      if (lista[0] !== undefined) onElegir(lista[0])
    }}
  />
  <ul class="flex flex-col overflow-hidden rounded-[0.75em] border border-borde" aria-label="Productos">
    {#each lista as p (p.id)}
      <li class="border-b border-superficie-2 last:border-b-0">
        <button
          type="button"
          class="flex h-[3.5em] w-full items-center gap-[0.75em] px-[1em] text-left hover:bg-fondo"
          data-testid="elegir-producto-fila"
          onclick={() => onElegir(p)}
        >
          <span class="min-w-0 flex-1 truncate font-semibold">{p.nombre}</span>
          <span class="num text-[0.9375em] text-tinta-2">{lineaProducto(p)}</span>
        </button>
      </li>
    {:else}
      <li class="px-[1em] py-[1em] text-tinta-2">{cargando ? 'Buscando…' : error ? 'No se pudo buscar. Probá de nuevo.' : 'No hay productos con ese nombre.'}</li>
    {/each}
  </ul>
  <div class="flex justify-end">
    <button type="button" class="boton-secundario" data-cancelar-eleccion onclick={onCancelar}>Cancelar</button>
  </div>
</div>
