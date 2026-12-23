<script lang="ts">
  // «Ajustar el stock» (RF-19, RN-05, RN-15; P-Stock-y-baja): «Hay ahora», «Contaste» (unidades enteras; pesable en
  // gramos), el motivo y la diferencia. Los errores de stock y de motivo salen bajo su campo; el resto, en un aviso
  // arriba. Sin aviso de éxito: cierra y la ficha muestra el stock nuevo. La lógica (un solo pedido, `stock_cambio` con
  // clave nueva) vive en stores/ajusteStock.svelte.ts. RN-15: una lectura del lector con este modal abierto se ignora con
  // sonido de error (lo hace la vista de Productos, que ve el diálogo abierto).
  import { onMount, tick } from 'svelte'
  import { crearFlujoAjuste } from '../../stores/ajusteStock.svelte'
  import { entradaStock, formatearStockKg, parsearStockNuevo, MAX_LARGO_MOTIVO } from '../../lib/stock'
  import { partirStock } from '../../lib/fichaProductoVista'
  import { crearClienteStock, type AjusteStock, type ClienteStock } from '../../lib/stockApi'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Ventana from '../base/Ventana.svelte'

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

  let campoStock: HTMLInputElement | undefined = $state()

  const nuevo = $derived(parsearStockNuevo(flujo.entrada, pesable))
  const puede = $derived(nuevo !== null && !flujo.enviando)
  const actual = $derived(partirStock(flujo.stockActual, pesable))
  const diferencia = $derived.by(() => {
    if (nuevo === null) return null
    const d = nuevo - flujo.stockActual
    const valor = pesable ? formatearStockKg(Math.abs(d)) : `${partirStock(Math.abs(d), false).valor} u.`
    return { signo: d, texto: `${d < 0 ? '−' : d > 0 ? '+' : ''}${valor}` }
  })
  const visible = $derived(flujo.entrada.replace(/\B(?=(\d{3})+(?!\d))/g, '.'))

  function alEditarStock(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    flujo.entrada = entradaStock(el.value)
    el.value = visible
  }

  async function confirmar(): Promise<void> {
    const a = await flujo.confirmar()
    if (a !== null) onHecho(a)
  }

  function cerrar(): void {
    if (!flujo.enviando) onCerrar()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter') return
    ev.preventDefault()
    ev.stopPropagation()
    void confirmar()
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    void tick().then(() => campoStock?.focus())
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })
</script>

<Ventana titulo="Ajustar el stock" tituloSufijo={nombre} onCerrar={cerrar} cerrarDeshabilitado={flujo.enviando} tamano="max-w-95" testid="ajustar-stock-modal">
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="flex flex-col gap-3" onkeydown={alTeclear}>
    {#if flujo.aviso}<Aviso tipo="error" titulo={flujo.aviso} rol="alert" testid="ajustar-stock-aviso" />{/if}
    <div class="grid grid-cols-2 items-start gap-2.5">
      <div class="flex min-w-0 flex-col gap-0.75">
        <span class="text-minimo font-semibold text-tinta-suave">Hay ahora</span>
        <span class="flex h-8.5 items-center justify-between gap-1 rounded-control border border-borde-control bg-fondo px-2.5 text-texto font-medium" data-testid="ajustar-stock-actual">
          <span>{actual.valor}</span><span class="text-detalle text-tinta-suave">{actual.unidad}</span>
        </span>
      </div>
      <Campo
        rotulo={pesable ? 'Contaste (en gramos)' : 'Contaste'}
        unidad={pesable ? 'g' : 'u.'}
        value={visible}
        oninput={alEditarStock}
        inputmode="numeric"
        bind:elemento={campoStock}
        data-testid="ajustar-stock-nuevo"
        data-foco-inicial
        disabled={flujo.enviando}
        invalido={flujo.errorStock !== null}
        aria-describedby={flujo.errorStock !== null ? 'ajustar-stock-error' : undefined}
      />
    </div>
    {#if flujo.errorStock}<span id="ajustar-stock-error" role="alert" class="text-minimo font-semibold text-error" data-testid="ajustar-stock-error">✕ {flujo.errorStock}</span>{/if}
    <Campo
      rotulo="Motivo"
      value={flujo.motivo}
      oninput={(ev) => (flujo.motivo = ev.currentTarget.value.slice(0, MAX_LARGO_MOTIVO))}
      maxlength={MAX_LARGO_MOTIVO}
      data-testid="ajustar-stock-motivo"
      disabled={flujo.enviando}
      invalido={flujo.errorMotivo !== null}
      aria-describedby={flujo.errorMotivo !== null ? 'ajustar-stock-motivo-error' : undefined}
    />
    {#if flujo.errorMotivo}<span id="ajustar-stock-motivo-error" role="alert" class="text-minimo font-semibold text-error" data-testid="ajustar-stock-motivo-error">✕ {flujo.errorMotivo}</span>{/if}
    <div class="flex items-center justify-between rounded-control border border-linea px-2.5 py-2 text-control">
      <span>Diferencia</span>
      <b class={diferencia === null || diferencia.signo === 0 ? '' : diferencia.signo < 0 ? 'text-error' : 'text-listo'} data-testid="ajustar-stock-diferencia">{diferencia?.texto ?? '—'}</b>
    </div>
    <p class="m-0 text-detalle text-tinta-suave">Queda registrado con tu usuario.</p>
  </div>
  {#snippet pie()}
    <Boton disabled={flujo.enviando} onclick={cerrar}>Volver</Boton>
    <Boton variante="principal" icono="listo" data-testid="ajustar-stock-confirmar" disabled={!puede} sinFoco onclick={() => void confirmar()}>Guardar el ajuste</Boton>
  {/snippet}
</Ventana>
