<script lang="ts">
  // Revisión de la lista leída (RF-17, CU-03, CP-17, CP-54, RN-24; lámina Q-Lista-revisar). Como la de la boleta, sin
  // cantidad ni total: lo que dice la lista, el producto, cómo viene, el precio, el precio por unidad (con el costo
  // actual y el otro proveedor más barato) y cómo se leyó. Las dudosas no arrancan marcadas y las bloqueadas no se
  // pueden marcar. Todo lo leído por la IA es texto (RN-24): sin HTML.
  import type { Snippet } from 'svelte'
  import { motivoPrincipalLista, textoActual, textoMotivoLista, textoOtroProveedor, textoPorUnidad } from '../../lib/listaVista'
  import { textoDescartadas, textoRestantes, textoTildadas } from '../../lib/boletaVista'
  import { formatearPantalla } from '../../lib/dinero'
  import {
    contarTildadas,
    costoUnitario,
    esPesablePorPack,
    estadoFila,
    motivosVigentes,
    puedeTildar,
    revisionVigente,
    tildar,
    type EstadoLista,
  } from '../../lib/lista'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import Icono from '../base/Icono.svelte'
  import Panel from '../base/Panel.svelte'

  interface Props {
    estado: EstadoLista
    /** Nombre del proveedor para el que se leyó la lista (no se cambia: hay que leerla de nuevo). */
    proveedor?: string
    descartadas: number
    /** El archivo ya se guardó como lista (`ya_cargada`): aviso sin botón (no hay historial de cargas). */
    yaCargada: boolean
    lecturasRestantes: number
    /** Hoy (AAAA-MM-DD) para la fecha de «Otro proveedor». */
    hoy: string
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
    lecturasRestantes,
    hoy,
    errorFecha = null,
    acciones,
    avisos,
    alCambiarVigencia = () => {},
    alElegir,
    alEditar,
  }: Props = $props()

  let verDescartadas = $state(true)
  let verYaCargada = $state(true)

  // Lámina (px/16 en rem): casilla · «Dice la lista» · Producto · Viene en · Precio · Por unidad · estado · Editar.
  const COLUMNAS = 'grid-cols-[1.25rem_minmax(0,1.7fr)_minmax(0,2fr)_minmax(0,0.95fr)_minmax(0,0.9fr)_minmax(0,1.1fr)_minmax(0,1.6fr)_3.75rem] max-[1279px]:gap-1.5 max-[1279px]:grid-cols-[1.25rem_minmax(0,1.3fr)_minmax(0,1.6fr)_3.5rem_4.75rem_4.75rem_minmax(0,1.3fr)_3.25rem]'

  const seguras = $derived(estado.lineas.filter((_, i) => estadoFila(estado, i) === 'buena').length)
  const sinProducto = $derived(estado.lineas.filter((l, i) => l.producto === null && estadoFila(estado, i) !== 'buena').length)
  const paraRevisar = $derived(estado.lineas.length - seguras - sinProducto)

  let tocada = $state<number | null>(null)
  const elegida = $derived(tocada ?? Math.max(0, estado.lineas.findIndex((_, i) => estadoFila(estado, i) !== 'buena')))

  /** Lo leído literal del precio y el pack: «39.600,00 · x12». */
  function textoLeidoPrecio(i: number): string | null {
    const l = estado.lineas[i]!.leida
    const partes = [l.precioTexto, l.packTexto].filter((t): t is string => t !== null && t !== '')
    return partes.length === 0 ? null : `«${partes.join(' · ')}»`
  }

  function motivoDe(i: number): string | null {
    const m = motivoPrincipalLista(motivosVigentes(estado, i))
    return m === null ? null : textoMotivoLista(m, esPesablePorPack(estado, i))
  }

  /** «Otro proveedor» es del producto cruzado: si la persona eligió otro producto, no corresponde. */
  function otraDe(i: number) {
    const l = estado.lineas[i]!
    if (l.productoElegido && l.producto?.id !== l.leida.producto?.id) return null
    return l.leida.mejorOtraCotizacion
  }

  function vieneEn(i: number): string {
    const l = estado.lineas[i]!
    if (l.producto?.tipo === 'PESABLE') return 'Por kilo'
    const n = l.unidadesPorPack ?? l.leida.unidadPack
    return n !== null && n > 1 ? `Pack de ${n}` : 'Unidad'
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
  </div>

  <div class="shrink-0">
    <Aviso
      tipo="info"
      titulo="Se leyeron {estado.lineas.length} {estado.lineas.length === 1 ? 'producto' : 'productos'}: {seguras} {seguras === 1 ? 'seguro' : 'seguros'}, {paraRevisar} para revisar y {sinProducto} que no tenés."
      testid="lista-resumen"
    />
  </div>

  <div role="grid" aria-label="Renglones de la lista" data-testid="revision-lista" class="max-h-[65vh] shrink-0 overflow-auto rounded-control border border-linea text-control">
    <div role="row" class="sticky top-0 z-1 grid h-6.5 min-w-[38rem] items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white {COLUMNAS}">
      <span role="columnheader"><span class="sr-only">Incluir</span></span>
      <span role="columnheader" class="truncate">Dice la lista</span>
      <span role="columnheader" class="truncate">Producto</span>
      <span role="columnheader" class="truncate">Viene en</span>
      <span role="columnheader" class="truncate text-right">Precio</span>
      <span role="columnheader" class="truncate text-right">Por unidad</span>
      <span role="columnheader"><span class="sr-only">Lectura</span></span>
      <span role="columnheader"><span class="sr-only">Editar</span></span>
    </div>
    {#each estado.lineas as l, i (l.leida.indice)}
      {@const fila = estadoFila(estado, i)}
      {@const motivo = motivoDe(i)}
      {@const unitario = costoUnitario(l)}
      {@const rev = revisionVigente(estado, i)}
      {@const otra = otraDe(i)}
      {@const tipo = l.producto?.tipo ?? 'NORMAL'}
      {@const lectura = lecturaDe(i)}
      {@const si = i === elegida}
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
        class="grid min-h-10.5 min-w-[38rem] items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0 {COLUMNAS} {si ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]' : ''}"
      >
        <span role="gridcell">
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
        <span role="gridcell" class="flex min-w-0 flex-col" data-testid="lista-leido">
          <span class="break-words">{l.leida.descripcion}</span>
          {#if (l.leida.codigoProveedor ?? '') !== ''}
            <span class="text-minimo font-normal text-tinta-suave" data-testid="lista-codigo">{l.leida.codigoProveedor}</span>
          {/if}
        </span>
        <span role="gridcell" class="flex min-w-0 flex-col items-start gap-0.5">
          {#if l.producto === null}
            <Boton tamano="renglon" data-testid="lista-elegir-producto" onclick={() => alElegir(i)}>Elegir el producto</Boton>
          {:else if si && fila !== 'buena'}
            <Boton tamano="renglon" class="max-w-full" data-testid="lista-cambiar-producto" title="Cambiar el producto" onclick={() => alElegir(i)}>
              <span class="truncate" data-testid="lista-producto">{l.producto.nombre}</span><Icono nombre="abajo" tamano={14} />
            </Boton>
          {:else}
            <span class="max-w-full break-words" data-testid="lista-producto">{l.producto.nombre}</span>
          {/if}
          <span class="text-minimo font-normal text-tinta-suave" data-testid="lista-otro">
            {#if otra !== null}
              Otro: {textoPorUnidad(otra.costoUnitarioCentavos, tipo)} · <span data-testid="lista-otro-quien">{textoOtroProveedor(otra.proveedorNombre, otra.vigenciaDesde, hoy)}</span>
            {/if}
          </span>
        </span>
        <span role="gridcell">{vieneEn(i)}</span>
        <span role="gridcell" class="flex min-w-0 flex-col text-right">
          <span class="whitespace-nowrap" data-testid="lista-precio">{l.precioCostoCentavos === null ? '—' : formatearPantalla(l.precioCostoCentavos)}</span>
          {#if textoLeidoPrecio(i) !== null}
            <span class="text-minimo font-normal text-tinta-suave" data-testid="lista-precio-texto">{textoLeidoPrecio(i)}</span>
          {/if}
        </span>
        <span role="gridcell" class="flex min-w-0 flex-col text-right">
          <span class="font-bold whitespace-nowrap" data-testid="lista-por-unidad">{unitario === null ? '—' : textoPorUnidad(unitario, tipo)}</span>
          {#if rev !== null}
            <span class="text-minimo font-normal text-tinta-suave" data-testid="lista-actual">{textoActual(rev.costoVigenteCentavos, tipo)}</span>
          {/if}
        </span>
        <span role="gridcell" class="flex min-w-0 flex-col items-start">
          <Estado tono={lectura.tono} texto={lectura.texto} />
          {#if motivo !== null}<span id="lista-motivo-{i}" class="text-minimo font-normal text-tinta-suave" data-testid="lista-motivo">{motivo}</span>{/if}
        </span>
        <span role="gridcell" class="flex justify-end">
          <Boton variante="fantasma" tamano="renglon" data-testid="lista-editar" onclick={() => alEditar(i)}>Editar</Boton>
        </span>
      </div>
    {/each}
  </div>

  <p class="m-0 flex shrink-0 flex-wrap items-baseline justify-between gap-x-3 text-detalle text-tinta-suave">
    <span data-testid="guardar-frase">Guardar las cotizaciones no cambia tus costos ni tus precios.</span>
    <span>
      <span data-testid="lista-tildadas">{textoTildadas(contarTildadas(estado), estado.lineas.length)}</span> ·
      <span data-testid="lista-restantes">{textoRestantes(lecturasRestantes)}</span>
    </span>
  </p>
</Panel>
