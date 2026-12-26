<script lang="ts">
  // Aviso de una lectura del lector ignorada (RN-15, CP-37, hueco 14). Se ve
  // por encima de los modales y se va solo a los 3 s; no toma el foco.
  // T-PC1-11.
  import { onDestroy } from 'svelte'
  import Icono from './base/Icono.svelte'

  const DURACION_AVISO_MS = 3000

  let { texto, marca, onCerrar }: { texto: string; marca: number; onCerrar: () => void } = $props()

  let temporizador: ReturnType<typeof setTimeout> | null = null

  // Cada aviso nuevo (marca distinta) reinicia la cuenta.
  $effect(() => {
    void marca
    if (temporizador !== null) clearTimeout(temporizador)
    temporizador = setTimeout(onCerrar, DURACION_AVISO_MS)
    return () => {
      if (temporizador !== null) clearTimeout(temporizador)
    }
  })

  onDestroy(() => {
    if (temporizador !== null) clearTimeout(temporizador)
  })
</script>

<div class="pointer-events-none fixed inset-x-0 top-4 z-50 flex justify-center px-4">
  <p class="m-0 flex items-center gap-2 rounded-control bg-error px-4 py-2.5 text-panel font-bold text-white" role="status" aria-live="assertive" data-testid="aviso-lector">
    <Icono nombre="atencion" tamano={18} />{texto}
  </p>
</div>
