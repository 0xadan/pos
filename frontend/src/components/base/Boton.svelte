<script lang="ts">
  // Botón del sistema (S2). Uno solo principal por pantalla o ventana, más el de crear de cada lista («Producto nuevo»,
  // «Cliente nuevo»…), que va siempre en azul aunque haya un «Guardar» al lado (Dueño, 2026-12-26); lo irreversible confirma con `peligro-lleno`.
  // El atajo NO se escribe: va en `atajo` y aparece al mantener Alt (dentro de un contenedor `.con-teclas`).
  // Con `href` es un enlace. Los atributos de `<button>`/`<a>` (onclick, data-testid, aria-*, type…) pasan tal cual.
  import type { Snippet } from 'svelte'
  import type { HTMLAnchorAttributes, HTMLButtonAttributes } from 'svelte/elements'
  import Icono from './Icono.svelte'
  import type { NombreIcono } from './iconos'

  export type VarianteBoton = 'principal' | 'secundario' | 'fantasma' | 'peligro' | 'peligro-lleno' | 'agregar'
  export type TamanoBoton = 'renglon' | 'chico' | 'encabezado' | 'normal' | 'codigo' | 'grande' | 'cobrar'

  type Props = Omit<HTMLButtonAttributes, 'class'> &
    Pick<HTMLAnchorAttributes, 'href' | 'target' | 'rel' | 'download'> & {
      variante?: VarianteBoton
      /** Alto en px de lámina: renglon 28 · chico 30 · encabezado 34 · normal 36 · codigo 40 · grande 48 · cobrar 62. */
      tamano?: TamanoBoton
      icono?: NombreIcono
      /** Solo ícono: `nombre` es obligatorio (nombre accesible y `title`). */
      soloIcono?: boolean
      nombre?: string
      /** Tecla (o teclas) que se ven al mantener Alt. Siempre las de `config/atajos.json`. */
      atajo?: string | readonly string[]
      /** No toma el foco (caja: el cursor sigue en Código, RN-15). */
      sinFoco?: boolean
      /** Está trabajando («Guardando…»): no se puede tocar pero conserva su color. */
      ocupado?: boolean
      class?: string
      /** El elemento, para enfocarlo. */
      elemento?: HTMLElement
      children?: Snippet
    }

  let {
    variante = 'secundario',
    tamano = 'normal',
    icono,
    soloIcono = false,
    nombre,
    atajo,
    sinFoco = false,
    ocupado = false,
    class: clase = '',
    elemento = $bindable(),
    children,
    href,
    target,
    rel,
    download,
    disabled = false,
    type = 'button',
    tabindex,
    title,
    onmousedown,
    ...resto
  }: Props = $props()

  // Apagado: un solo aspecto en todo el sistema; el borde punteado quiere decir «ahora no se puede» y nada más.
  const APAGADO = 'disabled:border-dashed disabled:border-borde-control disabled:bg-fondo disabled:text-tinta-suave'

  const VARIANTES: Record<VarianteBoton, string> = {
    principal: 'kbd-clara border-azul bg-azul text-white enabled:hover:bg-azul-encima any-link:hover:bg-azul-encima',
    secundario: 'border-borde-control bg-superficie text-tinta enabled:hover:bg-azul-muy-claro any-link:hover:bg-azul-muy-claro',
    fantasma: 'border-transparent bg-transparent text-azul enabled:hover:bg-azul-claro any-link:hover:bg-azul-claro',
    peligro: 'border-error-contorno bg-superficie text-error enabled:hover:bg-error-fondo any-link:hover:bg-error-fondo',
    'peligro-lleno': 'kbd-clara border-error bg-error text-white enabled:hover:bg-error-encima any-link:hover:bg-error-encima',
    agregar: 'border-azul bg-transparent font-bold! text-azul enabled:hover:bg-azul-muy-claro any-link:hover:bg-azul-muy-claro',
  }
  const TAMANOS: Record<TamanoBoton, string> = {
    renglon: 'h-7 rounded-control px-2 text-control font-semibold',
    chico: 'h-7.5 rounded-control px-3 text-control font-semibold',
    encabezado: 'h-8.5 rounded-control px-3 text-control font-semibold',
    normal: 'h-9 rounded-control px-3 text-control font-semibold',
    codigo: 'h-10 rounded-control px-3 text-control font-semibold',
    grande: 'h-12 rounded-bloque px-5.5 text-panel font-extrabold',
    cobrar: 'h-15.5 rounded-bloque px-7 text-titular font-extrabold',
  }
  const CUADRADO: Record<TamanoBoton, string> = {
    renglon: 'w-7 px-0!',
    chico: 'w-7.5 px-0!',
    encabezado: 'w-8.5 px-0!',
    normal: 'w-9 px-0!',
    codigo: 'w-10 px-0!',
    grande: 'w-12 px-0!',
    cobrar: 'w-15.5 px-0!',
  }

  const teclas = $derived(atajo === undefined ? [] : typeof atajo === 'string' ? [atajo] : atajo)
  const clases = $derived(
    `inline-flex shrink-0 cursor-pointer items-center justify-center gap-1.5 whitespace-nowrap border no-underline disabled:cursor-default ${ocupado ? 'disabled:opacity-60' : APAGADO} ${VARIANTES[variante]} ${TAMANOS[tamano]} ${soloIcono ? CUADRADO[tamano] : ''} ${clase}`,
  )
  const tamanoIcono = $derived(tamano === 'renglon' ? 14 : 16)

  function alBajar(ev: MouseEvent & { currentTarget: EventTarget & HTMLButtonElement }): void {
    onmousedown?.(ev)
    if (sinFoco) ev.preventDefault()
  }
</script>

{#snippet contenido()}
  {#if icono}<Icono nombre={icono} tamano={tamanoIcono} />{/if}
  {#if !soloIcono}{@render children?.()}{/if}
  {#each teclas as tecla (tecla)}<kbd class="tecla-alt">{tecla}</kbd>{/each}
{/snippet}

{#if href !== undefined && !disabled}
  <a
    bind:this={elemento}
    {...resto as HTMLAnchorAttributes}
    {href}
    {target}
    rel={rel ?? (target === '_blank' ? 'noopener noreferrer' : undefined)}
    {download}
    class={clases}
    tabindex={sinFoco ? -1 : tabindex}
    aria-label={soloIcono ? nombre : resto['aria-label']}
    title={title ?? (soloIcono ? nombre : undefined)}>{@render contenido()}</a
  >
{:else}
  <button
    bind:this={elemento}
    {...resto}
    {type}
    disabled={disabled || ocupado}
    aria-busy={ocupado ? 'true' : undefined}
    class={clases}
    tabindex={sinFoco ? -1 : tabindex}
    aria-label={soloIcono ? nombre : resto['aria-label']}
    title={title ?? (soloIcono ? nombre : undefined)}
    onmousedown={alBajar}>{@render contenido()}</button
  >
{/if}
