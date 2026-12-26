<script lang="ts">
  // Tabla de Auditoría (I-Auditoria; T-PC6-06): Cuándo · Qué se hizo · Quién · Autorizó · Dónde · Detalle. El detalle va
  // en un renglón que se despliega debajo (varios a la vez); sin detalle, «—». Es dato libre del backend: siempre texto.
  // «Ver más registros» al pie mientras haya otra página.
  import { MENSAJE_SIN_COINCIDENCIAS_AUDITORIA, MENSAJE_VACIO_AUDITORIA, resumenDetalle, SIN_DATO, type FilaAuditoria } from '../../lib/auditoriaVista'
  import Boton from '../base/Boton.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import { MARCO_TABLA, TABLA, TD, TH, TR } from '../control/tabla'

  interface Props {
    filas: readonly FilaAuditoria[]
    hayMas: boolean
    cargandoMas?: boolean
    /** Error de «Ver más»: no borra lo ya cargado. */
    errorMas?: string
    onVerMas: () => void
    /** Hay algún filtro puesto: el vacío dice que nada coincide, no que no hay acciones. */
    conFiltro?: boolean
    /** Filas desplegadas de entrada (solo en pruebas de render). */
    abiertasInicial?: readonly number[]
    /** Cuántos registros hay en total con esos filtros (null: el backend todavía no lo manda). */
    total?: number | null
  }
  let { filas, hayMas, cargandoMas = false, errorMas = '', onVerMas, conFiltro = false, abiertasInicial = [], total = null }: Props = $props()

  // svelte-ignore state_referenced_locally
  let abiertas = $state<Record<number, boolean>>(Object.fromEntries(abiertasInicial.map((id) => [id, true])))
  const alternar = (id: number): void => {
    abiertas[id] = !abiertas[id]
  }
</script>

<div class={MARCO_TABLA} data-testid="auditoria-tabla">
  <table class={TABLA} aria-label="Auditoría">
    <thead class="sobre-azul">
      <tr>
        <th scope="col" class="{TH} w-27 2xl:w-30">Cuándo</th>
        <th scope="col" class="{TH} w-65">Qué se hizo</th>
        <th scope="col" class="{TH} w-22.5">Quién</th>
        <th scope="col" class="{TH} w-25">Autorizó</th>
        <th scope="col" class="{TH} w-25">Dónde</th>
        <th scope="col" class={TH}>Detalle</th>
      </tr>
    </thead>
    <tbody>
      {#each filas as f (f.id)}
        {@const abierta = abiertas[f.id] === true && f.detalle.length > 0}
        <tr class="{TR} {abierta ? 'bg-azul-claro' : ''}" data-testid="auditoria-fila-{f.id}">
          <td class={TD} data-celda>{f.fecha}</td>
          <td class={TD} data-celda title={f.accion}>{f.accion}</td>
          <td class={TD} data-celda title={f.usuario}>{f.usuario}</td>
          <td class={TD} data-celda title={f.autorizo}>{f.autorizo}</td>
          <td class={TD} data-celda title={f.dispositivo}>{f.dispositivo}</td>
          <td class={TD} data-celda>
            {#if f.detalle.length === 0}
              <span data-testid="auditoria-sin-detalle">{SIN_DATO}</span>
            {:else}
              <button
                type="button"
                class="flex w-full min-w-0 cursor-pointer items-center gap-1.5 border-0 bg-transparent p-0 text-left"
                aria-expanded={abierta}
                aria-controls="auditoria-detalle-{f.id}"
                data-testid="auditoria-detalle-boton-{f.id}"
                onclick={() => alternar(f.id)}
              >
                <span class="min-w-0 flex-1 truncate">{f.resumen ?? resumenDetalle(f.detalle)}</span>
              </button>
            {/if}
          </td>
        </tr>
        {#if abierta}
          <tr id="auditoria-detalle-{f.id}" data-testid="auditoria-detalle-{f.id}" class="border-b border-linea-renglon bg-fondo">
            <td colspan="6" class="px-3 py-2.5">
              <div class="grid grid-cols-4 gap-x-5 gap-y-2">
                {#each f.detalle as d (d.clave)}
                  <div class="flex min-w-0 flex-col {d.ancho ? 'col-span-full' : ''}">
                    <span class="text-minimo font-bold text-tinta-suave">{d.rotulo}</span>
                    {#each d.lineas as l, i (i)}
                      <span class="[overflow-wrap:anywhere]">{l}</span>
                    {/each}
                  </div>
                {/each}
              </div>
            </td>
          </tr>
        {/if}
      {/each}
    </tbody>
  </table>
  {#if filas.length === 0}
    <div aria-live="polite">
      <EstadoVacio
        titulo={conFiltro ? MENSAJE_SIN_COINCIDENCIAS_AUDITORIA : MENSAJE_VACIO_AUDITORIA}
        texto={conFiltro ? 'Probá con otros filtros.' : 'Probá con otro período.'}
        testid="auditoria-vacia"
        class="border-0"
      />
    </div>
  {/if}
</div>
<div class="flex shrink-0 items-center gap-2.5">
  {#if hayMas}
    <Boton tamano="encabezado" disabled={cargandoMas} data-testid="auditoria-ver-mas" onclick={onVerMas}>{cargandoMas ? 'Cargando…' : 'Ver más registros'}</Boton>
  {/if}
  {#if errorMas}<span role="alert" class="text-control font-semibold text-error">{errorMas}</span>{/if}
  <span class="text-control text-tinta-suave" data-testid="auditoria-cuenta">Mostrando {filas.length} de {total ?? '—'}.</span>
</div>
