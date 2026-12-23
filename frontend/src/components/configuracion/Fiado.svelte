<script lang="ts">
  // Fiado: encendido y plazo general de pago (RF-86). Mismo guardado con PIN de siempre (RN-21).
  // T-DIS-10 (propuesta 0057); antes en «Opciones». Lienzo 00f4 (ConfFiado): filas con interruptor y campos a la derecha, y
  // «Guardar» gris hasta que cambiás algo. «Límite de deuda por cliente» todavía no tiene backend: avisa en ámbar.
  import { onMount, untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_PLAZO, parsearPlazo } from '../../lib/clientesVista'
  import { crearClienteConfiguracionPaneles, mensajePendiente } from '../../lib/configuracionPanelesApi'
  import { centavosAEntrada, parsearCentavos } from '../../lib/dinero'
  import { PENDIENTE } from '../../lib/pendientesGestion'
  import { mensajeDe, type GuardarSeccion, type PedirPin } from './comun'
  import { NOMBRES } from './flagsComun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import BotonGuardar from './BotonGuardar.svelte'
  import FilaAjuste from './FilaAjuste.svelte'
  import Interruptor from './Interruptor.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let { flags, guardar, pedirPin }: { flags: Configuracion['flags']; guardar: GuardarSeccion; pedirPin?: PedirPin } = $props()

  const paneles = crearClienteConfiguracionPaneles()
  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  function inicial() {
    const v = flags.valores
    return { fiado_enabled: v.fiado_enabled as boolean, plazo: v.fiado_plazo_dias === undefined ? '' : String(v.fiado_plazo_dias), limite: '' }
  }

  let b = $state(untrack(inicial))
  let base = $state(untrack(inicial))
  let estado = $state('')
  let error = $state('')
  // T-PC4-07 (RF-86, ConfigOpcionesPlazo): el error de rango va bajo su campo, no arriba.
  let errorPlazo = $state('')
  let errorLimite = $state('')

  const cambio = $derived(b.fiado_enabled !== base.fiado_enabled || b.plazo !== base.plazo || b.limite !== base.limite)

  onMount(() => {
    // El límite no tiene backend todavía (PENDIENTE.fiadoLimite): sin bandera ni se pide ni se muestra, y no hay error al entrar.
    if (!PENDIENTE.fiadoLimite) return
    paneles.limiteFiado().then(
      (c) => {
        b.limite = base.limite = c === null ? '' : centavosAEntrada(c)
      },
      (e: unknown) => (errorLimite = mensajePendiente(e)),
    )
  })

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    errorPlazo = ''
    // Vacío no vale: el plazo general es obligatorio (1 a 365).
    const plazo = editables.has('fiado_plazo_dias') ? parsearPlazo(b.plazo) : null
    if (plazo !== null && (!plazo.ok || plazo.valor === null)) {
      errorPlazo = MENSAJE_PLAZO
      return
    }
    const limite = !PENDIENTE.fiadoLimite || b.limite.trim() === '' ? null : parsearCentavos(b.limite)
    if (PENDIENTE.fiadoLimite && b.limite.trim() !== '' && limite === null) {
      errorLimite = 'Escribí el límite en pesos.'
      return
    }
    const hayFlags = b.fiado_enabled !== base.fiado_enabled || b.plazo !== base.plazo
    try {
      if (hayFlags) {
        estado = await guardar('flags', { fiado_enabled: b.fiado_enabled, ...(plazo !== null && plazo.ok ? { fiado_plazo_dias: plazo.valor } : {}) })
        if (estado !== '') base = { ...base, fiado_enabled: b.fiado_enabled, plazo: b.plazo }
      }
      if (PENDIENTE.fiadoLimite && b.limite !== base.limite && pedirPin) {
        try {
          if (await pedirPin((pin) => paneles.fijarLimiteFiado(limite, pin))) base = { ...base, limite: b.limite }
        } catch (e) {
          errorLimite = mensajePendiente(e)
        }
      }
      if (estado !== '') {
        const recien = inicial()
        b = { ...recien, limite: b.limite }
        base = { ...recien, limite: base.limite }
      }
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<SeccionConfig titulo="Fiado" descripcion={PENDIENTE.fiadoLimite ? 'Vender a cuenta corriente, cuántos días tiene el cliente para pagar y cuánto puede deber.' : 'Vender a cuenta corriente y cuántos días tiene el cliente para pagar.'}>
  {#snippet accion()}
    <BotonGuardar inactivo={!cambio} onclick={() => void alGuardar()} />
  {/snippet}
  {#snippet avisos()}
    {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
    <Resultado {estado} {error} />
  {/snippet}
  <div class="shrink-0 rounded-[0.75em] border border-borde bg-superficie">
    {#if editables.has('fiado_enabled')}
      <FilaAjuste compacta titulo="Permitir fiado" ultima={!editables.has('fiado_plazo_dias') && !PENDIENTE.fiadoLimite} testid="flag-fiado_enabled">
        <Interruptor bind:checked={b.fiado_enabled} etiqueta={NOMBRES.fiado_enabled} />
      </FilaAjuste>
    {/if}
    {#if editables.has('fiado_plazo_dias')}
      <FilaAjuste compacta titulo="Plazo para pagar" error={errorPlazo || undefined} idError="flag-plazo-fiado-error" ultima={!PENDIENTE.fiadoLimite} testid="flag-fiado_plazo_dias">
        <input
          id="flag-plazo-fiado"
          class="campo-gestion num h-[2.8235em] w-[6.4706em] text-right"
          inputmode="numeric"
          autocomplete="off"
          aria-label="Plazo para pagar"
          value={b.plazo}
          oninput={(ev) => {
            b.plazo = ev.currentTarget.value
            errorPlazo = ''
          }}
          aria-invalid={errorPlazo ? 'true' : undefined}
          aria-describedby={errorPlazo ? 'flag-plazo-fiado-error' : undefined}
          data-clave="fiado_plazo_dias"
        />
        días
      </FilaAjuste>
    {/if}
    {#if PENDIENTE.fiadoLimite}
      <FilaAjuste compacta titulo="Límite de deuda por cliente" error={errorLimite || undefined} idError="fiado-limite-error" ultima testid="flag-fiado_limite">
        $
        <input
          id="fiado-limite"
          class="campo-gestion num h-[2.8235em] w-[8.2353em] text-right"
          inputmode="decimal"
          autocomplete="off"
          aria-label="Límite de deuda por cliente"
          placeholder="Sin límite"
          value={b.limite}
          oninput={(ev) => {
            b.limite = ev.currentTarget.value
            errorLimite = ''
          }}
        />
      </FilaAjuste>
    {/if}
  </div>
</SeccionConfig>
