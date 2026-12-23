<script lang="ts">
  // Genéricos 01–09 (RF-59, RN-20): nombre, rubro, margen estimado, alta en códigos libres y baja, con PIN (RN-21).
  // Lienzo 00f4 (ConfGenericos): una sola tabla editable y un «Guardar» arriba (gris hasta que cambiás algo) que manda
  // todas las filas tocadas con un solo PIN; «+ Agregar genérico NN» suma una fila al final y «⋯» de cada fila da de baja.
  // Con un Cajero (ConfCajeroGenericos) la tabla es de lectura, sin margen ni botones.
  import { onMount } from 'svelte'
  import type { ClienteConfiguracion, Generico } from '../../lib/configuracionApi'
  import { mezclarFilas, type FilaGenerico as Fila } from '../../lib/configuracionVista'
  import { parsearMargenPb } from '../../lib/formProducto'
  import type { Categoria } from '../../lib/productosApi'
  import MenuMas from '../gestion/MenuMas.svelte'
  import { GUARDADO, SIN_CAMBIOS, mensajeDe, type PedirPin } from './comun'
  import BotonGuardar from './BotonGuardar.svelte'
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

  // 64 / 1,2fr / 1fr / 140 / 44 del lienzo, con separación de 12.
  const COLUMNAS = 'grid-cols-[4em_minmax(0,1.2fr)_minmax(0,1fr)_8.75em_2.75em]'
  const CODIGOS = ['01', '02', '03', '04', '05', '06', '07', '08', '09']

  let originales = $state<Generico[]>([])
  let filas = $state<Fila[]>([])
  // Las filas agregadas con «+ Agregar genérico» y todavía sin guardar.
  let nuevas = $state<Fila[]>([])
  let categorias = $state<Categoria[]>([])
  let estado = $state('')
  let error = $state('')

  const usados = $derived(new Set([...originales.map((g) => g.codigo), ...nuevas.map((f) => f.codigo)]))
  const siguiente = $derived(CODIGOS.find((c) => !usados.has(c)) ?? '')

  function cambiada(f: Fila): boolean {
    const o = originales.find((g) => g.codigo === f.codigo)
    if (o === undefined) return false
    return f.nombre.trim() !== o.nombre || f.categoriaId !== o.categoriaId || parsearMargenPb(f.margen) !== o.margenEstimadoPb
  }
  const hayCambios = $derived(nuevas.length > 0 || filas.some(cambiada))

  async function cargar(guardada = ''): Promise<void> {
    const nuevosDatos = await cliente.genericos()
    filas = mezclarFilas(filas, originales, nuevosDatos, guardada)
    originales = nuevosDatos
    nuevas = nuevas.filter((f) => !nuevosDatos.some((g) => g.codigo === f.codigo))
  }

  onMount(() => {
    void Promise.all([listarCategorias(), cargar()])
      .then(([c]) => (categorias = c))
      .catch((e: unknown) => (error = mensajeDe(e)))
  })

  function datos(f: Fila) {
    const margenEstimadoPb = parsearMargenPb(f.margen)
    if (f.nombre.trim() === '' || f.categoriaId === 0 || margenEstimadoPb === null) {
      error = 'Completá nombre, rubro y margen.'
      return null
    }
    return { nombre: f.nombre.trim(), categoriaId: f.categoriaId, margenEstimadoPb }
  }

  function limpiar(): void {
    estado = ''
    error = ''
  }

  function agregar(): void {
    limpiar()
    if (siguiente === '') return
    nuevas = [...nuevas, { codigo: siguiente, nombre: '', categoriaId: 0, margen: '' }]
  }

  async function guardarTodo(): Promise<void> {
    limpiar()
    const trabajos: Array<{ codigo: string; nuevo: boolean; d: NonNullable<ReturnType<typeof datos>> }> = []
    for (const f of [...filas.filter(cambiada), ...nuevas]) {
      const d = datos(f)
      if (d === null) return
      trabajos.push({ codigo: f.codigo, nuevo: nuevas.includes(f), d })
    }
    if (trabajos.length === 0) {
      estado = SIN_CAMBIOS
      return
    }
    // Un solo PIN para todo; si una falla, las que siguen no se mandan y lo ya guardado no se repite.
    // eslint-disable-next-line svelte/prefer-svelte-reactivity -- local a la función, no es estado
    const hechos = new Set<string>()
    try {
      const hecho = await pedirPin(async (pin) => {
        for (const t of trabajos) {
          if (hechos.has(t.codigo)) continue
          if (t.nuevo) await cliente.crearGenerico({ codigo: t.codigo, ...t.d }, pin)
          else await cliente.modificarGenerico(t.codigo, t.d, pin)
          hechos.add(t.codigo)
        }
      })
      if (hecho) estado = GUARDADO
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      if (hechos.size > 0) {
        filas = filas.filter((f) => !hechos.has(f.codigo))
        await cargar()
      }
    }
  }

  async function baja(codigo: string): Promise<void> {
    limpiar()
    try {
      const confirmar = { titulo: '¿Dar de baja este genérico?', texto: 'Su botón deja de aparecer en la caja. Las ventas ya hechas no cambian.', boton: 'Dar de baja', peligro: true }
      if (!(await pedirPin((pin) => cliente.bajaGenerico(codigo, pin), undefined, confirmar))) return
      await cargar(codigo)
      estado = GUARDADO
    } catch (e) {
      error = mensajeDe(e)
    }
  }

  const nombreRubro = (id: number): string => categorias.find((c) => c.id === id)?.nombre ?? '—'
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

