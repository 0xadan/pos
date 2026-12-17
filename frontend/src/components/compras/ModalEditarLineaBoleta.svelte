<script lang="ts">
  // «Editar línea» de la revisión de la boleta (RF-72, CU-03; dibujo Almacén BoletaEditarLinea, 760×580). Lo leído va
  // entre «», el producto se cambia con «Cambiar» y los campos son los de la compra a mano. «Listo» valida con
  // `armarLinea` (los mismos textos de error, sin lógica nueva). Lo leído es texto (RN-24). Plan T-PC5-09, tanda 2.
  import { onMount } from 'svelte'
  import type { ProductoBoleta } from '../../lib/boleta'
  import type { CamposLinea } from '../../lib/compra'
  import { costoUnitarioDePack, formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import Segmentado from '../marco/Segmentado.svelte'

  interface Props {
    /** Los textos leídos, ya con «» (descripción aparte). */
    descripcion: string
    textosLeidos: string[]
    producto: ProductoBoleta | null
    camposIniciales: CamposLinea
    /** Hay otro modal arriba (Elegir producto): este no atiende Esc. */
    cubierto: boolean
    alCambiarProducto: () => void
    /** Devuelve el error de `armarLinea` o null si se aplicó. */
    alListo: (c: CamposLinea) => string | null
    alCerrar: () => void
  }
  let { descripcion, textosLeidos, producto, camposIniciales, cubierto, alCambiarProducto, alListo, alCerrar }: Props = $props()

  // svelte-ignore state_referenced_locally
  let campos = $state<CamposLinea>({ ...camposIniciales })
  let error = $state<string | null>(null)
  let campoCantidad = $state<HTMLInputElement>()

  const MODOS = [
    { id: 'UNIDAD', nombre: 'Por unidad' },
    { id: 'PACK', nombre: 'Por pack' },
  ] as const

  const pesable = $derived(producto?.tipo === 'PESABLE')
  const porPack = $derived(producto?.tipo === 'NORMAL' && campos.modo === 'PACK')
  const unitarioPack = $derived.by(() => {
    const costo = parsearCentavos(campos.costo)
    const unidades = /^[0-9]{1,4}$/.test(campos.unidadesPorPack.trim()) ? Number(campos.unidadesPorPack.trim()) : 0
    return costo === null || unidades < 2 ? null : costoUnitarioDePack(costo, unidades)
  })

  // Un producto que no es por unidad (pesable) no va por pack: el modo vuelve a «Por unidad».
  $effect(() => {
    if (producto !== null && producto.tipo !== 'NORMAL' && campos.modo === 'PACK') campos.modo = 'UNIDAD'
  })

  function listo(ev?: Event): void {
    ev?.preventDefault()
    error = alListo({ ...campos, modo: producto?.tipo === 'NORMAL' ? campos.modo : 'UNIDAD' })
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (cubierto || ev.defaultPrevented) return
    if (ev.key === 'Escape') {
      ev.preventDefault()
      alCerrar()
    }
  }

  onMount(() => campoCantidad?.focus())

  const CAMPO = 'campo-gestion h-[3.2941em] text-right'
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Editar línea" onCerrar={alCerrar} tamano="h-[36.25em] max-w-[47.5em]" ariaCerrar="Volver a la boleta" testid="modal-editar-linea">
  <form class="contents" onsubmit={listo} id="form-editar-linea">
    <div class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]">
      <span class="text-[0.9375em] text-tinta-2">Leído</span>
      <span class="min-w-0 flex-1 truncate text-[1.25em] font-bold tabular-nums" data-testid="editar-leido">{descripcion}</span>
      {#if textosLeidos.length > 0}
        <span class="text-[0.9375em] whitespace-nowrap text-tinta-2 tabular-nums" data-testid="editar-textos">{textosLeidos.join(' · ')}</span>
      {/if}
    </div>

    <div class="flex shrink-0 flex-col gap-[0.3529em]">
      <span class="etiqueta-campo">Producto</span>
      <div class="flex items-center gap-[0.5em]">
        <span class="flex h-[3.0588em] min-w-0 flex-1 items-center truncate rounded-[0.5882em] bg-fondo px-[0.8235em] text-[1.0625em]" data-testid="editar-producto">{producto?.nombre ?? 'Sin producto'}</span>
        <button type="button" class="boton-gestion h-[3.0588em] shrink-0 rounded-[0.5882em] px-[0.9412em] text-[0.8824em] font-semibold" data-testid="editar-cambiar-producto" onclick={alCambiarProducto}>{producto === null ? 'Elegir' : 'Cambiar'}</button>
      </div>
    </div>

    {#if producto?.tipo === 'NORMAL'}
      <Segmentado opciones={MODOS} elegido={campos.modo} onElegir={(m) => (campos.modo = m)} etiqueta="Cómo viene" testid="modo-linea-boleta" />
    {/if}

    <div class="grid shrink-0 gap-[0.875em] {porPack ? 'grid-cols-3' : 'grid-cols-2'}">
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="editar-cantidad">{porPack ? 'Packs' : pesable ? 'Cantidad (kg)' : 'Cantidad'}</label>
        <input id="editar-cantidad" bind:this={campoCantidad} bind:value={campos.cantidad} class={CAMPO} type="text" inputmode="decimal" autocomplete="off" data-testid="editar-cantidad" />
      </div>
      {#if porPack}
        <div class="flex min-w-0 flex-col">
          <label class="etiqueta-campo" for="editar-unidades">Unidades por pack</label>
          <input id="editar-unidades" bind:value={campos.unidadesPorPack} class={CAMPO} type="text" inputmode="numeric" autocomplete="off" data-testid="editar-unidades" />
        </div>
      {/if}
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="editar-costo">{porPack ? 'Costo del pack ($)' : pesable ? 'Costo por kg ($)' : 'Costo unitario ($)'}</label>
        <input id="editar-costo" bind:value={campos.costo} class={CAMPO} type="text" inputmode="decimal" autocomplete="off" data-testid="editar-costo-unitario" />
      </div>
    </div>
    {#if porPack && unitarioPack !== null}
      <p class="m-0 shrink-0 text-[0.9375em] text-tinta-2 tabular-nums" data-testid="editar-cada-unidad">Cada unidad: {formatearPantalla(unitarioPack)}</p>
    {/if}
    {#if error !== null}
      <p class="m-0 shrink-0 text-[0.9375em] font-bold text-error" role="alert" data-testid="editar-error">{error}</p>
    {/if}
  </form>

  {#snippet pie()}
    <button type="submit" form="form-editar-linea" class="boton-primario" data-testid="editar-listo">Listo</button>
  {/snippet}
</MarcoModal>
