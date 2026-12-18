<script lang="ts">
  // «Elegir producto» de la revisión de la boleta (RF-72, CU-03; dibujo Almacén BoletaElegirProducto, 760×560). Muestra
  // lo leído, los parecidos que trae la lectura (`candidatos`), un buscador y «+ Nuevo producto» (alta con el código
  // leído, como en la compra a mano). La lectura del lector llena el buscador (RN-15). Lo leído es texto (RN-24).
  // Plan T-PC5-09, tanda 2.
  import { onMount, tick } from 'svelte'
  import type { ProductoBoleta } from '../../lib/boleta'
  import type { CandidatoLeido } from '../../lib/boletaApi'
  import type { ClienteEAN } from '../../lib/ean'
  import type { ClienteEtiquetas } from '../../lib/etiquetasApi'
  import type { Categoria, ClienteProductos, Producto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import Buscador from '../gestion/Buscador.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import FormProducto from '../productos/FormProducto.svelte'
  import { mensajeError } from './errores'

  interface Props {
    /** Lo leído de la línea (descripción) y su código, para el alta. */
    leido: string
    codigo: string | null
    candidatos: CandidatoLeido[]
    proveedores: Proveedor[]
    categorias: Categoria[]
    productosApi: ClienteProductos
    eanApi: ClienteEAN
    etiquetasApi: ClienteEtiquetas
    alElegir: (p: ProductoBoleta) => void
    alCerrar: () => void
    alAbrirAlta: () => void
    /** A dónde vuelve «✕» y el alta: «Volver a la boleta» (por defecto) o «Volver a la lista» (T-PC6-01). */
    textoVolver?: string
  }
  let { leido, codigo, candidatos, proveedores, categorias, productosApi, eanApi, etiquetasApi, alElegir, alCerrar, alAbrirAlta, textoVolver = 'Volver a la boleta' }: Props = $props()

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
  let temporizador: ReturnType<typeof setTimeout> | undefined

  async function buscar(): Promise<void> {
    clearTimeout(temporizador)
    const t = busqueda.trim()
    const mia = ++consulta
    if (t === '') {
      resultados = null
      return
    }
    error = null
    try {
      const r = await productosApi.listar({ texto: t })
      if (mia === consulta) resultados = r.filter((p) => p.activo).slice(0, 20)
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

  function abrirAlta(): void {
    alAbrirAlta()
    codigoAlta = codigo ?? ''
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

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Escape' || ev.defaultPrevented) return
    ev.preventDefault()
    // Esc cierra lo de arriba: el alta, si está abierta; si no, este modal.
    if (codigoAlta !== null) void cerrarAlta()
    else alCerrar()
  }

  onMount(() => {
    campo?.focus()
    return () => clearTimeout(temporizador)
  })

  const CLASE_OPCION = 'flex h-[3.2941em] w-full shrink-0 items-center rounded-[0.75em] border border-borde bg-suave px-[1em] text-left text-[1em] font-semibold text-tinta'
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Elegir producto" onCerrar={alCerrar} tamano="h-[35em] max-w-[47.5em]" ariaCerrar={textoVolver} testid="modal-elegir-producto">
  <div class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]">
    <span class="text-[0.9375em] text-tinta-2">Leído</span>
    <span class="min-w-0 flex-1 truncate text-[1.25em] font-bold tabular-nums" data-testid="elegir-leido">{leido}</span>
  </div>

  <form
    class="flex shrink-0"
    onsubmit={(ev) => {
      ev.preventDefault()
      void buscar()
    }}
  >
    <Buscador bind:valor={busqueda} bind:campo grande etiqueta="Buscar producto" indicacion="Nombre o código" testid="buscar-producto-boleta" oninput={alEscribir} />
  </form>

  {#if error !== null}
    <p class="m-0 shrink-0 text-[0.9375em] font-semibold text-error" role="alert" data-testid="elegir-error">{error}</p>
  {/if}

  {#if resultados !== null}
    <div class="-mb-[0.3529em] shrink-0 text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">Resultados</div>
    <div class="flex min-h-0 flex-col gap-[0.3529em] overflow-y-auto" role="listbox" aria-label="Productos encontrados">
      {#each resultados as p (p.id)}
        <button type="button" role="option" aria-selected="false" class={CLASE_OPCION} data-testid="resultado-opcion" onclick={() => asignar(p)}>{p.nombre}</button>
      {:else}
        <p class="m-0 text-tinta-2" data-testid="elegir-sin-resultados">No encontramos ese producto.</p>
      {/each}
      <button
        type="button"
        class="flex h-[3.2941em] w-full shrink-0 items-center justify-center rounded-[0.75em] border border-dashed border-borde-fuerte bg-superficie text-[0.9412em] font-semibold text-tinta-suave hover:bg-suave"
        data-testid="boleta-nuevo-producto"
        onclick={abrirAlta}>+ Nuevo producto</button
      >
    </div>
  {:else if candidatos.length > 0}
    <div class="-mb-[0.3529em] shrink-0 text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">Parecidos</div>
    <div class="flex min-h-0 flex-col gap-[0.3529em] overflow-y-auto" role="listbox" aria-label="Productos parecidos">
      {#each candidatos as c (c.id)}
        <button type="button" role="option" aria-selected="false" class={CLASE_OPCION} data-testid="candidato-opcion" onclick={() => void elegirCandidato(c)}>{c.nombre}</button>
      {/each}
      <button
        type="button"
        class="flex h-[3.2941em] w-full shrink-0 items-center justify-center rounded-[0.75em] border border-dashed border-borde-fuerte bg-superficie text-[0.9412em] font-semibold text-tinta-suave hover:bg-suave"
        data-testid="boleta-nuevo-producto"
        onclick={abrirAlta}>+ Nuevo producto</button
      >
    </div>
  {:else}
    <div class="flex min-h-0 flex-col gap-[0.375em]">
      <button
        type="button"
        class="flex h-[3.2941em] w-full shrink-0 items-center justify-center rounded-[0.75em] border border-dashed border-borde-fuerte bg-superficie text-[0.9412em] font-semibold text-tinta-suave hover:bg-suave"
        data-testid="boleta-nuevo-producto"
        onclick={abrirAlta}>+ Nuevo producto</button
      >
    </div>
  {/if}

</MarcoModal>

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
    {etiquetasApi}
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
