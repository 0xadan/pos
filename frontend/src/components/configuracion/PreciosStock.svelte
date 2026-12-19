<script lang="ts">
  // Precios y stock: redondeo de precios calculados, días de precio desactualizado y control de stock (RF-19, RF-45).
  // Mismo guardado con PIN de siempre (RN-21). T-DIS-10 (propuesta 0057); antes en «Opciones».
  // T-DIS-22 (RF-12, ADR 0080): tarjeta «Códigos de barras» con una casilla por fuente del alta por código; la
  // atribución de los datos y las fotos va detrás del «?».
  import { untrack } from 'svelte'
  import { centavosAEntrada, parsearCentavos } from '../../lib/dinero'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_DIAS_MAS_VENDIDOS, parsearDiasMasVendidos } from '../../lib/configuracionVista'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import BotonAyuda from '../gestion/BotonAyuda.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import { CLASE_BOTON, CLASE_SECCION, mensajeDe, type GuardarSeccion } from './comun'
  import { ATRIBUCION_FUENTES_CODIGOS, CASILLA, NOMBRES, NOMBRES_FUENTES_CODIGOS, fuentesCodigosDe } from './flagsComun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let { flags, guardar }: { flags: Configuracion['flags']; guardar: GuardarSeccion } = $props()

  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  function inicial() {
    const v = flags.valores
    return {
      stock_control_global: v.stock_control_global === true,
      redondeo: centavosAEntrada(v.redondeo_precio_multiplo_centavos as number),
      precio_dias: v.precio_desactualizado_dias === undefined ? '' : String(v.precio_desactualizado_dias),
      fuentes: fuentesCodigosDe(v.fuentes_codigos),
    }
  }

  let b = $state(untrack(inicial))
  let estado = $state('')
  let error = $state('')
  // T-PC6-05 (RF-45, HU-15, ConfigOpcionesPrecioError): el error de rango va bajo su campo.
  let errorPrecio = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    errorPrecio = ''
    const redondeo = parsearCentavos(b.redondeo)
    if (redondeo === null) {
      error = 'Revisá los números.'
      return
    }
    const diasPrecio = editables.has('precio_desactualizado_dias') ? parsearDiasMasVendidos(b.precio_dias) : null
    if (editables.has('precio_desactualizado_dias') && diasPrecio === null) {
      errorPrecio = MENSAJE_DIAS_MAS_VENDIDOS
      return
    }
    try {
      estado = await guardar('flags', {
        ...(editables.has('stock_control_global') ? { stock_control_global: b.stock_control_global } : {}),
        redondeo_precio_multiplo_centavos: redondeo,
        ...(diasPrecio !== null ? { precio_desactualizado_dias: diasPrecio } : {}),
        ...(editables.has('fuentes_codigos') ? { fuentes_codigos: { ...b.fuentes } } : {}),
      })
      if (estado !== '') {
        b = inicial()
        // Aplica al instante (RF-19): se relee el estado que consumen ficha, categorías y mapa.
        if (editables.has('stock_control_global')) stockGlobal.fijar(b.stock_control_global)
        void stockGlobal.releer()
      }
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<SeccionConfig titulo="Precios y stock" descripcion="Cómo se redondean los precios calculados, cuándo un precio se considera viejo y si se controla el stock.">
  {#snippet accion()}
    <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar · PIN</button>
  {/snippet}
  {#snippet avisos()}
    {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
    <Resultado {estado} {error} />
  {/snippet}
  <div class="{CLASE_SECCION} shrink-0 gap-[0.75em] px-[1.125em] pt-[1em] pb-[1.25em]">
    <div class="grid grid-cols-2 items-start gap-x-[0.875em] gap-y-[0.75em]">
      {#if editables.has('redondeo_precio_multiplo_centavos')}
        <div data-testid="flag-redondeo_precio_multiplo_centavos">
          <CampoGestion etiqueta={NOMBRES.redondeo_precio_multiplo_centavos} para="flag-redondeo">
            <input id="flag-redondeo" class="campo-gestion h-[2.8235em]" inputmode="decimal" bind:value={b.redondeo} data-clave="redondeo_precio_multiplo_centavos" />
          </CampoGestion>
        </div>
      {/if}
      {#if editables.has('precio_desactualizado_dias')}
        <div data-testid="flag-precio_desactualizado_dias">
          <CampoGestion etiqueta={NOMBRES.precio_desactualizado_dias} para="flag-precio-dias" error={errorPrecio || undefined} ayuda="Se aplica al instante.">
            <input
              id="flag-precio-dias"
              class="campo-gestion h-[2.8235em]"
              inputmode="numeric"
              autocomplete="off"
              value={b.precio_dias}
              oninput={(ev) => {
                b.precio_dias = ev.currentTarget.value
                errorPrecio = ''
              }}
              aria-invalid={errorPrecio ? 'true' : undefined}
              aria-describedby={errorPrecio ? 'flag-precio-dias-error' : undefined}
              data-clave="precio_desactualizado_dias"
            />
          </CampoGestion>
        </div>
      {/if}
    </div>
    {#if editables.has('stock_control_global')}
      <label class="flex min-h-[2.75em] items-center gap-[0.75em]" data-testid="flag-stock_control_global">
        <input type="checkbox" class={CASILLA} bind:checked={b.stock_control_global} />
        {NOMBRES.stock_control_global}
      </label>
    {/if}
  </div>
  {#if editables.has('fuentes_codigos')}
    <section aria-label={NOMBRES.fuentes_codigos} class="{CLASE_SECCION} relative shrink-0 gap-[0.5em] px-[1.125em] pt-[0.75em] pb-[1em]" data-testid="flag-fuentes_codigos">
      <!-- El globo del «?» se ancla a la tarjeta entera: sale debajo y no tapa las casillas. -->
      <div class="flex items-center gap-[0.5em]">
        <h3 class="etiqueta-campo m-0">{NOMBRES.fuentes_codigos}</h3>
        <BotonAyuda texto={ATRIBUCION_FUENTES_CODIGOS} id="fuentes-codigos" />
      </div>
      <div class="grid grid-cols-2 items-start gap-[0.25em]">
        {#each NOMBRES_FUENTES_CODIGOS as f (f.clave)}
          <label class="flex min-h-[2.75em] items-center gap-[0.75em]" data-testid={`fuente-${f.clave}`}>
            <input type="checkbox" class={CASILLA} bind:checked={b.fuentes[f.clave]} />
            {f.nombre}
          </label>
        {/each}
      </div>
    </section>
  {/if}
</SeccionConfig>
