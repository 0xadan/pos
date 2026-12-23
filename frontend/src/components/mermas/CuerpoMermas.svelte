<script lang="ts">
  // Cuerpo de «Mermas y consumo» (RF-51, T-PC5-07): tres tarjetas y el recuadro con la tabla (Bajas o Por producto),
  // el vacío o el panel de error con «Reintentar». Solo presentación: la carga vive en ModalMermas.svelte y
  // lib/mermasVista.ts. Medidas de los dibujos Mermas* (px ÷ 16), sin style (CSP): sin barras de costo (lienzo 64be).
  import {
    filasBajas,
    filasPorProducto,
    MENSAJE_ERROR_MERMAS,
    MENSAJE_VACIO_MERMAS,
    sinBajas,
    tarjetasMermas,
    type EstadoMermas,
    type VistaMermas,
  } from '../../lib/mermasVista'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import Insignia from '../gestion/Insignia.svelte'

  interface Props {
    estado: EstadoMermas
    vista: VistaMermas
    /** Baja recién registrada: su fila va marcada. */
    destacadoId?: number | null
    onReintentar: () => void
  }
  let { estado, vista, destacadoId = null, onReintentar }: Props = $props()

  const resumen = $derived(estado.tipo === 'listo' ? estado.resumen : null)
  const tarjetas = $derived(tarjetasMermas(resumen))
  const bajas = $derived(resumen ? filasBajas(resumen, destacadoId) : [])
  const productos = $derived(resumen ? filasPorProducto(resumen) : [])
  const vacio = $derived(resumen !== null && sinBajas(resumen))

  // Columnas de los dibujos: 104·1fr·140·96·112·190·84 (Bajas) y 1fr·180·120·130 (Por producto), gap 12.
  const GRILLA_BAJAS = 'grid-cols-[5em_minmax(0,1fr)_9.375em_5.625em_6.875em_9.375em_5.625em]'
  const GRILLA_PRODUCTO = 'grid-cols-[minmax(0,1fr)_11.25em_7.5em_8.125em]'
  const grilla = $derived(vista === 'bajas' ? GRILLA_BAJAS : GRILLA_PRODUCTO)
  const CABECERA_BAJAS = ['Fecha', 'Producto', 'Tipo', 'Cantidad', 'Costo', 'Motivo', 'Usuario']
  const CABECERA_PRODUCTO = ['Producto', 'Tipo', 'Cantidad', 'Costo']
  const cabecera = $derived(vista === 'bajas' ? CABECERA_BAJAS : CABECERA_PRODUCTO)
  const derecha = $derived(vista === 'bajas' ? [3, 4] : [2, 3])

  // La lista es del período: el vacío dice que no hay en ese período y sugiere otro.
  const AYUDA_VACIO_MERMAS = 'Probá con otro período.'

  const FILA = 'g-fila relative grid min-h-[3.625em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em]'
  const CELDA = 'truncate tabular-nums'
</script>

