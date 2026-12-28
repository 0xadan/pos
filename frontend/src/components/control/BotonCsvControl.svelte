<script lang="ts">
  // «Descargar planilla» del informe de control (RF-76, HU-19, T-PC4-05): baja el CSV con fetch
  // (components/descarga/BotonDescarga.svelte; el nombre lo pone el backend), pasa a «✓ Descargado» un momento y, si
  // falla, lo dice en el mismo botón. Sin URL, botón apagado (vacío, error o cargando).
  import BotonDescarga from '../descarga/BotonDescarga.svelte'

  interface Props {
    url: string | null
    boton?: HTMLButtonElement
  }
  let { url, boton = $bindable() }: Props = $props()
</script>

<BotonDescarga
  bind:boton
  {url}
  rotulo="Descargar planilla"
  nombrePorDefecto="control.csv"
  clase="inline-flex h-8.5 cursor-pointer items-center rounded-control border border-borde-control bg-superficie px-3 text-control font-semibold whitespace-nowrap enabled:hover:bg-azul-muy-claro disabled:cursor-default disabled:opacity-45"
  testid="control-csv"
/>
