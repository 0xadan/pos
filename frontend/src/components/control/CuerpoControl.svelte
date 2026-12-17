<script lang="ts">
  // Cuerpo del informe de control (RF-76, HU-19, T-PC4-05): tres tarjetas neutras y el recuadro con la tabla
  // (Eventos o Por usuario), el vacío o el panel de error con «Reintentar». Solo presentación: la carga vive en
  // ModalInformeControl.svelte y lib/informeControl.ts. Medidas de los dibujos Control* (px ÷ 16), sin style (CSP).
  import {
    filasEventos,
    filasUsuarios,
    MENSAJE_ERROR_CONTROL,
    MENSAJE_VACIO_CONTROL,
    sinEventos,
    tarjetasControl,
    type EstadoControl,
    type VistaControl,
  } from '../../lib/informeControl'

  interface Props {
    estado: EstadoControl
    vista: VistaControl
    onReintentar: () => void
  }
  let { estado, vista, onReintentar }: Props = $props()

  const informe = $derived(estado.tipo === 'listo' ? estado.informe : null)
  const tarjetas = $derived(tarjetasControl(informe))
  const eventos = $derived(informe ? filasEventos(informe) : [])
  const usuarios = $derived(informe ? filasUsuarios(informe) : [])
  const vacio = $derived(informe !== null && sinEventos(informe))

  // Columnas de los dibujos: 104·150·100·100·1fr·110 (eventos) y 1fr·150·120·130·120·130 (por usuario), gap 12.
  const GRILLA_EVENTOS = 'grid-cols-[6.5em_9.375em_6.25em_6.25em_minmax(0,1fr)_6.875em]'
  const GRILLA_USUARIOS = 'grid-cols-[minmax(0,1fr)_9.375em_7.5em_8.125em_7.5em_8.125em]'
  const grilla = $derived(vista === 'eventos' ? GRILLA_EVENTOS : GRILLA_USUARIOS)
  const CABECERA_EVENTOS = ['Fecha', 'Tipo', 'Usuario', 'Autorizó', 'Motivo', 'Importe']
  const CABECERA_USUARIOS = ['Usuario', 'Cajón sin venta', 'Anulaciones', 'Anulado', 'Descuentos', 'Descontado']
  const cabecera = $derived(vista === 'eventos' ? CABECERA_EVENTOS : CABECERA_USUARIOS)

  // 52 px de fila más 1 de borde, como el dibujo.
  const FILA = 'grid min-h-[3.3125em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em]'
  const CELDA = 'truncate tabular-nums'
</script>

<div class="grid shrink-0 grid-cols-3 gap-[0.75em]">
  {#each tarjetas as t (t.id)}
    <div class="rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]" data-testid="control-tarjeta-{t.id}">
      <p class="text-[0.875em] text-tinta-2">{t.rotulo}</p>
      <p class="flex items-baseline justify-between gap-[0.5em]">
        <span class="text-[1.75em] font-extrabold tabular-nums" data-testid="control-tarjeta-{t.id}-cantidad">{t.cantidad}</span>
        {#if t.importe !== null}
          <span class="text-[1.125em] font-bold tabular-nums" data-testid="control-tarjeta-{t.id}-importe">{t.importe}</span>
        {/if}
      </p>
    </div>
  {/each}
</div>

{#if estado.tipo === 'error'}
  <div
    class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em] rounded-[0.875em] bg-fondo text-center"
    role="alert"
    data-testid="control-error"
  >
    <span
      aria-hidden="true"
      class="flex h-[2.1333em] w-[2.1333em] items-center justify-center rounded-full bg-error text-[1.875em] font-black text-white"
      >✕</span
    >
    <p class="mt-[0.1667em] text-[1.5em] font-bold">{MENSAJE_ERROR_CONTROL}</p>
    <button
      type="button"
      class="mt-[0.8em] h-[3.2em] rounded-[0.6667em] border border-borde bg-white px-[1.2em] text-[0.9375em] font-semibold text-tinta hover:bg-fondo"
      data-testid="control-reintentar"
      onclick={onReintentar}>Reintentar</button
    >
  </div>
{:else}
  <div
    class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-[0.75em] border border-borde"
    role="tabpanel"
    aria-label={vista === 'eventos' ? 'Eventos' : 'Por usuario'}
    data-testid="control-tabla"
  >
    <div class="grid shrink-0 {grilla} gap-[0.75em] border-b border-borde bg-suave px-[0.875em] py-[0.625em]" data-testid="control-cabecera">
      {#each cabecera as c, i (c)}
        <span
          class="truncate text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase {(vista === 'eventos' ? i === 5 : i > 0)
            ? 'text-right'
            : 'text-left'}">{c}</span
        >
      {/each}
    </div>
    {#if vacio}
      <div
        class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5556em] text-[1.125em] text-tinta-2"
        data-testid="control-vacio"
      >
        <svg
          class="h-[1.5556em] w-[1.5556em] text-tinta-3"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"><path d="M4 7h16M4 12h16M4 17h16" /></svg
        >
        {MENSAJE_VACIO_CONTROL}
      </div>
    {:else if informe === null}
      <p class="px-[1em] py-[1.5em] text-center text-tinta-2" data-testid="control-cargando">
        {estado.tipo === 'incompleto' ? 'Completá las dos fechas.' : 'Cargando informe…'}
      </p>
    {:else if vista === 'eventos'}
      <div class="min-h-0 flex-1 overflow-y-auto">
        {#each eventos as f (f.clave)}
          <div class="{FILA} {GRILLA_EVENTOS}" data-testid="control-evento">
            <span class={CELDA} data-celda>{f.fecha}</span>
            <span class="{CELDA} font-semibold" data-celda title={f.tipo}>{f.tipo}</span>
            <span class={CELDA} data-celda title={f.usuario}>{f.usuario}</span>
            <span class={CELDA} data-celda title={f.autorizo}>{f.autorizo}</span>
            <span class={CELDA} data-celda title={f.motivo}>{f.motivo}</span>
            <span class="{CELDA} text-right font-bold" data-celda>{f.importe}</span>
          </div>
        {/each}
      </div>
    {:else}
      <div class="min-h-0 flex-1 overflow-y-auto">
        {#each usuarios as u, i (i)}
          <div class="{FILA} {GRILLA_USUARIOS}" data-testid="control-usuario">
            <span class="{CELDA} font-semibold" data-celda title={u.usuario}>{u.usuario}</span>
            <span class="{CELDA} text-right" data-celda>{u.cajones}</span>
            <span class="{CELDA} text-right" data-celda>{u.anulaciones}</span>
            <span class="{CELDA} text-right font-bold" data-celda>{u.anulado}</span>
            <span class="{CELDA} text-right" data-celda>{u.descuentos}</span>
            <span class="{CELDA} text-right font-bold" data-celda>{u.descontado}</span>
          </div>
        {/each}
      </div>
    {/if}
  </div>
{/if}
