<script lang="ts">
  // Modal de la cola de etiquetas (Alt+E; RF-13, RF-15, RN-15) como el lienzo Etiquetas (T-DIS-04 carril D):
  // 820×560, precio anterior tachado y nuevo, «Quitar de la lista» y «Imprimir N etiquetas» en el pie. Reusa
  // ColaEtiquetas. Es un modal 'campo_codigo': la caja le pasa cada lectura
  // del lector con agregarCodigo (no toca el ticket). Con «Sumar un producto»
  // vacío, Enter imprime las tildadas y Supr descarta la enfocada (o la
  // primera); Esc y Alt+V cierran (los maneja la caja). Plan T-PC1-20, tanda D.
  import { onMount, tick } from 'svelte'
  import { crearClienteEtiquetas, textoImprimirEtiquetas } from '../lib/etiquetasApi'
  import { api } from '../stores/sesion.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import ColaEtiquetas from './productos/ColaEtiquetas.svelte'

  let { onCerrar }: { onCerrar: () => void } = $props()

  const etiquetasApi = crearClienteEtiquetas(api)
  let cola:
    | {
        enfocarCampo(): void
        agregarCodigo(c: string): Promise<void>
        descartarEnFoco(): Promise<void>
        campoVacio(): boolean
        confirmarEnter(): Promise<void>
        quitarTildadas(): Promise<void>
        imprimirTildadas(): Promise<void>
      }
    | undefined = $state()
  let nTildadas = $state(0)
  let ocupada = $state(false)

  export async function agregarCodigo(c: string): Promise<void> {
    await cola?.agregarCodigo(c)
    cola?.enfocarCampo()
  }

  export async function confirmar(): Promise<void> {
    await cola?.confirmarEnter()
    cola?.enfocarCampo()
  }

  export async function descartarEnFoco(): Promise<void> {
    await cola?.descartarEnFoco()
  }

  export function campoVacio(): boolean {
    return cola?.campoVacio() ?? true
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    void tick().then(() => cola?.enfocarCampo())
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })
</script>

<MarcoModal titulo="Etiquetas pendientes" idTitulo="titulo-etiquetas" {onCerrar} tamano="h-[35em] max-w-[51.25em]" testid="modal-etiquetas">
  <ColaEtiquetas bind:this={cola} {etiquetasApi} variante="caja" bind:nTildadas bind:ocupada />
  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      class="boton-secundario"
      disabled={ocupada || nTildadas === 0}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void cola?.quitarTildadas().then(() => cola?.enfocarCampo())}>Quitar de la lista</button
    >
    <button
      type="button"
      tabindex="-1"
      class="boton-primario"
      disabled={ocupada || nTildadas === 0}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void cola?.imprimirTildadas().then(() => cola?.enfocarCampo())}>{textoImprimirEtiquetas(nTildadas)}</button
    >
  {/snippet}
</MarcoModal>
