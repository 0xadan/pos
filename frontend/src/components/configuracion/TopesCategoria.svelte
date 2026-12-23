<script lang="ts">
  // Topes por categoría (RF-11, RF-70, RN-21; lienzo 00f4: bloque de la ficha en ConfTopeAnual): la lista con «Editar» y la
  // fila de alta «Categoría / Tope anual / Desde / Agregar». Cada alta o cambio pide el PIN del Dueño. T-PC3-09.
  import { onMount } from 'svelte'
  import { formatearPantalla, parsearCentavos, centavosAEntrada } from '../../lib/dinero'
  import { crearClienteTope, type TopeCategoria } from '../../lib/topeApi'
  import { fechaDesdeTexto, textoDesdeFecha } from '../../lib/topeVista'
  import { api } from '../../stores/sesion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Candado from './Candado.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'

  let { pedirPin, alGuardar = () => {} }: { pedirPin: PedirPin; alGuardar?: () => void } = $props()

  const cliente = crearClienteTope(api)
  let topes = $state<TopeCategoria[]>([])
  let editando = $state<TopeCategoria | null>(null)
  let categoria = $state('')
  let monto = $state('')
  let vigencia = $state('')
  let estado = $state('')
  let error = $state('')

  async function cargar(): Promise<void> {
    try {
      topes = await cliente.listarTopes()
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
    vigencia = textoDesdeFecha(t.vigenciaDesde)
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
    // Boceto ConfigTopeAnual: «dd/mm/aaaa» escrito, no el date nativo; a la API va AAAA-MM-DD.
    const desde = fechaDesdeTexto(vigencia)
    if (desde === null) {
      error = 'Ingresá la fecha desde la que vale (dd/mm/aaaa).'
      return
    }
    const previo = editando
    try {
      const hecho = await pedirPin((pin) =>
        previo === null
          ? cliente.crearTope({ categoria: cat, topeAnualCentavos: centavos, vigenciaDesde: desde }, pin)
          : cliente.editarTope(previo.id, { topeAnualCentavos: centavos, vigenciaDesde: desde }, pin),
      )
      if (!hecho) return
      limpiar()
      await cargar()
      estado = 'Tope guardado'
      alGuardar()
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<section class="flex flex-col gap-[0.5em]" aria-labelledby="titulo-topes-categoria" data-testid="topes-categoria">
  <h3 id="titulo-topes-categoria" class="etiqueta-campo m-0">Topes por categoría</h3>
  <Resultado {estado} {error} />
  <div class="overflow-hidden rounded-[0.75em] border border-borde-fuerte">
    {#if topes.length === 0}
      <p class="m-0 px-[0.875em] py-[0.75em] text-[0.9375em] text-tinta-suave">Todavía no hay topes cargados.</p>
    {/if}
    {#each topes as t (t.id)}
      <div class="flex min-h-[3.25em] items-center gap-[0.75em] border-b border-superficie-2 py-[0.25em] pr-[0.5em] pl-[0.875em]">
        <b class="w-[6.875em]">Categoría {t.categoria}</b>
        <span class="flex-1 tabular-nums">{formatearPantalla(t.topeAnualCentavos)} desde {t.vigenciaDesde}</span>
        <button type="button" class="boton-gestion" onclick={() => editar(t)}>Editar</button>
      </div>
    {/each}
    <form class="grid grid-cols-[6.875em_minmax(0,1fr)_8.125em_auto] items-end gap-[0.625em] bg-fondo py-[0.625em] pr-[0.5em] pl-[0.875em]" onsubmit={guardar}>
      <CampoGestion etiqueta="Categoría" para="tope-categoria">
        <input id="tope-categoria" class="campo-gestion h-[2.8235em]" maxlength="1" placeholder="E" bind:value={categoria} disabled={editando !== null} />
      </CampoGestion>
      <CampoGestion etiqueta="Tope anual (pesos)" para="tope-monto">
        <input id="tope-monto" class="campo-gestion h-[2.8235em]" inputmode="decimal" placeholder="$" bind:value={monto} />
      </CampoGestion>
      <CampoGestion etiqueta="Vigente desde" para="tope-vigencia">
        <input id="tope-vigencia" class="campo-gestion num h-[2.8235em]" type="text" inputmode="numeric" autocomplete="off" maxlength="10" placeholder="dd/mm/aaaa" bind:value={vigencia} />
      </CampoGestion>
      <div class="flex gap-[0.5em]">
        {#if editando !== null}
          <button type="button" class="boton-gestion" onclick={limpiar}>Cancelar</button>
        {/if}
        <button type="submit" class="boton-gestion-primario" aria-label="Guardar tope · PIN"><Candado />{editando === null ? 'Agregar' : 'Guardar'}</button>
      </div>
    </form>
  </div>
</section>
