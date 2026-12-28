<script lang="ts">
  // «Fiado» (lámina H-Fiado-precios-y-stock): permitir fiado, plazo general (RF-86) y el límite de deuda que se propone a
  // los clientes nuevos. Un solo «Guardar» para las llaves y el límite, que se guarda aparte (RN-21).
  import { onMount, untrack } from 'svelte'
  import { crearClienteConfiguracionPaneles } from '../../lib/configuracionPanelesApi'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_PLAZO, parsearPlazo } from '../../lib/clientesVista'
  import { formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { api } from '../../stores/sesion.svelte'
  import Campo from '../base/Campo.svelte'
  import Panel from '../base/Panel.svelte'
  import { GUARDADO, SIN_CAMBIOS, mensajeDe, type GuardarSeccion, type PedirPin } from './comun'
  import AjusteLlave from './AjusteLlave.svelte'
  import GuardarPanel from './GuardarPanel.svelte'

  let { flags, guardar, pedirPin }: { flags: Configuracion['flags']; guardar: GuardarSeccion; pedirPin?: PedirPin } = $props()

  const paneles = crearClienteConfiguracionPaneles(api)
  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  function inicial() {
    const v = flags.valores
    return { fiado_enabled: v.fiado_enabled as boolean, plazo: v.fiado_plazo_dias === undefined ? '' : String(v.fiado_plazo_dias) }
  }

  let b = $state(untrack(inicial))
  let base = $state(untrack(inicial))
  // El límite se lee y se guarda aparte: vacío = sin límite.
  let limite = $state('')
  let limiteBase = $state('')
  // T-PC4-07 (RF-86): el error de rango va bajo su campo.
  let errorPlazo = $state('')
  let errorLimite = $state('')

  onMount(() => {
    paneles.limiteFiado().then(
      (c) => (limite = limiteBase = c === null ? '' : formatearPantalla(c)),
      (e: unknown) => (errorLimite = mensajeDe(e)),
    )
  })

  /** «$50.000», «50000» o «50.000,50» → centavos; null si no se entiende. */
  function centavosDe(texto: string): number | null {
    let t = texto.replace(/[$\s]/g, '')
    if (/^\d{1,3}(\.\d{3})+(,\d{1,2})?$/.test(t)) t = t.replace(/\./g, '')
    const c = parsearCentavos(t)
    return c === null || c === 0 ? null : c
  }

  const cambio = $derived(b.fiado_enabled !== base.fiado_enabled || b.plazo !== base.plazo || limite !== limiteBase)
  let estado = $state('')
  let error = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    errorPlazo = ''
    errorLimite = ''
    // Vacío no vale: el plazo general es obligatorio (1 a 365).
    const plazo = editables.has('fiado_plazo_dias') ? parsearPlazo(b.plazo) : null
    if (plazo !== null && (!plazo.ok || plazo.valor === null)) {
      errorPlazo = MENSAJE_PLAZO
      return
    }
    const centavos = limite.trim() === '' ? null : centavosDe(limite)
    const cambioLimite = limite !== limiteBase
    if (cambioLimite && limite.trim() !== '' && centavos === null) {
      errorLimite = 'Escribí el límite en pesos.'
      return
    }
    if (cambioLimite && pedirPin !== undefined) {
      try {
        if (!(await pedirPin((pin) => paneles.fijarLimiteFiado(centavos, pin)))) return
        limite = limiteBase = centavos === null ? '' : formatearPantalla(centavos)
      } catch (e) {
        errorLimite = mensajeDe(e)
        return
      }
    }
    try {
      const r = await guardar('flags', {
        ...(editables.has('fiado_enabled') ? { fiado_enabled: b.fiado_enabled } : {}),
        ...(plazo !== null && plazo.ok ? { fiado_plazo_dias: plazo.valor } : {}),
      })
      // El límite ya quedó guardado aparte, aunque las llaves no hayan cambiado.
      estado = cambioLimite && r === SIN_CAMBIOS ? GUARDADO : r
      if (r === '') return
      b = inicial()
      base = inicial()
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<Panel titulo="Fiado" class="shrink-0">
  {#if editables.has('fiado_enabled')}
    <AjusteLlave
      titulo="Permitir vender fiado"
      etiqueta="Fiado (cuenta corriente)"
      detalle="Si lo apagás, «Fiado» no aparece en el cobro y Clientes queda solo para consultar."
      prendida={b.fiado_enabled}
      onCambiar={(v) => (b.fiado_enabled = v)}
      testid="flag-fiado_enabled"
    />
  {/if}
  <div class="flex items-start gap-2">
    {#if editables.has('fiado_plazo_dias')}
      <div class="min-w-0 flex-1" data-testid="flag-fiado_plazo_dias">
        <Campo
          rotulo="Plazo general para pagar"
          unidad="días"
          id="flag-plazo-fiado"
          inputmode="numeric"
          data-clave="fiado_plazo_dias"
          value={b.plazo}
          error={errorPlazo || null}
          oninput={(ev) => {
            b.plazo = ev.currentTarget.value
            errorPlazo = ''
          }}
        />
      </div>
    {/if}
    <div class="min-w-0 flex-1" data-testid="flag-fiado_limite">
      <Campo
        rotulo="Límite de deuda para clientes nuevos"
        id="fiado-limite"
        inputmode="decimal"
        placeholder="Sin límite"
        value={limite}
        error={errorLimite || null}
        oninput={(ev) => {
          limite = ev.currentTarget.value
          errorLimite = ''
        }}
      />
    </div>
  </div>
  <p class="m-0 text-detalle text-tinta-suave">
    Vacío, sin límite. Vale para los clientes nuevos: los que ya están no cambian.
  </p>
  <GuardarPanel inactivo={!cambio} {estado} {error} guardar={() => alGuardar()} />
</Panel>
