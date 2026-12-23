<script lang="ts">
  // Cuerpo de la pestaña «Auditoría» de Control (RF-46, HU-15, T-PC6-06): filtros, tabla, «Ver más» y los
  // estados de error. Solo Dueño y solo lectura. La página (T-PC6-05) lo cuelga de la pestaña; `alError` deja que
  // ella haga sonar el error del lector (RN-15). Sin teclas propias.
  import { onMount } from 'svelte'
  import { crearClienteAuditoria, type ClienteAuditoria } from '../../lib/auditoriaApi'
  import { crearCargaAuditoria } from '../../lib/auditoriaCarga.svelte'
  import { filaDe } from '../../lib/auditoriaVista'
  import { api } from '../../stores/sesion.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import FiltrosAuditoria from './FiltrosAuditoria.svelte'
  import TablaAuditoria from './TablaAuditoria.svelte'

  interface Props {
    /** Cliente de la API; por defecto el de la sesión. */
    cliente?: ClienteAuditoria
    /** Aviso a la página cuando algo falla (para el sonido de error). */
    alError?: () => void
    /** Hoy en AAAA-MM-DD (Buenos Aires); solo en pruebas. */
    hoy?: string
  }
  let { cliente = crearClienteAuditoria(api), alError, hoy }: Props = $props()

  // El cliente se toma una vez al montar (la pantalla no cambia de cliente).
  // svelte-ignore state_referenced_locally
  const carga = crearCargaAuditoria(cliente)
  const v = carga.vista
  const filas = $derived(v.entradas.map(filaDe))

  onMount(() => {
    void carga.iniciar()
    return () => carga.cerrar()
  })

  let ultimoError = ''
  $effect(() => {
    const e = v.estado === 'error' || v.estado === 'sinPermiso' ? v.mensaje : v.errorRango || v.errorMas
    if (e !== '' && e !== ultimoError) alError?.()
    ultimoError = e
  })
</script>

<div class="flex min-h-0 flex-1 flex-col gap-[1em]" data-testid="panel-auditoria">
  {#if v.estado === 'sinPermiso'}
    <div aria-live="assertive">
      <AvisoGestion tono="error" texto={v.mensaje} testid="auditoria-sin-permiso" />
    </div>
  {:else}
    <FiltrosAuditoria
      bind:desde={carga.filtros.desde}
      bind:hasta={carga.filtros.hasta}
      bind:accion={carga.filtros.accion}
      bind:usuarioId={carga.filtros.usuarioId}
      catalogo={v.catalogo}
      errorRango={v.errorRango}
      onCambio={() => void carga.recargar()}
      {hoy}
    />
    {#if v.estado === 'error'}
      <div aria-live="assertive">
        <AvisoGestion tono="error" texto={v.mensaje} testid="auditoria-error">
          {#snippet accion()}
            <button type="button" class="boton-fila border-current font-bold text-current" data-testid="auditoria-reintentar" onclick={() => void carga.iniciar()}>Reintentar</button>
          {/snippet}
        </AvisoGestion>
      </div>
    {:else if v.estado === 'cargando'}
      <p class="m-0 text-tinta-2" role="status" data-testid="auditoria-cargando">Cargando…</p>
    {:else}
      <TablaAuditoria {filas} conFiltro={carga.filtros.accion !== '' || carga.filtros.usuarioId !== ''} hayMas={v.siguiente !== null} cargandoMas={v.masCargando} errorMas={v.errorMas} onVerMas={() => void carga.verMas()} />
    {/if}
  {/if}
</div>
