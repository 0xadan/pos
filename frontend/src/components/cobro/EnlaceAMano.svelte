<script lang="ts">
  // «Confirmar a mano» como enlace dentro del panel previo (relevamiento completo, decisión 4 del Dueño): el pie
  // queda con 2 botones como el lienzo. Mismo comportamiento que el botón de antes (RF-77): cobra sin crear la
  // orden en Mercado Pago; con Point, primero pide los datos de la tarjeta. Área táctil de 44 px; no roba el foco (RN-15).
  interface Props {
    enviando: boolean
    onAMano: () => void
  }
  const { enviando, onAMano }: Props = $props()
</script>

<button
  type="button"
  class="inline-flex min-h-[2.75em] items-center self-center px-[0.75em] text-[1em] font-semibold text-info-texto underline underline-offset-[0.2em] enabled:hover:text-tinta disabled:opacity-60"
  tabindex="-1"
  disabled={enviando}
  data-testid="boton-confirmar-a-mano"
  onmousedown={(ev) => ev.preventDefault()}
  onclick={onAMano}
>
  Confirmar a mano
</button>
