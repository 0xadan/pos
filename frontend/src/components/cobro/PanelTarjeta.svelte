<script lang="ts">
  // Tarjeta (lienzo K-Tarjeta-Point y -a-mano): «Con el Point / A mano», la terminal o cuenta, los datos del cupón a
  // mano (RF-77), cuotas y recargo (RF-53). Solo presentación: los handlers y los importes (recargo y total, con
  // aritmética entera) llegan de ModalCobro.
  import { onDestroy, type Snippet } from 'svelte'
  import { teclado } from '../../stores/teclado.svelte'
  import { crearDigitoDiferido } from '../../teclado/digitoDiferido'
  import { UMBRAL_POR_DEFECTO_MS } from '../../teclado/lector'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import type { CampoTramo } from '../../lib/tramosCobro'
  import { porcentajeDePb, type RecargoCuotas } from '../../lib/recargosCuotas'
  import Aviso from '../base/Aviso.svelte'
  import Campo from '../base/Campo.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Icono from '../base/Icono.svelte'
  import CampoMarca from './CampoMarca.svelte'
  import CuotasElegir from './CuotasElegir.svelte'
  import { formatearPantalla } from '../../lib/dinero'

  interface Props {
    tramoId: number
    integrada: boolean
    enviando: boolean
    manual: { aviso: string } | null
    valores: { marca: string; cuotas: string; recargoPct: string; lote: string; cupon: string }
    /** Textos ya formateados: «—» si el recargo todavía no es válido. */
    recargoTexto: string
    totalTexto: string
    /** La terminal elegida puede cobrar con Point: se elige «Con el Point» o «A mano». */
    hayPoint: boolean
    /** La cuenta elegida también cobra cargando el cupón a mano. */
    admiteAMano?: boolean
    onModo: (aMano: boolean) => void
    onCampo: (campo: CampoTramo, ev: Event) => void
    /** Mensaje del backend si el lote y cupón ya se usaron (va en el campo). */
    errorCupon?: string | null
    /** Falta la marca: va en su campo (U-097). */
    errorMarca?: string | null
    /** Se cargan lote y cupón (propuesta 0140). */
    controlarLotes?: boolean
    cuenta: Snippet
    /** Tabla del Dueño; vacía: cuotas y recargo se escriben a mano. */
    recargos?: RecargoCuotas[]
  }
  const { tramoId, integrada, enviando, manual, valores, recargoTexto, totalTexto, hayPoint, admiteAMano = true, onModo, onCampo, errorCupon = null, errorMarca = null, controlarLotes = false, cuenta, recargos = [] }: Props = $props()

  /** Con la tabla del Dueño, el recargo lo pone ModalCobro. */
  function ponerCuotas(n: string): void {
    onCampo('cuotas', { currentTarget: { value: n } } as unknown as Event)
  }

  const conTabla = $derived(recargos.length > 0)
  const deTabla = $derived(recargos.map((x) => ({ id: String(x.cuotas), nombre: String(x.cuotas) })))
  const fila = $derived(recargos.find((x) => String(x.cuotas) === valores.cuotas) ?? null)
  const reglaRecargo = $derived.by(() => {
    if (fila === null) return ''
    const n = fila.cuotas === 1 ? '1 cuota' : `${fila.cuotas} cuotas`
    return fila.recargoPb === 0 ? `${n}: sin recargo` : `Recargo por ${n}: ${porcentajeDePb(fila.recargoPb)} %`
  })

  /**
   * Con el foco en el grupo, escribir el número elige esas cuotas de la tabla («12» también), sin Tab (RN-15). ← → no:
   * el foco cae solo acá con el Point y las flechas cambian de medio (teclado/caja.ts).
   */
  // El primer dígito de una lectura del lector no se distingue: el número se usa recién cuando no vino una ráfaga.
  const digito = crearDigitoDiferido({
    umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
    esDeRafaga,
    hacer: (escritos) => {
      let n = valores.cuotas
      for (const d of escritos) n = [n + d, d].find((x) => recargos.some((r) => String(r.cuotas) === x)) ?? n
      if (n !== valores.cuotas) ponerCuotas(n)
    },
  })
  onDestroy(digito.cancelar)

  function alTeclearCuotas(ev: KeyboardEvent): void {
    if (!enviando) digito.alTeclear(ev)
  }

  function elegirCuotas(n: string): void {
    digito.cancelar()
    ponerCuotas(n)
  }

  const marcaJunto = $derived(!integrada && !controlarLotes)
