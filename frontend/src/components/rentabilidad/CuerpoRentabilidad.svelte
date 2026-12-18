<script lang="ts">
  // Cuerpo de Rentabilidad (RF-22, RN-26, HU-12; T-PC5-06): las cuatro tarjetas (la neta primero), la caja ámbar de
  // avisos y la tabla por producto o por rubro con su barra y la franja «Otras comisiones» al pie. Solo presentación:
  // la carga vive en ModalRentabilidad.svelte y lib/rentabilidad.ts. Medidas de los dibujos RentabilidadAvisos,
  // RentabilidadRubro, RentabilidadVacia, RentabilidadFecha y RentabilidadError (px ÷ 16), sin style (CSP).
  import { ANCHOS_BARRA } from '../../lib/barras'
  import {
    filasProductos,
    filasRubros,
    MENSAJE_VACIO_RENTABILIDAD,
    otrasComisiones,
    tarjetasRentabilidad,
    type EstadoRentabilidad,
  } from '../../lib/rentabilidad'
  import AvisosRentabilidad from './AvisosRentabilidad.svelte'
  import CeldaImporte from './CeldaImporte.svelte'
  import PanelErrorRentabilidad from './PanelErrorRentabilidad.svelte'

  interface Props {
    estado: EstadoRentabilidad
    vista: 'producto' | 'rubro'
    onReintentar: () => void
    onCargarComisiones: () => void
  }
  let { estado, vista, onReintentar, onCargarComisiones }: Props = $props()

  const informe = $derived(estado.tipo === 'listo' ? estado.informe : null)
  const filas = $derived(informe === null ? [] : vista === 'producto' ? filasProductos(informe) : filasRubros(informe))
  const vacio = $derived(informe !== null && filas.length === 0)
  const tarjetas = $derived(tarjetasRentabilidad(informe))
  const otras = $derived(informe !== null && !vacio ? otrasComisiones(informe.comisionesAparte) : [])
  // La neta va en fondo oscuro con datos o con error de fecha; suave en el vacío, el error y la carga.
  const netaOscura = $derived((informe !== null && !vacio) || estado.tipo === 'fecha')

  // Columnas de los dibujos (px ÷ 16): 1fr·104·116·124·116·116 por producto y 1fr·140·140·130·140 por rubro.
  const GRILLA_PRODUCTO = 'grid-cols-[minmax(0,1fr)_6.5em_7.25em_7.75em_7.25em_7.25em]'
  const GRILLA_RUBRO = 'grid-cols-[minmax(0,1fr)_8.75em_8.75em_8.125em_8.75em]'
  const grilla = $derived(vista === 'producto' ? GRILLA_PRODUCTO : GRILLA_RUBRO)
  const cabecera = $derived(
    vista === 'producto'
      ? ['Producto', 'Cantidad', 'Vendido', 'Ganancia', 'Comisión', 'Neta']
      : ['Rubro', 'Vendido', 'Ganancia', 'Comisión', 'Neta'],
  )
  const FILA = 'relative grid min-h-[3.8125em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em] pb-[0.5em]'
  const CELDA = 'truncate tabular-nums text-right'
</script>

<div class="grid shrink-0 grid-cols-4 gap-[0.75em]">
  {#each tarjetas as t (t.id)}
    <div
      class="rounded-[0.75em] px-[1em] py-[0.75em] leading-[normal] {t.id === 'neta' && netaOscura ? 'bg-marca text-white' : 'bg-fondo'}"
      data-testid="rent-tarjeta-{t.id}"
      data-tono={t.id === 'neta' ? (netaOscura ? 'oscuro' : 'suave') : 'suave'}
    >
      <p class="text-[0.875em] {t.id === 'neta' && netaOscura ? 'text-marca-claro' : 'text-tinta-2'}">{t.rotulo}</p>
      <p class="text-[1.75em] font-extrabold tabular-nums" data-testid="rent-tarjeta-{t.id}-cifra">{t.cifra}</p>
    </div>
  {/each}
</div>

{#if informe !== null && informe.avisos.length > 0}
  <AvisosRentabilidad avisos={informe.avisos} {onCargarComisiones} />
{/if}

{#if estado.tipo === 'error'}
  <PanelErrorRentabilidad {onReintentar} />
{:else}
  <div
    class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-[0.75em] border border-borde"
    role="tabpanel"
    aria-label={vista === 'producto' ? 'Por producto' : 'Por rubro'}
    data-testid="rent-tabla"
  >
    <div class="grid shrink-0 {grilla} gap-[0.75em] border-b border-borde bg-suave px-[0.875em] py-[0.625em]" data-testid="rent-cabecera">
      {#each cabecera as c, i (c)}
        <span class="truncate text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase {i === 0 ? 'text-left' : 'text-right'}">{c}</span>
      {/each}
    </div>
    {#if vacio}
      <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5556em] text-[1.125em] text-tinta-2" data-testid="rent-vacio">
        <svg class="size-[1.5556em] text-tinta-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
          ><path d="M4 7h16M4 12h16M4 17h16" /></svg
        >
        {MENSAJE_VACIO_RENTABILIDAD}
      </div>
    {:else if informe === null}
      {#if estado.tipo !== 'fecha'}
        <p class="px-[1em] py-[1.5em] text-center text-tinta-2" data-testid="rent-cargando">
          {estado.tipo === 'incompleto' ? 'Completá las dos fechas.' : 'Cargando informe…'}
        </p>
      {:else}
        <div class="min-h-0 flex-1"></div>
      {/if}
    {:else}
      <div class="min-h-0 flex-1 overflow-y-auto">
        {#each filas as f (`${f.indice}-${f.id}`)}
          <div
            class="{FILA} {grilla}"
            data-testid="rent-fila"
            data-producto-id={vista === 'producto' && f.id !== null ? f.id : undefined}
            data-rubro-id={vista === 'rubro' && f.id !== null ? f.id : undefined}
          >
            <span class="truncate text-left font-semibold tabular-nums" title={f.nombre} data-testid="rent-celda-nombre">{f.nombre}</span>
            {#if vista === 'producto'}
              <span class={CELDA} data-testid="rent-celda-cantidad">{f.cantidad}</span>
            {/if}
            <span class={CELDA} data-testid="rent-celda-vendido">{f.vendido}</span>
            <span class={CELDA} data-testid="rent-celda-ganancia"><CeldaImporte celda={f.ganancia} /></span>
            <span class={CELDA} data-testid="rent-celda-comision"><CeldaImporte celda={f.comision} /></span>
            <span class="{CELDA} font-bold" data-testid="rent-celda-neta">{f.neta}</span>
            <i aria-hidden="true" class="absolute right-[0.875em] bottom-[0.1875em] left-[0.875em] h-[0.3125em] rounded-[0.5625em] bg-fondo">
              <i class="block h-full rounded-[0.5625em] bg-cobrar {ANCHOS_BARRA[f.paso]}" data-testid="rent-barra"></i>
            </i>
          </div>
        {/each}
      </div>
      {#if otras.length > 0}
        <div
          class="flex min-h-[2.8125em] shrink-0 items-center gap-[1em] border-t border-borde bg-suave px-[0.875em] text-[0.9375em]"
          data-testid="rent-otras-comisiones"
        >
          <span class="text-[0.8667em] font-bold tracking-[0.04em] text-tinta-2 uppercase">Otras comisiones</span>
          {#each otras as o (o.id)}
            <span class="tabular-nums" data-testid="rent-otra-{o.id}">{o.rotulo} <b>{o.texto}</b></span>
          {/each}
        </div>
      {/if}
    {/if}
  </div>
{/if}
