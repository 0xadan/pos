<script lang="ts">
  // «Descargar CSV» del informe de control (RF-76, HU-19, T-PC4-05): enlace con `download` (el nombre lo pone el
  // backend) que pasa a «✓ Descargado» un momento, sin agregar avisos (decisión 9). Sin URL, botón apagado
  // (vacío, error o cargando). Medidas de los dibujos Control*: 56 px, padding 0 20, radio 10, 16/600.
  interface Props {
    url: string | null
    descargado: boolean
    onDescargar: () => void
    enlace?: HTMLAnchorElement
  }
  let { url, descargado, onDescargar, enlace = $bindable() }: Props = $props()
</script>

{#if url === null}
  <button
    type="button"
    disabled
    class="boton-secundario border-transparent bg-superficie-2 text-tinta-3 disabled:opacity-100"
    data-testid="control-csv">Descargar CSV</button
  >
{:else}
  <a
    bind:this={enlace}
    href={url}
    download=""
    aria-live="polite"
    class="boton-secundario {descargado ? 'border-exito-borde bg-exito-fondo font-bold text-exito-texto hover:bg-exito-fondo' : ''}"
    data-testid="control-csv"
    onclick={onDescargar}>{descargado ? '✓ Descargado' : 'Descargar CSV'}</a
  >
{/if}
