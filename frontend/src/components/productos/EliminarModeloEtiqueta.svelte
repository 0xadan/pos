<script lang="ts">
  // «¿Eliminar «X»?» (RF-15, T-PC6-21 tanda 4; boceto EtiquetaModeloEliminar): baja lógica y final del modelo. Las
  // pendientes con este modelo pasan a la clásica (el modelo se elige al imprimir, así que no hay nada que migrar).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { muestraDe } from '../../lib/etiquetaModeloMuestra'
  import type { ClienteModelosEtiqueta, ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import VistaEtiquetaModelo from './VistaEtiquetaModelo.svelte'

  interface Props {
    modelo: ModeloEtiqueta
    svg: string | null
    modelosApi: ClienteModelosEtiqueta
    onVolver: () => void
    onEliminado: (m: ModeloEtiqueta) => void
  }
  let { modelo, svg, modelosApi, onVolver, onEliminado }: Props = $props()

  let trabajando = $state(false)
  let error = $state<string | null>(null)
  let cancelar = $state<HTMLButtonElement>()

  export async function eliminar(): Promise<void> {
    if (trabajando) return
    trabajando = true
    error = null
    try {
      onEliminado(await modelosApi.baja(modelo.id))
    } catch (e) {
      error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
    } finally {
      trabajando = false
    }
  }

  onMount(() => cancelar?.focus())
</script>

<MarcoModal
  titulo={`¿Eliminar «${modelo.nombre}»?`}
  idTitulo="titulo-eliminar-modelo"
  capa="encima"
  onCerrar={onVolver}
  ariaCerrar="Cerrar"
  testidCerrar="eliminar-modelo-cerrar"
  tamano="h-[25em] max-w-[38.75em]"
  testid="modal-eliminar-modelo"
>
  <div class="flex flex-none items-center justify-center rounded-[0.75em] bg-superficie-2 p-[1em]">
    <VistaEtiquetaModelo {svg} alto={modelo.alto_px} datos={muestraDe(modelo)} alt={`Modelo ${modelo.nombre}`} testid="eliminar-modelo-vista" />
  </div>
  <p class="text-tinta-suave">Las etiquetas pendientes con este modelo pasan a «Clásica».</p>
  {#if error}
    <p class="rounded-[0.75em] border border-error-borde bg-error-fondo px-[1em] py-[0.625em] font-semibold text-error-texto" role="alert">✕ {error}</p>
  {/if}
  {#snippet pie()}
    <button bind:this={cancelar} type="button" class="boton-secundario" data-testid="eliminar-modelo-cancelar" onclick={onVolver}>Cancelar</button>
    <button type="button" class="boton-peligro" disabled={trabajando} data-testid="eliminar-modelo-confirmar" onclick={() => void eliminar()}>Eliminar modelo</button>
  {/snippet}
</MarcoModal>
