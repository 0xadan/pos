<script lang="ts">
  // Diagnóstico (propuesta 0056, punto 2): las pruebas de memoria y de teclas, que dejaron el menú Gestión. T-DIS-10.
  // Lienzo 00f4 (ConfDiagnostico): suma la «Velocidad del lector» (antes en Caja y teclas), con su «Guardar» gris hasta que cambia.
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_UMBRAL_LECTOR, UMBRAL_LECTOR_MAX_MS, UMBRAL_LECTOR_MIN_MS, parsearUmbralLector } from '../../lib/configuracionVista'
  import { mensajeDe, type GuardarSeccion } from './comun'
  import BotonGuardar from './BotonGuardar.svelte'
  import FilaAjuste from './FilaAjuste.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let { flags, guardar }: { flags?: Configuracion['flags']; guardar?: GuardarSeccion } = $props()

  const PRUEBAS = [
    { id: 'prueba-ram', href: '#/prueba-ram', texto: 'Prueba de memoria', detalle: 'Mide cuánta memoria usa la pantalla de la caja con una venta larga.' },
    { id: 'prueba-teclas', href: '#/prueba-teclas', texto: 'Prueba de teclas', detalle: 'Muestra qué tecla llega a la caja, para revisar el teclado y el lector.' },
  ] as const

  const guardado = $derived(flags === undefined ? '' : String(flags.valores.lector_umbral_ms))
  const editable = $derived(flags?.catalogo.some((f) => f.clave === 'lector_umbral_ms' && f.editable) === true)
  let umbral = $state(untrack(() => (flags === undefined ? '' : String(flags.valores.lector_umbral_ms))))
  let estado = $state('')
  let error = $state('')
  let errorUmbral = $state('')
  const cambio = $derived(umbral !== guardado)

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    errorUmbral = ''
    const valor = parsearUmbralLector(umbral)
    if (valor === null) {
      errorUmbral = MENSAJE_UMBRAL_LECTOR
      return
    }
    try {
      estado = await guardar!('flags', { lector_umbral_ms: valor })
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<SeccionConfig titulo="Diagnóstico" descripcion="Pruebas para revisar la PC del local y la velocidad del lector. Las pruebas no cambian ningún dato.">
  {#snippet accion()}
    {#if editable}<BotonGuardar inactivo={!cambio} onclick={() => void alGuardar()} />{/if}
  {/snippet}
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <div class="shrink-0 rounded-[0.75em] border border-borde bg-superficie">
    {#if editable}
      <FilaAjuste
        titulo="Velocidad del lector"
        detalle="Si el lector corta los códigos, subila. Va de {UMBRAL_LECTOR_MIN_MS} a {UMBRAL_LECTOR_MAX_MS} ms."
        error={errorUmbral || undefined}
        idError="flag-umbral-error"
        testid="flag-lector_umbral_ms"
      >
        <input
          id="flag-umbral"
          class="campo-gestion num h-[2.8235em] w-[4.7059em] text-right"
          inputmode="numeric"
          autocomplete="off"
          aria-label="Velocidad del lector"
          value={umbral}
          oninput={(ev) => {
            umbral = ev.currentTarget.value
            errorUmbral = ''
          }}
          aria-invalid={errorUmbral ? 'true' : undefined}
          aria-describedby={errorUmbral ? 'flag-umbral-error' : undefined}
          data-clave="lector_umbral_ms"
        />
        ms
      </FilaAjuste>
    {/if}
    {#each PRUEBAS as p, i (p.id)}
      <FilaAjuste titulo={p.texto} detalle={p.detalle} ultima={i === PRUEBAS.length - 1} testid="diagnostico-{p.id}">
        <a class="boton-gestion no-underline" href={p.href} data-testid="diagnostico-abrir-{p.id}">Abrir</a>
      </FilaAjuste>
    {/each}
  </div>
</SeccionConfig>
