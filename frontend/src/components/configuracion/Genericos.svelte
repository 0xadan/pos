<script lang="ts">
  // Genéricos 01–09 (RF-59, RN-20): nombre, categoría, margen estimado, alta
  // en códigos libres y baja, con PIN (RN-21). T-PC1-24.
  // T-DIS-06: boceto ConfigGenericos (tabla con campos de 44, «Dar de baja» peligro secundario, tarjeta «Nuevo genérico»).
  import { onMount } from 'svelte'
  import type { ClienteConfiguracion, Generico } from '../../lib/configuracionApi'
  import { mezclarFilas, type FilaGenerico as Fila } from '../../lib/configuracionVista'
  import { parsearMargenPb } from '../../lib/formProducto'
  import type { Categoria } from '../../lib/productosApi'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, CLASE_SECCION, GUARDADO, SIN_CAMBIOS, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    cliente,
    categorias: listarCategorias,
    pedirPin,
    soloLectura = false,
  }: {
    cliente: ClienteConfiguracion
    categorias: () => Promise<Categoria[]>
    pedirPin: PedirPin
    /** Con un Cajero (RN-21): el backend le saca el margen, así que no se edita ni se guarda nada (no pisar el real con 0). */
    soloLectura?: boolean
  } = $props()

  // Tabla del boceto ConfigGenericos: código, nombre, categoría, margen y los dos botones de la fila.
  // Separación de 12 como el boceto (relevamiento completo 90): el nombre arranca a 86. Los campos de la fila llevan
  // el padding de 12 del boceto + 2 nativos (14).
  const COLUMNAS = 'grid-cols-[3.5em_minmax(0,14.5em)_10.75em_7.5em_minmax(12.25em,1fr)]'
  const ENCABEZADOS = [{ texto: 'Código' }, { texto: 'Nombre' }, { texto: 'Categoría' }, { texto: 'Margen est.' }, { texto: '' }]
  const CODIGOS = ['01', '02', '03', '04', '05', '06', '07', '08', '09']
  const filaVacia = (): Fila => ({ codigo: '', nombre: '', categoriaId: 0, margen: '' })

  let originales = $state<Generico[]>([])
  let filas = $state<Fila[]>([])
  let categorias = $state<Categoria[]>([])
  let alta = $state<Fila>(filaVacia())
  let estado = $state('')
  let error = $state('')

  const libres = $derived(CODIGOS.filter((c) => !originales.some((g) => g.codigo === c)))

  async function cargar(guardada = ''): Promise<void> {
    const nuevos = await cliente.genericos()
    filas = mezclarFilas(filas, originales, nuevos, guardada)
    originales = nuevos
    // El alta propone el primer código libre (boceto ConfigGenericos).
    if (alta.codigo === '' || nuevos.some((g) => g.codigo === alta.codigo)) alta.codigo = CODIGOS.find((c) => !nuevos.some((g) => g.codigo === c)) ?? ''
  }

  onMount(() => {
    void Promise.all([listarCategorias(), cargar()])
      .then(([c]) => (categorias = c))
      .catch((e: unknown) => (error = mensajeDe(e)))
  })

  function datos(f: Fila) {
    const margenEstimadoPb = parsearMargenPb(f.margen)
    if (f.nombre.trim() === '' || f.categoriaId === 0 || margenEstimadoPb === null) {
      error = 'Completá nombre, categoría y margen.'
      return null
    }
    return { nombre: f.nombre.trim(), categoriaId: f.categoriaId, margenEstimadoPb }
  }

  async function conPin(codigo: string, accion: (pin: string) => Promise<unknown>): Promise<boolean> {
    try {
      if (!(await pedirPin(accion))) return false
      await cargar(codigo)
      estado = GUARDADO
      return true
    } catch (e) {
      error = mensajeDe(e)
      return false
    }
  }

  function limpiar(): void {
    estado = ''
    error = ''
  }

  async function guardar(f: Fila): Promise<void> {
    limpiar()
    const d = datos(f)
    const o = originales.find((g) => g.codigo === f.codigo)
    if (d === null || o === undefined) return
    if (d.nombre === o.nombre && d.categoriaId === o.categoriaId && d.margenEstimadoPb === o.margenEstimadoPb) {
      estado = SIN_CAMBIOS
      return
    }
    await conPin(f.codigo, (pin) => cliente.modificarGenerico(f.codigo, d, pin))
  }

  async function baja(codigo: string): Promise<void> {
    limpiar()
    await conPin(codigo, (pin) => cliente.bajaGenerico(codigo, pin))
  }

  async function agregar(): Promise<void> {
    limpiar()
    if (alta.codigo === '') {
      error = 'Elegí el código.'
      return
    }
    const d = datos(alta)
    if (d === null) return
    const codigo = alta.codigo
    if (await conPin(codigo, (pin) => cliente.crearGenerico({ codigo, ...d }, pin))) alta = { ...filaVacia(), codigo: libres[0] ?? '' }
  }
</script>

