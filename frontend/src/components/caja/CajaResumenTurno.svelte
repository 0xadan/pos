<script lang="ts">
  // Resumen del turno abierto (fondo fijo, apertura, quién abrió y en qué pantalla). Solo presentación.
  import { formatearPantalla } from '../../lib/dinero'
  import type { Turno } from '../../lib/turno'

  let { turno }: { turno: Turno } = $props()

  const fechaHora = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
</script>

<dl
  class="mt-4 grid grid-cols-2 gap-x-6 gap-y-2 rounded-xl bg-white px-5 py-3 text-sm shadow sm:grid-cols-4"
  data-testid="resumen-turno"
>
  <div>
    <dt class="text-slate-500">Fondo fijo</dt>
    <dd class="text-lg font-bold">{formatearPantalla(turno.fondoFijoCentavos)}</dd>
  </div>
  <div>
    <dt class="text-slate-500">Apertura</dt>
    <dd class="font-medium">{fechaHora.format(new Date(turno.apertura))}</dd>
  </div>
  <div>
    <dt class="text-slate-500">Abrió</dt>
    <dd class="font-medium">{turno.usuario.nombre}</dd>
  </div>
  <div>
    <dt class="text-slate-500">Pantalla</dt>
    <dd class="font-medium">{turno.dispositivo.nombre}</dd>
  </div>
</dl>