{#snippet filaEditable(f: Fila, esNueva: boolean)}
  <div role="row" class="grid {COLUMNAS} min-h-[4em] items-center gap-[0.75em] border-b border-superficie-2 px-[1.125em]" data-testid="generico-{f.codigo}">
    <b role="cell" class="num">{f.codigo}</b>
    <span role="cell" class="min-w-0"><input class="campo-gestion h-[2.8235em]" aria-label="Nombre del genérico {f.codigo}" placeholder={esNueva ? 'Ej.: Pollo' : undefined} bind:value={f.nombre} /></span>
    <span role="cell" class="relative block min-w-0">
      <select class="campo-gestion h-[2.8235em] appearance-none pr-[2.2em]" aria-label="Rubro del genérico {f.codigo}" bind:value={f.categoriaId}>
        <option value={0}>Elegí…</option>
        {#each categorias as c (c.id)}
          <option value={c.id}>{c.nombre}</option>
        {/each}
      </select>
      {@render chevron()}
    </span>
    <span role="cell" class="flex items-center gap-[0.5em] text-tinta-2">
      <input class="campo-gestion num h-[2.8235em] w-[5.625em] text-right" inputmode="decimal" aria-label="Margen estimado del {f.codigo}" placeholder={esNueva ? '30' : undefined} bind:value={f.margen} />%
    </span>
    <span role="cell" class="flex justify-end">
      {#if esNueva}
        <button type="button" class="boton-gestion !size-[2.75em] !p-0 !text-[1.375em] leading-none" aria-label="Sacar el genérico {f.codigo} de la lista" title="Sacar de la lista" onclick={() => (nuevas = nuevas.filter((n) => n !== f))}><span aria-hidden="true">✕</span></button>
      {:else}
        <MenuMas soloIcono texto="Más acciones: dar de baja" testid="menu-generico-{f.codigo}" items={[{ id: 'baja', texto: 'Dar de baja', peligro: true, testid: `baja-generico-${f.codigo}`, onElegir: () => void baja(f.codigo) }]} />
      {/if}
    </span>
  </div>
{/snippet}

<SeccionConfig titulo="Genéricos" descripcion="Son los botones de importe libre de la caja: se cobra lo que escribís y se cuenta en su rubro.">
  {#snippet accion()}
    {#if !soloLectura}<BotonGuardar inactivo={!hayCambios} onclick={() => void guardarTodo()} />{/if}
  {/snippet}
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <div class="shrink-0 rounded-[0.75em] border border-borde bg-superficie" role="table" aria-label="Genéricos" data-testid="tabla-genericos">
    <div role="row" class="grid {COLUMNAS} items-center gap-[0.75em] rounded-t-[0.75em] border-b border-borde bg-suave px-[1.125em] py-[0.75em] text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">
      <span role="columnheader">Código</span>
      <span role="columnheader">Nombre en la caja</span>
      <span role="columnheader">Rubro</span>
      <span role="columnheader">Margen estimado</span>
      <span role="columnheader"></span>
    </div>
    {#if soloLectura}
      {#each filas as f (f.codigo)}
        <div role="row" class="grid {COLUMNAS} min-h-[4em] items-center gap-[0.75em] border-b border-superficie-2 px-[1.125em] last:border-b-0" data-testid="generico-{f.codigo}">
          <b role="cell" class="num">{f.codigo}</b>
          <b role="cell" class="min-w-0 truncate">{f.nombre}</b>
          <span role="cell" class="text-tinta-suave">{nombreRubro(f.categoriaId)}</span>
          <span role="cell" class="text-tinta-3">—</span>
          <span role="cell"></span>
        </div>
      {/each}
    {:else}
      {#each filas as f (f.codigo)}{@render filaEditable(f, false)}{/each}
      {#each nuevas as f (f.codigo)}{@render filaEditable(f, true)}{/each}
      {#if siguiente !== ''}
        <div class="px-[1.125em] py-[0.75em]">
          <button type="button" class="h-[3em] rounded-[0.625em] border border-dashed border-borde-fuerte bg-superficie px-[1.125em] text-[0.9375em] font-bold text-tinta-suave" onclick={agregar}>+ Agregar genérico {siguiente}</button>
        </div>
      {/if}
    {/if}
  </div>
</SeccionConfig>
