<script lang="ts">
  // Ticket en curso (C-Venta, C-Despues-de-cobrar): encabezado azul de columnas y un renglón por producto, de arriba
  // hacia abajo. El renglón elegido (o, sin elegir, el último agregado) lleva fondo y barra azul, negrita y los
  // controles «−», «+» y «×». Vacío: la última venta con su vuelto o la invitación a escanear. Solo presentación:
  // ningún control toma el foco (RN-15).
  import type { Snippet } from 'svelte'
  import { formatearKg, formatearPantalla, formatearConMenos } from '../../lib/dinero'
  import { hoyLocal } from '../../lib/fecha'
  import { type ItemTicket, type VentaTicket } from '../../lib/ticket'
  import { textoVencido } from '../../lib/vencimiento'
  import { cantidadVisible, controlesLinea, detalleLinea, esAjusteOferta, llevaOferta, nombreDeLinea, ordenarTicket } from '../../lib/lineaTicket'
  import { textoResumenUltima, textoUltimaVenta, type DatosUltimaVenta } from '../../lib/ultimaVenta'
  import { textoVentaCobrada } from '../../lib/cobroQR'
  import Boton from '../base/Boton.svelte'
  import EtiquetaRubro from '../base/EtiquetaRubro.svelte'
  import Icono from '../base/Icono.svelte'
  import DespuesDeCobrarDigital from './DespuesDeCobrarDigital.svelte'
  import FacturaDespues from './FacturaDespues.svelte'
  import { horaAR } from '../../lib/fechaAR'

  let {
    items,
    venta,
    seleccionadoId,
    enviando,
    teclaBorrar,
    teclaReimprimir = 'Alt+P',
    rubroDe = () => null,
    onSeleccionarItem,
    onQuitarItem,
    onSumarItem,
    onRestarItem,
    onReimprimir = () => {},
    onVerVenta = () => {},
    ultimaVenta = null,
    cuerpo,
  }: {
    items: ItemTicket[]
    venta: VentaTicket | null
    /** Renglón elegido a propósito (toque o ↑/↓); null si no hay. */
    seleccionadoId: number | null
    enviando: boolean
    teclaBorrar: string
    teclaReimprimir?: string
    /** Rubro del producto para la insignia; null si no se conoce. */
    rubroDe?: (it: ItemTicket) => string | null
    onSeleccionarItem: (id: number) => void
    /** Quita la fila entera. */
    onQuitarItem: (id: number) => void
    /** Suma una unidad a la línea (solo productos comunes y packs). */
    onSumarItem: (id: number) => void
    /** Resta uno (con una unidad quita la fila, como Supr). */
    onRestarItem: (id: number) => void
    onReimprimir?: () => void
    onVerVenta?: () => void
    /** Vuelto de la última venta: solo se ve con el ticket vacío. */
    ultimaVenta?: (DatosUltimaVenta & { imprimir?: boolean | null }) | null
    /** Reemplaza el cuerpo (caja cerrada). El encabezado de columnas queda. */
    cuerpo?: Snippet
  } = $props()

  // El último agregado nunca es el ajuste de una oferta (AD-7).
  const ultimoId = $derived.by(() => {
    if (!venta || venta.items.length === 0) return null
    const propios = ordenarTicket(venta.items, venta).filter((i) => !esAjusteOferta(i) && !i.enPausa)
    if (propios.length === 0) return null
    return (propios.find((i) => i.id === venta.ultimoItemId) ?? propios[propios.length - 1]).id
  })
  const filas = $derived(ordenarTicket(items, venta))
  const destacadoId = $derived(seleccionadoId ?? ultimoId)

  const sinFoco = (ev: Event): void => ev.preventDefault()
  // Hora de la última venta (Buenos Aires): se toma cuando aparece la tarjeta.
  const horaUltima = $derived(ultimaVenta ? horaAR(new Date()) : '')
  const textoUltima = $derived(ultimaVenta ? textoUltimaVenta(ultimaVenta, horaUltima) : null)
  const cobrada = $derived(ultimaVenta && ultimaVenta.numeroTicket !== null ? textoVentaCobrada(ultimaVenta.numeroTicket) : null)
  // La última venta se recuerda para mostrarla, más tranquila, cuando el ticket queda vacío.
  let recordada = $state<{ datos: DatosUltimaVenta; hora: string } | null>(null)
  $effect(() => {
    if (ultimaVenta) recordada = { datos: ultimaVenta, hora: horaUltima }
  })
  let lista: HTMLUListElement | undefined = $state()

  // Con filas nuevas, el último agregado a la vista (la lista crece hacia abajo).
  $effect(() => {
    void items.length
    void ultimoId
    if (!lista) return
    lista.querySelector<HTMLElement>('[data-ultimo="true"]')?.scrollIntoView?.({ block: 'nearest' })
  })

  // Cuando aparece o se va un aviso, la lista cambia de alto: se vuelve a mostrar la fila elegida o la última.
  let desplazable: HTMLDivElement | undefined = $state()
  $effect(() => {
    const caja = desplazable
    if (!caja || typeof ResizeObserver === 'undefined') return
    let alto = caja.clientHeight
    const obs = new ResizeObserver(() => {
      if (caja.clientHeight === alto) return
      alto = caja.clientHeight
      const fila =
        caja.querySelector<HTMLElement>('[data-seleccionado="true"]') ?? caja.querySelector<HTMLElement>('[data-ultimo="true"]')
      fila?.scrollIntoView?.({ block: 'nearest' })
    })
    obs.observe(caja)
    return () => obs.disconnect()
  })

  // La fila seleccionada siempre a la vista (↑ ↓ en una lista larga).
  $effect(() => {
    if (seleccionadoId === null || !lista) return
    lista.querySelector<HTMLElement>('[data-seleccionado="true"]')?.scrollIntoView?.({ block: 'nearest' })
  })

  function precio(it: ItemTicket): string {
    if (it.tipo === 'PESABLE') return `${formatearPantalla(it.precioUnitarioCentavos)} el kilo`
    if (it.tipo === 'GENERICO') return 'Importe libre'
    if (it.tipo === 'AJUSTE') return ''
    return `${formatearPantalla(it.precioUnitarioCentavos)} c/u`
  }
  const cantidad = (it: ItemTicket): string => (it.tipo === 'PESABLE' ? formatearKg(it.cantidadMilesimas) : cantidadVisible(it))
  // El descuento o recargo no lleva insignia: su nombre ya dice qué es y a qué se le hizo (U-041).
  const INSIGNIAS: Partial<Record<ItemTicket['tipo'], string>> = { SENA: 'SEÑA', ENVASE: 'ENVASE' }
