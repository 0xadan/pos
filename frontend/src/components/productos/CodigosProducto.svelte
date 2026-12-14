<script lang="ts">
  // Códigos de barras de un producto como el lienzo ProductoFicha (T-DIS-06 carril A; relevamiento 2.6): chips
  // de 44 con ✕ y «+ Agregar código» punteado, que despliega los tres campos de hoy (código, unidades del pack y
  // precio del pack opcional). El pack se lee en el chip («7790… · pack ×6 · $8.500»). Quitar pide confirmar en
  // un modal (no confirm() del navegador). La lectura del lector llena «Agregar código» (RN-15). RF-12.
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { parsearCentavos, parsearMultiplicador } from '../../lib/dinero'
  import type { ClienteProductos, CodigoBarra } from '../../lib/productosApi'
  import { textoPrecioPack } from '../../lib/productosVista'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    productoId: number
    productosApi: ClienteProductos
  }
  let { productoId, productosApi }: Props = $props()

  let codigos = $state<CodigoBarra[]>([])
  let abierto = $state(false)
  let nuevo = $state('')
  let unidades = $state('1')
  let precioPack = $state('')
  let error = $state<string | null>(null)
  let trabajando = $state(false)
  let aQuitar = $state<string | null>(null)
  let campoNuevo = $state<HTMLInputElement>()

  // El modal toma el foco al abrirse: así Esc lo cierra (MarcoModal no enfoca solo).
  let dialogo = $state<HTMLDivElement>()
  $effect(() => {
    dialogo?.focus()
  })

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargar(): Promise<void> {
    try {
      codigos = await productosApi.codigos(productoId)
    } catch (e) {
      error = mensajeError(e)
    }
  }

  async function abrir(): Promise<void> {
    abierto = true
    await tick()
    campoNuevo?.focus()
  }

  export function recibirLectura(codigo: string): void {
    nuevo = codigo
    void abrir()
  }

  async function agregar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    ev.stopPropagation()
    if (trabajando) return
    const c = nuevo.trim()
    const u = parsearMultiplicador(unidades)
    const pp = precioPack.trim() === '' ? null : parsearCentavos(precioPack)
    const falla =
      c === ''
        ? 'Ingresá un código.'
        : u === null
          ? 'Las unidades del pack van de 1 a 1000.'
          : precioPack.trim() !== '' && (pp === null || pp <= 0)
            ? 'El precio del pack no es válido.'
            : null
    if (falla !== null || u === null) {
      error = falla
      return
    }
    trabajando = true
    error = null
    try {
      await productosApi.agregarCodigo(productoId, { codigo: c, unidadesPorPack: u, precioPackCentavos: pp })
      nuevo = ''
      unidades = '1'
      precioPack = ''
      abierto = false
      await cargar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  async function quitar(): Promise<void> {
    const codigo = aQuitar
    if (codigo === null || trabajando) return
    trabajando = true
    error = null
    try {
      await productosApi.quitarCodigo(codigo)
      aQuitar = null
      await cargar()
    } catch (e) {
      aQuitar = null
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  onMount(() => {
    void cargar()
  })
</script>

<div class="flex flex-col leading-[normal]" data-testid="codigos-producto">
  <span class="etiqueta-campo" id="titulo-codigos">Códigos</span>
  <ul class="m-0 flex list-none flex-wrap items-center gap-[0.5em] p-0" aria-labelledby="titulo-codigos">
    {#each codigos as c (c.codigo)}
      <li class="num flex h-[2.75em] items-center gap-[0.25em] rounded-full bg-fondo pl-[0.875em]" data-testid="codigo-chip">
        {textoPrecioPack(c)}
        <button
          type="button"
          aria-label="Quitar código {c.codigo}"
          class="flex size-[2.75em] items-center justify-center rounded-full"
          onclick={() => (aQuitar = c.codigo)}
          ><span aria-hidden="true" class="flex size-[2em] items-center justify-center rounded-full bg-superficie-2 text-[0.875em]">✕</span></button
        >
      </li>
    {:else}
      <li class="nota-gestion">Sin códigos.</li>
    {/each}
    {#if !abierto}
      <li>
        <button type="button" class="boton-agregar h-[2.9333em] rounded-full text-[0.9375em]" onclick={() => void abrir()}>+ Agregar código</button>
      </li>
    {/if}
  </ul>
  {#if error}
    <p class="m-0 mt-[0.4286em] text-[0.875em] font-semibold text-error" role="alert">✕ {error}</p>
  {/if}
  {#if abierto}
    <form class="mt-[0.875em] grid grid-cols-[minmax(0,1fr)_7em_minmax(0,1fr)_auto] items-end gap-[0.875em]" onsubmit={(ev) => void agregar(ev)}>
      <CampoGestion etiqueta="Agregar código" para="cod-nuevo">
        <input id="cod-nuevo" bind:this={campoNuevo} bind:value={nuevo} class="campo-gestion num" type="text" autocomplete="off" spellcheck="false" />
      </CampoGestion>
      <CampoGestion etiqueta="Unidades" para="cod-unidades">
        <input id="cod-unidades" bind:value={unidades} class="campo-gestion num text-right" type="text" inputmode="numeric" autocomplete="off" />
      </CampoGestion>
      <CampoGestion etiqueta="Precio pack ($, opcional)" para="cod-pack">
        <input id="cod-pack" bind:value={precioPack} class="campo-gestion num text-right" type="text" inputmode="decimal" autocomplete="off" />
      </CampoGestion>
      <div class="flex gap-[0.5em]">
        <button type="button" class="boton-gestion h-[3.4667em]" onclick={() => (abierto = false)}>Cancelar</button>
        <button type="submit" class="boton-gestion h-[3.4667em]" disabled={trabajando}>Agregar</button>
      </div>
    </form>
  {/if}
</div>

<svelte:window
  onkeydown={(ev) => {
    if (aQuitar !== null && ev.key === 'Escape') {
      ev.preventDefault()
      aQuitar = null
    }
  }}
/>

{#if aQuitar !== null}
  <MarcoModal
    titulo="Quitar código"
    onCerrar={() => (aQuitar = null)}
    ariaCerrar="Cerrar"
    tamano="h-[22em] max-w-[40em]"
    testid="modal-quitar-codigo"
    bind:dialogo
  >
    <p class="m-0 text-[1.25em] font-bold">¿Quitar el código <span class="num">{aQuitar}</span>?</p>
    <p class="nota-modal mt-auto">El producto queda; solo deja de leerse con ese código.</p>
    {#snippet pie()}
      <button type="button" class="boton-secundario" onclick={() => (aQuitar = null)}>Volver</button>
      <button type="button" class="boton-peligro" disabled={trabajando} onclick={() => void quitar()}>Quitar código</button>
    {/snippet}
  </MarcoModal>
{/if}
