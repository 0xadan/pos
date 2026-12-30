<script lang="ts">
  // Láminas 04e «Cuenta que cobra»: con una sola, el renglón no se toca.
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  interface Cuenta {
    id: number
    nombre: string
    alias?: string | null
  }

  let { cuentas, elegida, ocupado, elegir }: { cuentas: Cuenta[]; elegida: Cuenta | undefined; ocupado: boolean; elegir: (id: number) => void } = $props()

  let abierta = $state(false)
</script>

<h2 class="rotulo primero">Cuenta que cobra</h2>
{#snippet datos(c: Cuenta)}
  <Icono nombre="cobro" /><span class="t"><b>{c.nombre}</b>{#if c.alias}<small>{c.alias}</small>{/if}</span>
{/snippet}

{#if elegida}
  <div class="panel">
    {#if cuentas.length < 2}
      <!-- Una sola: no hay qué elegir, pero no es algo apagado. -->
      <div class="renglon">{@render datos(elegida)}</div>
    {:else}
      <button type="button" class="renglon" disabled={ocupado} onclick={() => (abierta = true)}>
        {@render datos(elegida)}<Icono nombre="ir" clase="ir" />
      </button>
    {/if}
  </div>
{/if}

{#if abierta}
  <Hoja titulo="Cuenta que cobra" cerrar={() => (abierta = false)}>
    <div class="panel" role="radiogroup" aria-label="Cuenta que cobra">
      {#each cuentas as c (c.id)}
        <button
          type="button"
          class="renglon"
          class:elegido={c.id === elegida?.id}
          role="radio"
          aria-checked={c.id === elegida?.id}
          onclick={() => {
            elegir(c.id)
            abierta = false
          }}
        >
          <span class="t"><b>{c.nombre}</b>{#if c.alias}<small>{c.alias}</small>{/if}</span>
          {#if c.id === elegida?.id}<Icono nombre="tilde" />{/if}
        </button>
      {/each}
    </div>
  </Hoja>
{/if}
