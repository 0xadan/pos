<script lang="ts">
  // Fecha a mano: se escribe «dd/mm/aaaa», sin el calendario del navegador. Hacia afuera `value` es «AAAA-MM-DD» (lo que
  // espera la API) o vacío; si hay algo escrito que no es una fecha, `mal` queda prendido (así un campo opcional no se
  // guarda vacío sin querer) y al salir se avisa. También acepta «AAAA-MM-DD» pegado.
  import type { ComponentProps } from 'svelte'
  import { untrack } from 'svelte'
  import { fechaDesdeTexto, textoDesdeFecha } from '../../lib/topeVista'
  import Campo from './Campo.svelte'

  type Props = Omit<ComponentProps<typeof Campo>, 'value' | 'type' | 'oninput' | 'onblur' | 'max' | 'onchange'> & {
    value?: string
    mal?: boolean
    /** Última fecha que se acepta («AAAA-MM-DD»). */
    max?: string
    /** Cambió la fecha (o quedó vacía o mal escrita). */
    alCambiar?: (fecha: string) => void
  }
  let {
    value = $bindable(''),
    mal = $bindable(false),
    max = '2100-12-31',
    alCambiar,
    error = null,
    invalido = false,
    elemento = $bindable(),
    ...resto
  }: Props = $props()

  function leer(t: string): string | null {
    const limpio = t.trim()
    const iso = /^(\d{4})-(\d{2})-(\d{2})$/.exec(limpio)
    const fecha = fechaDesdeTexto(iso ? `${iso[3]}/${iso[2]}/${iso[1]}` : limpio)
    return fecha === null || fecha > max ? null : fecha
  }

  let texto = $state(textoDesdeFecha(value))
  let salio = $state(false)

  // El que lo usa cambió la fecha (la trajo la API, la vació): el texto la sigue. Lo que se está escribiendo no se toca.
  $effect.pre(() => {
    const v = value
    untrack(() => {
      if ((leer(texto) ?? '') !== v) {
        texto = textoDesdeFecha(v)
        mal = false
      }
    })
  })

  function alEscribir(t: string): void {
    texto = t
    salio = false
    const fecha = leer(t)
    mal = fecha === null && t.trim() !== ''
    if ((fecha ?? '') === value) return
    value = fecha ?? ''
    alCambiar?.(value)
  }
</script>

<Campo
  {...resto}
  value={texto}
  bind:elemento
  inputmode="numeric"
  maxlength={10}
  placeholder="dd/mm/aaaa"
  error={error ?? (mal && salio ? 'Poné la fecha como dd/mm/aaaa.' : null)}
  invalido={invalido}
  oninput={(ev) => alEscribir(ev.currentTarget.value)}
  onblur={() => {
    salio = true
    const fecha = leer(texto)
    if (fecha !== null) texto = textoDesdeFecha(fecha)
  }}
/>
