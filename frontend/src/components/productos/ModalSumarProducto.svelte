<script lang="ts">
  // «Sumar producto» desde la ficha del grupo (RF-93; imita el boceto 07): buscador de productos y lista (nombre, código,
  // precio). Solo se ofrecen los productos por unidad y activos; los que ya están en un grupo se ven apagados con el
  // nombre del grupo. Elegir lo resuelve quien lo abre (con el aviso de precio distinto si hace falta).
  import { onDestroy, onMount } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import { mensajeGrupo } from '../../lib/gruposPrecioApi'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import { teclaModal } from '../configuracion/foco'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import IconoGrupo from './IconoGrupo.svelte'

  interface Props {
    productosApi: ClienteProductos
    /** Productos que ya son de este grupo (no se ofrecen). */
    yaEnElGrupo: readonly number[]
    onElegir: (p: Producto) => void
    onCerrar: () => void
    error?: string | null
    ocupado?: boolean
  }
  let { productosApi, yaEnElGrupo, onElegir, onCerrar, error = null, ocupado = false }: Props = $props()

  let buscar = $state('')
  let productos = $state<Producto[]>([])
  let cargando = $state(false)
  let errorLista = $state<string | null>(null)
  let campoBuscar = $state<HTMLInputElement>()
  let dialogo = $state<HTMLDivElement>()
  let pedido = 0
  let espera: ReturnType<typeof setTimeout> | undefined

  const visibles = $derived(productos.filter((p) => p.tipo === 'NORMAL' && p.activo && !yaEnElGrupo.includes(p.id)))

  async function cargar(): Promise<void> {
    const t = buscar.trim()
    if (t === '') {
      productos = []
      return
    }
    const mio = ++pedido
    cargando = true
    try {
      const l = await productosApi.listar({ buscar: t, tipo: 'NORMAL' })
      if (mio === pedido) {
        productos = l
        errorLista = null
      }
    } catch (e) {
      if (mio === pedido) errorLista = mensajeGrupo(e)
    } finally {
      if (mio === pedido) cargando = false
    }
  }

  function alEscribir(): void {
    clearTimeout(espera)
    espera = setTimeout(() => void cargar(), 250)
  }

  /** RN-15: el modal tiene campo de código; una lectura del lector lo llena y busca. */
  export function recibirLectura(c: string): void {
    if (ocupado) return
    buscar = c
    clearTimeout(espera)
    void cargar()
  }

  onMount(() => campoBuscar?.focus())
  onDestroy(() => clearTimeout(espera))
</script>

<MarcoModal
  titulo="Sumar un producto"
  {onCerrar}
  ariaCerrar="Cerrar"
  tamano="max-w-[40em]"
  testid="modal-sumar-producto"
  bind:dialogo
  onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, ocupado)}
>
  <Buscador tipo="text" bind:valor={buscar} bind:campo={campoBuscar} etiqueta="Buscar productos" indicacion="Nombre o código" testid="buscar-producto-sumar" oninput={alEscribir} />
  {#if errorLista}<AvisoGestion tono="error" texto={errorLista} />{/if}
  {#if error}<AvisoGestion tono="error" texto={error} testid="sumar-error" />{/if}
  <ul class="m-0 max-h-[17em] shrink-0 list-none overflow-y-auto rounded-[0.75em] border border-borde p-0" data-testid="lista-productos-sumar">
    {#each visibles as p (p.id)}
      {@const enOtro = p.grupoPrecio ?? null}
      <li class="border-b border-superficie-2 last:border-b-0">
        <button
          type="button"
          class="flex min-h-[3.75em] w-full items-center gap-[0.75em] bg-transparent px-[1em] py-[0.375em] text-left leading-[normal] hover:bg-suave disabled:opacity-60"
          data-testid="producto-opcion"
          disabled={ocupado || enOtro !== null}
          onclick={() => onElegir(p)}
        >
          <span class="min-w-0 flex-1">
            <span class="block truncate font-bold">{p.nombre}{#if p.marca}<span class="font-normal text-tinta-2"> · {p.marca}</span>{/if}</span>
            {#if enOtro !== null}
              <span class="inline-flex items-center gap-[0.375em] text-[0.875em] text-aviso-texto"><IconoGrupo clase="size-[0.9em]" />Ya está en el grupo «{enOtro.nombre}»</span>
            {:else}
              <span class="num block text-[0.875em] text-tinta-2">{p.codigoPrincipal ?? 'Sin código'}</span>
            {/if}
          </span>
          <span class="num text-[1.125em] font-bold">{p.precioVentaCentavos === null ? '—' : formatearPantalla(p.precioVentaCentavos)}</span>
          <span aria-hidden="true" class="text-tinta-2">›</span>
        </button>
      </li>
    {:else}
      <li class="px-[1em] py-[1em] text-tinta-2">{buscar.trim() === '' ? 'Escribí el nombre o el código del producto.' : cargando ? 'Buscando…' : 'No hay productos con eso.'}</li>
    {/each}
  </ul>
  {#snippet pie()}
    <button type="button" class="boton-secundario" onclick={onCerrar}>Cancelar</button>
  {/snippet}
</MarcoModal>
