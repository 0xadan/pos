<script lang="ts">
  // Tope anual por CUIT y topes por categoría (RF-11, RF-70, RN-21). Solo muestra lo que calcula el backend. T-PC3-09.
  import { onMount } from 'svelte'
  import { formatearPantalla, parsearCentavos, centavosAEntrada } from '../../lib/dinero'
  import { crearClienteTope, type ResumenTope, type TopeCategoria } from '../../lib/topeApi'
  import { claseNivelTope, textoPorcentajePB, textoProyeccion } from '../../lib/topeVista'
  import { api } from '../../stores/sesion.svelte'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, CLASE_CAMPO, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'

  let { pedirPin }: { pedirPin: PedirPin } = $props()

  const cliente = crearClienteTope(api)
  let resumen = $state<ResumenTope | null>(null)
  let topes = $state<TopeCategoria[]>([])
  let editando = $state<TopeCategoria | null>(null)
  let categoria = $state('')
  let monto = $state('')
  let vigencia = $state('')
  let estado = $state('')
  let error = $state('')

  async function cargar(): Promise<void> {
    try {
      ;[resumen, topes] = await Promise.all([cliente.resumen(), cliente.listarTopes()])
    } catch (e) {
      error = mensajeDe(e)
    }
  }
  onMount(() => void cargar())

  function limpiar(): void {
    editando = null
    categoria = ''
    monto = ''
    vigencia = ''
  }

  function editar(t: TopeCategoria): void {
    editando = t
    categoria = t.categoria
    monto = centavosAEntrada(t.topeAnualCentavos)
    vigencia = t.vigenciaDesde
    estado = ''
    error = ''
  }

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    estado = ''
    error = ''
    const centavos = parsearCentavos(monto)
    const cat = categoria.trim().toUpperCase()
    if (centavos === null || centavos <= 0) {
      error = 'Ingresá el tope en pesos.'
      return
    }
    if (editando === null && !/^[A-K]$/.test(cat)) {
      error = 'La categoría va de la A a la K.'
      return
    }
    if (!/^\d{4}-\d{2}-\d{2}$/.test(vigencia)) {
      error = 'Ingresá la fecha desde la que vale.'
      return
    }
    const previo = editando
    try {
      const hecho = await pedirPin((pin) =>
        previo === null
          ? cliente.crearTope({ categoria: cat, topeAnualCentavos: centavos, vigenciaDesde: vigencia }, pin)
          : cliente.editarTope(previo.id, { topeAnualCentavos: centavos, vigenciaDesde: vigencia }, pin),
      )
      if (!hecho) return
      limpiar()
      await cargar()
      estado = 'Tope guardado'
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<div role="region" aria-label="Tope anual" class="mt-5 border-t border-slate-200 pt-4">
  <h3 class="text-lg font-bold text-slate-900">Tope anual</h3>
  {#if resumen}
    <p class="mt-1 text-sm text-slate-600" data-testid="tope-aclaracion">{resumen.aclaracion}</p>
    <ul class="mt-3 divide-y divide-slate-200">
      {#each resumen.cuits as c (c.cuit)}
        <li class="flex flex-wrap items-center gap-3 py-2">
          <span class="font-mono">{c.cuit}</span>
          <span class="flex-1">{c.razonSocial}{c.categoria !== '' ? ` · categoría ${c.categoria}` : ''}</span>
          <span>Facturado: <strong data-testid="tope-facturado">{formatearPantalla(c.facturadoCentavos)}</strong></span>
          {#if c.enTramiteCentavos > 0}
            <span class="text-sm text-slate-600">en trámite {formatearPantalla(c.enTramiteCentavos)}</span>
          {/if}
          <span class="rounded-full px-3 py-1 text-sm font-semibold {claseNivelTope(c.nivel)}" data-testid="tope-porcentaje">{textoPorcentajePB(c.porcentajePB)}</span>
          <span class="text-sm text-slate-700" data-testid="tope-proyeccion">{textoProyeccion(c.proyeccion)}</span>
          {#if c.categoriaInvalida}<span class="text-sm text-amber-900">Categoría inválida en el CUIT</span>{/if}
        </li>
      {/each}
    </ul>
  {/if}

  <h4 class="mt-4 font-semibold text-slate-800">Topes por categoría</h4>
  <ul class="mt-2 divide-y divide-slate-200">
    {#each topes as t (t.id)}
      <li class="flex items-center gap-3 py-2">
        <span class="w-24">Categoría {t.categoria}</span>
        <span class="flex-1">{formatearPantalla(t.topeAnualCentavos)} desde {t.vigenciaDesde}</span>
        <button type="button" class="{CLASE_BOTON_SUAVE} min-h-11" onclick={() => editar(t)}>Editar</button>
      </li>
    {/each}
  </ul>
  <form class="mt-3 flex flex-wrap items-end gap-3" onsubmit={guardar}>
    <label class="block w-28 font-medium text-slate-700">
      Categoría
      <input class={CLASE_CAMPO} maxlength="1" bind:value={categoria} disabled={editando !== null} />
    </label>
    <label class="block flex-1 font-medium text-slate-700">
      Tope anual (pesos)
      <input class={CLASE_CAMPO} inputmode="decimal" bind:value={monto} />
    </label>
    <label class="block flex-1 font-medium text-slate-700">
      Vigente desde
      <input class={CLASE_CAMPO} type="date" bind:value={vigencia} />
    </label>
    <button type="submit" class="{CLASE_BOTON} min-h-11">Guardar tope</button>
    {#if editando !== null}
      <button type="button" class="{CLASE_BOTON_SUAVE} min-h-11" onclick={limpiar}>Cancelar</button>
    {/if}
  </form>
  <Resultado {estado} {error} />
</div>
