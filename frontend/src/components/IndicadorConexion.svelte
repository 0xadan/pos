<script lang="ts">
  // Indicador de conexión con el sistema (hueco 10). T-PC1-08 (a).
  import type { EstadoConexion } from '../lib/ws'

  let { estado }: { estado: EstadoConexion } = $props()

  const texto = $derived(
    estado === 'conectado'
      ? 'Conectado'
      : estado === 'conectando'
        ? 'Conectando…'
        : estado === 'no_emparejado'
          ? 'Pantalla sin emparejar'
          : 'Sin conexión con el sistema. Reintentando…',
  )
  const color = $derived(
    estado === 'conectado' ? 'bg-green-600' : estado === 'conectando' ? 'bg-amber-500' : 'bg-red-600',
  )
</script>

<p role="status" aria-live="polite" class="flex items-center gap-2 text-lg font-medium">
  <span class="inline-block size-3 rounded-full {color}" aria-hidden="true"></span>
  <span>{texto}</span>
</p>
