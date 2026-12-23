<script lang="ts">
  // Fila de una lista con panel (lienzo 00f4: ProdListaPanel, ProdGruposPanel, ProdRubrosPanel, OfeListaPanel): 68 de alto
  // mínimo, relleno 8×14, línea inferior superficie-2. La fila elegida (la que está abierta en el panel) lleva fondo
  // `marca-tinte` y una barra de 4 px `marca` a la izquierda. Con `href` es un enlace; con `onElegir`, una fila tocable
  // (Enter y espacio). Props:
  //   actual     La fila abierta en el panel (`aria-current`).
  //   marcada    Con `conCasilla`: la casilla de «Elegir varios» tildada.
  //   conCasilla Muestra la casilla de 26 px a la izquierda.
  //   alta       `true` (68 de alto, por defecto) o `false` (64, como las ofertas, con relleno 7×12).
  //   icono      Snippet con lo que va en el cuadrado de 44 de la izquierda (opcional).
  //   children   Cuerpo: título y renglón de detalle.
  //   derecha    Snippet con la columna de la derecha (precio, estado…).
  import type { Snippet } from 'svelte'

  interface Props {
    actual?: boolean
    marcada?: boolean
    conCasilla?: boolean
    alta?: boolean
    href?: string
    onElegir?: () => void
    onCasilla?: () => void
    etiquetaCasilla?: string
    testidCasilla?: string
    casillaBloqueada?: boolean
    etiqueta?: string
    testid?: string
    datos?: Record<string, string>
    icono?: Snippet
    children: Snippet
    derecha?: Snippet
  }
  let { actual = false, marcada = false, conCasilla = false, alta = true, href, onElegir, onCasilla, etiquetaCasilla = 'Elegir', testidCasilla, casillaBloqueada = false, etiqueta, testid, datos, icono, children, derecha }: Props = $props()

  const CLASE = $derived(
    `g-fila-panel flex w-full items-center text-left no-underline leading-[normal] border-b border-superficie-2 text-tinta ${alta ? 'min-h-[4.25em] gap-[0.75em] px-[0.875em] py-[0.5em]' : 'min-h-[4em] gap-[0.625em] px-[0.75em] py-[0.4375em]'} ${
      actual ? 'bg-marca-tinte shadow-[inset_0.25em_0_0_var(--color-marca)]' : marcada ? 'bg-[#f2f7f4]' : 'bg-superficie hover:bg-suave'
    }`,
  )

  function alTeclear(ev: KeyboardEvent): void {
    if (onElegir && (ev.key === 'Enter' || ev.key === ' ') && ev.target === ev.currentTarget) {
      ev.preventDefault()
      onElegir()
    }
  }
</script>

{#snippet contenido()}
  {#if conCasilla}
    <!-- La celda entera (44×44) elige la fila y no abre el panel. -->
    <div role="presentation" class="flex size-[2.75em] flex-none items-center justify-center" onclick={(ev) => ev.stopPropagation()}>
      <label class="flex size-[2.75em] cursor-pointer items-center justify-center">
        <input
          type="checkbox"
          class="casilla-marca m-0 size-[1.625em] flex-none cursor-pointer disabled:cursor-default"
          aria-label={etiquetaCasilla}
          data-testid={testidCasilla}
          checked={marcada}
          disabled={casillaBloqueada}
          onchange={(ev) => {
            onCasilla?.()
            ev.currentTarget.checked = marcada
          }}
        />
      </label>
    </div>
  {/if}
  {#if icono}{@render icono()}{/if}
  <span class="flex min-w-0 flex-1 flex-col gap-[0.1875em]">{@render children()}</span>
  {#if derecha}{@render derecha()}{/if}
{/snippet}

{#if href}
  <a {href} class={CLASE} aria-current={actual ? 'true' : undefined} aria-label={etiqueta} data-testid={testid} {...datos}>{@render contenido()}</a>
{:else}
  <div
    role="link"
    tabindex="0"
    class="{CLASE} {onElegir ? 'cursor-pointer' : ''}"
    aria-current={actual ? 'true' : undefined}
    aria-label={etiqueta}
    data-testid={testid}
    {...datos}
    onclick={onElegir}
    onkeydown={alTeclear}
  >{@render contenido()}</div>
{/if}
