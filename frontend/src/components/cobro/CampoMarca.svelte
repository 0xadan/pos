<script lang="ts">
  // «Marca» de la tarjeta a mano, en el cobro del ticket y en el de una deuda: se escribe o se elige. La flecha es la de
  // las listas del sistema; la del navegador queda invisible encima, así se abre igual con el mouse.
  import Campo from '../base/Campo.svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    id: string
    value: string
    disabled?: boolean
    error?: string | null
    class?: string
    oninput: (ev: Event) => void
  }
  const { id, value, disabled = false, error = null, class: clase = '', oninput }: Props = $props()

  const MARCAS = ['Visa', 'Mastercard', 'Naranja', 'Cabal', 'Amex', 'Prex', 'Visa Débito', 'Mastercard Débito']
</script>

<Campo {id} rotulo="Marca" {error} {disabled} class={clase}>
    <input
      {id}
      {value}
      {disabled}
      {oninput}
      data-campo="marca"
      data-texto-libre="true"
      list="{id}-sugeridas"
      placeholder="Visa, Mastercard…"
      autocomplete="off"
      spellcheck="false"
      aria-invalid={error ? 'true' : undefined}
      aria-describedby={error ? `${id}-error` : undefined}
      class="sin-aro w-full min-w-0 border-0 bg-transparent p-0 text-texto font-medium outline-none [&::-webkit-calendar-picker-indicator]:opacity-0"
    />
    <Icono nombre="abajo" tamano={15} class="pointer-events-none -ml-5 shrink-0 text-tinta-suave" />
    <datalist id="{id}-sugeridas">
      {#each MARCAS as m (m)}
        <option value={m}></option>
      {/each}
    </datalist>
</Campo>
