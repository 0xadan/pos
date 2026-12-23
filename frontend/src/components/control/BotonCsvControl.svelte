<script lang="ts">
  // «Descargar planilla» del informe de control (RF-76, HU-19, T-PC4-05): baja el CSV con fetch
  // (components/descarga/BotonDescarga.svelte; el nombre lo pone el backend), pasa a «✓ Descargado» un momento y, si
  // falla, lo dice en el mismo botón. Sin URL, botón apagado (vacío, error o cargando). Medidas de los dibujos
  // Control*: 56 px, padding 0 20, radio 10, 16/600.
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
  clase="boton-secundario"
  claseApagado="border-transparent bg-superficie-2 text-tinta-3 disabled:opacity-100"
  testid="control-csv"
/>
