<script lang="ts">
  // Grupo «De etiqueta» de «Mis modelos» (T-DIS-18, propuesta 0061, RF-15, T-PC6-21 tanda 4; boceto 05): tarjetas con la
  // miniatura, el nombre, «Probar» y «Dar de baja» (no la clásica) y «+ Subir un modelo». Abre los modales de subir, probar y
  // dar de baja (con su confirmación). Solo el Dueño. Mientras uno está abierto, el lector se ignora (RN-15, modales).
  import { onMount } from 'svelte'
  import { muestraDe } from '../../lib/etiquetaModeloMuestra'
  import type { ClienteModelosEtiqueta, ModeloConSvg, ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'
  import { crearClienteProductos } from '../../lib/productosApi'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import { api } from '../../stores/sesion.svelte'
  import EliminarModeloEtiqueta from '../productos/EliminarModeloEtiqueta.svelte'
  import ProbarModeloEtiqueta from '../productos/ProbarModeloEtiqueta.svelte'
  import SubirModeloEtiqueta from '../productos/SubirModeloEtiqueta.svelte'
  import VistaEtiquetaModelo from '../productos/VistaEtiquetaModelo.svelte'

  interface Props {
    modelosApi: ClienteModelosEtiqueta
  }
  let { modelosApi }: Props = $props()

  const TOPE = 20
  const productosApi = crearClienteProductos(api)

  type Sub = { tipo: 'subir' } | { tipo: 'probar'; modelo: ModeloEtiqueta } | { tipo: 'eliminar'; modelo: ModeloEtiqueta }
  let modelos = $state<ModeloConSvg[]>([])
  let cargando = $state(true)
  let error = $state(false)
  let sub = $state<Sub | null>(null)
  let aviso = $state<{ tono: 'ok' | 'aviso'; titulo: string; resto: string } | null>(null)

  const subidos = $derived(modelos.filter((m) => !m.clasica).length)

  async function cargar(): Promise<void> {
    cargando = true
    error = false
    try {
      const lista = await modelosApi.listar()
      // El SVG de cada uno para la miniatura; si uno no se puede leer, se muestra sin dibujo.
      modelos = await Promise.all(
        lista.map((m) => (m.clasica ? Promise.resolve({ ...m, svg: null }) : modelosApi.ver(m.id).catch(() => ({ ...m, svg: null })))),
      )
    } catch {
      error = true
    } finally {
      cargando = false
    }
  }

  function cerrarSub(): void {
    sub = null
  }

  /** Esc (o Alt+V): con la elección de producto abierta (Subir o Probar) solo la cancela; si no, cierra el modal de arriba. */
  function volver(): void {
    const cancelarEleccion = document.querySelector<HTMLButtonElement>('[data-testid="elegir-producto-modelo"] [data-cancelar-eleccion]')
    if (cancelarEleccion) cancelarEleccion.click()
    else cerrarSub()
  }

  /** Enter: activa el botón enfocado; si no hay, la acción principal del modal de arriba (nunca «Dar de baja»). */
  function confirmar(): void {
    // Con la elección de producto abierta, Enter nunca activa el botón primario de abajo (imprimir o guardar).
    if (document.querySelector('[data-testid="elegir-producto-modelo"]')) return
    const f = document.activeElement
    if (f instanceof HTMLButtonElement && !f.disabled) {
      f.click()
      return
    }
    const dialogos = Array.from(document.querySelectorAll<HTMLElement>('[role="dialog"]'))
    const ultimo = dialogos[dialogos.length - 1]
    const prim = ultimo?.querySelector<HTMLButtonElement>('button[data-primario]')
    if (prim && !prim.disabled) prim.click()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (sub === null || teclaUsada(ev) || ev.repeat) return
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      volver()
    } else if (ev.key === 'Enter' && !(ev.target instanceof HTMLTextAreaElement)) {
      ev.preventDefault()
      confirmar()
    }
  }

  function textoSub(m: ModeloEtiqueta): string {
    return m.para_pesables ? 'Sirve para fiambres' : 'No sirve para fiambres'
  }

  function subir(): void {
    if (subidos >= TOPE) {
      aviso = { tono: 'aviso', titulo: `Ya hay ${TOPE} modelos.`, resto: 'Eliminá uno para subir otro.' }
      return
    }
    aviso = null
    sub = { tipo: 'subir' }
  }

  onMount(() => {
    void cargar()
  })
</script>

<svelte:window onkeydown={alTeclear} />

