<script lang="ts">
  // Elegir el producto con que se prueba un modelo de etiqueta (RF-15, T-PC6-21 tanda 4; boceto
  // EtiquetaModeloProbarElegirProducto): busca por nombre o código y lista hasta 8 con precio.
  import { onMount } from 'svelte'
  import { lineaProducto, tienePrecio } from '../../lib/etiquetaModeloMuestra'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'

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

<div class="flex flex-col gap-2" data-testid="elegir-producto-modelo">
  <Campo
    rotulo="Producto"
    bind:elemento={campo}
    value={texto}
    oninput={(ev) => {
      texto = ev.currentTarget.value
      void buscar(texto)
    }}
    placeholder="Buscá por nombre o código"
    onkeydown={(ev) => {
      // Enter elige la primera fila (o no hace nada); nunca llega al botón principal de la ventana.
      if (ev.key !== 'Enter') return
      ev.preventDefault()
      ev.stopPropagation()
      if (lista[0] !== undefined) onElegir(lista[0])
    }}
  />
  <ul class="m-0 flex list-none flex-col overflow-hidden rounded-control border border-linea p-0" aria-label="Productos">
    {#each lista as p (p.id)}
      <li class="border-b border-linea-renglon last:border-b-0">
        <button type="button" class="flex h-9 w-full cursor-pointer items-center gap-2 border-0 bg-transparent px-3 text-left hover:bg-azul-muy-claro" data-testid="elegir-producto-fila" onclick={() => onElegir(p)}>
          <span class="min-w-0 flex-1 truncate font-semibold">{p.nombre}</span>
          <span class="num text-control text-tinta-suave">{lineaProducto(p)}</span>
        </button>
      </li>
    {:else}
      <li class="px-3 py-3 text-tinta-suave">{cargando ? 'Buscando…' : error ? 'No se pudo buscar. Probá de nuevo.' : 'No hay productos con ese nombre.'}</li>
    {/each}
  </ul>
  <div class="flex justify-end">
    <Boton tamano="chico" data-cancelar-eleccion onclick={onCancelar}>Cancelar</Boton>
  </div>
</div>
