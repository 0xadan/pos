<script lang="ts">
  // Contenido de la pestaña «Resultado» de la ficha de oferta (T-PC5-12 tanda 1; lienzos OfertaResultadoParcial, Final,
  // BajoPiso, SinComision, SinVentas, Error, BorradorSinResultado; RF-85 b, RN-25, RN-17, RN-26). Solo muestra lo que
  // el backend calculó. «Cargar comisiones» lleva a Configuración. Las pestañas las pone la ficha.
  import { MENSAJE_SIN_VENTAS, estadoErrorResultado, vistaResultado } from '../../lib/resultadoOferta'
  import type { ResultadoOferta } from '../../lib/combosApi'
  import { hrefSeccionConfiguracion } from '../../lib/gestion'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import Insignia from '../gestion/Insignia.svelte'

  export type EstadoPanel = { tipo: 'cargando' } | { tipo: 'listo'; resultado: ResultadoOferta } | { tipo: 'error'; error: unknown }

  interface Props {
    estado: EstadoPanel
    onReintentar?: () => void
  }
  let { estado, onReintentar }: Props = $props()

  const vista = $derived(estado.tipo === 'listo' ? vistaResultado(estado.resultado) : null)
  const err = $derived(estado.tipo === 'error' ? estadoErrorResultado(estado.error) : null)
</script>

<div class="flex flex-col gap-[0.75em] leading-[normal]" data-testid="resultado">
  {#if estado.tipo === 'cargando'}
    <EstadoVacio texto="Cargando…" icono="rayas" testid="res-cargando" />
  {:else if err}
    <div class="flex flex-col gap-[0.625em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[0.875em] py-[0.75em] text-error-texto" role="alert" data-testid="res-error">
      <span class="text-[0.875em] leading-[1.35] font-bold" data-testid="res-error-texto">{err.texto}</span>
      {#if err.reintentar}
        <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" data-testid="res-reintentar" onclick={() => onReintentar?.()}>Reintentar</button>
      {/if}
    </div>
  {:else if vista && 'sinVentas' in vista && vista.sinVentas}
    <div class="rounded-[0.75em] bg-suave px-[1.125em] py-[0.875em] text-[1em] text-tinta" data-testid="res-vacio">{MENSAJE_SIN_VENTAS}</div>
  {:else if vista && !('sinVentas' in vista && vista.sinVentas)}
    <div
      class="rounded-[0.75em] px-[1.125em] py-[0.875em] {vista.bajoPiso ? 'bg-aviso-fondo text-aviso-texto' : 'bg-suave'}"
      data-testid="res-cifra"
      data-bajo-piso={vista.bajoPiso ? 'true' : 'false'}
    >
      <div class="flex justify-between gap-[0.5em] text-[0.875em]">
        <span class="opacity-85" data-testid="res-rotulo">{vista.rotulo}</span>
        {#if vista.bajoPiso}<span class="font-bold" data-testid="res-bajo-piso">! Bajo el piso</span>{/if}
      </div>
      <div class="text-[1.75em] font-extrabold tabular-nums">{vista.cifra}</div>
    </div>
    <div class="flex flex-wrap items-center gap-[0.375em]">
      {#if vista.estado === 'final'}
        <Insignia tono="exito" texto="✓ Final" testid="res-insignia-estado" />
      {:else}
        <Insignia tono="info" texto="… Parcial" testid="res-insignia-estado" />
      {/if}
      {#if vista.costoEstimado}<Insignia tono="neutra" texto="Costo estimado" testid="res-insignia-costo" />{/if}
      {#if vista.comisionEstimada}<Insignia tono="neutra" texto="Comisión estimada" testid="res-insignia-comision" />{/if}
    </div>
    <div>
      {#each vista.filas as f (f.id)}
        <div class="flex justify-between gap-[0.5em] border-b border-superficie-2 py-[0.6em] text-[0.9375em]" data-testid="res-fila-{f.id}">
          <span class="text-tinta-2">{f.rotulo}</span>
          <span class="font-bold tabular-nums">{#if f.estimada}<span aria-label="estimada" class="font-normal text-tinta-2">≈&#32;</span>{/if}{f.valor}</span>
        </div>
      {/each}
    </div>
    {#if vista.soloOfrecido !== null}
      <div class="rounded-[0.75em] bg-suave px-[1.125em] py-[0.75em]" data-testid="res-solo-ofrecido">
        <div class="text-[0.875em] text-tinta-2">Solo el producto ofrecido</div>
        <div class="text-[1.0625em] font-bold tabular-nums">{vista.soloOfrecido}</div>
      </div>
    {/if}
    {#if vista.avisos.length > 0}
      <div class="flex flex-col gap-[0.625em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[0.875em] py-[0.75em] text-aviso-texto" role="status" data-testid="res-avisos-comision">
        {#each vista.avisos as m, i (i)}<span class="text-[0.875em] leading-[1.35] font-bold">{m}</span>{/each}
        <a class="boton-fila border-current bg-superficie font-bold text-current" href={hrefSeccionConfiguracion('cuentas-de-cobro')} data-testid="res-cargar-comisiones">Cargar comisiones</a>
      </div>
    {/if}
  {/if}
</div>
