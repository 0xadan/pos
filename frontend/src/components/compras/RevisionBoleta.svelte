<script lang="ts">
  // Revisión de la boleta leída (RF-72, RF-41, CU-03, HU-12, CP-17; lámina Q-Boleta-revisar). Un renglón por línea
  // leída: lo que dice la boleta, el producto, cantidad, costo por unidad y cómo se leyó (ícono + palabra). El renglón
  // elegido se edita con Enter o con «Editar». «Pasar a la compra» la lleva a `CompraDeBoleta`, donde se tilda, se paga
  // y se guarda. Las dudosas y las bloqueadas no entran solas. Todo lo leído por la IA va como texto (RN-24, CP-54).
  import type { Snippet } from 'svelte'
  import {
    bloqueada,
    cambiarFecha,
    cambiarNumero,
    cambiarProveedor,
    estadoFila,
    motivosVigentes,
    sumaLeida,
    type EstadoBoleta,
  } from '../../lib/boleta'
  import { motivoPrincipal, textoDescartadas, textoMotivo } from '../../lib/boletaVista'
  import { costoUnitarioDePack, formatearCantidadEntera, formatearPantalla, formatearRestado } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import type { FichaProveedor } from '../../lib/proveedores'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import CampoFecha from '../base/CampoFecha.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'

  interface Props {
    estado: EstadoBoleta
    proveedores: FichaProveedor[]
    descartadas: number
    yaCargada: { compraId: number } | null
    /** Total impreso en la boleta, si se vio. */
    totalLeidoCentavos?: number
    /** «Descartar» y «Pasar a la compra», en la cabecera del panel. */
    acciones?: Snippet
    /** Lo que salió mal al guardar. */
    avisos?: Snippet
    alElegir: (i: number) => void
    alEditar: (i: number) => void
    alReintentar: (i: number) => void
    /** Cambió el proveedor: la pantalla precarga cómo pasa los precios (RF-92). */
    alCambiarProveedor?: (id: number | null) => void
  }
  let { estado, proveedores, descartadas, yaCargada, totalLeidoCentavos, acciones, avisos, alElegir, alEditar, alReintentar, alCambiarProveedor = () => {} }: Props = $props()

  let verDescartadas = $state(true)
  let verYaCargada = $state(true)

  // Lámina (px/16 en rem): «Dice la boleta» · Producto · Cantidad · Costo unidad · estado.
  const COLUMNAS = 'grid-cols-[12.5rem_13rem_minmax(0,7.5rem)_minmax(0,5.5rem)_minmax(0,1fr)] max-[1535px]:gap-1.5 max-[1535px]:grid-cols-[minmax(0,1.4fr)_minmax(0,1.6fr)_minmax(0,1.1fr)_minmax(0,0.9fr)_minmax(0,1.8fr)] max-[1279px]:grid-cols-[minmax(0,1.1fr)_minmax(0,1.3fr)_minmax(0,0.9fr)_4.25rem_8rem]'

  const esDescuento = (i: number): boolean => estado.lineas[i].leida.descuentoCentavos !== undefined
  const paraRevisar = $derived(estado.lineas.filter((l, i) => !l.agregada && !esDescuento(i) && estadoFila(estado, i) !== 'buena').length)
  const suma = $derived(sumaLeida(estado))
  const diferencia = $derived(totalLeidoCentavos === undefined ? 0 : totalLeidoCentavos - suma)
  // U-049: sin ningún renglón con producto no hay nada que sumar; decir $0 parece un error de lectura.
  const sinSumables = $derived(estado.lineas.some((l, i) => !l.agregada && !esDescuento(i) && l.producto === null) && !estado.lineas.some((l, i) => l.producto !== null && !l.agregada && !bloqueada(estado, i)))
  /** Cuántos renglones de producto no piden revisión. */
  const bienLeidos = $derived(estado.lineas.filter((l, i) => !l.agregada && !esDescuento(i)).length - paraRevisar)

  // El elegido arranca en el primer renglón que pide revisión.
  let tocada = $state<number | null>(null)
  const elegida = $derived(tocada ?? Math.max(0, estado.lineas.findIndex((_, i) => !esDescuento(i) && estadoFila(estado, i) !== 'buena')))

  function cantidadDe(i: number): string {
    const l = estado.lineas[i]
    const milesimas = l.propuesta?.cantidadMilesimas ?? l.leida.cantidadMilesimas
    if (milesimas === null) return '—'
    const t = formatearCantidadEntera(milesimas)
    if (l.producto?.tipo === 'PESABLE') return t.endsWith('kg') ? t : `${t} kg`
    if (t.endsWith('kg')) return t
    const packs = l.propuesta?.modo === 'PACK' ? l.propuesta.packs : 0
    return packs > 0 ? `${packs} ${packs === 1 ? 'pack' : 'packs'} · ${t} u.` : `${t} u.`
  }

  /** El motivo que se ve en la fila: el error de `armarLinea` si lo hay, si no el principal de los vigentes. */
  function motivoDe(i: number): string | null {
    const l = estado.lineas[i]
    if (l.errorPropuesta !== null) return l.errorPropuesta
    const m = motivoPrincipal(motivosVigentes(estado, i))
    if (m === 'ambiguo' && l.leida.candidatos.length > 1) return `${l.leida.candidatos.length} productos parecidos`
    return m === null ? null : textoMotivo(m)
  }

  /** Cómo se leyó la línea: ícono, palabra y el motivo si ayuda. */
  /** Sin producto no hay propuesta: se muestra el costo por unidad de lo que dice el papel. */
  function costoLeido(l: { precioCostoCentavos: number | null; unidadPack: number | null }): string {
    if (l.precioCostoCentavos === null || l.precioCostoCentavos < 0) return '—'
    return formatearPantalla(costoUnitarioDePack(l.precioCostoCentavos, Math.max(1, l.unidadPack ?? 1)))
  }

  function lecturaDe(i: number): { tono: TonoEstado; texto: string; motivo: string | null } {
    const fila = estadoFila(estado, i)
    if (fila === 'buena') return { tono: 'listo', texto: 'Seguro', motivo: null }
    const l = estado.lineas[i]
    if (l.producto === null && motivosVigentes(estado, i).includes('sin_cruce')) return { tono: 'error', texto: 'No lo encontramos', motivo: null }
    const texto = l.producto !== null && bloqueada(estado, i) ? 'No se puede incluir' : 'Dudoso'
    // «Dudoso: Lectura dudosa.» dice dos veces lo mismo.
    const leido = motivoDe(i)
    const motivo = leido === textoMotivo('confianza_baja') ? null : leido
    return { tono: texto === 'Dudoso' ? 'atencion' : 'error', texto: motivo === null ? texto : `${texto}:`, motivo }
  }

  function alTecladoFila(ev: KeyboardEvent & { currentTarget: HTMLDivElement }, i: number): void {
    if (ev.target !== ev.currentTarget) return
    if (ev.key === 'Enter') {
      ev.preventDefault()
      if (!esDescuento(i)) alEditar(i)
    } else if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
      const otra = ev.key === 'ArrowDown' ? ev.currentTarget.nextElementSibling : ev.currentTarget.previousElementSibling
      if (!(otra instanceof HTMLElement)) return
      ev.preventDefault()
      otra.focus()
    }
  }
