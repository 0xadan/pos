<script lang="ts">
  // Borrador vacío de un proveedor (T-PC6-03, «Armar pedido» desde la agenda sin sugeridos; decisión del Dueño delegado).
  // El backend rechaza un pedido sin productos, así que acá no se crea nada hasta elegir el primero: ese producto hace
  // el POST con 1 unidad (1 kg si es pesable) y abre el borrador de siempre. La lectura del lector llena el buscador
  // (RN-15), como en un borrador abierto.
  import { crearAudioWeb } from '../../../lib/audio'
  import { hrefGestion } from '../../../lib/gestion'
  import type { ClienteProductos, Producto } from '../../../lib/productosApi'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import type { ClienteReposicion } from '../../../lib/reposicionApi'
  import { irA } from '../../../stores/ruta.svelte'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import Buscador from '../../gestion/Buscador.svelte'
  import CabeceraGestion from '../../gestion/CabeceraGestion.svelte'
  import EstadoVacio from '../../gestion/EstadoVacio.svelte'
  import TablaGestion from '../../gestion/TablaGestion.svelte'
  import { mensajeError } from '../errores'

  interface Props {
    proveedorId: number
    proveedores: FichaProveedor[]
    reposicionApi: ClienteReposicion
    productosApi: ClienteProductos
  }
  let { proveedorId, proveedores, reposicionApi, productosApi }: Props = $props()

  const audio = crearAudioWeb()
  const proveedor = $derived(proveedores.find((p) => p.id === proveedorId) ?? null)

  let texto = $state('')
  let campoBusqueda = $state<HTMLInputElement>()
  let errorBusqueda = $state(false)
  let resultados = $state<Producto[]>([])
  let error = $state<string | null>(null)
  let creando = $state(false)
  let busquedaN = 0

  async function crear(prod: Producto): Promise<void> {
    if (creando) return
    creando = true
    error = null
    texto = ''
    resultados = []
    try {
      const p = await reposicionApi.crear({
        proveedorId,
        incluyeCostos: false,
        items: [{ productoId: prod.id, cantidadMilesimas: 1000, unidadesPorPack: 1, cantidadSugeridaMilesimas: null }],
      })
      irA(hrefGestion('compras', 'reposicion', 'pedidos', p.id))
    } catch (e) {
      error = mensajeError(e)
    } finally {
      creando = false
    }
  }

  async function buscar(t: string): Promise<void> {
    const q = t.trim()
    if (q === '' || creando) return
    const mia = ++busquedaN
    error = null
    try {
      const lista = (await productosApi.listar({ texto: q })).filter((x) => x.activo && x.tipo !== 'PRECIO_LIBRE')
      if (mia !== busquedaN) return
      if (lista.length === 0) {
        errorBusqueda = true
        resultados = []
        audio.error()
      } else if (lista.length === 1) {
        await crear(lista[0]!)
      } else {
        errorBusqueda = false
        resultados = lista.slice(0, 8)
      }
    } catch (e) {
      if (mia === busquedaN) error = mensajeError(e)
    }
  }

  /** La lectura del lector llena el buscador y busca (RN-15). */
  export function recibirLectura(codigo: string): void {
    texto = codigo
    void buscar(codigo)
  }
  /** «Volver» a donde se vino (Reposición, Agenda o Proveedores); sin historial, a Reposición. */
  function volver(): void {
    if (history.length > 1) history.back()
    else irA(hrefGestion('compras', 'reposicion'))
  }
  export function modalAbierto(): boolean {
    return creando
  }
  export function borradorAbierto(): boolean {
    return true
  }
</script>

<CabeceraGestion
  titulo="Pedido a {proveedor?.nombre ?? 'proveedor'}"
  miga={[{ texto: 'Compras', href: hrefGestion('compras') }, { texto: 'Reposición', href: hrefGestion('compras', 'reposicion') }, { texto: 'Borrador' }]}
>
  {#snippet acciones()}
    <button type="button" class="boton-gestion" data-testid="pedido-volver" onclick={volver}>Volver</button>
  {/snippet}
</CabeceraGestion>

{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} testid="pedido-error" />
{/if}

<div class="flex shrink-0 flex-col gap-[0.5em]">
  <div class="flex">
    <Buscador
      bind:valor={texto}
      bind:campo={campoBusqueda}
      indicacion="Escaneá o buscá el producto para sumarlo"
      etiqueta="Buscar producto"
      testid="pedido-buscar"
      invalido={errorBusqueda}
      oninput={() => {
        errorBusqueda = false
        resultados = []
      }}
      onkeydown={(ev) => {
        if (ev.key === 'Enter') {
          ev.preventDefault()
          void buscar(texto)
        }
      }}
    />
  </div>
  {#if errorBusqueda}<p class="m-0 text-[0.875em] font-semibold text-error" role="alert" data-testid="pedido-buscar-error">✕ Ese producto no existe.</p>{/if}
  {#if resultados.length > 0}
    <ul class="m-0 flex list-none flex-col overflow-hidden rounded-[0.75em] border border-borde bg-superficie p-0" data-testid="pedido-resultados">
      {#each resultados as r (r.id)}
        <li class="border-b border-superficie-2 last:border-b-0">
          <button type="button" class="flex min-h-[3.25em] w-full items-center gap-[0.75em] px-[1.125em] text-left hover:bg-suave" onclick={() => void crear(r)}>
            <span class="min-w-0 flex-1 truncate font-semibold">{r.nombre}</span>
            {#if r.marca}<span class="text-[0.875em] text-tinta-2">{r.marca}</span>{/if}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<TablaGestion
  columnas="grid-cols-[minmax(0,1fr)]"
  encabezados={[{ texto: 'Producto' }]}
  etiqueta="Productos del pedido"
  testid="pedido-items"
  vacia
>
  {#snippet vacio()}
    <EstadoVacio texto="Buscá un producto para empezar el pedido." testid="pedido-nuevo-vacio" />
  {/snippet}
</TablaGestion>
