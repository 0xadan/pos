<script lang="ts" generics="T extends string">
  // Chips de filtro de gestión (guía §3.2; lienzo Productos): 48 alto, padding 0 16, radio 999, 15/600,
  // separación 8; el elegido con borde 2 px azul, fondo selección y texto info. A diferencia de marco/Pildoras
  // (modales de la caja), se llega con Tab: en gestión no hay lector que proteger.
  interface Props {
    opciones: readonly { id: T; texto: string; enlace?: boolean }[]
    elegido: T | null
    onElegir: (id: T) => void
    /** Nombre accesible del grupo. */
    etiqueta: string
    testid?: string
    deshabilitado?: boolean
    /** Ancho mínimo de 72 (bocetos ConfigImpresora/ConfigImpresion: chips de un número). */
    anchoMinimo?: boolean
    /** 'marca' (por defecto, lienzo 00f4): elegido con borde verde y fondo `marca-tinte`. 'foco' es el azul de antes. */
    tono?: 'foco' | 'marca'
    /** Con `tono` 'marca': tilde delante del elegido (ConfImpresion). */
    tilde?: boolean
    /** Cuenta ámbar a la derecha del rótulo (lienzo 00f4, ProvListaPanel: «Por pagar 3»); con 0 o sin dato no se ve. */
    cuentas?: Partial<Record<T, number>>
  }
  let { opciones, elegido, onElegir, etiqueta, testid, deshabilitado = false, anchoMinimo = false, tono = 'marca', tilde = false, cuentas }: Props = $props()

  const CLASE_ELEGIDO = $derived(tono === 'marca' ? 'border-2 border-marca bg-marca-tinte text-marca' : 'border-2 border-foco bg-seleccion text-info-texto')
  const CLASE_LIBRE = 'border border-borde bg-superficie text-tinta hover:bg-fondo'
</script>

<div class="flex flex-wrap gap-[0.5em]" role="radiogroup" aria-label={etiqueta} data-testid={testid}>
  {#each opciones as o (o.id)}
    <button
      type="button"
      role="radio"
      aria-checked={o.id === elegido}
      disabled={deshabilitado}
      data-testid={testid ? `${testid}-${o.id}` : undefined}
      class="g-chip h-[3.2em] rounded-full leading-[normal] font-semibold whitespace-nowrap transition-colors duration-[120ms] disabled:opacity-60 {o.enlace
        ? `px-[0.75em] text-[0.875em] underline hover:text-tinta ${o.id === elegido ? 'text-marca' : 'text-tinta-2'}`
        : `${anchoMinimo ? 'min-w-[4.8em]' : 'min-w-[3em]'} px-[1.0667em] text-[0.9375em] ${o.id === elegido ? CLASE_ELEGIDO : CLASE_LIBRE}`}"
      onclick={() => onElegir(o.id)}>{#if tilde && o.id === elegido}<span aria-hidden="true">✓ </span>{/if}{o.texto}{#if (cuentas?.[o.id] ?? 0) > 0}<span class="num ml-[0.5em] inline-flex h-[1.4667em] min-w-[1.4667em] items-center justify-center rounded-full bg-aviso px-[0.4em] text-[0.8667em] font-bold text-white" data-testid={testid ? `${testid}-${o.id}-cuenta` : undefined}>{cuentas?.[o.id]}</span>{/if}</button
    >
  {/each}
</div>
