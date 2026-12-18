<script lang="ts">
  // «Modelos de etiqueta» del Dueño (RF-15, T-PC6-21 tanda 4; lienzo EtiquetaModelos y estados EtiquetaModelosVacio,
  // …Cargando, …Error, …Tope, …OtroPredeterminado): la lista con miniaturas, «Probar», «✕» (no la clásica) y «Subir un
  // modelo». Abre los modales de subir, probar y eliminar y vuelve a la cola con «Volver a las etiquetas». Mientras está
  // abierto, el lector se ignora (RN-15, modales): lo resuelve el modal de etiquetas que lo contiene.
  import { onMount, tick } from 'svelte'
  import { muestraDe } from '../../lib/etiquetaModeloMuestra'
  import type { ClienteModelosEtiqueta, ModeloConSvg, ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'
  import { crearClienteProductos } from '../../lib/productosApi'
  import { api } from '../../stores/sesion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import EliminarModeloEtiqueta from './EliminarModeloEtiqueta.svelte'
  import ProbarModeloEtiqueta from './ProbarModeloEtiqueta.svelte'
  import SubirModeloEtiqueta from './SubirModeloEtiqueta.svelte'
  import VistaEtiquetaModelo from './VistaEtiquetaModelo.svelte'

  interface Props {
    modelosApi: ClienteModelosEtiqueta
    /** «Volver a las etiquetas» (también la ✕). */
    onVolver: () => void
  }
  let { modelosApi, onVolver }: Props = $props()

  const TOPE = 20
  const productosApi = crearClienteProductos(api)

  type Sub = { tipo: 'subir' } | { tipo: 'probar'; modelo: ModeloEtiqueta } | { tipo: 'eliminar'; modelo: ModeloEtiqueta }
  let modelos = $state<ModeloConSvg[]>([])
  let cargando = $state(true)
  let error = $state(false)
  let sub = $state<Sub | null>(null)
  let aviso = $state<{ tono: 'ok' | 'aviso'; titulo: string; resto: string } | null>(null)
  let botonVolver = $state<HTMLButtonElement>()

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

  /** Cierra el modal de arriba y devuelve el foco a «Volver a las etiquetas» (para que el lector no escriba abajo). */
  function cerrarSub(): void {
    sub = null
    void tick().then(() => botonVolver?.focus())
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

  /** Esc (o Alt+V): cierra el modal de arriba; sin ninguno, vuelve a las etiquetas. Siempre usa la tecla. */
  export function volver(): boolean {
    // Con la elección de producto abierta (Subir o Probar), Esc solo la cancela, como «Cancelar».
    const cancelarEleccion = document.querySelector<HTMLButtonElement>('[data-testid="elegir-producto-modelo"] [data-cancelar-eleccion]')
    if (cancelarEleccion) cancelarEleccion.click()
    else if (sub !== null) cerrarSub()
    else onVolver()
    return true
  }

  /** Enter: activa el botón enfocado; si no hay, la acción principal del modal de arriba (nunca «Eliminar»). */
  export function confirmar(): void {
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

  onMount(() => {
    void cargar()
    botonVolver?.focus()
  })
</script>

<MarcoModal
  titulo="Modelos de etiqueta"
  idTitulo="titulo-modelos-etiqueta"
  capa="encima"
  onCerrar={onVolver}
  ariaCerrar="Cerrar"
  testidCerrar="modelos-etiqueta-cerrar"
  tamano="h-[41.5em] max-w-[68.75em]"
  testid="modal-modelos-etiqueta"
  claseCuerpo="flex flex-col gap-[1em] overflow-y-auto px-[1.5em] py-[1.25em]"
>
  <div class="contents">
    {#if aviso}
      <div
        class="flex min-h-[3.25em] flex-none items-center gap-[0.75em] rounded-[0.75em] border py-[0.25em] pr-[0.25em] pl-[0.75em] {aviso.tono === 'ok'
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
      <p class="m-auto text-tinta-2" data-testid="modelos-cargando">Cargando los modelos…</p>
    {:else if error}
      <div class="m-auto flex items-center gap-[1em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[1.25em] py-[0.875em] text-error-texto" role="alert" data-testid="modelos-error">
        <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
        <span class="font-bold">No se pudieron cargar los modelos.</span>
        <button type="button" class="boton-secundario" onclick={() => void cargar()}>Reintentar</button>
      </div>
    {:else}
      <div class="grid grid-cols-3 gap-[1em] [grid-auto-rows:13.625em]" data-testid="lista-modelos">
        {#each modelos as m (m.id)}
          <div
            class="flex flex-col overflow-hidden rounded-[1em] {m.predeterminado ? 'border-2 border-foco' : 'border border-borde'}"
            data-testid="modelo-tarjeta"
            data-modelo={m.nombre}
          >
            <div class="relative flex h-[9.25em] flex-none items-center justify-center overflow-hidden bg-superficie-2 px-[0.5em]">
              {#if m.predeterminado}
                <span class="absolute top-[0.5em] left-[0.5em] rounded-full bg-foco px-[0.625em] py-[0.125em] text-[0.8125em] font-bold text-white" data-testid="modelo-predeterminado">✓ La que se usa siempre</span>
              {/if}
              <div class="flex max-h-full w-full justify-center">
                <VistaEtiquetaModelo svg={m.svg} alto={m.alto_px} datos={muestraDe(m)} alt={`Modelo ${m.nombre}`} testid="modelo-miniatura" />
              </div>
            </div>
            <div class="flex items-center gap-[0.5em] px-[0.875em] py-[0.625em]">
              <div class="min-w-0 flex-1">
                <b class="block truncate text-[1.0625em]">{m.nombre}</b>
                <div class="truncate text-[0.8125em] text-tinta-2">{textoSub(m)}</div>
              </div>
              <button type="button" class="h-[2.75em] flex-none rounded-[0.625em] border border-borde bg-white px-[0.75em] text-[0.875em] font-semibold" data-testid="modelo-probar" onclick={() => (sub = { tipo: 'probar', modelo: m })}
                >Probar</button
              >
              {#if !m.clasica}
                <button
                  type="button"
                  class="h-[2.75em] w-[2.75em] flex-none rounded-[0.625em] border border-error-borde bg-white text-[1em] text-error"
                  aria-label={`Eliminar ${m.nombre}`}
                  data-testid="modelo-eliminar"
                  onclick={() => (sub = { tipo: 'eliminar', modelo: m })}>✕</button
                >
              {/if}
            </div>
          </div>
        {/each}
        <button
          type="button"
          class="flex flex-col items-center justify-center rounded-[1em] border-2 border-dashed border-marca-suave bg-suave text-[1.125em] font-bold"
          data-testid="modelos-subir"
          onclick={subir}
        >
          <span class="block text-[1.9em] leading-none font-normal" aria-hidden="true">+</span>Subir un modelo
        </button>
      </div>
      {#if subidos === 0}
        <p class="text-center text-tinta-2" data-testid="modelos-vacio">Todavía no subiste ningún modelo. Las etiquetas salen con la clásica.</p>
      {/if}
    {/if}
  </div>
  {#snippet pie()}
    <button bind:this={botonVolver} type="button" class="boton-secundario font-bold" data-testid="modelos-volver" onclick={onVolver}>Volver a las etiquetas</button>
  {/snippet}
</MarcoModal>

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
