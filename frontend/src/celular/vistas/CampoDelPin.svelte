<script lang="ts">
  import { onMount } from 'svelte'
  import Icono from '../componentes/Icono.svelte'

  let { de, value = $bindable(''), error }: { de: string; value?: string; error: string | null } = $props()

  let campo = $state<HTMLInputElement>()
  onMount(() => campo?.focus())
  // Un PIN rechazado queda marcado para escribir encima.
  $effect(() => {
    if (error !== null) campo?.select()
  })
</script>

<label class="campo" class:mal={error !== null}>
  <span>PIN de {de}</span>
  <span class="caja">
    <input
      bind:this={campo}
      bind:value
      type="password"
      inputmode="numeric"
      name="pin"
      autocomplete="off"
      maxlength="8"
      aria-invalid={error !== null}
      aria-describedby={error !== null ? 'e-pin' : undefined}
    />
  </span>
  {#if error !== null}<span class="ayuda" id="e-pin" role="alert"><Icono nombre="error" />{error}</span>{/if}
</label>
