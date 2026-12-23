<script lang="ts">
  // Revisión de la lista leída (RF-17, CU-03, CP-17, CP-54, RN-24; dibujos Almacén ListaRevision, ListaMotivos,
  // ListaDescartadas y ListaYaCargada). Tabla como la de la boleta, sin cantidad ni total: Leído, Producto, Precio de
  // lista (con el texto leído), Por unidad (con «Actual $…») y Otro proveedor. Las dudosas van en ámbar con su motivo
  // y sin tildar; las bloqueadas, con la casilla punteada. Todo lo leído por la IA es texto (RN-24): sin HTML.
  // Plan T-PC6-01, tanda 4.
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
  import AvisoGestion from '../gestion/AvisoGestion.svelte'

  interface Props {
    estado: EstadoLista
    descartadas: number
    /** El archivo ya se guardó como lista (`ya_cargada`): aviso sin botón (no hay historial de cargas). */
    yaCargada: boolean
    lecturasRestantes: number
    /** Hoy (AAAA-MM-DD) para la fecha de «Otro proveedor». */
    hoy: string
    alElegir: (i: number) => void
    alEditar: (i: number) => void
  }
  let { estado, descartadas, yaCargada, lecturasRestantes, hoy, alElegir, alEditar }: Props = $props()

  let verDescartadas = $state(true)
  let verYaCargada = $state(true)

  // Dibujo ListaRevision: 24 · 1fr · 1,3fr · 124 · 120 · 166 · 76, separación 12, relleno 5 × 18.
  const COLUMNAS = 'grid-cols-[1.5em_minmax(0,1fr)_minmax(0,1.3fr)_8.5em_7.5em_11em_4.75em]'
  const BOTON_FILA = 'boton-fila shrink-0 whitespace-nowrap'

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
</script>

