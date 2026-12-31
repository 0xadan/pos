<script lang="ts">
  // Mapa de productos (I-Mapa-de-productos; RF-22, RN-26, HU-12): tres tarjetas y los cuatro grupos con sus productos más
  // vendidos; «Ver los N» abre la tabla del grupo. `SIN_CLASIFICAR` no se muestra.
  import { formatearPantalla } from '../../lib/dinero'
  import { datoMapa, filasGrupo, gruposMapa, MENSAJE_ERROR_RENTABILIDAD, MENSAJE_VACIO_GRUPO, type EstadoMapa, type GrupoMapa } from '../../lib/rentabilidad'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Icono from '../base/Icono.svelte'
  import { moverEnFila } from '../../teclado/flechas'
  import Panel from '../base/Panel.svelte'
  import Tarjeta from '../control/Tarjeta.svelte'
  import { MARCO_TABLA, TABLA, TD, TH, TR } from '../control/tabla'
  import AvisosRentabilidad from './AvisosRentabilidad.svelte'
  import CeldaImporte from './CeldaImporte.svelte'
  import Cargando from '../base/Cargando.svelte'

  interface Props {
    estado: EstadoMapa
    /** null: los cuatro grupos; si no, la tabla de ese grupo. */
    grupo: GrupoMapa | null
    onGrupo: (g: GrupoMapa | null) => void
    onReintentar: () => void
    onCargarComisiones: () => void
    /** Control de stock global (RF-19, RN-05): apagado, no hay plata parada. */
    controlStock?: boolean
  }
  let { estado, grupo, onGrupo, onReintentar, onCargarComisiones, controlStock = false }: Props = $props()

  /** Cuántos productos muestra cada grupo. */
  const TOPE = 4
  const TONOS = { listo: 'text-listo', info: 'text-azul', atencion: 'text-atencion', error: 'text-error' }
  const ICONOS_TONO = { listo: 'listo', info: 'info', atencion: 'atencion', error: 'atencion' } as const

  const mapa = $derived(estado.tipo === 'listo' ? estado.mapa : null)
  const grupos = $derived(gruposMapa(mapa?.productos ?? []))
  const filas = $derived(mapa === null || grupo === null ? [] : filasGrupo(mapa.productos, grupo))
  const clasificados = $derived((mapa?.productos ?? []).filter((p) => p.categoria !== 'SIN_CLASIFICAR').length)

  // «Plata parada» (RF-22, RN-17): solo con control de stock y si algún inmovilizado trae importe.
  const parados = $derived((mapa?.productos ?? []).filter((p) => p.categoria === 'INMOVILIZADO'))
  const conCapital = $derived(controlStock && parados.some((p) => p.capitalParadoCentavos !== null))
  const plata = $derived(parados.reduce((s, p) => s + (p.capitalParadoCentavos ?? 0), 0))
  const columnaCapital = $derived(conCapital && grupo === 'INMOVILIZADO' && filas.some((f) => f.capital !== null))
  const estrellas = $derived(grupos.find((g) => g.id === 'ESTRELLA')?.cantidad ?? 0)

</script>