</script>

{#snippet campoMarca(clase: string)}
  <CampoMarca id="cobro-tarjeta-marca-{tramoId}" class={clase} error={errorMarca} value={valores.marca} oninput={(ev) => onCampo('marca', ev)} />
{/snippet}

<div class="flex flex-col gap-3" data-testid="cobro-tarjeta">
  {#if manual}
    <Aviso tipo="atencion" testid="aviso-point-manual" texto={manual.aviso} />
  {/if}
  {#if hayPoint}
    <FilaBotones
      etiqueta="Cómo se cobra la tarjeta"
      opciones={[{ id: 'point', nombre: 'Con el Point' }, { id: 'mano', nombre: 'A mano', deshabilitado: !admiteAMano }]}
      elegido={integrada ? 'point' : 'mano'}
      onElegir={(id) => onModo(id === 'mano')}
      deshabilitado={enviando}
      estirar
      sinFoco
      conTab
      class="[&>button]:h-8"
    />
  {/if}

  {@render cuenta()}
  {#if !integrada && controlarLotes}
    <div class="flex items-start gap-3">
      {@render campoMarca('min-w-0 flex-1')}
      <Campo id="cobro-tarjeta-lote-{tramoId}" rotulo="Lote" class="min-w-0 flex-1" data-texto-libre="true" inputmode="numeric" value={valores.lote} oninput={(ev) => onCampo('lote', ev)} />
      <Campo id="cobro-tarjeta-cupon-{tramoId}" rotulo="Cupón" error={errorCupon} class="min-w-0 flex-1" data-texto-libre="true" inputmode="numeric" value={valores.cupon} oninput={(ev) => onCampo('cupon', ev)} />
    </div>
  {/if}

  <!-- Sin lotes, la marca va en el mismo renglón que las cuotas y toma el ancho que sobra. -->
  <div class="flex flex-wrap items-start gap-3">
  {#if marcaJunto}{@render campoMarca('min-w-52 flex-1')}{/if}
  {#if conTabla}
    <div>
      <div class="mb-0.75 text-minimo font-semibold text-tinta-suave" aria-hidden="true">Cuotas</div>
      <div class="flex flex-wrap items-center gap-x-5 gap-y-1">
        <!-- El foco del teclado va al grupo: un número elige las cuotas. -->
        <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
        <div role="group" aria-label="Cuotas" tabindex="0" data-campo="cuotas" data-cuotas={valores.cuotas} class="rounded-control" onkeydown={alTeclearCuotas}>
          <FilaBotones etiqueta="Cantidad de cuotas" opciones={deTabla} elegido={valores.cuotas} onElegir={elegirCuotas} deshabilitado={enviando} sinFoco class="[&>button]:h-8.5 [&>button]:w-8.5" />
        </div>
        <span class="flex min-w-0 items-center gap-1.5 text-control text-tinta-suave" data-testid="cobro-recargo-fijo">
          <Icono nombre="candado" tamano={15} /><span><b class="text-tinta">{reglaRecargo}</b></span>
        </span>
      </div>
      <span class="sr-only">Recargo <span data-testid="cobro-tarjeta-recargo">{recargoTexto}</span>, total tarjeta <span data-testid="cobro-tarjeta-total">{totalTexto}</span></span>
    </div>
  {:else}
    <CuotasElegir id="cobro-tarjeta-cuotas-{tramoId}" valor={valores.cuotas} {enviando} onCambiar={(_, ev) => onCampo('cuotas', ev)} />
    <Campo
      id="cobro-tarjeta-recargo-pct-{tramoId}"
      rotulo="Recargo (%)"
      class="w-24"
      derecha
      inputmode="decimal"
      value={valores.recargoPct}
      oninput={(ev) => onCampo('recargoPct', ev)}
    />
    <!-- Sin recargo no se repite el total de la franja. -->
    <span
      class={recargoTexto === formatearPantalla(0)
        ? 'sr-only'
        : `flex items-center justify-end gap-3 text-control whitespace-nowrap text-tinta-suave ${marcaJunto ? 'basis-full' : 'h-8.5 min-w-max flex-1 self-end'}`}
    >
      <span>Recargo <b class="text-tinta" data-testid="cobro-tarjeta-recargo">{recargoTexto}</b></span>
      <span>Total tarjeta <b class="text-panel text-tinta" data-testid="cobro-tarjeta-total">{totalTexto}</b></span>
    </span>
  {/if}
  </div>
</div>
