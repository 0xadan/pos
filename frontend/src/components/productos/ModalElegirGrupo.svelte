<script lang="ts">
  // «Sumar a un grupo de precio» (RF-93, bocetos 07 y 07b): buscador de grupos, lista (nombre, «N productos», precio) y
  // «+ Crear grupo nuevo», que muestra el nombre del grupo nuevo (arranca con lo que se buscó) y el pie «Crear grupo y
  // sumar». Elegir o crear lo resuelve quien lo abre (ficha: llama a la API; alta: lo guarda para crear el producto).
  import { onDestroy, onMount, tick } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import { textoCantidad } from '../../lib/grupoPrecio'
  import { mensajeGrupo, type ClienteGruposPrecio, type GrupoConMuestra } from '../../lib/gruposPrecioApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Campo from '../base/Campo.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    gruposApi: ClienteGruposPrecio
    onElegir: (g: GrupoConMuestra) => void
    onCrear: (nombre: string) => void
    onCerrar: () => void
    /** Línea bajo el nombre nuevo: «El grupo arranca con el precio y el costo de este producto: $2.400.». */
    textoCrear?: string
    /** Error de lo que se intentó (409 de «sumar», nombre repetido…). */
    error?: string | null
    ocupado?: boolean
  }
  let { gruposApi, onElegir, onCrear, onCerrar, textoCrear, error = null, ocupado = false }: Props = $props()

  let buscar = $state('')
  let grupos = $state<GrupoConMuestra[]>([])
  let creando = $state(false)
  let nombreNuevo = $state('')
  let errorLista = $state<string | null>(null)
  let campoBuscar = $state<HTMLInputElement>()
  let campoNombre = $state<HTMLInputElement>()
  let pedido = 0
  let espera: ReturnType<typeof setTimeout> | undefined

  async function cargar(): Promise<void> {
    const mio = ++pedido
    try {
      const l = await gruposApi.listar(buscar)
      if (mio === pedido) {
        grupos = l
        errorLista = null
      }
    } catch (e) {
      if (mio === pedido) errorLista = mensajeGrupo(e)
    }
  }

  function alEscribir(valor: string): void {
    buscar = valor
    clearTimeout(espera)
    espera = setTimeout(() => void cargar(), 200)
  }

  async function abrirCrear(): Promise<void> {
    creando = true
    if (nombreNuevo === '') nombreNuevo = buscar.trim()
    await tick()
    campoNombre?.focus()
  }

  function crear(): void {
    const n = nombreNuevo.trim()
    if (n !== '' && !ocupado) onCrear(n)
  }

  onMount(() => {
    void cargar()
  })
  onDestroy(() => clearTimeout(espera))
</script>

<Ventana titulo="Sumar a un grupo de precio" {onCerrar} tamano="max-w-130" testid="modal-elegir-grupo" cerrarDeshabilitado={ocupado}>
  <Buscador
    etiqueta="Buscar grupos"
    placeholder="Nombre del grupo"
    value={buscar}
    bind:elemento={campoBuscar}
    oninput={(ev) => alEscribir(ev.currentTarget.value)}
    data-testid="buscar-grupo"
    data-foco-inicial
  />
  {#if errorLista}<Aviso tipo="error" texto={errorLista} rol="alert" />{/if}
  {#if error}<Aviso tipo="error" texto={error} rol="alert" testid="grupo-error" />{/if}
  <ul class="m-0 max-h-52 shrink-0 list-none overflow-y-auto rounded-control border border-linea p-0" data-testid="lista-grupos-modal">
    {#each grupos as g (g.id)}
      <li class="border-b border-linea-renglon last:border-b-0">
        <button type="button" class="flex min-h-12 w-full cursor-pointer items-center gap-2 border-0 bg-transparent px-3 py-1 text-left hover:bg-azul-muy-claro disabled:cursor-default disabled:opacity-45" data-testid="grupo-opcion" disabled={ocupado} onclick={() => onElegir(g)}>
          <span class="min-w-0 flex-1">
            <span class="block truncate font-bold">{g.nombre}</span>
            <span class="block text-minimo text-tinta-suave">{textoCantidad(g.cantidadProductos)}</span>
          </span>
          <b>{g.precioVentaCentavos === null ? '—' : formatearPantalla(g.precioVentaCentavos)}</b>
        </button>
      </li>
    {:else}
      <li class="px-3 py-3 text-tinta-suave">No hay grupos con ese nombre.</li>
    {/each}
  </ul>
  {#if !creando}
    <Boton variante="punteado" tamano="codigo" icono="mas" data-testid="grupo-crear-nuevo" onclick={() => void abrirCrear()}>Crear grupo nuevo</Boton>
  {:else}
    <div class="flex shrink-0 flex-col gap-2" data-testid="grupo-nuevo">
      <Campo
        rotulo="Nombre del grupo nuevo"
        bind:elemento={campoNombre}
        bind:value={nombreNuevo}
        maxlength={60}
        onkeydown={(ev) => {
          if (ev.key === 'Enter') {
            ev.preventDefault()
            crear()
          }
        }}
      />
      {#if textoCrear}<p class="m-0 text-control text-tinta-suave">{textoCrear}</p>{/if}
    </div>
  {/if}
  {#snippet pie()}
    <Boton tamano="codigo" onclick={onCerrar}>Cancelar</Boton>
    {#if creando}
      <Boton variante="principal" tamano="codigo" data-testid="grupo-crear-y-sumar" disabled={ocupado || nombreNuevo.trim() === ''} onclick={crear}>Crear grupo y sumar</Boton>
    {/if}
  {/snippet}
</Ventana>
