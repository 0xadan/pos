<script lang="ts">
  // Filtros de Auditoría (T-PC6-06, decisión 2; artboards Auditoria*): a la izquierda los chips de período y
  // «Otro rango» (el componente del informe de control) y, a la derecha, los desplegables «Acción» y «Usuario»
  // con etiqueta. Cambiar uno avisa con `onCambio` y la pantalla recarga desde la primera página.
  import type { FiltrosAuditoria } from '../../lib/auditoriaApi'
  import { opcionesAccion, opcionesUsuario } from '../../lib/auditoriaVista'
  import PildorasPeriodo from '../marco/PildorasPeriodo.svelte'
  import ListaDesplegable from './ListaDesplegable.svelte'

  interface Props {
    desde: string
    hasta: string
    accion: string
    usuarioId: string
    catalogo: FiltrosAuditoria | null
    /** 400 del rango (fechas): «✕ …» bajo los campos. */
    errorRango?: string
    onCambio: () => void
    /** Hoy en AAAA-MM-DD (Buenos Aires); solo en pruebas. */
    hoy?: string
  }
  let { desde = $bindable(), hasta = $bindable(), accion = $bindable(), usuarioId = $bindable(), catalogo, errorRango = '', onCambio, hoy }: Props = $props()

  const sinCatalogo: FiltrosAuditoria = { acciones: [], usuarios: [] }
  const accionesOp = $derived(opcionesAccion(catalogo ?? sinCatalogo))
  const usuariosOp = $derived(opcionesUsuario(catalogo ?? sinCatalogo))
</script>

<div class="flex shrink-0 items-end gap-[0.5em] leading-[normal]" data-testid="auditoria-filtros">
  <div class="min-w-0 flex-1">
    <PildorasPeriodo id="auditoria" bind:desde bind:hasta {onCambio} {hoy} error={errorRango} anchoFecha="w-[8.875em]" />
  </div>
  <div class="ml-[0.5em] flex flex-none gap-[0.75em]">
    <ListaDesplegable
      id="auditoria-accion"
      etiqueta="Acción"
      opciones={accionesOp}
      valor={accion}
      ancho="w-[13.5em]"
      anchoLista="w-[17.5em]"
      onElegir={(v) => {
        accion = v
        onCambio()
      }}
    />
    <ListaDesplegable
      id="auditoria-usuario"
      etiqueta="Usuario"
      opciones={usuariosOp}
      valor={usuarioId}
      ancho="w-[9.375em]"
      anchoLista="w-[13.75em]"
      onElegir={(v) => {
        usuarioId = v
        onCambio()
      }}
    />
  </div>
</div>
