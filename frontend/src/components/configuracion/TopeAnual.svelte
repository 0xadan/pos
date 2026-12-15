<script lang="ts">
  // Tope anual por CUIT y topes por categoría (RF-11, RF-70, RN-21). Solo muestra lo que calcula el backend. T-PC3-09.
  // T-DIS-06: boceto ConfigTopeAnual (una tarjeta por CUIT y la tarjeta «Topes por categoría»; su propia sección).
  import { onMount } from 'svelte'
  import { formatearPantalla, parsearCentavos, centavosAEntrada } from '../../lib/dinero'
  import { crearClienteTope, type ResumenTope, type TopeCategoria } from '../../lib/topeApi'
  import { insigniaTope } from '../../lib/configuracionVista'
  import { fechaDesdeTexto, textoDesdeFecha, textoProyeccion } from '../../lib/topeVista'
  import { api } from '../../stores/sesion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, CLASE_SECCION, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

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
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<SeccionConfig titulo="Tope anual">
  {#snippet avisos()}
    {#if resumen}<p class="nota-gestion m-0 shrink-0" data-testid="tope-aclaracion">{resumen.aclaracion}</p>{/if}
    <Resultado {estado} {error} />
  {/snippet}
  {#if resumen}
    <ul class="m-0 flex shrink-0 list-none flex-col gap-[0.75em] p-0">
      {#each resumen.cuits as c (c.cuit)}
        {@const ins = insigniaTope(c.nivel, c.porcentajePB)}
        <li class="flex items-center gap-[1em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[1em] leading-[normal]">
          <div class="min-w-0 flex-1">
            <div class="truncate text-[1.125em] font-bold">{c.razonSocial}{c.categoria !== '' ? ` · categoría ${c.categoria}` : ''}</div>
            <div class="mt-[0.2857em] flex flex-wrap items-center gap-[0.7143em] text-[0.875em] text-tinta-2">
              <span class="tabular-nums">CUIT {c.cuit}</span>
              {#if c.categoriaInvalida}<span class="text-[1.1429em]"><Insignia tono="aviso" texto="! Categoría inválida en el CUIT" /></span>{/if}
            </div>
          </div>
          <div class="w-[7.5em] flex-none text-right">
            <div class="text-[0.875em] text-tinta-2">Facturado</div>
            <div class="text-[1.375em] font-extrabold tabular-nums" data-testid="tope-facturado">{formatearPantalla(c.facturadoCentavos)}</div>
            {#if c.enTramiteCentavos > 0}
              <div class="text-[0.875em] text-tinta-2 tabular-nums">en trámite {formatearPantalla(c.enTramiteCentavos)}</div>
            {/if}
          </div>
          <div class="flex w-[11.875em] flex-none flex-col items-start gap-[0.375em]">
            <Insignia tono={ins.tono} texto={ins.texto} testid="tope-porcentaje" />
            <span class="text-[0.875em] text-tinta-2" data-testid="tope-proyeccion">{textoProyeccion(c.proyeccion)}</span>
          </div>
        </li>
      {/each}
    </ul>
  {/if}

  <div class="{CLASE_SECCION} shrink-0 gap-[0.625em] px-[1.125em] py-[1em]">
    <h3 id="titulo-topes-categoria" class="etiqueta-campo m-0">Topes por categoría</h3>
    {#if topes.length === 0}
      <p class="m-0 text-[0.9375em] text-tinta-suave">Todavía no hay topes cargados.</p>
    {:else}
      <ul class="m-0 flex list-none flex-col p-0">
        {#each topes as t (t.id)}
          <li class="flex min-h-[3.5em] items-center gap-[1em] border-b border-superficie-2 last:border-b-0">
            <span class="w-[7.5em] font-semibold">Categoría {t.categoria}</span>
            <span class="flex-1 tabular-nums">{formatearPantalla(t.topeAnualCentavos)} desde {t.vigenciaDesde}</span>
            <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => editar(t)}>Editar</button>
          </li>
        {/each}
      </ul>
    {/if}
    <form class="grid grid-cols-[7.5em_minmax(0,1fr)_12.5em_auto] items-end gap-[0.75em]" onsubmit={guardar}>
      <CampoGestion etiqueta="Categoría" para="tope-categoria">
        <input id="tope-categoria" class="campo-gestion h-[2.8235em]" maxlength="1" bind:value={categoria} disabled={editando !== null} />
      </CampoGestion>
      <CampoGestion etiqueta="Tope anual (pesos)" para="tope-monto">
        <span class="relative block">
          <span aria-hidden="true" class="pointer-events-none absolute top-1/2 left-[0.8235em] -translate-y-1/2 text-[1.0625em] text-tinta-2">$</span>
          <input id="tope-monto" class="campo-gestion h-[2.8235em] pl-[1.7em]" inputmode="decimal" bind:value={monto} />
        </span>
      </CampoGestion>
      <CampoGestion etiqueta="Vigente desde" para="tope-vigencia">
        <input id="tope-vigencia" class="campo-gestion num h-[2.8235em]" type="text" inputmode="numeric" autocomplete="off" maxlength="10" placeholder="dd/mm/aaaa" bind:value={vigencia} />
      </CampoGestion>
      <div class="flex gap-[0.75em]">
        {#if editando !== null}
          <button type="button" class="boton-gestion" onclick={limpiar}>Cancelar</button>
        {/if}
        <button type="submit" class={CLASE_BOTON}>Guardar tope · PIN</button>
      </div>
    </form>
  </div>
</SeccionConfig>
