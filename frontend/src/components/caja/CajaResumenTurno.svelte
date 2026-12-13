<script lang="ts">
  // Resumen del turno abierto como dato chico de la cabecera: «Abrió Dueño · 00:54» (T-DIS-02,
  // decisión 1). El fondo fijo y la pantalla quedan para lectores de pantalla. Solo presentación.
  import { formatearPantalla } from '../../lib/dinero'
  import type { Turno } from '../../lib/turno'

  let { turno }: { turno: Turno } = $props()

  const hora = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
</script>

<p class="text-etiqueta text-tinta-3" data-testid="resumen-turno">
  Abrió {turno.usuario.nombre} · {hora.format(new Date(turno.apertura))}
  <span class="sr-only"> Fondo fijo {formatearPantalla(turno.fondoFijoCentavos)}. Pantalla {turno.dispositivo.nombre}.</span>
</p>
