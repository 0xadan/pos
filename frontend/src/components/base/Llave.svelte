<script lang="ts">
  // Prender o apagar una función (S2): `role="switch"` con la palabra «prendido / apagado» al lado (nunca solo color).
  // No cambia sola: avisa lo pedido y el valor lo fija el que la usa (suele pedir PIN).
  interface Props {
    prendida: boolean
    onCambiar: (prender: boolean) => void
    /** Qué se prende: nombre visible y accesible. */
    texto: string
    textoOculto?: boolean
    /** Palabras del estado (p. ej. «prendida» / «apagada»). */
    palabras?: readonly [string, string]
    deshabilitado?: boolean
    testid?: string
    /** Medida de la lámina: 'normal' 38×22 (Configuración), 'media' 34×20 (Categorías) o 'chica' 30×16 (Sinónimos). */
    tamano?: 'normal' | 'media' | 'chica'
    /** Color prendida: azul, o verde (con la palabra en color) como en Sinónimos. */
    tono?: 'azul' | 'listo'
    class?: string
  }
  let { prendida, onCambiar, texto, textoOculto = false, palabras = ['prendido', 'apagado'], deshabilitado = false, testid, tamano = 'normal', tono = 'azul', class: clase = '' }: Props = $props()

  const CAJAS = { normal: 'h-5.5 w-9.5 px-0.75', media: 'h-5 w-8.5 px-0.75', chica: 'h-4 w-7.5 px-0.5' }
  const PERILLAS = { normal: 'size-4', media: 'size-3.5', chica: 'size-3' }
  const color = $derived(
    !prendida ? 'justify-start border-[1.5px] border-borde-control bg-superficie' : tono === 'listo' ? 'justify-end bg-listo' : 'justify-end bg-azul',
  )
</script>

<span class="inline-flex min-w-0 items-center text-control {tono === 'listo' ? `gap-1.5 text-detalle font-semibold ${prendida ? 'text-listo' : 'text-tinta-suave'}` : 'gap-2'} {clase}">
  <button
    type="button"
    role="switch"
    aria-checked={prendida}
    aria-label={texto}
    disabled={deshabilitado}
    data-testid={testid}
    onclick={() => onCambiar(!prendida)}
    class="flex shrink-0 cursor-pointer items-center rounded-full disabled:cursor-default disabled:opacity-45 {CAJAS[tamano]} {color}"
  >
    <span aria-hidden="true" class="shrink-0 rounded-full {PERILLAS[tamano]} {prendida ? 'bg-white' : 'bg-borde-control'}"></span>
  </button>
  {#if !textoOculto}<span aria-hidden="true" class="min-w-0">{texto}</span>{/if}
  <b class={tono === 'listo' ? 'font-semibold' : ''} aria-hidden="true">{prendida ? palabras[0] : palabras[1]}</b>
</span>
