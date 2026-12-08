<script lang="ts">
  // Genéricos 01–09 (RF-59, RN-20): nombre, categoría, margen estimado, alta
  // en códigos libres y baja, con PIN (RN-21). T-PC1-24.
  import { onMount } from 'svelte'
  import type { ClienteConfiguracion, Generico } from '../../lib/configuracionApi'
  import { mezclarFilas, type FilaGenerico as Fila } from '../../lib/configuracionVista'
  import { parsearMargenPb } from '../../lib/formProducto'
  import type { Categoria } from '../../lib/productosApi'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, CLASE_CAMPO, CLASE_SECCION, CLASE_TITULO, GUARDADO, SIN_CAMBIOS, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'

  let {
    cliente,
    categorias: listarCategorias,
    pedirPin,
  }: {
    cliente: ClienteConfiguracion
    categorias: () => Promise<Categoria[]>
    pedirPin: PedirPin
  } = $props()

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
    if (await conPin(codigo, (pin) => cliente.crearGenerico({ codigo, ...d }, pin))) alta = filaVacia()
  }
</script>

{#snippet campos(f: Fila)}
  <label class="block flex-2 font-medium text-slate-700">
    Nombre
    <input class={CLASE_CAMPO} bind:value={f.nombre} />
  </label>
  <label class="block flex-2 font-medium text-slate-700">
    Categoría
    <select class={CLASE_CAMPO} bind:value={f.categoriaId}>
      <option value={0}>Elegí…</option>
      {#each categorias as c (c.id)}
        <option value={c.id}>{c.nombre}</option>
      {/each}
    </select>
  </label>
  <label class="block flex-1 font-medium text-slate-700">
    Margen estimado (%)
    <input class={CLASE_CAMPO} inputmode="decimal" bind:value={f.margen} />
  </label>
{/snippet}

<section class={CLASE_SECCION} aria-label="Genéricos">
  <h2 class={CLASE_TITULO}>Genéricos</h2>
  <Resultado {estado} {error} />
  {#each filas as f (f.codigo)}
    <div class="mt-3 flex items-end gap-3" data-testid="generico-{f.codigo}">
      <span class="pb-2 font-bold">{f.codigo}</span>
      {@render campos(f)}
      <button type="button" class={CLASE_BOTON} onclick={() => void guardar(f)}>Guardar</button>
      <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => void baja(f.codigo)}>Dar de baja</button>
    </div>
  {/each}
  {#if libres.length > 0}
    <h3 class="mt-5 font-bold text-slate-800">Nuevo genérico</h3>
    <div class="mt-2 flex items-end gap-3">
      <label class="block font-medium text-slate-700">
        Código
        <select class={CLASE_CAMPO} bind:value={alta.codigo}>
          <option value="">—</option>
          {#each libres as c (c)}
            <option value={c}>{c}</option>
          {/each}
        </select>
      </label>
      {@render campos(alta)}
      <button type="button" class={CLASE_BOTON} onclick={() => void agregar()}>Agregar</button>
    </div>
  {/if}
</section>
