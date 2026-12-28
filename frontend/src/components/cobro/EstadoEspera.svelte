<script lang="ts">
  // Cuerpo de una espera de cobro (láminas K-Espera-*). Esperando: tarjeta con el ícono del medio, título, texto, la
  // cuenta regresiva y «Revisar ahora». Con un problema: aviso (rojo si terminó sin pago, ámbar si sigue) y los
  // botones abajo. Con `lista` (transferencias encontradas): encabezado, lista y botones. Nunca solo color: ícono y
  // título. Los botones no toman el foco (RN-15).
  import type { Snippet } from 'svelte'
  import { NO_SE_PUDO_CANCELAR, type VisualEspera } from '../../lib/estadoVisualEspera'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import type { NombreIcono } from '../base/iconos'

  interface Props {
    visual: VisualEspera
    iconoMedio: NombreIcono
    /** El problema es de tiempo (esperar, ventana terminada): reloj en lugar de triángulo. */
    deTiempo?: boolean
    /** testid del alias o CVU destacado dentro del texto (transferencia). */
    idDestacado?: string
    /** Mensaje de Mercado Pago (role=status) y su testid; si repite el título, queda solo para el lector de pantalla. */
    mensaje: string
    idMensaje: string
    /** El mensaje no suma a lo que ya dicen el título y el texto: queda solo para el lector de pantalla. */
    mensajeRedundante?: boolean
    error?: string | null
    /** Antes del texto de la tarjeta: terminal y cuotas. */
    detalle?: Snippet
    /** Transferencias encontradas, con su encabezado. */
    lista?: Snippet
    encabezado?: { titulo: string; texto: string }
    /** Píldora con la cuenta regresiva o la ventana. */
    linea?: Snippet
    botones: { id: string; texto: string }[]
    /** Los botones van debajo de la tarjeta, con «cargar a mano» a la derecha (lámina 0128-1), y no adentro. */
    accionesAbajo?: boolean
    enviando: boolean
    onBoton: (id: string) => void
  }
  const {
    visual, iconoMedio, deTiempo = false, idDestacado, mensaje, idMensaje, mensajeRedundante = false, error = null, detalle, lista,
    encabezado, linea, botones, accionesAbajo = false, enviando, onBoton,
  }: Props = $props()

  const conProblema = $derived(visual.tono !== 'espera')
  // Un solo aviso por vez: si no se pudo cancelar, cambia el texto del que ya está.
  const sinCancelar = $derived(conProblema && error?.startsWith(NO_SE_PUDO_CANCELAR) === true)
  const repiteTitulo = $derived(sinCancelar || mensajeRedundante || mensaje.trim().replace(/\.$/, '') === visual.titulo)
  const CAJA = { espera: '', aviso: 'border-atencion-borde bg-atencion-fondo', error: 'border-error-borde bg-error-fondo' } as const
</script>

{#snippet acciones()}
  {#if linea || botones.length > 0}
    <div class="flex flex-wrap items-center gap-2.5">
      {#if linea}
        <span class="inline-flex h-7.5 items-center gap-1.5 rounded-full bg-azul-claro px-3 text-control font-bold whitespace-nowrap text-azul">
          <Icono nombre="reloj" tamano={15} />{@render linea()}
        </span>
      {/if}
      {#each botones as b (b.id)}
        <Boton
          class="h-8! {(lista || accionesAbajo) && b.id === 'manual' ? 'ml-auto' : ''}"
          icono={b.id === 'manual' ? 'candado' : undefined}
          sinFoco
          disabled={enviando}
          onclick={() => onBoton(b.id)}>{b.texto}</Boton
        >
      {/each}
    </div>
  {/if}
{/snippet}

{#snippet estadoMensaje()}
  <p class="m-0 text-control font-semibold text-atencion empty:hidden {repiteTitulo ? 'sr-only' : ''}" role="status" data-testid={idMensaje}>{mensaje}</p>
{/snippet}

{#snippet mensajeEnAviso()}
  <span class={repiteTitulo ? 'sr-only' : 'text-tinta'} role="status" data-testid={idMensaje}>{mensaje}</span>
{/snippet}

{#snippet texto()}
  <span data-testid="estado-espera-texto">{visual.texto}{#if visual.destacado}<b class="text-tinta" data-testid={idDestacado}>{visual.destacado}</b>.{/if}</span>
{/snippet}

{#if conProblema}
  <div class="flex shrink-0 items-center gap-2.5 rounded-control border px-2.5 py-2 text-control {CAJA[visual.tono]}">
    <span aria-hidden="true" data-testid="estado-espera-icono" data-tono={visual.tono} class={visual.tono === 'error' ? 'text-error' : 'text-atencion'}>
      <Icono nombre={deTiempo ? 'reloj' : 'atencion'} tamano={18} />
    </span>
    <span class="min-w-0 flex-1">
      <h3 class="m-0 inline text-control font-bold after:content-['.']" data-testid="estado-espera-titulo">{sinCancelar ? NO_SE_PUDO_CANCELAR : visual.titulo}</h3>
      {@render mensajeEnAviso()}
      {#if sinCancelar}
        <span class="text-tinta-suave" role="alert" data-testid="estado-espera-texto">{error?.slice(NO_SE_PUDO_CANCELAR.length + 2)}</span>
      {:else}
        <span class="text-tinta-suave">{@render texto()}</span>
      {/if}
    </span>
  </div>
{/if}

{#if lista && encabezado}
  <div>
    <h3 class="m-0 text-panel font-bold" data-testid={conProblema ? undefined : 'estado-espera-titulo'}>{encabezado.titulo}</h3>
    <p class="m-0 text-control text-tinta-suave">{encabezado.texto}</p>
  </div>
  {@render lista()}
  {#if !conProblema}{@render estadoMensaje()}{/if}
  {@render acciones()}
{:else if conProblema}
  {@render acciones()}
{:else}
  <div class="flex shrink-0 items-center gap-4.5 rounded-bloque border border-linea px-4.5 py-4">
    <span aria-hidden="true" data-testid="estado-espera-icono" data-tono={visual.tono} class="text-azul max-sm:hidden">
      <Icono nombre={iconoMedio} tamano={54} grosor={1.5} />
    </span>
    <div class="flex min-w-0 flex-1 flex-col gap-1.5">
      <h3 class="m-0 text-titular font-bold tracking-[-0.01em]" data-testid="estado-espera-titulo">{visual.titulo}</h3>
      <p class="m-0 text-control text-tinta-suave tabular-nums">{@render detalle?.()}{@render texto()}</p>
      {@render estadoMensaje()}
      {#if !accionesAbajo}<div class="mt-0.5 empty:hidden">{@render acciones()}</div>{/if}
    </div>
  </div>
  {#if accionesAbajo}{@render acciones()}{/if}
{/if}

{#if error && error !== mensaje && !sinCancelar}
  <p class="m-0 flex items-center gap-2.5 rounded-control border border-error-borde bg-error-fondo px-2.5 py-2 text-control" role="alert">
    <span aria-hidden="true" class="text-error"><Icono nombre="atencion" tamano={18} /></span>{error}
  </p>
{/if}