<div class="grid shrink-0 grid-cols-3 gap-[0.75em]" data-testid="mermas-tarjetas">
  {#each tarjetas as t (t.id)}
    <!-- Lienzo 64be: tarjeta en una fila (rótulo a la izquierda, importe de 21 px a la derecha). -->
    <div class="flex items-center justify-between gap-[0.625em] rounded-[0.75em] bg-fondo px-[0.875em] py-[0.4375em]">
      <p class="text-[0.875em] text-tinta-2">{t.rotulo}</p>
      <p class="flex items-center justify-between gap-[0.5em]">
        <span class="text-[1.3125em] font-extrabold tabular-nums" data-testid={t.id === 'total' ? 'mermas-total' : `mermas-${t.id}`}>{t.importe}</span>
        {#if t.estimado}<Insignia tono="neutra" texto="Costo estimado" testid="mermas-insignia-estimado" />{/if}
      </p>
    </div>
  {/each}
</div>

{#if estado.tipo === 'error'}
  <div
    class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em] rounded-[0.875em] bg-fondo text-center"
    role="alert"
    data-testid="mermas-error"
  >
    <span
      aria-hidden="true"
      class="flex h-[2.1333em] w-[2.1333em] items-center justify-center rounded-full bg-error text-[1.875em] font-black text-white"
      >✕</span
    >
    <p class="mt-[0.1667em] text-[1.5em] font-bold">{MENSAJE_ERROR_MERMAS}</p>
    <button
      type="button"
      class="mt-[0.8em] h-[3.2em] rounded-[0.6667em] border border-borde bg-white px-[1.2em] text-[0.9375em] font-semibold text-tinta hover:bg-fondo"
      data-testid="mermas-reintentar"
      onclick={onReintentar}>Reintentar</button
    >
  </div>
{:else}
  <div
    class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-[0.75em] border border-borde"
    role="tabpanel"
    aria-label={vista === 'bajas' ? 'Bajas' : 'Por producto'}
    data-testid="mermas-vista"
    data-vista={vista}
  >
    <div class="grid shrink-0 {grilla} gap-[0.75em] border-b border-borde bg-suave px-[0.875em] py-[0.625em]" data-testid="mermas-cabecera">
      {#each cabecera as c, i (c)}
        <span class="truncate text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase {derecha.includes(i) ? 'text-right' : 'text-left'}">{c}</span>
      {/each}
    </div>
    {#if vacio}
      <EstadoVacio icono="rayas" texto={MENSAJE_VACIO_MERMAS} ayuda={AYUDA_VACIO_MERMAS} testid="mermas-vacio" />
    {:else if resumen === null}
      {#if estado.tipo === 'invertido'}
        <!-- El aviso va junto a las fechas (como Ganancia): acá no hay nada que mostrar. -->
        <div class="min-h-0 flex-1"></div>
      {:else}
        <p class="px-[1em] py-[1.5em] text-center text-tinta-2" data-testid="mermas-cargando">
          {estado.tipo === 'incompleto' ? 'Completá las dos fechas.' : 'Cargando listado…'}
        </p>
      {/if}
    {:else if vista === 'bajas'}
      <div class="min-h-0 flex-1 overflow-y-auto">
        {#each bajas as f (f.clave)}
          <div class="{FILA} {GRILLA_BAJAS} {f.destacado ? 'bg-destacado' : ''}" data-testid="merma-fila" data-destacado={f.destacado ? 'true' : 'false'}>
            <span class={CELDA} data-celda>{f.fecha}</span>
            <span class="{CELDA} font-semibold" data-celda title={f.producto}>{f.producto}</span>
            <span class={CELDA} data-celda>{f.tipo}</span>
            <span class="{CELDA} text-right" data-celda data-testid="merma-cantidad">{f.cantidad}</span>
            <span class="{CELDA} text-right font-bold" data-celda data-testid="merma-costo">
              {#if f.estimado}
                <span class="block leading-[1.15]">{f.costo}</span>
                <span class="block text-[0.8125em] leading-[1.15] font-semibold text-tinta-2" data-testid="merma-estimado">Estimado</span>
              {:else}{f.costo}{/if}
            </span>
            <span class={CELDA} data-celda title={f.motivo}>{f.motivo}</span>
            <span class={CELDA} data-celda title={f.usuario}>{f.usuario}</span>
          </div>
        {/each}
      </div>
    {:else}
      <div class="min-h-0 flex-1 overflow-y-auto">
        {#each productos as f (f.clave)}
          <div class="{FILA} {GRILLA_PRODUCTO}" data-testid="merma-producto-fila">
            <span class="{CELDA} font-semibold" data-celda title={f.producto}>{f.producto}</span>
            <span class={CELDA} data-celda>{f.tipo}</span>
            <span class="{CELDA} text-right" data-celda>{f.cantidad}</span>
            <span class="{CELDA} text-right font-bold" data-celda>{f.costo}</span>
          </div>
        {/each}
      </div>
    {/if}
  </div>
{/if}
