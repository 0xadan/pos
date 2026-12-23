<script lang="ts">
  // «Descargar paquete del mes» (RF-89, CP-69; dibujos ConciliacionDescargando y ConciliacionDescargado): baja el ZIP
  // con fetch (components/descarga/BotonDescarga.svelte), pasa a «Descargando…» y a «✓ Descargado». Si falla, avisa la
  // pantalla.
  import { urlPaquete } from '../../lib/conciliacionApi'
  import BotonDescarga from '../descarga/BotonDescarga.svelte'

  interface Props {
    mes: string
    cuit: string | null
    /** Sin mes válido o sin datos, apagado. */
    deshabilitado?: boolean
    alFallar: () => void
    alEmpezar?: () => void
  }
  let { mes, cuit, deshabilitado = false, alFallar, alEmpezar }: Props = $props()
</script>

<BotonDescarga
  url={urlPaquete(mes, cuit ?? undefined)}
  rotulo="Descargar paquete del mes"
  nombrePorDefecto="paquete-contador.zip"
  clase="boton-gestion-primario disabled:!bg-superficie-2 disabled:!text-tinta-3"
  claseHecho="!border !border-exito-borde !bg-exito-fondo !text-exito-texto"
  testid="boton-paquete"
  {deshabilitado}
  avisarFallo={false}
  {alEmpezar}
  {alFallar}
/>
