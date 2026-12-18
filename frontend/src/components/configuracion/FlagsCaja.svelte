<script lang="ts">
  // Llaves de la caja (features.json), en «Caja y teclas» bajo los atajos: agrupar escaneos, velocidad del lector,
  // más usados y búsqueda. Mismo guardado con PIN de siempre (RN-21). T-DIS-10 (propuesta 0057); antes en «Opciones».
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_DIAS_MAS_VENDIDOS, UMBRAL_LECTOR_MAX_MS, UMBRAL_LECTOR_MIN_MS, parsearDiasMasVendidos, parsearUmbralLector } from '../../lib/configuracionVista'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import { CLASE_SECCION, type GuardarSeccion, type ParteGuardado } from './comun'
  import { CASILLA, NOMBRES } from './flagsComun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import Resultado from './Resultado.svelte'

  // `guardar` ya no se usa: el botón de la sección («Guardar · PIN» arriba, en Atajos) guarda todo con un solo PIN (T-DIS-19).
  let { flags }: { flags: Configuracion['flags']; guardar?: GuardarSeccion } = $props()

  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  function inicial() {
    const v = flags.valores
    const mas = v.mas_usados as { cantidad: number; dias: number }
    const busq = (v.busqueda ?? { tolerante: true, dias_mas_vendidos: 30 }) as { tolerante: boolean; dias_mas_vendidos: number }
    return {
      agrupar_escaneos: v.agrupar_escaneos as boolean,
      umbral: String(v.lector_umbral_ms),
      cantidad: String(mas.cantidad),
      dias: String(mas.dias),
      busqueda_tolerante: busq.tolerante,
      busqueda_dias: String(busq.dias_mas_vendidos),
    }
  }

  let b = $state(untrack(inicial))
  let estado = $state('')
  let error = $state('')
  // T-PC5-11 (RF-87, ConfigOpcionesBusquedaError): el error de rango va bajo su campo.
  let errorBusqueda = $state('')

  function enteroDe(t: string): number | null {
    return /^\d{1,6}$/.test(t.trim()) ? Number(t.trim()) : null
  }

  /** Valida y devuelve las claves a guardar (el botón de la sección las guarda junto con los atajos). */
  export function preparar(): ParteGuardado | 'invalido' {
    estado = ''
    error = ''
    errorBusqueda = ''
    // El rango se exige solo si se cambia, igual que en el backend.
    const guardado = inicial().umbral
    const umbral = b.umbral === guardado ? Number(guardado) : parsearUmbralLector(b.umbral)
    const cantidad = enteroDe(b.cantidad)
    const dias = enteroDe(b.dias)
    if (umbral === null) {
      error = `La velocidad del lector va de ${UMBRAL_LECTOR_MIN_MS} a ${UMBRAL_LECTOR_MAX_MS} ms.`
      return 'invalido'
    }
    if (cantidad === null || dias === null) {
      error = 'Revisá los números.'
      return 'invalido'
    }
    const diasBusqueda = editables.has('busqueda') ? parsearDiasMasVendidos(b.busqueda_dias) : null
    if (editables.has('busqueda') && diasBusqueda === null) {
      errorBusqueda = MENSAJE_DIAS_MAS_VENDIDOS
      return 'invalido'
    }
    return {
      nombre: 'flags',
      cambios: {
        agrupar_escaneos: b.agrupar_escaneos,
        lector_umbral_ms: umbral,
        mas_usados: { cantidad, dias },
        ...(diasBusqueda !== null ? { busqueda: { tolerante: b.busqueda_tolerante, dias_mas_vendidos: diasBusqueda } } : {}),
      },
    }
  }

  /** Resultado del guardado compartido: con éxito, el formulario vuelve a los valores guardados. */
  export function terminar(e: string, err: string): void {
    estado = e
    error = err
    if (e !== '') b = inicial()
  }
</script>

{#snippet campo(clave: string, id: string, etiqueta: string, valor: () => string, poner: (v: string) => void)}
  <CampoGestion {etiqueta} para={id}>
    <input {id} class="campo-gestion h-[2.8235em]" inputmode="numeric" value={valor()} oninput={(ev) => poner(ev.currentTarget.value)} data-clave={clave} />
  </CampoGestion>
{/snippet}

<section aria-label="Lector y búsqueda" class="{CLASE_SECCION} shrink-0 gap-[0.75em] px-[1.125em] pt-[1em] pb-[1.25em]" data-testid="flags-caja">
  <div class="flex items-center justify-between gap-[0.75em]">
    <h3 class="etiqueta-campo m-0">Lector y búsqueda</h3>
  </div>
  {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
  <Resultado {estado} {error} />
  <div class="grid grid-cols-3 items-start gap-x-[0.875em] gap-y-[0.75em]">
    {#if editables.has('lector_umbral_ms')}
      <div data-testid="flag-lector_umbral_ms">
        {@render campo('lector_umbral_ms', 'flag-umbral', NOMBRES.lector_umbral_ms, () => b.umbral, (v) => (b.umbral = v))}
      </div>
    {/if}
    {#if editables.has('mas_usados')}
      <div class="grid grid-cols-2 gap-[0.75em]" data-testid="flag-mas_usados">
        {@render campo('mas_usados', 'flag-mas-cantidad', 'Más usados: cantidad', () => b.cantidad, (v) => (b.cantidad = v))}
        {@render campo('mas_usados', 'flag-mas-dias', 'Más usados: días', () => b.dias, (v) => (b.dias = v))}
      </div>
    {/if}
    {#if editables.has('busqueda')}
      <div data-testid="flag-busqueda_dias">
        <CampoGestion etiqueta="Búsqueda: más vendidos (días)" para="flag-busqueda-dias" error={errorBusqueda || undefined}>
          <input
            id="flag-busqueda-dias"
            class="campo-gestion h-[2.8235em]"
            inputmode="numeric"
            autocomplete="off"
            value={b.busqueda_dias}
            oninput={(ev) => {
              b.busqueda_dias = ev.currentTarget.value
              errorBusqueda = ''
            }}
            aria-invalid={errorBusqueda ? 'true' : undefined}
            aria-describedby={errorBusqueda ? 'flag-busqueda-dias-error' : undefined}
            data-clave="busqueda"
          />
        </CampoGestion>
      </div>
    {/if}
  </div>
  <div class="grid grid-cols-3 items-start gap-[0.25em]">
    {#if editables.has('agrupar_escaneos')}
      <label class="flex min-h-[2.75em] items-center gap-[0.75em]" data-testid="flag-agrupar_escaneos">
        <input type="checkbox" class={CASILLA} bind:checked={b.agrupar_escaneos} />
        {NOMBRES.agrupar_escaneos}
      </label>
    {/if}
    {#if editables.has('busqueda')}
      <label class="flex min-h-[2.75em] items-center gap-[0.75em]" data-testid="flag-busqueda">
        <input type="checkbox" class={CASILLA} bind:checked={b.busqueda_tolerante} />
        {NOMBRES.busqueda}
      </label>
    {/if}
  </div>
</section>
