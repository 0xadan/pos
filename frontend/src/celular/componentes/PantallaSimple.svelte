<script lang="ts">
  // Una pantalla de la vista simple (lámina 04f): barra sin flecha, franja, cuerpo, la acción y el pie fijo. En la
  // vista común (ofertas y pedidos) son las mismas, con la flecha arriba y sin el pie.
  import { getContext, type Snippet } from 'svelte'
  import Barra from './Barra.svelte'
  import Franja from './Franja.svelte'
  import PieSimple from './PieSimple.svelte'

  let {
    titulo,
    franja,
    antes = undefined,
    children,
    accion = undefined,
    pie = undefined,
    volver = undefined,
  }: {
    titulo: string
    franja: 'conectado' | 'sin_red'
    /** Lo que no baja con el cuerpo (el buscador). */
    antes?: Snippet
    children: Snippet
    /** Un solo botón principal, justo encima del pie. */
    accion?: Snippet
    /** En vez de «Volver» e «Inicio» (el Inicio). */
    pie?: Snippet
    volver?: () => void
  } = $props()

  const enSimple = getContext<(() => boolean) | undefined>('celular-simple')
  const simple = $derived(enSimple?.() ?? true)
</script>

<Barra {titulo} atras={simple ? undefined : (volver ?? (() => history.back()))} />
<Franja estado={franja} />
{@render antes?.()}
<main class="cuerpo">{@render children()}</main>
{#if accion}<div class="accion-simple">{@render accion()}</div>{/if}
{#if pie}{@render pie()}{:else if simple}<PieSimple {volver} />{/if}