{#snippet chevron()}
  <svg
    class="pointer-events-none absolute top-1/2 right-[0.75em] size-[1.25em] -translate-y-1/2 text-tinta-2"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg
  >
{/snippet}

{#snippet categoria(f: Fila, id: string | undefined, alto: string)}
  <span class="relative block min-w-0">
    <select {id} disabled={soloLectura} class="campo-gestion {alto} appearance-none pr-[2.2em]" aria-label={id ? undefined : 'Categoría'} bind:value={f.categoriaId}>
      <option value={0}>Elegí…</option>
      {#each categorias as c (c.id)}
        <option value={c.id}>{c.nombre}</option>
      {/each}
    </select>
    {@render chevron()}
  </span>
{/snippet}

{#snippet margen(f: Fila, id: string | undefined, alto: string, indicacion?: string, fila = false)}
  <span class="relative block min-w-0">
    <input
      {id}
      class="campo-gestion {alto} {fila ? 'pl-[0.8235em]' : ''} pr-[2em]"
      inputmode="decimal"
      aria-label={id ? undefined : 'Margen estimado (%)'}
      placeholder={indicacion}
      bind:value={f.margen}
    />
    <!-- «30 %» junto, como el boceto: el valor invisible empuja el signo hasta después del número. Vacío, solo la
         indicación «30», sin «%» (boceto ConfigGenericos, Nuevo genérico). -->
    {#if f.margen !== ''}
      <span aria-hidden="true" class="pointer-events-none absolute inset-y-0 left-0 flex items-center overflow-hidden {fila
          ? 'pl-[0.8235em]'
          : 'pl-[0.9412em]'} text-[1.0625em] whitespace-pre"
        ><span class="invisible">{f.margen}</span><span class="text-tinta-2">&nbsp;%</span></span
      >
    {/if}
  </span>
{/snippet}

<SeccionConfig titulo="Genéricos" descripcion={soloLectura ? 'Los botones de importe libre del panel de la caja.' : 'Los botones de importe libre del panel de la caja. Los cambios piden el PIN del Dueño.'}>
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <TablaGestion columnas={COLUMNAS} separacion="gap-[0.75em]" encabezados={ENCABEZADOS} etiqueta="Genéricos" llenar={false} testid="tabla-genericos">
    {#each filas as f (f.codigo)}
      <div role="row" class="grid {COLUMNAS} min-h-[3.8125em] items-center gap-[0.75em] border-b border-superficie-2 px-[1.125em] last:border-b-0" data-testid="generico-{f.codigo}">
        <span role="cell" class="text-[1em] font-bold">{f.codigo}</span>
        <span role="cell" class="min-w-0"><input class="campo-gestion h-[2.5882em] px-[0.8235em]" aria-label="Nombre" disabled={soloLectura} bind:value={f.nombre} /></span>
        <span role="cell" class="min-w-0">{@render categoria(f, undefined, 'h-[2.5882em]')}</span>
        <span role="cell" class="min-w-0">
          {#if soloLectura}<span class="px-[0.8235em] text-tinta-2">—</span>{:else}{@render margen(f, undefined, 'h-[2.5882em]', undefined, true)}{/if}
        </span>
        <span role="cell" class="flex justify-end gap-[0.5em]">
          {#if !soloLectura}
            <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => void guardar(f)}>Guardar</button>
            <button type="button" class="boton-fila-peligro" onclick={() => void baja(f.codigo)}>Dar de baja</button>
          {/if}
        </span>
      </div>
    {/each}
  </TablaGestion>
  {#if libres.length > 0 && !soloLectura}
    <div class="{CLASE_SECCION} shrink-0 gap-[0.625em] px-[1.125em] py-[1em]" role="group" aria-labelledby="titulo-nuevo-generico">
      <h3 id="titulo-nuevo-generico" class="etiqueta-campo m-0">Nuevo genérico</h3>
      <div class="grid grid-cols-[6em_minmax(0,1fr)_12.375em_7.5em_auto] items-end gap-[0.75em]">
        <CampoGestion etiqueta="Código" para="generico-alta-codigo">
          <span class="relative block">
            <select id="generico-alta-codigo" class="campo-gestion h-[2.8235em] appearance-none pr-[2.2em]" bind:value={alta.codigo}>
              <option value="">—</option>
              {#each libres as c (c)}
                <option value={c}>{c}</option>
              {/each}
            </select>
            {@render chevron()}
          </span>
        </CampoGestion>
        <CampoGestion etiqueta="Nombre" para="generico-alta-nombre">
          <input id="generico-alta-nombre" class="campo-gestion h-[2.8235em]" placeholder="Ej.: Pollo" bind:value={alta.nombre} />
        </CampoGestion>
        <CampoGestion etiqueta="Categoría" para="generico-alta-categoria">
          {@render categoria(alta, 'generico-alta-categoria', 'h-[2.8235em]')}
        </CampoGestion>
        <CampoGestion etiqueta="Margen %" para="generico-alta-margen">
          {@render margen(alta, 'generico-alta-margen', 'h-[2.8235em]', '30')}
        </CampoGestion>
        <button type="button" class="{CLASE_BOTON} h-[3.2em]" onclick={() => void agregar()}>Agregar</button>
      </div>
    </div>
  {/if}
</SeccionConfig>
