<script lang="ts">
  // Llaves de la caja (features.json), en «Caja y teclas» bajo los atajos: agrupar escaneos, velocidad del lector,
  // más usados y búsqueda. Mismo guardado con PIN de siempre (RN-21). T-DIS-10 (propuesta 0057); antes en «Opciones».
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_DIAS_MAS_VENDIDOS, parsearDiasMasVendidos } from '../../lib/configuracionVista'
  import type { GuardarSeccion, ParteGuardado } from './comun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import FilaAjuste from './FilaAjuste.svelte'
  import Interruptor from './Interruptor.svelte'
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
    // La velocidad del lector pasó a Diagnóstico (lienzo 00f4).
    const cantidad = enteroDe(b.cantidad)
    const dias = enteroDe(b.dias)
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
        mas_usados: { cantidad, dias },
        ...(diasBusqueda !== null ? { busqueda: { tolerante: b.busqueda_tolerante, dias_mas_vendidos: diasBusqueda } } : {}),
      },
    }
  }

  /** Resultado del guardado compartido: con éxito, el formulario vuelve a los valores guardados. El «Guardado.» y los errores
   * los muestra una sola vez el aviso de la sección (Atajos); acá solo queda el error de cada campo. */
  export function terminar(e: string, _err: string): void {
    estado = ''
    error = ''
    if (e !== '') b = inicial()
  }
</script>

<section aria-label="Lector y búsqueda" class="flex shrink-0 flex-col overflow-hidden rounded-[0.75em] border border-borde bg-superficie leading-[normal]" data-testid="flags-caja">
  <h3 class="m-0 border-b border-superficie-2 bg-suave px-[1.3846em] pt-[0.7692em] pb-[0.6154em] text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">Lector y búsqueda</h3>
  {#if flags.pendienteReinicio}<div class="p-[0.75em]"><AvisoReinicio /></div>{/if}
  {#if error || estado}<div class="p-[0.75em]"><Resultado {estado} {error} /></div>{/if}
  {#if editables.has('mas_usados')}
    <FilaAjuste titulo="Botones de lo más vendido" detalle="Los que aparecen en la caja para tocar rápido." testid="flag-mas_usados">
      Mostrar los
      <input id="flag-mas-cantidad" class="campo-gestion num h-[2.8235em] w-[4.2353em] text-right" inputmode="numeric" aria-label="Cuántos productos" value={b.cantidad} oninput={(ev) => (b.cantidad = ev.currentTarget.value)} data-clave="mas_usados" />
      de los últimos
      <input id="flag-mas-dias" class="campo-gestion num h-[2.8235em] w-[4.2353em] text-right" inputmode="numeric" aria-label="Días" value={b.dias} oninput={(ev) => (b.dias = ev.currentTarget.value)} data-clave="mas_usados" />
      días
    </FilaAjuste>
  {/if}
  {#if editables.has('busqueda')}
    <FilaAjuste titulo="Al buscar, primero lo más vendido" detalle="Ordena los resultados por lo vendido en estos días." error={errorBusqueda || undefined} idError="flag-busqueda-dias-error" testid="flag-busqueda_dias">
      <input
        id="flag-busqueda-dias"
        class="campo-gestion num h-[2.8235em] w-[4.2353em] text-right"
        inputmode="numeric"
        autocomplete="off"
        aria-label="Días para ordenar la búsqueda"
        value={b.busqueda_dias}
        oninput={(ev) => {
          b.busqueda_dias = ev.currentTarget.value
          errorBusqueda = ''
        }}
        aria-invalid={errorBusqueda ? 'true' : undefined}
        aria-describedby={errorBusqueda ? 'flag-busqueda-dias-error' : undefined}
        data-clave="busqueda"
      />
      días
    </FilaAjuste>
  {/if}
  {#if editables.has('agrupar_escaneos')}
    <FilaAjuste titulo="Juntar escaneos repetidos" detalle="Si pasás dos veces el mismo producto, suma 2 en la misma línea." ultima={!editables.has('busqueda')} testid="flag-agrupar_escaneos">
      <Interruptor bind:checked={b.agrupar_escaneos} etiqueta="Juntar escaneos repetidos" />
    </FilaAjuste>
  {/if}
  {#if editables.has('busqueda')}
    <FilaAjuste titulo="Encontrar aunque esté mal escrito" detalle="Por ejemplo, «yerva» encuentra «Yerba»." ultima testid="flag-busqueda">
      <Interruptor bind:checked={b.busqueda_tolerante} etiqueta="Encontrar aunque esté mal escrito" />
    </FilaAjuste>
  {/if}
</section>