</script>

<Panel titulo="Revisá lo que se leyó" {acciones} class="flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
  {@render avisos?.()}
  {#if verYaCargada && yaCargada !== null}
    <div data-testid="boleta-ya-cargada" data-tono="aviso" class="shrink-0">
      <Aviso
        tipo="atencion"
        titulo="Esta foto ya se cargó como compra."
        onCerrar={() => (verYaCargada = false)}
        accion={{ texto: 'Ver compra', href: hrefGestion('compras', yaCargada.compraId), testid: 'boleta-ver-compra' }}
      />
    </div>
  {/if}
  {#if verDescartadas && descartadas > 0}
    <div data-testid="boleta-descartadas" data-tono="aviso" class="shrink-0">
      <Aviso tipo="atencion" titulo={textoDescartadas(descartadas)} onCerrar={() => (verDescartadas = false)} />
    </div>
  {/if}
  <div class="shrink-0">
    {#if paraRevisar > 0}
      <Aviso tipo="atencion" titulo="Revisá {paraRevisar} {paraRevisar === 1 ? 'renglón' : 'renglones'} antes de guardar." texto={bienLeidos === 0 ? undefined : bienLeidos === 1 ? 'El otro se leyó bien.' : 'Los demás se leyeron bien.'} testid="boleta-revisar-n" />
    {:else}
      <Aviso tipo="listo" titulo="Todo se leyó bien." testid="boleta-revisar-n" />
    {/if}
  </div>

  <div class="grid shrink-0 grid-cols-[2.5fr_1.66fr_1.66fr] items-start gap-2 max-[1279px]:grid-cols-2">
    <ListaElegir
      id="boleta-revision-proveedor"
      rotulo="Proveedor"
      value={estado.proveedorId === null ? '' : String(estado.proveedorId)}
      opciones={[{ id: '', nombre: 'Elegí uno' }, ...proveedores.map((p) => ({ id: String(p.id), nombre: p.nombre }))]}
      onchange={(v) => {
        cambiarProveedor(estado, v === '' ? null : Number(v))
        alCambiarProveedor(estado.proveedorId)
      }}
    />
    <Campo id="boleta-revision-numero" rotulo="N.º de factura" maxlength={40} value={estado.numero} oninput={(ev) => cambiarNumero(estado, ev.currentTarget.value)} />
    <CampoFecha id="boleta-revision-fecha" rotulo="Fecha" value={estado.fecha} alCambiar={(f) => cambiarFecha(estado, f)} />
  </div>

  <div role="grid" aria-label="Renglones de la boleta" data-testid="revision-boleta" class="max-h-[65vh] shrink-0 overflow-auto rounded-control border border-linea text-control">
    <div role="row" class="sticky top-0 z-1 grid h-6.5 min-w-[34rem] max-[1279px]:min-w-0 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white {COLUMNAS}">
      <span role="columnheader" class="truncate">Dice la boleta</span>
      <span role="columnheader" class="truncate">Producto</span>
      <span role="columnheader" class="truncate">Cantidad</span>
      <span role="columnheader" class="truncate text-right">Costo unidad</span>
      <span role="columnheader"><span class="sr-only">Lectura</span></span>
    </div>
    {#each estado.lineas as l, i (l.leida.indice)}
      {#if !l.agregada}
      {@const si = i === elegida}
      {@const descuento = l.leida.descuentoCentavos}
      {@const lectura = descuento === undefined ? lecturaDe(i) : null}
      <div
        role="row"
        tabindex={si ? 0 : -1}
        aria-selected={si}
        data-testid="boleta-linea"
        data-estado={descuento === undefined ? estadoFila(estado, i) : 'descuento'}
        data-tildada={l.tildada ? 'si' : 'no'}
        onfocusin={() => (tocada = i)}
        onclick={() => (tocada = i)}
        onkeydown={(ev) => alTecladoFila(ev, i)}
        class="group grid min-h-10.5 min-w-[34rem] max-[1279px]:min-w-0 items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0 {COLUMNAS} {si ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]' : ''}"
      >
        <span role="gridcell" class="flex min-w-0 flex-col" data-testid="boleta-leido">
          <span class="break-words" data-testid="boleta-leido-descripcion" title={l.leida.descripcion}>{l.leida.descripcion}</span>
        </span>
        <span role="gridcell" class="flex min-w-0 flex-col items-start gap-0.5">
          {#if descuento !== undefined}
            <span class="text-tinta-suave">No es un producto</span>
          {:else if l.producto === null}
            <Boton tamano="renglon" data-testid="boleta-elegir-producto" onclick={() => alElegir(i)}>Elegir el producto</Boton>
          {:else if si && estadoFila(estado, i) !== 'buena'}
            <Boton tamano="renglon" class="w-full justify-between!" data-testid="boleta-cambiar-producto" title="Cambiar el producto" onclick={() => alElegir(i)}>
              <span class="truncate" data-testid="boleta-producto">{l.producto.nombre}</span><Icono nombre="abajo" tamano={14} />
            </Boton>
          {:else}
            <span class="max-w-full break-words" data-testid="boleta-producto">{l.producto.nombre}</span>
          {/if}
          {#if l.estadoRev === 'fallo'}
            <span class="flex flex-wrap items-center gap-1.5 text-minimo text-atencion">
              <span data-testid="boleta-revision-fallo">No se pudo comparar el costo. Reintentá.</span>
              <Boton tamano="renglon" data-testid="boleta-revision-reintentar" onclick={() => alReintentar(i)}>Reintentar</Boton>
            </span>
          {/if}
        </span>
        <span role="gridcell" data-testid="boleta-cantidad">{descuento === undefined ? cantidadDe(i) : '—'}</span>
        <span role="gridcell" class="whitespace-nowrap text-right" data-testid="boleta-costo">
          {descuento !== undefined ? formatearRestado(descuento) : l.propuesta === null ? costoLeido(l.leida) : formatearPantalla(l.propuesta.costoUnitarioCentavos)}
        </span>
        <span role="gridcell" class="flex min-w-0 items-center justify-between gap-1.5 max-[1279px]:flex-col max-[1279px]:items-start max-[1279px]:justify-center max-[1279px]:gap-0">
          {#if lectura === null}
            <Estado tono="info" texto="Se toma como descuento" class="max-[1279px]:[&>span]:whitespace-normal" />
          {:else}
            <span class="flex min-w-0 flex-wrap items-center gap-x-1">
              <Estado tono={lectura.tono} texto={lectura.texto} class="max-[1279px]:[&>span]:whitespace-normal" />
              {#if lectura.motivo !== null}<span class="text-detalle font-semibold {lectura.tono === 'error' ? 'text-error' : 'text-atencion'}" data-testid="boleta-motivo">{lectura.motivo}</span>{/if}
            </span>
            <!-- La lámina no dibuja el botón: se ve en el renglón elegido y al pasar el mouse. -->
            <span class="shrink-0 opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 {si ? 'opacity-100' : ''}">
              <Boton tamano="renglon" data-testid="boleta-editar" onclick={() => alEditar(i)}>Editar</Boton>
            </span>
          {/if}
        </span>
      </div>
      {/if}
    {/each}
  </div>

  <div class="w-137.5 max-w-full shrink-0 rounded-control border border-linea text-control">
    <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-3">
      <span>Total leído en la boleta</span>
      <b data-testid="boleta-total-leido">{totalLeidoCentavos === undefined ? '—' : formatearPantalla(totalLeidoCentavos)}</b>
    </div>
    <div class="flex min-h-7.5 flex-wrap items-center justify-between gap-x-3 px-3">
      <span>Suma de los renglones</span>
      {#if sinSumables}
        <span class="text-tinta-suave" data-testid="boleta-suma">Falta elegir los productos</span>
      {:else if diferencia === 0}
        <b data-testid="boleta-suma">{formatearPantalla(suma)}</b>
      {:else}
        <span data-testid="boleta-suma"><Estado tono="atencion" texto="{formatearPantalla(suma)} · no coincide: {diferencia > 0 ? 'faltan' : 'sobran'} {formatearPantalla(Math.abs(diferencia))}" /></span>
      {/if}
    </div>
  </div>
</Panel>
