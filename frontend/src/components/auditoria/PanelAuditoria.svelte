<script lang="ts">
  // Informes › Auditoría (I-Auditoria; RF-46, HU-15, T-PC6-06): el período arriba y «Todo lo que se hizo»: filtros, tabla
  // con el detalle que se despliega y «Ver más registros». Solo Dueño y solo lectura. La búsqueda y «Solo con PIN»
  // filtran lo ya cargado. `alError` deja que la pantalla haga sonar el error. Sin teclas propias.
  import { onMount, type Snippet } from 'svelte'
  import { crearClienteAuditoria, type ClienteAuditoria, type FiltrosAuditoria } from '../../lib/auditoriaApi'
  import { crearCargaAuditoria } from '../../lib/auditoriaCarga.svelte'
  import { filaDe, filtrarFilas, gruposAccion, opcionesAccion, opcionesUsuario } from '../../lib/auditoriaVista'
  import { hoyLocal } from '../../lib/fecha'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Buscador from '../base/Buscador.svelte'
  import EncabezadoPantalla from '../base/EncabezadoPantalla.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import BotonesInforme from '../control/BotonesInforme.svelte'
  import SelectorPeriodo from '../control/SelectorPeriodo.svelte'
  import TablaAuditoria from './TablaAuditoria.svelte'
  import Cargando from '../base/Cargando.svelte'

  interface Props {
    /** Cliente de la API; por defecto el de la sesión. */
    cliente?: ClienteAuditoria
    /** Aviso a la página cuando algo falla (para el sonido de error). */
    alError?: () => void
    /** Hoy en AAAA-MM-DD (Buenos Aires); solo en pruebas. */
    hoy?: string
    pestanas?: Snippet
  }
  let { cliente = crearClienteAuditoria(api), alError, hoy = hoyLocal(), pestanas }: Props = $props()

  // El cliente se toma una vez al montar (la pantalla no cambia de cliente).
  // svelte-ignore state_referenced_locally
  const carga = crearCargaAuditoria(cliente)
  const v = carga.vista
  let texto = $state('')
  let pin = $state<'todos' | 'pin'>('todos')

  const sinCatalogo: FiltrosAuditoria = { acciones: [], usuarios: [] }
  const acciones = $derived(gruposAccion(opcionesAccion(v.catalogo ?? sinCatalogo)))
  const usuarios = $derived(
    opcionesUsuario(v.catalogo ?? sinCatalogo).map((o) => ({ id: o.valor, nombre: o.valor === '' ? 'Todos los usuarios' : o.baja ? `${o.nombre} (de baja)` : o.nombre })),
  )
  const filas = $derived(filtrarFilas(v.entradas.map(filaDe), texto, pin === 'pin'))
  const conFiltro = $derived(carga.filtros.accion !== '' || carga.filtros.usuarioId !== '' || texto.trim() !== '' || pin === 'pin')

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

<section class="flex min-h-0 flex-1 flex-col gap-3" aria-label="Auditoría" data-testid="panel-auditoria">
  <EncabezadoPantalla titulo="Informes" {pestanas} class="-mx-3 -mt-3">
    {#snippet acciones()}
      {#if v.estado !== 'sinPermiso'}
        <SelectorPeriodo id="auditoria" bind:desde={carga.filtros.desde} bind:hasta={carga.filtros.hasta} {hoy} error={v.errorRango} onCambio={() => void carga.recargar()} />
        <BotonesInforme csv="/api/auditoria.csv" periodo={{ desde: carga.filtros.desde, hasta: carga.filtros.hasta }} />
      {/if}
    {/snippet}
  </EncabezadoPantalla>

  {#if v.estado === 'sinPermiso'}
    <div aria-live="assertive">
      <Aviso tipo="error" titulo={v.mensaje} testid="auditoria-sin-permiso" />
    </div>
  {:else}
    <Panel titulo="Todo lo que se hizo" class="min-h-0 flex-1" claseCuerpo="flex min-h-0 flex-col gap-2.5 p-3">
      <div class="flex shrink-0 flex-wrap items-center gap-2.5" data-testid="auditoria-filtros">
        <Buscador etiqueta="Buscar en el detalle" bind:value={texto} data-testid="auditoria-buscar" class="min-w-48 flex-1" />
        <ListaElegir etiqueta="Acción" value={carga.filtros.accion} data-testid="auditoria-accion" class="w-50" onchange={(a) => { carga.filtros.accion = a; void carga.recargar() }}>
          <option value="">Todas las acciones</option>
          {#each acciones as g (g.nombre)}
            <optgroup label={g.nombre}>
              {#each g.opciones as o (o.valor)}<option value={o.valor}>{o.nombre}</option>{/each}
            </optgroup>
          {/each}
        </ListaElegir>
        <ListaElegir etiqueta="Usuario" value={carga.filtros.usuarioId} opciones={usuarios} data-testid="auditoria-usuario" class="w-45" onchange={(u) => { carga.filtros.usuarioId = u; void carga.recargar() }} />
        <ListaElegir etiqueta="Autorización" bind:value={pin} opciones={[{ id: 'todos', nombre: 'Todas las autorizaciones' }, { id: 'pin', nombre: 'Solo con PIN' }]} data-testid="auditoria-pin" class="w-56" />
      </div>
      {#if v.estado === 'error'}
        <div aria-live="assertive">
          <Aviso tipo="error" titulo={v.mensaje} testid="auditoria-error" accion={{ texto: 'Reintentar', onclick: () => void carga.iniciar(), testid: 'auditoria-reintentar' }} />
        </div>
      {:else if v.estado === 'cargando'}
        <Cargando role="status" data-testid="auditoria-cargando" />
      {:else}
        <TablaAuditoria {filas} total={v.total} {conFiltro} hayMas={v.siguiente !== null} cargandoMas={v.masCargando} errorMas={v.errorMas} onVerMas={() => void carga.verMas()} />
      {/if}
    </Panel>
  {/if}
</section>
