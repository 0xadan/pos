<script lang="ts">
  // Opciones (features.json). Las de etapas futuras se ven deshabilitadas con
  // su etapa; impresion_* van en Impresión (RNF-10). T-PC1-24.
  // T-DIS-06: boceto ConfigOpciones (dos tarjetas: «Se pueden cambiar» y «Solo lectura · se cambian en su etapa»).
  import { untrack } from 'svelte'
  import { centavosAEntrada, parsearCentavos } from '../../lib/dinero'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_DIAS_MAS_VENDIDOS, UMBRAL_LECTOR_MAX_MS, UMBRAL_LECTOR_MIN_MS, parsearDiasMasVendidos, parsearUmbralLector, segundosAVencimiento, textoValorFlag, vencimientoASegundos, VENCIMIENTO_QR_MIN_S } from '../../lib/configuracionVista'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import { MENSAJE_PLAZO, parsearPlazo } from '../../lib/clientesVista'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import { CLASE_BOTON, CLASE_SECCION, mensajeDe, type GuardarSeccion } from './comun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let { flags, guardar }: { flags: Configuracion['flags']; guardar: GuardarSeccion } = $props()

  const NOMBRES: Record<string, string> = {
    politica_facturacion: 'Política de facturación',
    redondeo_precio_multiplo_centavos: 'Redondear precios calculados de a ($, 0 = no)',
    arca_tope_consumidor_final_centavos: 'Tope de consumidor final',
    arca_condicion_iva_receptor_default: 'Condición de IVA por defecto',
    monotributo_alerta_pct: 'Avisos de monotributo (%)',
    stock_control_global: 'Control de stock',
    balanza_serie_enabled: 'Balanza por puerto serie',
    balanza_ean: 'Etiquetas de balanza',
    fiado_enabled: 'Fiado (cuenta corriente)',
    listas_precios_enabled: 'Listas de precios',
    reparto_enabled: 'Reparto',
    visor_cliente_enabled: 'Visor para el cliente',
    ia_module_enabled: 'Ayuda con IA',
    multi_cuit_enabled: 'Varios CUIT',
    terminales: 'Terminales de tarjeta',
    mp_integracion_enabled: 'Integración con Mercado Pago',
    mp_qr_vencimiento: 'Vencimiento del QR (segundos)',
    transferencia_ventana: 'Ventana de transferencias',
    agrupar_escaneos: 'Agrupar escaneos repetidos',
    lector_umbral_ms: `Velocidad del lector (ms, de ${UMBRAL_LECTOR_MIN_MS} a ${UMBRAL_LECTOR_MAX_MS})`,
    mas_usados: 'Más usados',
    pin_intentos_max: 'Intentos de PIN',
    alerta_costo_pb: 'Aviso de cambio de costo',
    precio_desactualizado_dias: 'Precio desactualizado (días, de 1 a 365)',
    pendiente_cae_alerta_horas: 'Aviso de CAE pendiente (horas)',
    cert_arca_alerta_dias: 'Aviso de vencimiento del certificado (días)',
    fiado_plazo_dias: 'Plazo de pago del fiado (días)',
    busqueda: 'Búsqueda tolerante',
  }

  const filas = $derived(flags.catalogo.filter((f) => !f.clave.startsWith('impresion_')))
  const editables = $derived(new Set(filas.filter((f) => f.editable).map((f) => f.clave)))
  const soloLectura = $derived(filas.filter((f) => !f.editable))

  /** Casilla de 24 px (boceto ConfigOpciones). */
  const CASILLA = 'm-0 size-[1.5em] flex-none accent-tinta'

  // Sí/No en lugar de una casilla deshabilitada (LEEME-2, decisión 5).
  function textoSoloLectura(clave: string, valor: unknown): string {
    if (typeof valor === 'boolean') return valor ? 'Sí' : 'No'
    return textoValorFlag(clave, valor)
  }

  function inicial() {
    const v = flags.valores
    const mas = v.mas_usados as { cantidad: number; dias: number }
    const terminales = Array.isArray(v.terminales) ? (v.terminales as string[]) : ['manual']
    const busq = (v.busqueda ?? { tolerante: true, dias_mas_vendidos: 30 }) as { tolerante: boolean; dias_mas_vendidos: number }
    return {
      fiado_enabled: v.fiado_enabled as boolean,
      stock_control_global: v.stock_control_global === true,
      agrupar_escaneos: v.agrupar_escaneos as boolean,
      ia_module_enabled: v.ia_module_enabled as boolean,
      mp_integracion_enabled: v.mp_integracion_enabled as boolean,
      terminales_mp_point: terminales.includes('mp_point'),
      vencimiento: vencimientoASegundos(String(v.mp_qr_vencimiento)),
      redondeo: centavosAEntrada(v.redondeo_precio_multiplo_centavos as number),
      umbral: String(v.lector_umbral_ms),
      cantidad: String(mas.cantidad),
      dias: String(mas.dias),
      busqueda_tolerante: busq.tolerante,
      busqueda_dias: String(busq.dias_mas_vendidos),
      precio_dias: v.precio_desactualizado_dias === undefined ? '' : String(v.precio_desactualizado_dias),
      plazo: v.fiado_plazo_dias === undefined ? '' : String(v.fiado_plazo_dias),
    }
  }

  let b = $state(untrack(inicial))
  let estado = $state('')
  let error = $state('')
  // T-PC4-07 (RF-86, ConfigOpcionesPlazo): el error de rango va bajo su campo, no arriba.
  let errorPlazo = $state('')
  // T-PC5-11 (RF-87, ConfigOpcionesBusquedaError): el error de rango va bajo su campo.
  let errorBusqueda = $state('')
  // T-PC6-05 (RF-45, HU-15, ConfigOpcionesPrecioError): ídem para los días de precio desactualizado.
  let errorPrecio = $state('')

  function enteroDe(t: string): number | null {
    return /^\d{1,6}$/.test(t.trim()) ? Number(t.trim()) : null
  }

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    errorPlazo = ''
    errorBusqueda = ''
    errorPrecio = ''
    const redondeo = parsearCentavos(b.redondeo)
    // El rango se exige solo si se cambia, igual que en el backend.
    const guardado = inicial().umbral
    const umbral = b.umbral === guardado ? Number(guardado) : parsearUmbralLector(b.umbral)
    const cantidad = enteroDe(b.cantidad)
    const dias = enteroDe(b.dias)
    // Sin cambios se manda el valor guardado, tal como está escrito.
    const vencimiento =
      b.vencimiento === inicial().vencimiento ? String(flags.valores.mp_qr_vencimiento) : segundosAVencimiento(b.vencimiento)
    if (vencimiento === null) {
      error = `El vencimiento del QR es de ${VENCIMIENTO_QR_MIN_S} segundos o más.`
      return
    }
    if (umbral === null) {
      error = `La velocidad del lector va de ${UMBRAL_LECTOR_MIN_MS} a ${UMBRAL_LECTOR_MAX_MS} ms.`
      return
    }
    if (redondeo === null || cantidad === null || dias === null) {
      error = 'Revisá los números.'
      return
    }
    // Vacío no vale: el plazo general es obligatorio (1 a 365).
    const plazo = editables.has('fiado_plazo_dias') ? parsearPlazo(b.plazo) : null
    if (plazo !== null && (!plazo.ok || plazo.valor === null)) {
      errorPlazo = MENSAJE_PLAZO
      return
    }
    const diasPrecio = editables.has('precio_desactualizado_dias') ? parsearDiasMasVendidos(b.precio_dias) : null
    if (editables.has('precio_desactualizado_dias') && diasPrecio === null) {
      errorPrecio = MENSAJE_DIAS_MAS_VENDIDOS
      return
    }
    const diasBusqueda = editables.has('busqueda') ? parsearDiasMasVendidos(b.busqueda_dias) : null
    if (editables.has('busqueda') && diasBusqueda === null) {
      errorBusqueda = MENSAJE_DIAS_MAS_VENDIDOS
      return
    }
    const terminalesBase = Array.isArray(flags.valores.terminales)
      ? (flags.valores.terminales as string[]).filter((t) => t !== 'mp_point')
      : ['manual']
    if (terminalesBase.length === 0) terminalesBase.push('manual')
    const terminales = b.terminales_mp_point ? [...terminalesBase, 'mp_point'] : terminalesBase
    try {
      estado = await guardar('flags', {
        fiado_enabled: b.fiado_enabled,
        ...(editables.has('stock_control_global') ? { stock_control_global: b.stock_control_global } : {}),
        agrupar_escaneos: b.agrupar_escaneos,
        ia_module_enabled: b.ia_module_enabled,
        mp_integracion_enabled: b.mp_integracion_enabled,
        terminales,
        mp_qr_vencimiento: vencimiento,
        redondeo_precio_multiplo_centavos: redondeo,
        lector_umbral_ms: umbral,
        mas_usados: { cantidad, dias },
        ...(plazo !== null && plazo.ok ? { fiado_plazo_dias: plazo.valor } : {}),
        ...(diasPrecio !== null ? { precio_desactualizado_dias: diasPrecio } : {}),
        ...(diasBusqueda !== null ? { busqueda: { tolerante: b.busqueda_tolerante, dias_mas_vendidos: diasBusqueda } } : {}),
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

{#snippet casilla(clave: 'fiado_enabled' | 'stock_control_global' | 'agrupar_escaneos' | 'ia_module_enabled' | 'mp_integracion_enabled')}
  {#if editables.has(clave)}
    <label class="flex min-h-[2.75em] items-center gap-[0.75em]" data-testid="flag-{clave}">
      <input type="checkbox" class={CASILLA} bind:checked={b[clave]} />
      {NOMBRES[clave]}
    </label>
  {/if}
{/snippet}

{#snippet campo(clave: string, id: string, etiqueta: string, inputmode: 'numeric' | 'decimal', valor: () => string, poner: (v: string) => void)}
  <CampoGestion {etiqueta} para={id}>
    <input {id} class="campo-gestion h-[2.8235em]" {inputmode} value={valor()} oninput={(ev) => poner(ev.currentTarget.value)} data-clave={clave} />
  </CampoGestion>
{/snippet}

<SeccionConfig titulo="Opciones">
  {#snippet accion()}
    <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar · PIN</button>
  {/snippet}
  {#snippet avisos()}
    {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
    <Resultado {estado} {error} />
  {/snippet}
  <div class="{CLASE_SECCION} shrink-0 gap-[0.75em] px-[1.125em] pt-[1em] pb-[1.25em]">
    <h3 class="etiqueta-campo m-0">Se pueden cambiar</h3>
    <div class="grid grid-cols-2 gap-x-[0.875em] gap-y-[0.75em]">
      {#if editables.has('redondeo_precio_multiplo_centavos')}
        <div data-testid="flag-redondeo_precio_multiplo_centavos">
          {@render campo('redondeo_precio_multiplo_centavos', 'flag-redondeo', NOMBRES.redondeo_precio_multiplo_centavos, 'decimal', () => b.redondeo, (v) => (b.redondeo = v))}
        </div>
      {/if}
      {#if editables.has('mp_qr_vencimiento')}
        <div data-testid="flag-mp_qr_vencimiento">
          {@render campo('mp_qr_vencimiento', 'flag-vencimiento', NOMBRES.mp_qr_vencimiento, 'numeric', () => b.vencimiento, (v) => (b.vencimiento = v))}
        </div>
      {/if}
      {#if editables.has('lector_umbral_ms')}
        <div data-testid="flag-lector_umbral_ms">
          {@render campo('lector_umbral_ms', 'flag-umbral', NOMBRES.lector_umbral_ms, 'numeric', () => b.umbral, (v) => (b.umbral = v))}
        </div>
      {/if}
      {#if editables.has('mas_usados')}
        <div class="grid grid-cols-2 gap-[0.75em]" data-testid="flag-mas_usados">
          {@render campo('mas_usados', 'flag-mas-cantidad', 'Más usados: cantidad', 'numeric', () => b.cantidad, (v) => (b.cantidad = v))}
          {@render campo('mas_usados', 'flag-mas-dias', 'Más usados: días', 'numeric', () => b.dias, (v) => (b.dias = v))}
        </div>
      {/if}
      {#if editables.has('fiado_plazo_dias')}
        <div data-testid="flag-fiado_plazo_dias">
          <CampoGestion etiqueta={NOMBRES.fiado_plazo_dias} para="flag-plazo-fiado" error={errorPlazo || undefined}>
            <input
              id="flag-plazo-fiado"
              class="campo-gestion h-[2.8235em]"
              inputmode="numeric"
              autocomplete="off"
              value={b.plazo}
              oninput={(ev) => {
                b.plazo = ev.currentTarget.value
                errorPlazo = ''
              }}
              aria-invalid={errorPlazo ? 'true' : undefined}
              aria-describedby={errorPlazo ? 'flag-plazo-fiado-error' : undefined}
              data-clave="fiado_plazo_dias"
            />
          </CampoGestion>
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
      {#if editables.has('precio_desactualizado_dias')}
        <div class="col-start-1" data-testid="flag-precio_desactualizado_dias">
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
    <div class="grid grid-cols-3 items-start gap-[0.25em]">
      {@render casilla('fiado_enabled')}
      {@render casilla('ia_module_enabled')}
      {@render casilla('agrupar_escaneos')}
      {@render casilla('mp_integracion_enabled')}
      {#if editables.has('terminales')}
        <label class="flex min-h-[2.75em] items-center gap-[0.75em]" data-testid="flag-terminales">
          <input type="checkbox" class={CASILLA} bind:checked={b.terminales_mp_point} />
          {NOMBRES.terminales}: Mercado Pago Point
        </label>
      {/if}
      {#if editables.has('busqueda')}
        <label class="flex min-h-[2.75em] items-center gap-[0.75em]" data-testid="flag-busqueda">
          <input type="checkbox" class={CASILLA} bind:checked={b.busqueda_tolerante} />
          {NOMBRES.busqueda}
        </label>
      {/if}
      {@render casilla('stock_control_global')}
    </div>
  </div>
  {#if soloLectura.length > 0}
    <div class="shrink-0 overflow-hidden rounded-[0.75em] border border-borde bg-superficie">
      <div class="border-b border-borde bg-suave px-[1.125em] py-[0.75em]">
        <h3 class="etiqueta-campo m-0">Solo lectura · se cambian en su etapa</h3>
      </div>
      {#each soloLectura as f (f.clave)}
        {@const valor = flags.valores[f.clave]}
        <div
          class="grid min-h-[3.2em] grid-cols-[minmax(0,1fr)_minmax(0,1fr)_6.4em] items-center gap-[1.0667em] border-b border-superficie-2 px-[1.2em] text-[0.9375em] last:border-b-0"
          data-testid="flag-{f.clave}"
        >
          <span class="text-tinta-suave">{NOMBRES[f.clave] ?? f.clave}</span>
          <span class="celda-gestion font-semibold" title={textoSoloLectura(f.clave, valor)}>{textoSoloLectura(f.clave, valor)}</span>
          <span class="justify-self-end rounded-[0.6667em] border border-dashed border-borde-fuerte bg-superficie-2 px-[0.6667em] py-[0.1667em] text-[0.8em] font-bold whitespace-nowrap text-tinta-suave">desde {f.etapa}</span>
        </div>
      {/each}
    </div>
  {/if}
</SeccionConfig>