{#if estado.tipo === 'error' || estado.tipo === 'fecha'}
  <Aviso
    tipo="error"
    rol="alert"
    titulo={estado.tipo === 'fecha' ? estado.mensaje : MENSAJE_ERROR_RENTABILIDAD}
    testid="mapa-error"
    accion={{ texto: 'Reintentar', onclick: onReintentar, testid: 'mapa-error-reintentar' }}
  />
{:else}
  <div class="grid shrink-0 grid-cols-3 gap-3">
    <Tarjeta rotulo="Productos con ventas o stock" valor={mapa ? String(clasificados) : '—'} testid="mapa-tarjeta-productos" />
    <Tarjeta rotulo="Plata parada en productos que no se mueven" valor={mapa && conCapital ? formatearPantalla(plata) : '—'} testid="mapa-tarjeta-parada">
      {#if mapa}
        <span class="inline-flex items-center gap-1 text-detalle font-semibold {parados.length === 0 ? 'text-tinta-suave' : 'text-atencion'}">{#if parados.length > 0}<Icono nombre="atencion" tamano={13} />{/if}{parados.length} {parados.length === 1 ? 'producto' : 'productos'}</span>
      {/if}
    </Tarjeta>
    <Tarjeta rotulo="Estrellas" valor={mapa ? String(estrellas) : '—'} testid="mapa-tarjeta-estrellas">
      {#if mapa && clasificados > 0}
        <span class="inline-flex items-center gap-1 text-detalle font-semibold text-listo"><Icono nombre="listo" tamano={13} />{Math.round((estrellas * 100) / clasificados)} %</span>
      {/if}
    </Tarjeta>
  </div>

  {#if mapa !== null && mapa.avisos.length > 0}
    <AvisosRentabilidad avisos={mapa.avisos} {onCargarComisiones} />
  {/if}

  {#if mapa === null}
    <Cargando texto="Cargando informe…" class="py-6 text-center" data-testid="mapa-cargando" />
  {:else if grupo === null}
    <div class="grid min-h-0 flex-1 grid-cols-1 gap-3 md:grid-cols-2 md:grid-rows-2" role="group" aria-label="Grupos del mapa">
      {#each grupos as g (g.id)}
        {@const lista = filasGrupo(mapa.productos, g.id)}
        <Panel titulo="{g.nombre} · {g.cantidad}" testid="mapa-panel-{g.id}" claseCuerpo="flex min-h-0 flex-col items-start gap-1 overflow-y-auto p-3">
          {#snippet acciones()}
            <!-- Un grupo vacío no pide hacer nada: en gris. -->
            <span class="inline-flex items-center gap-1 text-control font-semibold {lista.length === 0 ? 'text-tinta-suave' : TONOS[g.accion.tono]}"><Icono nombre={ICONOS_TONO[g.accion.tono]} tamano={14} />{g.accion.texto}</span>
          {/snippet}
          <p class="m-0 text-detalle text-tinta-suave">
            {g.frases[0]} {g.frases[1]}{g.id === 'INMOVILIZADO' ? ` Plata parada: ${conCapital ? formatearPantalla(plata) : '—'}.` : ''}
          </p>
          {#if lista.length === 0}
            <p class="m-0 py-3 text-tinta-suave">{MENSAJE_VACIO_GRUPO}</p>
          {/if}
          {#each lista.slice(0, TOPE) as f (`${f.indice}-${f.id}`)}
            {@const p = mapa.productos.find((x) => x.productoId === f.id)}
            <div class="flex h-9 w-full shrink-0 items-center gap-2.5 border-b border-linea-renglon text-texto">
              <span class="min-w-0 flex-1 truncate" title={f.nombre}>{f.nombre}</span>
              <span class="text-detalle whitespace-nowrap text-tinta-suave">{p ? datoMapa(p, g.id) : ''}
              </span>
            </div>
          {/each}
          {#if lista.length > 0}
            <Boton tamano="encabezado" class="mt-1" data-testid="mapa-grupo-{g.id}" onclick={() => onGrupo(g.id)}>{g.cantidad === 1 ? 'Ver 1' : `Ver los ${g.cantidad}`}</Boton>
          {/if}
        </Panel>
      {/each}
    </div>
  {:else}
    <Panel titulo="Productos del grupo" class="min-h-80 flex-1" testid="mapa-tabla" claseCuerpo="flex min-h-0 flex-col gap-2.5 p-3">
      <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
      <div class="flex flex-wrap items-center gap-2" role="group" aria-label="Grupo" onkeydown={(ev) => moverEnFila(ev, 'button[aria-pressed]')}>
        <Boton tamano="chico" data-testid="mapa-volver" onclick={() => onGrupo(null)}>Volver al mapa</Boton>
        {#each grupos as g (g.id)}
          <button
            type="button"
            aria-pressed={g.id === grupo}
            data-testid="mapa-grupo-{g.id}"
            class="h-6.5 cursor-pointer rounded-full border px-2.25 text-detalle font-semibold {g.id === grupo ? 'border-azul bg-azul text-white' : 'border-borde-control bg-superficie'}"
            onclick={() => onGrupo(g.id)}>{g.nombre} · {g.cantidad}</button
          >
        {/each}
      </div>
      {#if filas.length === 0}
        <EstadoVacio titulo={MENSAJE_VACIO_GRUPO} testid="mapa-vacio" />
      {:else}
        <div class={MARCO_TABLA}>
          <table class={TABLA} aria-label="Productos del grupo">
            <thead class="sobre-azul">
              <tr>
                <th scope="col" class={TH}>Producto</th>
                <th scope="col" class="{TH} w-20 text-right">Tickets</th>
                <th scope="col" class="{TH} w-28 text-right">Vendido</th>
                <th scope="col" class="{TH} w-28 text-right">Ganancia</th>
                <th scope="col" class="{TH} w-24 text-right">Margen</th>
                {#if columnaCapital}<th scope="col" class="{TH} w-32 text-right">Capital parado</th>{/if}
              </tr>
            </thead>
            <tbody>
              {#each filas as f (`${f.indice}-${f.id}`)}
                <tr class={TR} data-testid="mapa-fila" data-producto-id={f.id}>
                  <td class={TD} title={f.nombre}>{f.nombre}</td>
                  <td class="{TD} text-right" data-testid="mapa-celda-tickets">{f.tickets}</td>
                  <td class="{TD} text-right" data-testid="mapa-celda-vendido">{f.vendido}</td>
                  <td class="{TD} text-right font-bold" data-testid="mapa-celda-neta"><CeldaImporte celda={f.neta} /></td>
                  <td class="{TD} text-right" data-testid="mapa-celda-margen">{f.margen}</td>
                  {#if columnaCapital}
                    <td class="{TD} text-right" data-testid="mapa-celda-capital">{#if f.capital === null}—{:else}<CeldaImporte celda={f.capital} />{/if}</td>
                  {/if}
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    </Panel>
  {/if}
{/if}