{#if verYaCargada && yaCargada}
  <AvisoGestion tono="aviso" texto="Esta lista ya se guardó." testid="lista-ya-cargada" onCerrar={() => (verYaCargada = false)} />
{/if}
{#if verDescartadas && descartadas > 0}
  <AvisoGestion tono="aviso" texto={textoDescartadas(descartadas)} testid="lista-descartadas" onCerrar={() => (verDescartadas = false)} />
{/if}

<div role="table" aria-label="Renglones de la lista" data-testid="revision-lista" class="flex min-h-0 flex-1 flex-col overflow-auto rounded-[0.75em] border border-borde bg-superficie">
  <div role="rowgroup" class="sticky top-0 z-[1]">
    <div role="row" class="grid {COLUMNAS} gap-[0.75em] border-b border-borde bg-suave px-[1.125em] py-[0.75em] leading-[normal]">
      {#each [{ t: '' }, { t: 'En la lista' }, { t: 'Producto' }, { t: 'Precio de lista', d: true }, { t: 'Por unidad', d: true }, { t: 'Otro proveedor', d: true }, { t: '' }] as c, k (k)}
        <span role="columnheader" class="celda-gestion overflow-visible whitespace-nowrap text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase {c.d ? 'text-right' : ''}">{c.t}</span>
      {/each}
    </div>
  </div>
  <div role="rowgroup" class="flex flex-1 flex-col">
    {#each estado.lineas as l, i (l.leida.indice)}
      {@const fila = estadoFila(estado, i)}
      {@const motivo = motivoDe(i)}
      {@const unitario = costoUnitario(l)}
      {@const rev = revisionVigente(estado, i)}
      {@const otra = otraDe(i)}
      {@const tipo = l.producto?.tipo ?? 'NORMAL'}
      <div
        role="row"
        data-testid="lista-linea"
        data-estado={fila}
        data-tildada={l.tildada ? 'si' : 'no'}
        class="grid {COLUMNAS} min-h-[3.5em] items-center gap-[0.75em] border-b px-[1.125em] py-[0.3125em] leading-[normal] {fila === 'buena' ? 'border-superficie-2' : 'border-aviso-halo bg-aviso-fondo'}"
      >
        <span role="cell">
          <label class="flex size-[2.75em] cursor-pointer items-center justify-center">
            <input
              type="checkbox"
              class="m-0 size-[1.5em] accent-tinta {fila === 'bloqueada' ? 'appearance-none rounded-[0.25em] border border-dashed border-punto-vacio bg-superficie-2' : 'disabled:appearance-none disabled:rounded-[0.25em] disabled:border disabled:border-tinta disabled:bg-white'}"
              aria-label={fila === 'bloqueada' ? 'No se puede incluir' : 'Incluir'}
              aria-describedby={fila === 'bloqueada' && motivo !== null ? `lista-motivo-${i}` : undefined}
              data-testid="lista-tildar"
              checked={l.tildada}
              disabled={!puedeTildar(estado, i)}
              onchange={(ev) => tildar(estado, i, ev.currentTarget.checked)}
            />
          </label>
        </span>
        <span role="cell" class="flex min-w-0 flex-col text-left tabular-nums" data-testid="lista-leido">
          <span class="truncate">{l.leida.descripcion}</span>
          {#if l.leida.codigoProveedor !== null && l.leida.codigoProveedor !== ''}
            <span class="truncate text-[0.875em] text-tinta-2" data-testid="lista-codigo">{l.leida.codigoProveedor}</span>
          {/if}
        </span>
        <span role="cell" class="flex min-w-0 flex-col gap-[0.1875em]">
          {#if l.producto !== null}
            <span class="truncate font-semibold" data-testid="lista-producto">{l.producto.nombre}</span>
          {:else}
            <span class="flex items-center gap-[0.625em]">
              <button type="button" class={BOTON_FILA} data-testid="lista-elegir-producto" onclick={() => alElegir(i)}>Elegir producto</button>
              {#if motivo !== null}
                <span id="lista-motivo-{i}" class="text-[0.875em] leading-[1.25] font-bold text-aviso-texto" data-testid="lista-motivo">! {motivo}</span>
              {/if}
            </span>
          {/if}
          {#if motivo !== null && l.producto !== null}
            <span id="lista-motivo-{i}" class="text-[0.875em] font-bold whitespace-nowrap text-aviso-texto" data-testid="lista-motivo">! {motivo}</span>
          {/if}
        </span>
        <span role="cell" class="flex min-w-0 flex-col text-right tabular-nums">
          <span class="truncate" data-testid="lista-precio">{l.precioCostoCentavos === null ? '—' : formatearPantalla(l.precioCostoCentavos)}</span>
          {#if textoLeidoPrecio(i) !== null}
            <span class="text-[0.875em] whitespace-nowrap text-tinta-2" data-testid="lista-precio-texto">{textoLeidoPrecio(i)}</span>
          {/if}
        </span>
        <span role="cell" class="flex min-w-0 flex-col text-right tabular-nums">
          <span class="truncate" data-testid="lista-por-unidad">{unitario === null ? '—' : textoPorUnidad(unitario, tipo)}</span>
          {#if rev !== null}
            <span class="truncate text-[0.875em] text-tinta-2" data-testid="lista-actual">{textoActual(rev.costoVigenteCentavos, tipo)}</span>
          {/if}
        </span>
        <span role="cell" class="flex min-w-0 flex-col text-right tabular-nums" data-testid="lista-otro">
          {#if otra !== null}
            <span class="truncate">{textoPorUnidad(otra.costoUnitarioCentavos, tipo)}</span>
            <span class="text-[0.875em] whitespace-nowrap text-tinta-2" data-testid="lista-otro-quien">{textoOtroProveedor(otra.proveedorNombre, otra.vigenciaDesde, hoy)}</span>
          {:else}
            <span>—</span>
          {/if}
        </span>
        <span role="cell" class="flex justify-end">
          <button type="button" class={BOTON_FILA} data-testid="lista-editar" onclick={() => alEditar(i)}>Editar</button>
        </span>
      </div>
    {/each}
  </div>
</div>

<div class="flex shrink-0 items-center px-[0.125em] py-[0.25em] leading-[normal] text-tinta-2">
  <span class="flex flex-1 items-baseline justify-between gap-[1em] tabular-nums">
    <span data-testid="lista-tildadas">{textoTildadas(contarTildadas(estado), estado.lineas.length)}</span>
    <span class="text-[0.875em] text-tinta-2" data-testid="lista-restantes">{textoRestantes(lecturasRestantes)}</span>
  </span>
</div>
