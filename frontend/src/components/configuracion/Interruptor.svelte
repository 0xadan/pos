<script lang="ts">
  // Interruptor del lienzo 00f4 (ConfFiado, ConfPreciosStock…): 52 × 30, perilla de 24, verde `marca` encendido. Es una
  // casilla nativa con otra cara: se sigue leyendo como casilla (Tab, espacio, `check()` de las pruebas) y el nombre accesible
  // va en `etiqueta`. Se opera con el mouse o el dedo en un área de 52 × 44 (ADR 0028).
  interface Props {
    checked: boolean
    etiqueta: string
    id?: string
    disabled?: boolean
    testid?: string
    clave?: string
    onchange?: (valor: boolean) => void
  }
  let { checked = $bindable(), etiqueta, id, disabled = false, testid, clave, onchange }: Props = $props()
</script>

<span class="relative inline-flex h-[2.75em] w-[3.25em] flex-none items-center justify-center">
  <input
    {id}
    type="checkbox"
    class="interruptor"
    aria-label={etiqueta}
    {disabled}
    data-testid={testid}
    data-clave={clave}
    bind:checked
    onchange={(ev) => onchange?.(ev.currentTarget.checked)}
  />
</span>

<style>
  .interruptor {
    appearance: none;
    position: relative;
    margin: 0;
    flex: none;
    width: 3.25em;
    height: 1.875em;
    border-radius: 999px;
    background: var(--color-borde-fuerte);
    cursor: pointer;
    transition: background-color 120ms;
  }
  .interruptor::before {
    content: '';
    position: absolute;
    top: 0.1875em;
    left: 0.1875em;
    width: 1.5em;
    height: 1.5em;
    border-radius: 999px;
    background: #fff;
    box-shadow: 0 1px 2px rgb(0 0 0 / 0.2);
    transition: transform 120ms;
  }
  .interruptor:checked {
    background: var(--color-marca);
  }
  .interruptor:checked::before {
    transform: translateX(1.375em);
  }
  .interruptor:disabled {
    opacity: 0.6;
    cursor: default;
  }
</style>
