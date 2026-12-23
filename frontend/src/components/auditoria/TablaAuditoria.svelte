<script lang="ts">
  // Tabla de Auditoría (T-PC6-06, decisiones 3, 4 y 7; artboards Auditoria, AuditoriaDetalle, AuditoriaVerMas y
  // AuditoriaVacia): Fecha · Acción · Usuario · Autorizó · Dónde · «Detalle». Cada fila se despliega debajo
  // (fila en `seleccion`, bloque en `suave`), varias a la vez; sin detalle el botón queda apagado. El detalle es
  // dato libre del backend: siempre texto. «Ver más» al final mientras haya otra página.
  import type { FilaAuditoria } from '../../lib/auditoriaVista'
  import { MENSAJE_SIN_COINCIDENCIAS_AUDITORIA, MENSAJE_VACIO_AUDITORIA } from '../../lib/auditoriaVista'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'

  interface Props {
    filas: readonly FilaAuditoria[]
    hayMas: boolean
    cargandoMas?: boolean
    /** Error de «Ver más»: no borra lo ya cargado. */
    errorMas?: string
    onVerMas: () => void
    /** Hay una acción o un usuario elegidos: el vacío dice que nada coincide, no que no hay acciones. */
    conFiltro?: boolean
    /** Filas desplegadas de entrada (solo en pruebas de render). */
    abiertasInicial?: readonly number[]
  }
  let { filas, hayMas, cargandoMas = false, errorMas = '', onVerMas, conFiltro = false, abiertasInicial = [] }: Props = $props()

  const COLUMNAS = 'grid-cols-[7em_minmax(0,1fr)_8.125em_8.125em_8.75em_7.375em]'
  const ENCABEZADOS = [{ texto: 'Fecha' }, { texto: 'Acción' }, { texto: 'Usuario' }, { texto: 'Autorizó' }, { texto: 'Dónde' }, { texto: '' }]
  const CELDA = 'overflow-hidden text-ellipsis whitespace-nowrap tabular-nums'

  // svelte-ignore state_referenced_locally
  let abiertas = $state<Record<number, boolean>>(Object.fromEntries(abiertasInicial.map((id) => [id, true])))
  const alternar = (id: number): void => {
    abiertas[id] = !abiertas[id]
  }
</script>

<TablaGestion columnas={COLUMNAS} encabezados={ENCABEZADOS} etiqueta="Auditoría" testid="auditoria-tabla" vacia={filas.length === 0}>
  {#snippet vacio()}
    <div aria-live="polite" class="flex flex-1 flex-col">
      {#if conFiltro}
        <EstadoVacio texto={MENSAJE_SIN_COINCIDENCIAS_AUDITORIA} ayuda="Probá con otra acción u otro usuario." icono="lupa" testid="auditoria-vacia" />
      {:else}
        <EstadoVacio texto={MENSAJE_VACIO_AUDITORIA} icono="check" testid="auditoria-vacia" />
      {/if}
    </div>
  {/snippet}
  {#each filas as f (f.id)}
    {@const abierta = abiertas[f.id] === true && f.detalle.length > 0}
    <div
      role="row"
      data-testid="auditoria-fila-{f.id}"
      class="g-fila grid {COLUMNAS} min-h-[3.5625em] items-center gap-[1em] border-b border-superficie-2 px-[1.125em] leading-[normal] {abierta ? 'bg-seleccion' : ''}"
    >
      <span role="cell" class={CELDA}>{f.fecha}</span>
      <span role="cell" class="{CELDA} font-semibold">{f.accion}</span>
      <span role="cell" class={CELDA}>{f.usuario}</span>
      <span role="cell" class={CELDA}>{f.autorizo}</span>
      <span role="cell" class={CELDA}>{f.dispositivo}</span>
      <span role="cell" class="justify-self-end">
        <button
          type="button"
          class="boton-fila"
          disabled={f.detalle.length === 0}
          aria-expanded={abierta}
          aria-controls="auditoria-detalle-{f.id}"
          data-testid="auditoria-detalle-boton-{f.id}"
          onclick={() => alternar(f.id)}
        >
          Detalle
          <svg class="size-[1.1429em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
            >{#if abierta}<path d="m6 15 6-6 6 6"></path>{:else}<path d="m6 9 6 6 6-6"></path>{/if}</svg
          >
        </button>
      </span>
    </div>
    {#if abierta}
      <div
        id="auditoria-detalle-{f.id}"
        role="row"
        data-testid="auditoria-detalle-{f.id}"
        class="grid grid-cols-6 gap-x-[1.5em] gap-y-[0.75em] border-b border-superficie-2 bg-suave px-[1.125em] pt-[0.875em] pb-[1em] leading-[normal]"
      >
        {#each f.detalle as d (d.clave)}
          <div role="cell" class="flex min-w-0 flex-col gap-[0.125em] {d.ancho ? 'col-span-full' : ''}">
            <span class="text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">{d.rotulo}</span>
            {#each d.lineas as l, i (i)}
              <span class="tabular-nums [overflow-wrap:anywhere]">{l}</span>
            {/each}
          </div>
        {/each}
      </div>
    {/if}
  {/each}
  {#if hayMas}
    <div class="flex flex-none flex-col items-center gap-[0.5em] px-[1.125em] py-[0.75em]">
      {#if errorMas}<div role="alert" class="text-[0.875em] font-semibold text-error">✕ {errorMas}</div>{/if}
      <button
        type="button"
        class="h-[3.2em] rounded-[0.6667em] border border-borde bg-superficie px-[1.6em] text-[0.9375em] font-semibold text-tinta hover:bg-fondo disabled:opacity-60"
        disabled={cargandoMas}
        data-testid="auditoria-ver-mas"
        onclick={onVerMas}>{cargandoMas ? 'Cargando…' : 'Ver más'}</button
      >
    </div>
  {/if}
</TablaGestion>
