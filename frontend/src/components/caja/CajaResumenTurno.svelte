<script lang="ts">
  // Resumen del turno abierto como dato chico de la cabecera: «Abrió Dueño · 00:54» (T-DIS-02,
  // decisión 1). T-DIS-05: el lienzo no lo dibuja, queda solo para lectores de pantalla. Solo presentación.
  import { formatearPantalla } from '../../lib/dinero'
  import type { Turno } from '../../lib/turno'
  import { horaAR } from '../../lib/fechaAR'

  let { turno }: { turno: Turno } = $props()

</script>

<p class="sr-only" data-testid="resumen-turno">
  Abrió {turno.usuario.nombre} · {horaAR(new Date(turno.apertura))}
  <span class="sr-only"> Fondo fijo {formatearPantalla(turno.fondoFijoCentavos)}. Pantalla {turno.dispositivo.nombre}.</span>
</p>
