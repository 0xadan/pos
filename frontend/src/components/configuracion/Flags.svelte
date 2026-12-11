<script lang="ts">
  // Opciones (features.json). Las de etapas futuras se ven deshabilitadas con
  // su etapa; impresion_* van en Impresión (RNF-10). T-PC1-24.
  import { untrack } from 'svelte'
  import { centavosAEntrada, parsearCentavos } from '../../lib/dinero'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { UMBRAL_LECTOR_MAX_MS, UMBRAL_LECTOR_MIN_MS, parsearUmbralLector, segundosAVencimiento, textoValorFlag, vencimientoASegundos, VENCIMIENTO_QR_MIN_S } from '../../lib/configuracionVista'
  import { AVISO_REINICIO, CLASE_BOTON, CLASE_CAMPO, CLASE_SECCION, CLASE_TITULO, mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'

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
    precio_desactualizado_dias: 'Días para precio desactualizado',
    pendiente_cae_alerta_horas: 'Aviso de CAE pendiente (horas)',
    cert_arca_alerta_dias: 'Aviso de vencimiento del certificado (días)',
  }

  const filas = $derived(flags.catalogo.filter((f) => !f.clave.startsWith('impresion_')))

  function inicial() {
    const v = flags.valores
    const mas = v.mas_usados as { cantidad: number; dias: number }
    const terminales = Array.isArray(v.terminales) ? (v.terminales as string[]) : ['manual']
    return {
      fiado_enabled: v.fiado_enabled as boolean,
      agrupar_escaneos: v.agrupar_escaneos as boolean,
      ia_module_enabled: v.ia_module_enabled as boolean,
      mp_integracion_enabled: v.mp_integracion_enabled as boolean,
      terminales_mp_point: terminales.includes('mp_point'),
      vencimiento: vencimientoASegundos(String(v.mp_qr_vencimiento)),
      redondeo: centavosAEntrada(v.redondeo_precio_multiplo_centavos as number),
      umbral: String(v.lector_umbral_ms),
      cantidad: String(mas.cantidad),
      dias: String(mas.dias),
    }
  }

  let b = $state(untrack(inicial))
  let estado = $state('')
  let error = $state('')

  function enteroDe(t: string): number | null {
    return /^\d{1,6}$/.test(t.trim()) ? Number(t.trim()) : null
  }

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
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
    const terminalesBase = Array.isArray(flags.valores.terminales)
      ? (flags.valores.terminales as string[]).filter((t) => t !== 'mp_point')
      : ['manual']
    if (terminalesBase.length === 0) terminalesBase.push('manual')
    const terminales = b.terminales_mp_point ? [...terminalesBase, 'mp_point'] : terminalesBase
    try {
      estado = await guardar('flags', {
        fiado_enabled: b.fiado_enabled,
        agrupar_escaneos: b.agrupar_escaneos,
        ia_module_enabled: b.ia_module_enabled,
        mp_integracion_enabled: b.mp_integracion_enabled,
        terminales,
        mp_qr_vencimiento: vencimiento,
        redondeo_precio_multiplo_centavos: redondeo,
        lector_umbral_ms: umbral,
        mas_usados: { cantidad, dias },
      })
      if (estado !== '') b = inicial()
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<section class={CLASE_SECCION} aria-label="Opciones">
  <h2 class={CLASE_TITULO}>Opciones</h2>
  {#if flags.pendienteReinicio}
    <p class="mt-2 rounded-lg bg-amber-50 px-4 py-2 font-medium text-amber-900">{AVISO_REINICIO}</p>
  {/if}
  <div class="mt-3 grid gap-3 md:grid-cols-2">
    {#each filas as f (f.clave)}
      {@const nombre = NOMBRES[f.clave] ?? f.clave}
      <div data-testid="flag-{f.clave}">
        {#if !f.editable}
          {@const valor = flags.valores[f.clave]}
          <label class="block text-slate-500">
            {nombre} <span class="text-sm">(desde {f.etapa})</span>
            {#if typeof valor === 'boolean'}
              <input type="checkbox" class="ml-2 size-5" checked={valor} disabled />
            {:else}
              <input class={CLASE_CAMPO} value={textoValorFlag(f.clave, valor)} disabled />
            {/if}
          </label>
        {:else if f.clave === 'fiado_enabled' || f.clave === 'agrupar_escaneos' || f.clave === 'ia_module_enabled' || f.clave === 'mp_integracion_enabled'}
          <label class="flex items-center gap-2 font-medium text-slate-700">
            <input type="checkbox" class="size-5" bind:checked={b[f.clave]} />
            {nombre}
          </label>
        {:else if f.clave === 'terminales'}
          <div class="font-medium text-slate-700">
            <span class="block">{nombre}</span>
            <label class="mt-1 flex items-center gap-2">
              <input type="checkbox" class="size-5" bind:checked={b.terminales_mp_point} />
              Mercado Pago Point
            </label>
          </div>
        {:else if f.clave === 'redondeo_precio_multiplo_centavos'}
          <label class="block font-medium text-slate-700">
            {nombre}
            <input class={CLASE_CAMPO} inputmode="decimal" bind:value={b.redondeo} />
          </label>
        {:else if f.clave === 'mp_qr_vencimiento'}
          <label class="block font-medium text-slate-700">
            {nombre}
            <input class={CLASE_CAMPO} inputmode="numeric" bind:value={b.vencimiento} />
          </label>
        {:else if f.clave === 'lector_umbral_ms'}
          <label class="block font-medium text-slate-700">
            {nombre}
            <input class={CLASE_CAMPO} inputmode="numeric" bind:value={b.umbral} />
          </label>
        {:else if f.clave === 'mas_usados'}
          <div class="flex gap-3">
            <label class="block flex-1 font-medium text-slate-700">
              Más usados: cantidad
              <input class={CLASE_CAMPO} inputmode="numeric" bind:value={b.cantidad} />
            </label>
            <label class="block flex-1 font-medium text-slate-700">
              Más usados: días
              <input class={CLASE_CAMPO} inputmode="numeric" bind:value={b.dias} />
            </label>
          </div>
        {/if}
      </div>
    {/each}
  </div>
  <button type="button" class="mt-4 {CLASE_BOTON}" onclick={() => void alGuardar()}>Guardar</button>
  <Resultado {estado} {error} />
</section>
