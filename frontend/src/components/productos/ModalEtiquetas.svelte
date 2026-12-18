<script lang="ts">
  // «Etiquetas pendientes» desde «Etiquetas · N» de Productos (T-DIS-06 carril A; lienzo Etiquetas, relevamiento
  // b.10): MarcoModal de 820×560 con ColaEtiquetas variante 'gestion' y, en el pie, «Quitar de la lista» e
  // «Imprimir N etiquetas». La lectura del lector la manda Productos con agregarCodigo (RN-15: modal con campo
  // de código). Esc y ✕ cierran. El modal Alt+E de la caja es otro (components/ModalEtiquetas.svelte).
  import { onMount, tick } from 'svelte'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import { textoImprimirEtiquetas, type ClienteEtiquetas } from '../../lib/etiquetasApi'
  import { crearClienteModelosEtiqueta } from '../../lib/modelosEtiquetaApi'
  import { api } from '../../stores/sesion.svelte'
  import { operador } from '../../stores/operador.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import ColaEtiquetas from './ColaEtiquetas.svelte'
  import ModelosEtiqueta from './ModelosEtiqueta.svelte'

  interface Props {
    etiquetasApi: ClienteEtiquetas
    onCerrar: () => void
    alCambiar?: (pendientes: number) => void
  }
  let { etiquetasApi, onCerrar, alCambiar }: Props = $props()

  const modelosApi = crearClienteModelosEtiqueta(api)
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  let cola = $state<ReturnType<typeof ColaEtiquetas>>()
  let nTildadas = $state(0)
  let ocupada = $state(false)
  // «Modelos» (RF-15, T-PC6-21; solo el Dueño): sus modales van encima; la lectura se ignora con error (lo decide
  // Productos: hay otro diálogo abierto) y Esc cierra de a un modal.
  let modelosAbierto = $state(false)
  let modelosRef = $state<ReturnType<typeof ModelosEtiqueta>>()

  /** Devuelve false si la lectura se ignoró (con «Modelos» abierto): Productos hace sonar el error (RN-15). */
  export async function agregarCodigo(c: string): Promise<boolean> {
    if (modelosAbierto) return false
    await cola?.agregarCodigo(c)
    cola?.enfocarCampo()
    return true
  }

  // Esc o la tecla de volver (Alt+V), como los demás modales; si otro oyente ya la usó, no cierra.
  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat) return
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      if (modelosAbierto) modelosRef?.volver()
      else onCerrar()
    }
  }

  function cerrarModelos(): void {
    modelosAbierto = false
    void cola?.recargarModelos()
    void tick().then(() => cola?.enfocarCampo())
  }

  onMount(() => {
    void tick().then(() => cola?.enfocarCampo())
  })
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal
  titulo="Etiquetas pendientes"
  idTitulo="titulo-etiquetas-gestion"
  {onCerrar}
  ariaCerrar="Cerrar"
  tamano="h-[35em] max-w-[51.25em]"
  testid="modal-etiquetas-gestion"
>
  <ColaEtiquetas bind:this={cola} {etiquetasApi} {modelosApi} {esDueno} onModelos={() => (modelosAbierto = true)} variante="gestion" {alCambiar} bind:nTildadas bind:ocupada />
  {#snippet pie()}
    <button type="button" class="boton-secundario" disabled={ocupada || nTildadas === 0} onclick={() => void cola?.quitarTildadas()}>Quitar de la lista</button>
    <button type="button" class="boton-primario" disabled={ocupada || nTildadas === 0} onclick={() => void cola?.imprimirTildadas()}
      >{textoImprimirEtiquetas(nTildadas)}</button
    >
  {/snippet}
</MarcoModal>
{#if esDueno && modelosAbierto}
  <ModelosEtiqueta bind:this={modelosRef} {modelosApi} onVolver={cerrarModelos} />
{/if}
