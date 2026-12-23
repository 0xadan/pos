<script lang="ts">
  // Aviso (S3): ícono, qué pasó, qué se puede hacer y un botón que dice a dónde lleva («Ir a Facturas», nunca «Ver»
  // solo). Rojo = hay que resolver; ámbar = para tener en cuenta; azul = información; gris = sin internet o apagado.
  // En la caja se muestra de a uno, el más urgente.
  import type { Snippet } from 'svelte'
  import Boton from './Boton.svelte'
  import Icono from './Icono.svelte'
  import type { NombreIcono } from './iconos'

  export type TipoAviso = 'info' | 'listo' | 'atencion' | 'error' | 'sin-internet' | 'apagado'

  interface Props {
    tipo: TipoAviso
    /** Qué pasó (en negrita). */
    titulo?: string
    /** El resto de la frase, en tinta suave. */
    texto?: string
    accion?: { texto: string; onclick?: () => void; href?: string; testid?: string }
    /** En lugar de `accion`, o además. */
    acciones?: Snippet
    children?: Snippet
    onCerrar?: () => void
    icono?: NombreIcono
    rol?: 'status' | 'alert'
    testid?: string
    class?: string
  }
  let { tipo, titulo, texto, accion, acciones, children, onCerrar, icono, rol = 'status', testid, class: clase = '' }: Props = $props()

  const TIPOS: Record<TipoAviso, { caja: string; color: string; icono: NombreIcono }> = {
    info: { caja: 'border-info-borde bg-azul-muy-claro', color: 'text-azul', icono: 'info' },
    listo: { caja: 'border-listo-borde bg-listo-fondo', color: 'text-listo', icono: 'listo' },
    atencion: { caja: 'border-atencion-borde bg-atencion-fondo', color: 'text-atencion', icono: 'atencion' },
    error: { caja: 'border-error-borde bg-error-fondo', color: 'text-error', icono: 'atencion' },
    'sin-internet': { caja: 'border-apagado-borde bg-apagado-fondo', color: 'text-apagado', icono: 'sin-internet' },
    apagado: { caja: 'border-apagado-borde bg-apagado-fondo', color: 'text-apagado', icono: 'prohibido' },
  }
  const t = $derived(TIPOS[tipo])
</script>

<div class="flex min-w-0 items-center gap-2.5 rounded-control border px-2.5 py-2 text-control {t.caja} {clase}" role={rol} data-testid={testid} data-tono={tipo === 'atencion' ? 'aviso' : tipo}>
  <Icono nombre={icono ?? t.icono} tamano={18} class={t.color} />
  <span class="min-w-0 flex-1">
    {#if titulo}<b>{titulo}</b>{/if}
    {#if texto}<span class="text-tinta-suave">{texto}</span>{/if}
    {@render children?.()}
  </span>
  {#if acciones}{@render acciones()}{/if}
  {#if accion}
    <Boton tamano="chico" href={accion.href} onclick={accion.onclick} data-testid={accion.testid}>{accion.texto}</Boton>
  {/if}
  {#if onCerrar}<Boton variante="fantasma" tamano="chico" soloIcono icono="cerrar" nombre="Cerrar aviso" onclick={onCerrar} />{/if}
</div>
