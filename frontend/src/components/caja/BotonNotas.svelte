<script lang="ts">
  // Botón «Notas · N» del encabezado (C-Venta; T-PC4-08, RF-91): siempre a la vista, con la cantidad si hay
  // pendientes. No toma el foco (RN-15).
  import { botonNotas } from '../../lib/notasTurno'
  import Boton from '../base/Boton.svelte'

  let { cantidad, onAbrir }: { cantidad: number; onAbrir: () => void } = $props()

  const etiqueta = $derived(cantidad === 0 ? 'Notas' : `${botonNotas(cantidad)} ${cantidad === 1 ? 'pendiente' : 'pendientes'}. Ver notas`)
</script>

<Boton variante="fantasma" tamano="chico" class="h-8!" sinFoco icono="nota" data-testid="boton-notas" aria-label={etiqueta} onclick={onAbrir}>
  <span class="tabular-nums">{cantidad === 0 ? 'Notas' : `Notas · ${cantidad}`}</span>
</Boton>
