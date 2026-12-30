<script lang="ts">
  // El `<input>` de un importe (va dentro de `.caja`). `value` es lo escrito; lo que se ve sale de lib/montoCampo.
  import type { HTMLInputAttributes } from 'svelte/elements'
  import { montoEditable, montoVisible } from '../lib/montoCampo'

  let { value = $bindable(''), ...resto }: Omit<HTMLInputAttributes, 'value' | 'type'> & { value?: string } = $props()

  let editando = $state(false)

  // En el acto: lo que se teclee enseguida no se mezcla con el cambio de formato.
  function alEnfocar(e: FocusEvent & { currentTarget: HTMLInputElement }): void {
    editando = true
    value = montoEditable(value)
    if (e.currentTarget.value !== value) e.currentTarget.value = value
  }
</script>

<input
  {...resto}
  type="text"
  inputmode="decimal"
  autocomplete="off"
  value={editando ? value : montoVisible(value)}
  oninput={(e) => (value = e.currentTarget.value)}
  onfocus={alEnfocar}
  onblur={() => (editando = false)}
/>
