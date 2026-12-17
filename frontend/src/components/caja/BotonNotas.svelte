<script lang="ts">
  // Botón azul «N notas» de la cabecera (T-PC4-08; RF-91; dibujos CajaAvisoTrasNotas y CajaNotasConCliente). Tiene la
  // forma de «N sin facturar» y va a su izquierda. Aparece en lugar de la banda cuando hay cliente asignado o la nota
  // se cerró con ✕; nunca están los dos a la vez (lib/notasTurno `presentacion`). No toma el foco (RN-15).
  import { botonNotas } from '../../lib/notasTurno'

  let { cantidad, onAbrir }: { cantidad: number; onAbrir: () => void } = $props()

  const etiqueta = $derived(`${botonNotas(cantidad)} ${cantidad === 1 ? 'pendiente' : 'pendientes'}. Ver notas`)
</script>

<button
  type="button"
  tabindex="-1"
  data-testid="boton-notas"
  aria-label={etiqueta}
  class="flex h-[3.15em] min-h-[44px] items-center gap-[0.45em] rounded-[8px] border border-info-borde bg-info-fondo px-[0.8em] text-[0.875em] font-semibold text-info-texto hover:brightness-95"
  onmousedown={(ev) => ev.preventDefault()}
  onclick={onAbrir}
>
  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 4h14v10l-5 6H5z"></path><path d="M14 20v-6h5"></path></svg>
  <span class="tabular-nums">{botonNotas(cantidad)}</span>
</button>
