<script lang="ts">
  // «Sumar a un grupo de precio» (RF-93, bocetos 07 y 07b): buscador de grupos, lista (nombre, «N productos», precio) y
  // «+ Crear grupo nuevo», que muestra el nombre del grupo nuevo (arranca con lo que se buscó) y el pie «Crear grupo y
  // sumar». Elegir o crear lo resuelve quien lo abre (ficha: llama a la API; alta: lo guarda para crear el producto).
  import { onDestroy, onMount, tick } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import { textoCantidad } from '../../lib/grupoPrecio'
  import { mensajeGrupo, type ClienteGruposPrecio, type GrupoConMuestra } from '../../lib/gruposPrecioApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import { teclaModal } from '../configuracion/foco'
  import MarcoModal from '../marco/MarcoModal.svelte'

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
  let dialogo = $state<HTMLDivElement>()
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

  function alEscribir(): void {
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
    campoBuscar?.focus()
  })
  onDestroy(() => clearTimeout(espera))
</script>

<MarcoModal
  titulo="Sumar a un grupo de precio"
  onCerrar={onCerrar}
  ariaCerrar="Cerrar"
  tamano="max-w-[40em]"
  testid="modal-elegir-grupo"
  bind:dialogo
  onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, ocupado)}
>
  <Buscador modal tipo="text" bind:valor={buscar} bind:campo={campoBuscar} etiqueta="Buscar grupos" indicacion="Nombre del grupo" testid="buscar-grupo" oninput={alEscribir} />
  {#if errorLista}<AvisoGestion tono="error" texto={errorLista} />{/if}
  {#if error}<AvisoGestion tono="error" texto={error} testid="grupo-error" />{/if}
  <ul class="m-0 max-h-[11.75em] shrink-0 list-none overflow-y-auto rounded-[0.75em] border border-borde p-0" data-testid="lista-grupos-modal">
    {#each grupos as g (g.id)}
      <li class="border-b border-superficie-2 last:border-b-0">
        <button
          type="button"
          class="flex min-h-[3.75em] w-full items-center gap-[0.75em] bg-transparent px-[1em] py-[0.375em] text-left leading-[normal] hover:bg-suave disabled:opacity-60"
          data-testid="grupo-opcion"
          disabled={ocupado}
          onclick={() => onElegir(g)}
        >
          <span class="min-w-0 flex-1">
            <span class="block truncate text-[1.0625em] leading-[1.2941] font-bold">{g.nombre}</span>
            <span class="block text-[0.875em] text-tinta-2">{textoCantidad(g.cantidadProductos)}</span>
          </span>
          <span class="num text-[1.1875em] font-extrabold">{g.precioVentaCentavos === null ? '—' : formatearPantalla(g.precioVentaCentavos)}</span>
          <svg class="size-[1.125em] shrink-0 text-tinta-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 6l6 6-6 6" /></svg>
        </button>
      </li>
    {:else}
      <li class="px-[1em] py-[1em] text-tinta-2">No hay grupos con ese nombre.</li>
    {/each}
  </ul>
  {#if !creando}
    <button type="button" class="boton-agregar h-[3.5em] shrink-0 rounded-[0.75em] text-[1.0625em] !font-bold" data-testid="grupo-crear-nuevo" onclick={() => void abrirCrear()}>+ Crear grupo nuevo</button>
  {:else}
    <div class="flex shrink-0 flex-col rounded-[0.75em] border border-borde bg-suave px-[1em] py-[0.875em]" data-testid="grupo-nuevo">
      <label class="etiqueta-campo" for="grupo-nombre-nuevo">Nombre del grupo nuevo</label>
      <input
        id="grupo-nombre-nuevo"
        bind:this={campoNombre}
        bind:value={nombreNuevo}
        class="campo-gestion"
        type="text"
        autocomplete="off"
        maxlength="60"
        onkeydown={(ev) => {
          if (ev.key === 'Enter') {
            ev.preventDefault()
            crear()
          }
        }}
      />
      {#if textoCrear}<p class="m-0 mt-[0.5em] text-[0.9375em] leading-[1.3333] text-tinta-2">{#each textoCrear.split(/(\$[\d.,]+\d)/) as trozo, i (i)}{#if /^\$\d/.test(trozo)}<b class="text-tinta">{trozo}</b>{:else}{trozo}{/if}{/each}</p>{/if}
    </div>
  {/if}
  {#snippet pie()}
    <button type="button" class="boton-secundario boton-18" onclick={onCerrar}>Cancelar</button>
    {#if creando}
      <button type="button" class="boton-primario boton-18" data-testid="grupo-crear-y-sumar" disabled={ocupado || nombreNuevo.trim() === ''} onclick={crear}>Crear grupo y sumar</button>
    {/if}
  {/snippet}
</MarcoModal>
