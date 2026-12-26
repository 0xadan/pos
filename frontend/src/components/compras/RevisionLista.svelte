<script lang="ts">
  // Revisión de la lista leída (RF-17, CU-03, CP-17, CP-54, RN-24; lámina Q-Lista-revisar). Como la de la boleta, sin
  // cantidad ni total: lo que dice la lista, el producto, cómo viene, el precio, el precio por unidad y cómo se
  // leyó. Las dudosas no arrancan marcadas y las bloqueadas no se pueden marcar (CP-17). Todo lo leído por la IA es texto (RN-24): sin HTML.
  import type { Snippet } from 'svelte'
  import { motivoPrincipalLista, textoMotivoLista, textoPorUnidad } from '../../lib/listaVista'
  import { textoDescartadas } from '../../lib/boletaVista'
  import { costoUnitarioDePack, formatearPantalla } from '../../lib/dinero'
  import {
    costoUnitario,
    esPesablePorPack,
    estadoFila,
    motivosVigentes,
    puedeTildar,
    tildar,
    type EstadoLista,
  } from '../../lib/lista'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'

  interface Props {
    estado: EstadoLista
    /** Nombre del proveedor para el que se leyó la lista (no se cambia: hay que leerla de nuevo). */
    proveedor?: string
    descartadas: number
    /** El archivo ya se guardó como lista (`ya_cargada`): aviso sin botón (no hay historial de cargas). */
    yaCargada: boolean
    errorFecha?: string | null
    /** «Descartar» y «Guardar», en la cabecera del panel. */
    acciones?: Snippet
    avisos?: Snippet
    alCambiarVigencia?: (fecha: string) => void
    alElegir: (i: number) => void
    alEditar: (i: number) => void
  }
  let {
    estado,
    proveedor = '',
    descartadas,
    yaCargada,
    errorFecha = null,
    acciones,
    avisos,
    alCambiarVigencia = () => {},
    alElegir,
    alEditar,
  }: Props = $props()

  let verDescartadas = $state(true)
  let verYaCargada = $state(true)

  // Lámina (px/16 en rem): «Dice la lista» · Producto · Viene en · Precio · Por unidad · estado.
  const COLUMNAS = 'grid-cols-[12.5rem_13rem_minmax(0,5.5rem)_minmax(0,4.25rem)_minmax(0,5rem)_minmax(0,1fr)] max-[1535px]:gap-1.5 max-[1535px]:grid-cols-[minmax(0,1.4fr)_minmax(0,1.6fr)_3.75rem_5rem_5rem_minmax(0,1.6fr)] max-[1279px]:grid-cols-[minmax(0,1.1fr)_minmax(0,1.3fr)_2.75rem_4.25rem_4.25rem_7.5rem]'

  const seguras = $derived(estado.lineas.filter((_, i) => estadoFila(estado, i) === 'buena').length)
  const sinProducto = $derived(estado.lineas.filter((l, i) => l.producto === null && estadoFila(estado, i) !== 'buena').length)
  const paraRevisar = $derived(estado.lineas.length - seguras - sinProducto)

  let tocada = $state<number | null>(null)
  const elegida = $derived(tocada ?? Math.max(0, estado.lineas.findIndex((_, i) => estadoFila(estado, i) !== 'buena')))

  /** El precio del pack; sin producto no hay propuesta y se muestra el que dice la lista. */
  function precioDe(l: EstadoLista['lineas'][number]): number | null {
    if (l.precioCostoCentavos !== null || l.producto !== null) return l.precioCostoCentavos
    const leido = l.leida.precioCostoCentavos
    return leido !== null && leido >= 0 ? leido : null
  }

  function motivoDe(i: number): string | null {
    const m = motivoPrincipalLista(motivosVigentes(estado, i))
    return m === null ? null : textoMotivoLista(m, esPesablePorPack(estado, i))
  }

  function vieneEn(i: number): string {
    const l = estado.lineas[i]!
    if (l.producto?.tipo === 'PESABLE') return 'Por kilo'
    const n = l.unidadesPorPack ?? l.leida.unidadPack
    // Como la comparación (ListasCorredores): hasta 6 es un pack; más, una caja (lámina Q-Lista-revisar).
    return n !== null && n > 1 ? `${n > 6 ? 'Caja' : 'Pack'} de ${n}` : 'Unidad'
  }

  function lecturaDe(i: number): { tono: TonoEstado; texto: string } {
    if (estadoFila(estado, i) === 'buena') return { tono: 'listo', texto: 'Seguro' }
    const l = estado.lineas[i]!
    if (l.producto === null && l.leida.candidatos.length === 0) return { tono: 'apagado', texto: 'No lo tenés: se saltea' }
    return estadoFila(estado, i) === 'bloqueada' ? { tono: 'error', texto: 'No se puede incluir' } : { tono: 'atencion', texto: 'Dudoso' }
  }

  function alTecladoFila(ev: KeyboardEvent & { currentTarget: HTMLDivElement }, i: number): void {
    if (ev.target !== ev.currentTarget) return
    if (ev.key === 'Enter') {
      ev.preventDefault()
      alEditar(i)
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
  {#if verYaCargada && yaCargada}
    <div data-testid="lista-ya-cargada" data-tono="aviso" class="shrink-0">
      <Aviso tipo="atencion" titulo="Esta lista ya se guardó." onCerrar={() => (verYaCargada = false)} />
    </div>
  {/if}
  {#if verDescartadas && descartadas > 0}
    <div data-testid="lista-descartadas" data-tono="aviso" class="shrink-0">
      <Aviso tipo="atencion" titulo={textoDescartadas(descartadas)} onCerrar={() => (verDescartadas = false)} />
    </div>
  {/if}

  <div class="grid shrink-0 grid-cols-[1.5fr_1fr_1fr] items-start gap-2">
    <div class="flex min-w-0 flex-col gap-0.75">
      <span class="text-minimo font-semibold text-tinta-suave">Proveedor</span>
      <span class="flex h-8.5 items-center truncate rounded-control border border-linea bg-fondo px-2.5 text-texto font-medium" data-testid="guardar-proveedor">{proveedor}</span>
    </div>
    <div class="flex min-w-0 flex-col gap-0.75">
      <Campo id="guardar-vigencia" rotulo="Fecha de la lista" type="date" invalido={errorFecha !== null} value={estado.vigenciaDesde} data-testid="guardar-vigencia" oninput={(ev) => alCambiarVigencia(ev.currentTarget.value)} />
      {#if errorFecha !== null}
        <span class="flex items-center gap-1 text-minimo font-semibold text-error" role="alert" data-testid="guardar-error"><Icono nombre="atencion" tamano={13} />{errorFecha}</span>
      {/if}
    </div>
    <ListaElegir
      id="guardar-iva"
      rotulo="Los precios vienen"
      data-testid="guardar-iva"
      value={estado.preciosConIva === true ? 'con' : estado.preciosConIva === false ? 'sin' : ''}
      opciones={[{ id: 'con', nombre: 'Con IVA' }, { id: 'sin', nombre: 'Sin IVA' }, { id: '', nombre: 'No lo aclara' }]}
      onchange={(v) => (estado.preciosConIva = v === '' ? undefined : v === 'con')}
    />
  </div>

  <div class="shrink-0">
    <Aviso
      tipo="info"
      titulo="Se leyeron {estado.lineas.length} {estado.lineas.length === 1 ? 'producto' : 'productos'}: {seguras} {seguras === 1 ? 'seguro' : 'seguros'}, {paraRevisar} para revisar y {sinProducto} que no tenés."
      testid="lista-resumen"
    />
  </div>

  <div role="grid" aria-label="Renglones de la lista" data-testid="revision-lista" class="max-h-[65vh] shrink-0 overflow-auto rounded-control border border-linea text-control">
    <div role="row" class="sticky top-0 z-1 grid h-6.5 min-w-[36rem] max-[1279px]:min-w-0 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white {COLUMNAS}">
      <span role="columnheader" class="truncate">Dice la lista</span>
      <span role="columnheader" class="truncate">Producto</span>
      <span role="columnheader" class="truncate">Viene en</span>
      <span role="columnheader" class="truncate text-right">Precio</span>
      <span role="columnheader" class="truncate text-right">Por unidad</span>
      <span role="columnheader"><span class="sr-only">Lectura</span></span>
    </div>
    {#each estado.lineas as l, i (l.leida.indice)}
      {@const fila = estadoFila(estado, i)}
      {@const motivo = motivoDe(i)}
      {@const unitario = costoUnitario(l)}
      {@const tipo = l.producto?.tipo ?? 'NORMAL'}
      {@const lectura = lecturaDe(i)}
      {@const si = i === elegida}
      {@const oculto = `opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 ${si ? 'opacity-100' : ''}`}
      <div
        role="row"
        tabindex={si ? 0 : -1}
        aria-selected={si}
        data-testid="lista-linea"
        data-estado={fila}
        data-tildada={l.tildada ? 'si' : 'no'}
        onfocusin={() => (tocada = i)}
        onclick={() => (tocada = i)}
        onkeydown={(ev) => alTecladoFila(ev, i)}
        class="group grid min-h-10.5 min-w-[36rem] max-[1279px]:min-w-0 items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0 {COLUMNAS} {si ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]' : ''}"
      >
        <span role="gridcell" class="min-w-0 break-words" data-testid="lista-leido" title={l.leida.codigoProveedor ?? undefined}>{l.leida.descripcion}</span>
        <span role="gridcell" class="flex min-w-0 flex-col items-start">
          {#if l.producto === null}
            <Boton tamano="renglon" data-testid="lista-elegir-producto" onclick={() => alElegir(i)}>Elegir el producto</Boton>
          {:else if si && fila !== 'buena'}
            <Boton tamano="renglon" class="w-full justify-between!" data-testid="lista-cambiar-producto" title="Cambiar el producto" onclick={() => alElegir(i)}>
              <span class="truncate" data-testid="lista-producto">{l.producto.nombre}</span><Icono nombre="abajo" tamano={14} />
            </Boton>
          {:else}
            <span class="max-w-full break-words" data-testid="lista-producto">{l.producto.nombre}</span>
          {/if}
        </span>
        <span role="gridcell">{vieneEn(i)}</span>
        <span role="gridcell" class="whitespace-nowrap text-right" data-testid="lista-precio">{precioDe(l) === null ? '—' : formatearPantalla(precioDe(l)!)}</span>
        <span role="gridcell" class="whitespace-nowrap text-right font-bold" data-testid="lista-por-unidad">{unitario !== null ? textoPorUnidad(unitario, tipo) : l.producto === null && precioDe(l) !== null ? textoPorUnidad(costoUnitarioDePack(precioDe(l)!, Math.max(1, l.leida.unidadPack ?? 1)), tipo) : '—'}</span>
        <span role="gridcell" class="flex min-w-0 items-center justify-between gap-1.5 max-[1279px]:flex-col max-[1279px]:items-start max-[1279px]:justify-center max-[1279px]:gap-0">
          <span class="flex min-w-0 items-center gap-1.5">
            <!-- La lámina no dibuja la casilla en las seguras: aparece en el renglón elegido y al pasar el mouse. -->
            <span class="shrink-0 {l.producto === null ? 'invisible' : fila === 'buena' && l.tildada ? oculto : ''}">
            <label class="-m-2.75 flex size-10 cursor-pointer items-center justify-center">
              <input
                type="checkbox"
                class="m-0 size-4.5 cursor-pointer accent-azul disabled:cursor-default"
                aria-label={fila === 'bloqueada' ? 'No se puede incluir' : `Incluir ${l.leida.descripcion}`}
                aria-describedby={fila === 'bloqueada' && motivo !== null ? `lista-motivo-${i}` : undefined}
                data-testid="lista-tildar"
                checked={l.tildada}
                disabled={!puedeTildar(estado, i)}
                onchange={(ev) => tildar(estado, i, ev.currentTarget.checked)}
              />
            </label>
            </span>
            <span class="flex min-w-0 flex-col">
              <Estado tono={lectura.tono} texto={lectura.texto} class="max-[1279px]:whitespace-normal max-[1279px]:[&>span]:whitespace-normal" />
              {#if motivo !== null && lectura.tono !== 'apagado'}<span id="lista-motivo-{i}" class="text-minimo font-normal text-tinta-suave" data-testid="lista-motivo">{motivo}</span>{/if}
            </span>
          </span>
          {#if l.producto !== null}
            <span class="shrink-0 {oculto}">
              <Boton variante="fantasma" tamano="renglon" data-testid="lista-editar" onclick={() => alEditar(i)}>Editar</Boton>
            </span>
          {/if}
        </span>
      </div>
    {/each}
  </div>

  <p class="m-0 shrink-0 text-detalle text-tinta-suave" data-testid="guardar-frase">Guardar las cotizaciones no cambia tus costos ni tus precios.</p>
</Panel>
