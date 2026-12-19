<script lang="ts">
  // Códigos de barras de un producto como el lienzo ProductoFicha (T-DIS-06 carril A; relevamiento 2.6): chips
  // de 44 con ✕ y «+ Agregar código» punteado, que despliega los tres campos de hoy (código, unidades del pack y
  // precio del pack opcional). El pack se lee en el chip («7790… · pack ×6 · $8.500»). Quitar pide confirmar en
  // un modal (no confirm() del navegador). La lectura del lector llena «Agregar código» (RN-15). RF-12.
  // T-DIS-13: «Cambiar» en cada chip abre los mismos campos con los valores del código; guardar agrega el nuevo y
  // recién después quita el viejo (lib/cambiarCodigo), y la lectura del lector llena el campo abierto.
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { cambiarCodigo } from '../../lib/cambiarCodigo'
  import { centavosAEntrada, parsearCentavos, parsearMultiplicador } from '../../lib/dinero'
  import type { ClienteProductos, CodigoBarra } from '../../lib/productosApi'
  import { textoPrecioPack } from '../../lib/productosVista'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    productoId: number
    productosApi: ClienteProductos
    /** Ficha del Cajero (RN-21): solo los chips con el código, sin «Cambiar», «✕» ni «+ Agregar». */
    soloLectura?: boolean
  }
  let { productoId, productosApi, soloLectura = false }: Props = $props()

  let codigos = $state<CodigoBarra[]>([])
  let abierto = $state(false)
  let nuevo = $state('')
  let unidades = $state('1')
  let precioPack = $state('')
  let error = $state<string | null>(null)
  let trabajando = $state(false)
  let aQuitar = $state<string | null>(null)
  /** Código que se está cambiando; null = «Agregar código». */
  let cambiando = $state<string | null>(null)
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

  function abrirAgregar(): void {
    if (cambiando !== null) {
      cambiando = null
      nuevo = ''
      unidades = '1'
      precioPack = ''
    }
    error = null
    void abrir()
  }

  /** «Cambiar»: los mismos campos, con los valores actuales del código. */
  function abrirCambio(c: CodigoBarra): void {
    cambiando = c.codigo
    nuevo = c.codigo
    unidades = String(c.unidadesPorPack)
    precioPack = c.precioPackCentavos === null ? '' : centavosAEntrada(c.precioPackCentavos)
    error = null
    void abrir().then(() => campoNuevo?.select())
  }

  function cerrarForm(): void {
    abierto = false
    cambiando = null
    nuevo = ''
    unidades = '1'
    precioPack = ''
  }

  /** La lectura del lector llena el campo abierto (agregar o cambiar); si no hay ninguno, abre «Agregar código». */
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
      if (cambiando !== null) {
        const r = await cambiarCodigo(productosApi, productoId, cambiando, { codigo: c, unidadesPorPack: u, precioPackCentavos: pp })
        // Si falló el agregado nada cambió y el formulario queda abierto para corregir; si falló el quitar, el
        // código nuevo ya está: se cierra y se avisa.
        if (!r.ok) {
          error = r.error
          if (r.etapa === 'quitar') {
            cerrarForm()
            await cargar()
          }
          return
        }
      } else {
        await productosApi.agregarCodigo(productoId, { codigo: c, unidadesPorPack: u, precioPackCentavos: pp })
      }
      cerrarForm()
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
      <li class="num flex h-[2.75em] items-center gap-[0.125em] rounded-full bg-superficie-2 pl-[0.875em] {soloLectura ? 'pr-[0.875em]' : ''}" data-testid="codigo-chip">
        {textoPrecioPack(c)}
        {#if !soloLectura}<button
          type="button"
          aria-label="Cambiar código {c.codigo}"
          data-testid="codigo-cambiar"
          class="ml-[0.25em] h-[3.1429em] rounded-full px-[0.5em] text-[0.875em] font-bold text-info-texto underline-offset-2 hover:underline"
          onclick={() => abrirCambio(c)}>Cambiar</button
        >
        <button
          type="button"
          aria-label="Quitar código {c.codigo}"
          class="flex size-[2.75em] items-center justify-center rounded-full"
          onclick={() => (aQuitar = c.codigo)}
          ><span aria-hidden="true" class="flex size-[2em] items-center justify-center rounded-full bg-fondo text-[0.875em]">✕</span></button
        >{/if}
      </li>
    {:else}
      <li class="nota-gestion">Sin códigos.</li>
    {/each}
    {#if !abierto && !soloLectura}
      <li>
        <button type="button" class="boton-agregar h-[2.9333em] rounded-full !px-[0.875em] text-[0.9375em] !font-bold" onclick={abrirAgregar}>+ Agregar<span class="sr-only"> código</span></button>
      </li>
    {/if}
  </ul>
  {#if error}
    <p class="m-0 mt-[0.4286em] text-[0.875em] font-semibold text-error" role="alert">✕ {error}</p>
  {/if}
  {#if abierto}
    <!-- Entra en media ficha (Tipo | Códigos, T-DIS-23): el código arriba y, abajo, unidades, precio del pack y botones. -->
    <form class="mt-[0.625em] grid grid-cols-[5.5em_minmax(0,1fr)_auto] items-end gap-[0.625em]" onsubmit={(ev) => void agregar(ev)}>
      <div class="col-span-3">
        <CampoGestion etiqueta={cambiando === null ? 'Agregar código' : `Cambiar ${cambiando} por`} para="cod-nuevo">
          <input id="cod-nuevo" bind:this={campoNuevo} bind:value={nuevo} class="campo-gestion num" type="text" autocomplete="off" spellcheck="false" />
        </CampoGestion>
      </div>
      <CampoGestion etiqueta="Unidades" para="cod-unidades">
        <input id="cod-unidades" bind:value={unidades} class="campo-gestion num text-right" type="text" inputmode="numeric" autocomplete="off" />
      </CampoGestion>
      <CampoGestion etiqueta="Precio pack ($, opcional)" para="cod-pack">
        <input id="cod-pack" bind:value={precioPack} class="campo-gestion num text-right" type="text" inputmode="decimal" autocomplete="off" />
      </CampoGestion>
      <div class="flex gap-[0.5em]">
        <button type="button" class="boton-gestion h-[3.4667em]" onclick={cerrarForm}>Cancelar</button>
        <button type="submit" class="boton-gestion h-[3.4667em]" data-testid="codigo-guardar" disabled={trabajando}>{cambiando === null ? 'Agregar' : 'Guardar'}</button>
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