</script>

{#snippet paso(testid: string, etiqueta: string, titulo: string, icono: 'mas' | 'menos', accion: () => void)}
  <button
    type="button"
    data-testid={testid}
    tabindex="-1"
    aria-label={etiqueta}
    title={titulo}
    class="flex size-6.5 shrink-0 cursor-pointer items-center justify-center rounded-[5px] border border-borde-control bg-superficie text-tinta enabled:hover:bg-azul-muy-claro disabled:opacity-45"
    disabled={enviando}
    onmousedown={sinFoco}
    onclick={(ev) => {
      ev.stopPropagation()
      accion()
    }}
  >
    <Icono nombre={icono} tamano={14} />
  </button>
{/snippet}

<div class="flex min-h-0 flex-1 flex-col">
  <div class="sobre-azul flex h-6.5 shrink-0 items-center gap-2.5 bg-azul px-3.5 text-minimo font-bold text-white">
    <span class="w-5 shrink-0" aria-hidden="true"></span>
    <span class="w-17 shrink-0 text-right">Cantidad</span>
    <span class="min-w-0 flex-1 truncate" data-testid="ticket-cabecera">Producto</span>
    <span class="w-29.5 shrink-0 text-right max-[90rem]:w-22">Precio</span>
    <span class="w-23 shrink-0 text-right">Importe</span>
    <span class="ml-0.5 w-6.5 shrink-0" aria-hidden="true"></span>
    <span class="sr-only">Unidades: <span data-testid="contador-unidades">{venta?.unidades ?? 0}</span></span>
  </div>

  {#if cuerpo}
    <div class="min-h-0 flex-1 overflow-y-auto">{@render cuerpo()}</div>
  {:else}
    <div bind:this={desplazable} class="flex min-h-0 flex-1 flex-col overflow-y-auto" data-testid="ticket-desplazable">
      <ul bind:this={lista} role="listbox" aria-label="Ticket" class="m-0 list-none p-0 {items.length === 0 ? 'flex flex-1 flex-col' : ''}" data-testid="ticket-lista">
        {#if filas.length === 0 && ultimaVenta?.digital && ultimaVenta.numeroTicket !== null}
          <li class="flex-1" role="presentation">
            {#key ultimaVenta.digital.ventaId}
              <DespuesDeCobrarDigital aviso={{ ...ultimaVenta, digital: ultimaVenta.digital }} {teclaReimprimir} {onReimprimir} {onVerVenta} />
            {/key}
          </li>
        {:else if filas.length === 0}
          <li class="flex flex-1 flex-col items-center justify-center gap-2.5 px-6 py-3 text-center" role="presentation" data-testid="ticket-vacio">
            {#if textoUltima}
              <div class="flex flex-col items-center gap-2.5" data-testid="aviso-ultima-venta" role="status">
                {#if cobrada}<span class="flex items-center gap-1.5 text-texto font-bold text-listo" data-testid="ultima-venta-titulo"><Icono nombre="listo" tamano={18} />{textoUltima.titulo}</span>{/if}
                {#if !cobrada || textoUltima.rotulo !== textoUltima.titulo}<span class="text-panel font-extrabold" data-testid="ultima-venta-rotulo">{textoUltima.rotulo}</span>{/if}
                <span class="text-n54 leading-none font-black tracking-[-0.03em] tabular-nums" data-testid="ultima-venta-vuelto">{formatearPantalla(textoUltima.importeCentavos)}</span>
                <span class="text-texto text-tinta-suave tabular-nums" data-testid="ultima-venta-detalle">{textoUltima.detalle}</span>
                {#if textoUltima.medios.length > 0}
                  <ul class="m-0 flex list-none flex-col gap-0.5 p-0 text-texto font-bold tabular-nums" data-testid="ultima-venta-medios" aria-label="Cómo se pagó">
                    {#each textoUltima.medios as m (m)}<li>{m}</li>{/each}
                  </ul>
                {/if}
                {#if ultimaVenta?.conFactura}
                  {#key ultimaVenta.conFactura.ventaId}
                    <FacturaDespues ventaId={ultimaVenta.conFactura.ventaId} partes={ultimaVenta.conFactura.partes} imprime={ultimaVenta.imprimir !== false} />
                  {/key}
                {/if}
                <div class="mt-1.5 flex flex-wrap justify-center gap-2">
                  <Boton sinFoco icono="impresora" atajo={teclaReimprimir} onclick={onReimprimir}>Reimprimir el ticket</Boton>
                  <Boton sinFoco onclick={onVerVenta}>Ver la venta</Boton>
                </div>
              </div>
            {:else if recordada}
              <div class="flex min-w-72 flex-col gap-1 rounded-bloque border border-linea bg-superficie px-4 py-3" data-testid="ultima-venta-quieta" role="status">
                <span class="text-detalle font-bold text-tinta-suave">Última venta · {recordada.hora}</span>
                <span class="flex items-baseline justify-center gap-2">
                  <b class="text-pantalla tabular-nums">{formatearPantalla(recordada.datos.totalCentavos)}</b>
                  <span class="text-control text-tinta-suave tabular-nums">{textoResumenUltima(recordada.datos)}</span>
                </span>
              </div>
              <p class="m-0 text-control text-tinta-suave">Escaneá un producto para empezar la próxima venta.</p>
            {:else}
              <Icono nombre="codigo" tamano={32} class="text-borde-control" />
              <p class="m-0 text-texto text-tinta-suave">Escaneá un producto para empezar la próxima venta.</p>
            {/if}
          </li>
        {:else}
          {#each filas as it (it.id)}
            <!-- El descuento por monto no es el renglón verde de oferta: va como lo dibuja su lámina (T-NUE-160). -->
            {#if esAjusteOferta(it) && it.ofertaTipo !== 'MONTO'}
              <li
                data-testid="ticket-item"
                data-tipo={it.tipo}
                data-oferta="true"
                data-seleccionado={it.id === seleccionadoId ? 'true' : 'false'}
                data-ultimo="false"
                role="option"
                aria-selected={it.id === seleccionadoId}
                tabindex="-1"
                class="flex h-9.5 shrink-0 cursor-pointer items-center gap-2.5 border-b border-linea-renglon px-3.5 text-listo {it.id === destacadoId
                  ? 'bg-azul-claro shadow-[inset_0.25rem_0_0_var(--color-azul)]'
                  : 'hover:bg-azul-muy-claro'}"
                onmousedown={sinFoco}
                onclick={() => onSeleccionarItem(it.id)}
                onkeydown={() => {}}
              >
                <span class="w-5 shrink-0" aria-hidden="true"></span>
                <span class="w-17 shrink-0" aria-hidden="true"></span>
                <span class="flex min-w-0 flex-1 items-center gap-1.5 font-semibold">
                  <Icono nombre="precio" tamano={14} />
                  <span data-testid="item-nombre" class="truncate">{it.descripcion}</span>
                </span>
                <span class="min-w-23 shrink-0 text-right font-bold whitespace-nowrap tabular-nums">{formatearConMenos(it.importeCentavos)}</span>
                <span class="ml-0.5 w-6.5 shrink-0" aria-hidden="true"></span>
              </li>
            {:else}
              {@const elegido = it.id === seleccionadoId}
              {@const destacado = it.id === destacadoId}
              {@const rubro = rubroDe(it)}
              {@const vencido = textoVencido(it.venceEl, hoyLocal())}
              {@const detalle = it.tipo === 'PRODUCTO' && it.unidadesPorPack > 1 ? detalleLinea(it).split(' · ')[0] : ''}
              {@const porMonto = it.enPausa === true || it.ofertaTipo === 'MONTO'}
              <li
                data-testid="ticket-item"
                data-tipo={it.tipo}
                data-seleccionado={elegido ? 'true' : 'false'}
                data-ultimo={it.id === ultimoId ? 'true' : 'false'}
                role="option"
                aria-selected={elegido}
                tabindex="-1"
                class="flex h-9.5 shrink-0 cursor-pointer items-center gap-2.5 border-b border-linea-renglon px-3.5 {destacado
                  ? 'bg-azul-claro shadow-[inset_0.25rem_0_0_var(--color-azul)]'
                  : 'hover:bg-azul-muy-claro'}"
                onmousedown={sinFoco}
                onclick={() => onSeleccionarItem(it.id)}
                onkeydown={() => {}}
              >
                <span class="w-5 shrink-0">{#if rubro}<EtiquetaRubro {rubro} />{:else if porMonto}<span class="flex justify-center text-tinta-suave"><Icono nombre="porcentaje" tamano={16} /></span>{/if}</span>
                <span data-testid="item-cantidad" aria-live="polite" class="min-w-17 shrink-0 text-right font-bold whitespace-nowrap tabular-nums">{cantidad(it)}</span>
                <span class="flex min-w-0 flex-1 items-center gap-1.5 {destacado ? 'font-bold' : 'font-medium'}">
                  <span data-testid="item-nombre" class={destacado ? 'line-clamp-2 leading-tight wrap-anywhere' : 'truncate'} title={nombreDeLinea(it, items)}>{nombreDeLinea(it, items)}</span>
                  {#if it.enPausa}<span data-testid="item-pausa" class="flex shrink-0 items-center gap-1 text-detalle font-semibold text-tinta-suave"><Icono nombre="reloj" tamano={13} />En pausa</span>{/if}
                  {#if detalle}<span data-testid="item-detalle" class="shrink-0 text-detalle font-normal text-tinta-suave">{detalle}</span>{/if}
                  {#if vencido !== null}<span data-testid="item-vencido" class="shrink-0 rounded-etiqueta border border-error-contorno bg-superficie px-1.5 text-minimo font-bold text-error">{vencido}</span>{/if}
                  {#if llevaOferta(it, items)}<span data-testid="item-oferta" class="shrink-0 rounded-etiqueta border border-azul bg-superficie px-1.5 text-minimo font-bold text-azul">Oferta</span>{/if}
                  {#if INSIGNIAS[it.tipo]}<span class="shrink-0 rounded-etiqueta border border-borde-control px-1 text-minimo font-bold text-tinta-suave">{INSIGNIAS[it.tipo]}</span>{/if}
                </span>
                {#if destacado && controlesLinea(it) === 'pasos'}
                  <span role="group" aria-label="Cantidad" class="flex shrink-0 gap-1">
                    {@render paso('item-restar', `Restar uno a ${it.descripcion}`, 'Restar uno (-)', 'menos', () => onRestarItem(it.id))}
                    {@render paso('item-sumar', `Sumar uno a ${it.descripcion}`, 'Sumar uno (+)', 'mas', () => onSumarItem(it.id))}
                  </span>
                {/if}
                <!-- Mínimos y no anchos fijos: con millones se ensancha el renglón y se corta el nombre, no la plata. -->
                <span data-testid="item-precio" class="min-w-29.5 shrink-0 text-right text-detalle font-normal whitespace-nowrap text-tinta-suave tabular-nums max-[90rem]:min-w-22">{porMonto ? detalleLinea(it) : precio(it)}</span>
                <span data-testid="item-importe" class="min-w-23 shrink-0 text-right font-bold whitespace-nowrap tabular-nums {it.enPausa ? 'text-tinta-suave' : ''}">{porMonto ? formatearConMenos(it.importeCentavos) : formatearPantalla(it.importeCentavos)}</span>
                <span class="ml-0.5 w-6.5 shrink-0">
                  {#if destacado && controlesLinea(it) !== 'ninguno'}
                    <button
                      type="button"
                      data-testid="quitar-item"
                      tabindex="-1"
                      aria-label="Quitar {it.descripcion}"
                      title="Quitar del ticket ({teclaBorrar})"
                      class="flex size-6.5 cursor-pointer items-center justify-center rounded-[5px] border border-error-contorno bg-superficie text-error enabled:hover:bg-error-fondo disabled:opacity-45"
                      disabled={enviando}
                      onmousedown={sinFoco}
                      onclick={(ev) => {
                        ev.stopPropagation()
                        onQuitarItem(it.id)
                      }}
                    >
                      <Icono nombre="cerrar" tamano={14} />
                    </button>
                  {/if}
                </span>
              </li>
            {/if}
          {/each}
        {/if}
      </ul>
    </div>
  {/if}
</div>