<section aria-label="Modelos de etiqueta" data-testid="modelos-etiqueta-grupo">
  <h2 class="m-0 mb-[0.5em] text-[0.8125em] font-bold tracking-[0.08em] text-tinta-2 uppercase">De etiqueta</h2>
  {#if aviso}
    <div
      class="mb-[0.75em] flex min-h-[3.25em] flex-none items-center gap-[0.75em] rounded-[0.75em] border py-[0.25em] pr-[0.25em] pl-[0.75em] {aviso.tono === 'ok'
        ? 'border-exito-borde bg-exito-fondo text-exito-texto'
        : 'border-aviso-borde bg-aviso-fondo text-aviso-texto'}"
      role="status"
      data-testid="aviso-modelos"
    >
      <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full font-black text-white {aviso.tono === 'ok' ? 'bg-exito' : 'bg-aviso'}" aria-hidden="true"
        >{aviso.tono === 'ok' ? '✓' : '!'}</span
      >
      <span class="min-w-0 flex-1 py-[0.25em] text-[0.9375em]"><b>{aviso.titulo}</b> {aviso.resto}</span>
      <button type="button" class="h-[2.75em] w-[2.75em] flex-none rounded-[0.5em] text-[1.125em]" aria-label="Cerrar aviso" onclick={() => (aviso = null)}>✕</button>
    </div>
  {/if}
  {#if cargando}
    <p class="text-tinta-2" data-testid="modelos-cargando">Cargando los modelos…</p>
  {:else if error}
    <div class="flex items-center gap-[1em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[1.25em] py-[0.875em] text-error-texto" role="alert" data-testid="modelos-error">
      <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
      <span class="font-bold">No se pudieron cargar los modelos.</span>
      <button type="button" class="boton-secundario" onclick={() => void cargar()}>Reintentar</button>
    </div>
  {:else}
    <div class="grid grid-cols-4 gap-[1em]" data-testid="lista-modelos">
      {#each modelos as m (m.id)}
        <div
          class="flex flex-col overflow-hidden rounded-[1em] bg-superficie {m.predeterminado ? 'border-2 border-foco' : 'border border-borde'}"
          data-testid="modelo-tarjeta"
          data-modelo={m.nombre}
        >
          <div class="relative flex h-[9em] flex-none items-center justify-center overflow-hidden bg-superficie-2 px-[0.5em]">
            {#if m.predeterminado}
              <span class="absolute top-[0.5em] left-[0.5em] rounded-full bg-foco px-[0.625em] py-[0.125em] text-[0.8125em] font-bold text-white" data-testid="modelo-predeterminado">✓ La que se usa siempre</span>
            {/if}
            <div class="flex max-h-full w-full justify-center text-[0.8em]">
              <VistaEtiquetaModelo svg={m.svg} alto={m.alto_px} datos={muestraDe(m)} alt={`Modelo ${m.nombre}`} testid="modelo-miniatura" />
            </div>
          </div>
          <div class="flex flex-col gap-[0.5em] px-[0.875em] py-[0.75em]">
            <div class="min-w-0">
              <b class="block truncate text-[1.0625em]">{m.nombre}</b>
              <div class="truncate text-[0.8125em] text-tinta-2">{textoSub(m)}</div>
            </div>
            <div class="flex gap-[0.5em]">
              <button type="button" class="boton-secundario flex-1 font-semibold" data-testid="modelo-probar" onclick={() => (sub = { tipo: 'probar', modelo: m })}>Probar</button>
              {#if !m.clasica}
                <button type="button" class="boton-peligro-claro flex-1 font-semibold" data-testid="modelo-eliminar" onclick={() => (sub = { tipo: 'eliminar', modelo: m })}>Dar de baja</button>
              {/if}
            </div>
          </div>
        </div>
      {/each}
      <button
        type="button"
        class="flex min-h-[13em] flex-col items-center justify-center rounded-[1em] border-2 border-dashed border-marca-suave bg-suave text-[1.125em] font-bold"
        data-testid="modelos-subir"
        onclick={subir}
      >
        <span class="block text-[1.9em] leading-none font-normal" aria-hidden="true">+</span>Subir un modelo
      </button>
    </div>
  {/if}
</section>

{#if sub?.tipo === 'subir'}
  <SubirModeloEtiqueta
    {modelosApi}
    {productosApi}
    onVolver={cerrarSub}
    onGuardado={(m) => {
      cerrarSub()
      aviso = { tono: 'ok', titulo: `Se guardó «${m.nombre}».`, resto: '' }
      void cargar()
    }}
  />
{:else if sub?.tipo === 'probar'}
  <ProbarModeloEtiqueta
    modelo={sub.modelo}
    {modelosApi}
    {productosApi}
    onVolver={cerrarSub}
    onPredeterminado={(m) => {
      aviso = { tono: 'ok', titulo: `Desde ahora se usa «${m.nombre}».`, resto: '' }
      void cargar()
    }}
  />
{:else if sub?.tipo === 'eliminar'}
  {@const objetivo = sub.modelo}
  <EliminarModeloEtiqueta
    modelo={objetivo}
    svg={modelos.find((x) => x.id === objetivo.id)?.svg ?? null}
    {modelosApi}
    onVolver={cerrarSub}
    onEliminado={(m) => {
      cerrarSub()
      aviso = { tono: 'ok', titulo: `Se eliminó «${m.nombre}».`, resto: '' }
      void cargar()
    }}
  />
{/if}
