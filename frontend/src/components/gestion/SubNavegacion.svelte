<script lang="ts" generics="T extends string">
  // Lista fija de secciones de Configuración (lienzo «desde cero», H-): panel de 230 px; la elegida con fondo claro y
  // barra azul; las que tienen algo para resolver llevan triángulo y número (rojo si no puede esperar). Abajo, qué
  // pide guardar. Son enlaces: la sección vive en la ruta.
  import Icono from '../base/Icono.svelte'

  interface MarcaSeccion {
    cantidad: number
    grave?: boolean
  }

  interface Props {
    items: readonly { id: T; texto: string; href: string }[]
    activa: T
    marcas?: Partial<Record<T, MarcaSeccion>>
    etiqueta?: string
    testid?: string
    /** Renglón al pie del panel. */
    pie?: string
  }
  let { items, activa, marcas = {}, etiqueta = 'Secciones', testid = 'subnav', pie }: Props = $props()
</script>

<div class="flex w-57.5 shrink-0 flex-col gap-2.5 overflow-y-auto rounded-bloque border border-linea bg-superficie p-2 [scrollbar-width:thin] max-[1279px]:w-44">
  <nav aria-label={etiqueta} data-testid={testid} class="flex flex-col gap-0.5">
    {#each items as it (it.id)}
      {@const m = marcas[it.id]}
      <a
        href={it.href}
        aria-current={it.id === activa ? 'page' : undefined}
        data-testid="{testid}-{it.id}"
        class="flex min-h-9.5 shrink-0 items-center gap-2 rounded-control px-3 text-control text-tinta no-underline {it.id === activa ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]' : 'font-medium hover:bg-azul-muy-claro'}"
      >
        <span class="min-w-0 flex-1">{it.texto}</span>
        {#if m && m.cantidad > 0}
          <span class="flex items-center gap-1 text-detalle font-semibold {m.grave ? 'text-error' : 'text-atencion'}" data-testid="{testid}-{it.id}-marca">
            <Icono nombre="atencion" tamano={13} />{m.cantidad}<span class="sr-only"> para resolver</span>
          </span>
        {/if}
      </a>
    {/each}
  </nav>
  <span class="flex-1"></span>
  {#if pie}<p class="m-0 text-detalle text-tinta-suave">{pie}</p>{/if}
</div>
