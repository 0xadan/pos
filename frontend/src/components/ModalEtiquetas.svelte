<script lang="ts">
  // Modal de la cola de etiquetas (Alt+E; RF-13, RF-15, RN-15). Reusa
  // ColaEtiquetas. Es un modal 'campo_codigo': la caja le pasa cada lectura
  // del lector con agregarCodigo (no toca el ticket). Con «Agregar producto»
  // vacío, Enter imprime las tildadas y Supr descarta la enfocada (o la
  // primera); Esc y Alt+V cierran (los maneja la caja). Plan T-PC1-20, tanda D.
  import { onMount, tick } from 'svelte'
  import { crearClienteEtiquetas } from '../lib/etiquetasApi'
  import { api } from '../stores/sesion.svelte'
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
      }
    | undefined = $state()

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

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="flex max-h-[92vh] w-full max-w-3xl flex-col overflow-y-auto rounded-xl bg-white p-6 shadow-xl"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-etiquetas"
  >
    <h2 id="titulo-etiquetas" class="text-2xl font-bold">Etiquetas</h2>
    <p class="mt-1 text-sm text-slate-600">
      Escaneá un producto para sumarlo. Con el campo vacío: Enter imprime las tildadas, Supr descarta.
    </p>
    <div class="mt-4">
      <ColaEtiquetas bind:this={cola} {etiquetasApi} />
    </div>
    <div class="mt-4 flex justify-end">
      <button type="button" class="rounded-lg px-4 py-3 text-lg" tabindex="-1" onclick={onCerrar}>Cerrar (Esc)</button>
    </div>
  </div>
</div>
