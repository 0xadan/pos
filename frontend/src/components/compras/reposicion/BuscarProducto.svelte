<script lang="ts">
  // Buscador de un pedido (lámina Q-Pedido-borrador): con un solo resultado lo suma; con varios, se elige. La lectura
  // del lector llena el campo y busca (RN-15). Sin resultados: error con sonido.
  import type { Snippet } from 'svelte'
  import { mensajeError } from '../../../lib/api'
  import { crearAudioWeb } from '../../../lib/audio'
  import type { ClienteProductos, Producto } from '../../../lib/productosApi'
  import Buscador from '../../base/Buscador.svelte'
  import ErrorCampo from '../../base/ErrorCampo.svelte'

  interface Props {
    productosApi: ClienteProductos
    onProducto: (p: Producto) => void | Promise<void>
    onError: (mensaje: string) => void
    onBuscar?: () => void
    texto?: string
    /** Lo que se hace con cada resultado, en lugar de elegirlo al tocarlo; así también uno solo se muestra. */
    acciones?: Snippet<[Producto, () => void]>
  }
  let { productosApi, onProducto, onError, onBuscar, texto: ayuda = 'Escaneá o buscá un producto para sumarlo', acciones }: Props = $props()

  const audio = crearAudioWeb()
  let texto = $state('')
  let noExiste = $state(false)
  let resultados = $state<Producto[]>([])
  let busquedaN = 0

  function limpiar(): void {
    texto = ''
    resultados = []
    noExiste = false
  }
  async function elegir(p: Producto): Promise<void> {
    limpiar()
    await onProducto(p)
  }

  async function buscar(t: string): Promise<void> {
    const q = t.trim()
    if (q === '') return
    const mia = ++busquedaN
    onBuscar?.()
    try {
      const lista = (await productosApi.listar({ texto: q })).filter((x) => x.activo && x.tipo !== 'PRECIO_LIBRE')
      if (mia !== busquedaN) return
      if (lista.length === 0) {
        noExiste = true
        resultados = []
        audio.error()
      } else if (lista.length === 1 && acciones === undefined) {
        await elegir(lista[0]!)
      } else {
        noExiste = false
        resultados = lista.slice(0, 8)
      }
    } catch (e) {
      if (mia === busquedaN) onError(mensajeError(e))
    }
  }

  export function recibirLectura(codigo: string): void {
    texto = codigo
    void buscar(codigo)
  }
</script>

<div class="flex shrink-0 flex-col gap-1.5">
  <Buscador
    bind:value={texto}
    etiqueta="Buscar producto"
    placeholder={ayuda}
    data-testid="pedido-buscar"
    invalido={noExiste}
    oninput={(ev) => {
      texto = ev.currentTarget.value
      noExiste = false
      resultados = []
    }}
    onkeydown={(ev) => {
      if (ev.key === 'Enter') {
        ev.preventDefault()
        void buscar(texto)
      }
    }}
  />
  {#if noExiste}<ErrorCampo como="p" detalle data-testid="pedido-buscar-error">Ese producto no existe.</ErrorCampo>{/if}
  {#if resultados.length > 0}
    <ul class="m-0 flex list-none flex-col overflow-hidden rounded-control border border-borde-control bg-superficie p-0" data-testid="pedido-resultados">
      {#each resultados as r (r.id)}
        <li class="border-b border-linea-renglon last:border-b-0">
          {#if acciones}
            <span class="flex min-h-11 items-center gap-2.5 px-3">
              <b class="truncate">{r.nombre}</b>
              {#if r.marca}<span class="text-detalle text-tinta-suave">{r.marca}</span>{/if}
              <span class="flex-1"></span>
              {@render acciones(r, limpiar)}
            </span>
          {:else}
            <button type="button" class="flex min-h-9 w-full cursor-pointer items-center gap-2.5 border-0 bg-transparent px-3 text-left hover:bg-azul-muy-claro" onclick={() => void elegir(r)}>
              <span class="min-w-0 flex-1 truncate font-semibold">{r.nombre}</span>
              {#if r.marca}<span class="text-detalle text-tinta-suave">{r.marca}</span>{/if}
            </button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>
