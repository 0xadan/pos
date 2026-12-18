<script lang="ts">
  // Cuerpo de «Mermas y consumo» (RF-51, T-PC5-07): tres tarjetas y el recuadro con la tabla (Bajas o Por producto),
  // el vacío o el panel de error con «Reintentar». Solo presentación: la carga vive en ModalMermas.svelte y
  // lib/mermasVista.ts. Medidas de los dibujos Mermas* (px ÷ 16), sin style (CSP): la barra del costo es una de 21
  // clases fijas (lib/barras.ts).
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
  const GRILLA_BAJAS = 'grid-cols-[6.5em_minmax(0,1fr)_8.75em_6em_7em_11.875em_5.25em]'
  const GRILLA_PRODUCTO = 'grid-cols-[minmax(0,1fr)_11.25em_7.5em_8.125em]'
  const grilla = $derived(vista === 'bajas' ? GRILLA_BAJAS : GRILLA_PRODUCTO)
  const CABECERA_BAJAS = ['Fecha', 'Producto', 'Tipo', 'Cantidad', 'Costo', 'Motivo', 'Usuario']
  const CABECERA_PRODUCTO = ['Producto', 'Tipo', 'Cantidad', 'Costo']
  const cabecera = $derived(vista === 'bajas' ? CABECERA_BAJAS : CABECERA_PRODUCTO)
  const derecha = $derived(vista === 'bajas' ? [3, 4] : [2, 3])

  // Escala fija del ancho de la barra (lib/barras.ts: 0 a 20, de a 5 %). Literales para que Tailwind las vea.
  const ANCHOS = [
    'w-0', 'w-[5%]', 'w-[10%]', 'w-[15%]', 'w-[20%]', 'w-[25%]', 'w-[30%]', 'w-[35%]', 'w-[40%]', 'w-[45%]', 'w-[50%]',
    'w-[55%]', 'w-[60%]', 'w-[65%]', 'w-[70%]', 'w-[75%]', 'w-[80%]', 'w-[85%]', 'w-[90%]', 'w-[95%]', 'w-full',
  ]

  // 52 px de fila (8 de pie para la barra) más 1 de borde, como el dibujo.
  const FILA = 'relative grid min-h-[3.8125em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em] pb-[0.5em]'
  const CELDA = 'truncate tabular-nums'
</script>

<div class="grid shrink-0 grid-cols-3 gap-[0.75em]" data-testid="mermas-tarjetas">
  {#each tarjetas as t (t.id)}
    <div class="rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]">
      <p class="text-[0.875em] text-tinta-2">{t.rotulo}</p>
      <p class="flex items-center justify-between gap-[0.5em]">
        <span class="text-[1.75em] font-extrabold tabular-nums" data-testid={t.id === 'total' ? 'mermas-total' : `mermas-${t.id}`}>{t.importe}</span>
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
      <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5556em] text-[1.125em] text-tinta-2" data-testid="mermas-vacio">
        <svg class="h-[1.5556em] w-[1.5556em] text-tinta-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 7h16M4 12h16M4 17h16" /></svg>
        {MENSAJE_VACIO_MERMAS}
      </div>
    {:else if resumen === null}
      <p class="px-[1em] py-[1.5em] text-center text-tinta-2" data-testid="mermas-cargando">
        {estado.tipo === 'incompleto' ? 'Completá las dos fechas.' : estado.tipo === 'invertido' ? 'Revisá las fechas.' : 'Cargando listado…'}
      </p>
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
            <span aria-hidden="true" class="absolute right-[0.875em] bottom-[0.1875em] left-[0.875em] h-[0.3125em] rounded-[0.5625em] bg-fondo">
              <span class="block h-full rounded-[0.5625em] bg-cobrar {ANCHOS[f.paso]}"></span>
            </span>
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
            <span aria-hidden="true" class="absolute right-[0.875em] bottom-[0.1875em] left-[0.875em] h-[0.3125em] rounded-[0.5625em] bg-fondo">
              <span class="block h-full rounded-[0.5625em] bg-cobrar {ANCHOS[f.paso]}"></span>
            </span>
          </div>
        {/each}
      </div>
    {/if}
  </div>
{/if}
