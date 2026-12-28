<script lang="ts">
  // «Elegir producto» de la revisión de una boleta o de una lista (RF-72, RF-17, CU-03). Muestra
  // lo leído, los parecidos que trae la lectura (`candidatos`), un buscador y «+ Nuevo producto» (alta con el código
  // leído, como en la compra a mano). La lectura del lector llena el buscador (RN-15). Lo leído es texto (RN-24).
  // Plan T-PC5-09, tanda 2.
  import { mensajeError } from '../../lib/api'
  import { onMount, tick } from 'svelte'
  import type { ProductoBoleta } from '../../lib/boleta'
  import type { CandidatoLeido } from '../../lib/boletaApi'
  import type { ClienteEAN } from '../../lib/ean'
  import { teclaEnLista } from '../../lib/listaTeclas'
  import type { Categoria, ClienteProductos, Producto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Ventana from '../base/Ventana.svelte'
  import FormProducto from '../productos/FormProducto.svelte'

  interface Props {
    /** Lo leído de la línea (descripción) y su código, para el alta. */
    leido: string
    codigo: string | null
    candidatos: CandidatoLeido[]
    proveedores: Proveedor[]
    categorias: Categoria[]
    productosApi: ClienteProductos
    eanApi: ClienteEAN
    alElegir: (p: ProductoBoleta) => void
    alCerrar: () => void
    alAbrirAlta: () => void
    /** A dónde vuelve «✕» y el alta: «Volver a la boleta» (por defecto) o «Volver a la lista» (T-PC6-01). */
    textoVolver?: string
    /** Con qué arranca el buscador (lo tipeado o escaneado para sumar un producto, sin renglón leído). */
    busquedaInicial?: string
  }
  let { leido, codigo, candidatos, proveedores, categorias, productosApi, eanApi, alElegir, alCerrar, alAbrirAlta, textoVolver = 'Volver a la boleta', busquedaInicial = '' }: Props = $props()

  const ESPERA_MS = 250

  let busqueda = $state('')
  let resultados = $state<Producto[] | null>(null)
  let error = $state<string | null>(null)
  let codigoAlta = $state<string | null>(null)
  let campo = $state<HTMLInputElement>()
  let form = $state<ReturnType<typeof FormProducto>>()
  // Producto creado en el alta cuyo código falló: se asigna al cerrar el alta.
  let creado: Producto | null = null
  let consulta = 0
  let activo = $state(0)
  /** El texto al que responden los resultados: Enter no elige una lista vieja. */
  let buscado = ''
  let opciones = $state<HTMLDivElement>()
  let temporizador: ReturnType<typeof setTimeout> | undefined

  async function buscar(): Promise<void> {
    clearTimeout(temporizador)
    const t = busqueda.trim()
    const mia = ++consulta
    if (t === '') {
      activo = 0
      buscado = ''
      resultados = null
      return
    }
    error = null
    try {
      const r = await productosApi.listar({ texto: t })
      if (mia !== consulta) return
      resultados = r.filter((p) => p.activo).slice(0, 20)
      activo = 0
      buscado = t
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    }
  }

  function alEscribir(): void {
    clearTimeout(temporizador)
    if (busqueda.trim() === '') {
      void buscar()
      return
    }
    temporizador = setTimeout(() => void buscar(), ESPERA_MS)
  }

  /** La lectura del lector llena el buscador y busca. */
  export function recibirLectura(c: string): void {
    busqueda = c
    void buscar()
  }

  export function recibirLecturaAlta(c: string): void {
    form?.recibirLectura(c)
  }

  export function altaAbierta(): boolean {
    return codigoAlta !== null
  }

  function asignar(p: { id: number; nombre: string; tipo: ProductoBoleta['tipo'] }): void {
    creado = null
    codigoAlta = null
    alElegir({ id: p.id, nombre: p.nombre, tipo: p.tipo })
  }

  async function elegirCandidato(c: CandidatoLeido): Promise<void> {
    error = null
    try {
      asignar(await productosApi.ver(c.id))
    } catch (e) {
      error = mensajeError(e)
    }
  }

  /** ↑ y ↓ recorren lo que se ve y Enter lo elige (U-066); sin nada que corresponda a lo escrito, Enter busca. */
  function alTeclearBusqueda(ev: KeyboardEvent): void {
    if (buscado !== busqueda.trim()) return
    const accion = teclaEnLista(ev, activo, (resultados ?? candidatos).length)
    if (accion === null) return
    ev.preventDefault()
    if (accion.tipo === 'mover') {
      activo = accion.indice
      opciones?.querySelectorAll('[role="option"]')[activo]?.scrollIntoView({ block: 'nearest' })
    } else if (resultados !== null) asignar(resultados[accion.indice])
    else void elegirCandidato(candidatos[accion.indice])
  }

  function abrirAlta(): void {
    alAbrirAlta()
    // Sumando a mano, lo que se escaneó y no existe es el código del alta.
    codigoAlta = codigo ?? (/^[0-9]{4,}$/.test(busqueda.trim()) ? busqueda.trim() : '')
  }

  async function cerrarAlta(): Promise<void> {
    if (creado !== null) {
      asignar(creado)
      return
    }
    codigoAlta = null
    await tick()
    campo?.focus()
  }

  /** Sin código, el alta queda abierta para mostrar el error. */
  function alCrearEnAlta(p: Producto, conCodigo: boolean): void {
    if (conCodigo) asignar(p)
    else creado = p
  }

  onMount(() => {
    campo?.focus()
    if (busquedaInicial !== '') recibirLectura(busquedaInicial)
    return () => clearTimeout(temporizador)
  })

  /** Con el alta abierta encima, Esc la cierra a ella sola (RN-15): su ventana lo deja en manos de quien la abre. */
  function alTeclearAlta(ev: KeyboardEvent): void {
    if (ev.key !== 'Escape' || ev.defaultPrevented || codigoAlta === null) return
    ev.preventDefault()
    void cerrarAlta()
  }

  const CLASE_OPCION = 'flex min-h-9 w-full shrink-0 cursor-pointer items-center rounded-control border px-2.5 text-left text-control font-semibold'
  const claseOpcion = (i: number): string => `${CLASE_OPCION} ${i === activo ? 'border-azul bg-azul-claro' : 'border-linea bg-superficie hover:bg-azul-muy-claro'}`
  const rotulo = $derived(textoVolver === 'Volver a la lista' ? 'En la lista' : 'En la boleta')
</script>

<svelte:window onkeydown={alTeclearAlta} />

<Ventana titulo="Elegir producto" onCerrar={alCerrar} escCierra={codigoAlta === null} tamano="max-w-150" ariaCerrar={textoVolver} testid="modal-elegir-producto">
  {#if leido !== ''}
    <div class="flex shrink-0 items-center gap-2 rounded-control border border-linea bg-fondo px-2.5 py-2 text-control">
      <span class="text-tinta-suave">{rotulo}</span>
      <b class="min-w-0 flex-1 truncate text-panel" data-testid="elegir-leido">{leido}</b>
    </div>
  {/if}

  <form
    class="flex shrink-0"
    onsubmit={(ev) => {
      ev.preventDefault()
      void buscar()
    }}
  >
    <Buscador bind:value={busqueda} bind:elemento={campo} class="w-full" etiqueta="Buscar producto" placeholder="Nombre o código" data-testid="buscar-producto-boleta" data-foco-inicial onkeydown={alTeclearBusqueda} oninput={(ev) => {
      busqueda = ev.currentTarget.value
      alEscribir()
    }} />
  </form>

  {#if error !== null}
    <p class="m-0 shrink-0 text-control font-semibold text-error" role="alert" data-testid="elegir-error">{error}</p>
  {/if}

  {#if resultados !== null || candidatos.length > 0}
    <div class="shrink-0 border-b border-linea text-detalle font-bold text-azul">{resultados !== null ? 'Resultados' : 'Parecidos'}</div>
    <div bind:this={opciones} class="flex max-h-75 min-h-0 flex-col gap-1 overflow-y-auto" role="listbox" aria-label={resultados !== null ? 'Productos encontrados' : 'Productos parecidos'}>
      {#if resultados !== null}
        {#each resultados as p, i (p.id)}
          <button type="button" role="option" aria-selected={i === activo} class={claseOpcion(i)} data-testid="resultado-opcion" onclick={() => asignar(p)}>{p.nombre}</button>
        {:else}
          <p class="m-0 text-control text-tinta-suave" data-testid="elegir-sin-resultados">No encontramos ese producto.</p>
        {/each}
      {:else}
        {#each candidatos as c, i (c.id)}
          <button type="button" role="option" aria-selected={i === activo} class={claseOpcion(i)} data-testid="candidato-opcion" onclick={() => void elegirCandidato(c)}>{c.nombre}</button>
        {/each}
      {/if}
    </div>
  {/if}
  <Boton variante="punteado" icono="mas" class="w-full" data-testid="boleta-nuevo-producto" onclick={abrirAlta}>Nuevo producto</Boton>
</Ventana>

{#if codigoAlta !== null}
  <FormProducto
    bind:this={form}
    variante="modal"
    testid="modal-nuevo-producto"
    productoId={null}
    codigoInicial={codigoAlta}
    {categorias}
    {proveedores}
    {productosApi}
    {eanApi}
    {textoVolver}
    alCrear={alCrearEnAlta}
    alAbrir={(id) =>
      void productosApi.ver(id).then(asignar, (e) => {
        codigoAlta = null
        error = mensajeError(e)
      })}
    alCerrar={() => void cerrarAlta()}
  />
{/if}
