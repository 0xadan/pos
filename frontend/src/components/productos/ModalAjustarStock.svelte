<script lang="ts">
  // «Ajustar stock» (RF-19, RN-05, RN-15, T-PC6-04): 860×600 como los dibujos AjustarStock*. «Stock actual», «Stock
  // nuevo» con teclado en pantalla (unidades enteras; pesable en gramos, como «Dar de baja») y «Motivo». Los errores
  // de stock y de motivo salen bajo su campo; el resto, en un aviso rojo arriba. Sin aviso de éxito: cierra y la
  // ficha muestra el stock nuevo. La lógica (un solo pedido, `stock_cambio` con clave nueva) vive en
  // stores/ajusteStock.svelte.ts. RN-15: una lectura del lector con este modal abierto se ignora con sonido de error
  // (lo hace la vista de Productos, que ve el diálogo abierto).
  import { onMount, tick } from 'svelte'
  import { crearFlujoAjuste } from '../../stores/ajusteStock.svelte'
  import { aplicarTeclaStock, entradaStock, formatearStock, parsearStockNuevo, textoAjustarA, MAX_LARGO_MOTIVO } from '../../lib/stock'
  import { crearClienteStock, type AjusteStock, type ClienteStock } from '../../lib/stockApi'
  import { api } from '../../stores/sesion.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CampoGrande from '../marco/CampoGrande.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import TecladoNumerico from '../marco/TecladoNumerico.svelte'

  interface Props {
    productoId: number
    nombre: string
    pesable: boolean
    stockActualMilesimas: number
    /** Stock vigente del producto; se pide ante `stock_cambio`. */
    releerStock: () => Promise<number>
    onCerrar: () => void
    /** Ajuste hecho: la ficha relee el producto y cierra. */
    onHecho: (a: AjusteStock) => void
    cliente?: Pick<ClienteStock, 'ajustar'>
  }
  let { productoId, nombre, pesable, stockActualMilesimas, releerStock, onCerrar, onHecho, cliente = crearClienteStock(api) }: Props = $props()

  // svelte-ignore state_referenced_locally
  const flujo = crearFlujoAjuste({ productoId, pesable, stockActualMilesimas, cliente, releerStock })

  let dialogo: HTMLDivElement | undefined = $state()
  let campoStock: HTMLInputElement | undefined = $state()

  const nuevo = $derived(parsearStockNuevo(flujo.entrada, pesable))
  const puede = $derived(nuevo !== null && !flujo.enviando)
  const etiquetaBoton = $derived(nuevo === null ? 'Ajustar stock' : textoAjustarA(nuevo, pesable))
  const visible = $derived(flujo.entrada.replace(/\B(?=(\d{3})+(?!\d))/g, '.'))

  function alEditarStock(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    flujo.entrada = entradaStock(el.value)
    el.value = visible
  }

  function tecla(t: string): void {
    if (flujo.enviando) return
    flujo.entrada = aplicarTeclaStock(flujo.entrada, t)
  }

  async function confirmar(): Promise<void> {
    const a = await flujo.confirmar()
    if (a !== null) onHecho(a)
  }

  function cerrar(): void {
    if (!flujo.enviando) onCerrar()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape') {
      ev.preventDefault()
      ev.stopPropagation()
      cerrar()
    } else if (ev.key === 'Enter') {
      ev.preventDefault()
      ev.stopPropagation()
      void confirmar()
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    void tick().then(() => campoStock?.focus())
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const ETIQUETA = 'etiqueta-campo'
</script>

<MarcoModal
  titulo="Ajustar stock · {nombre}"
  idTitulo="titulo-ajustar-stock"
  testid="ajustar-stock-modal"
  tamano="h-[37.5em] max-w-[53.75em]"
  bind:dialogo
  onCerrar={cerrar}
  cerrarDeshabilitado={flujo.enviando}
  claseCuerpo="flex flex-col gap-[0.75em] overflow-y-auto px-[1.5em] py-[1.25em]"
>
  <div role="presentation" class="flex min-h-0 flex-1 flex-col gap-[0.75em]" onkeydown={alTeclear}>
    {#if flujo.aviso}
      <AvisoGestion tono="error" texto={flujo.aviso} testid="ajustar-stock-aviso" />
    {/if}
    <div class="flex min-h-0 flex-1 gap-[1em]">
      <div class="flex min-w-0 flex-1 flex-col gap-[0.5em]">
        <div class="flex h-[4em] shrink-0 items-center justify-between rounded-[0.75em] bg-fondo px-[1.25em]">
          <span class="text-tinta-2">Stock actual</span>
          <span class="text-[1.375em] font-extrabold tabular-nums" data-testid="ajustar-stock-actual">{formatearStock(flujo.stockActual, pesable)}</span>
        </div>
        <CampoGrande
          id="ajustar-stock-nuevo"
          etiqueta={pesable ? 'Stock nuevo en gramos' : 'Stock nuevo'}
          valor={visible}
          onInput={alEditarStock}
          unidad={pesable ? 'g' : undefined}
          inputmode="numeric"
          bind:campo={campoStock}
          testid="ajustar-stock-nuevo"
          invalido={flujo.errorStock !== null}
          describedby="ajustar-stock-error"
          deshabilitado={flujo.enviando}
        />
        {#if flujo.errorStock}
          <span id="ajustar-stock-error" class="shrink-0 text-[0.875em] font-semibold text-error-texto" data-testid="ajustar-stock-error">✕ {flujo.errorStock}</span>
        {/if}
        <label class="{ETIQUETA} mt-[0.25em] -mb-[0.4375em]" for="ajustar-stock-motivo">Motivo</label>
        <span class="flex h-[3.5em] shrink-0 items-center rounded-[0.625em] border-2 px-[0.875em] {flujo.errorMotivo ? 'border-error' : 'border-borde-fuerte focus-within:border-foco focus-within:shadow-[0_0_0_4px_var(--color-foco-halo)]'}">
          <input
            id="ajustar-stock-motivo"
            value={flujo.motivo}
            oninput={(ev) => (flujo.motivo = ev.currentTarget.value.slice(0, MAX_LARGO_MOTIVO))}
            data-testid="ajustar-stock-motivo"
            aria-invalid={flujo.errorMotivo ? 'true' : undefined}
            aria-describedby={flujo.errorMotivo ? 'ajustar-stock-motivo-error' : undefined}
            maxlength={MAX_LARGO_MOTIVO}
            autocomplete="off"
            disabled={flujo.enviando}
            class="sin-aro w-full border-0 bg-transparent text-[1.0625em] text-tinta outline-0"
          />
        </span>
        {#if flujo.errorMotivo}
          <span id="ajustar-stock-motivo-error" class="shrink-0 text-[0.875em] font-semibold text-error-texto" data-testid="ajustar-stock-motivo-error">✕ {flujo.errorMotivo}</span>
        {/if}
      </div>
      <div class="w-[16.5em] shrink-0 [&>div]:h-full">
        <TecladoNumerico onTecla={tecla} deshabilitado={flujo.enviando} testid="ajustar-stock-teclado" variante="cuenta" />
      </div>
    </div>
  </div>

  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      class="boton-primario disabled:bg-superficie-2 disabled:text-tinta-3 disabled:opacity-100"
      data-testid="ajustar-stock-confirmar"
      disabled={!puede}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void confirmar()}>{etiquetaBoton}</button
    >
  {/snippet}
</MarcoModal>
