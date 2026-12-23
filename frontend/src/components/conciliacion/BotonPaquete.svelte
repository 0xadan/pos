<script lang="ts">
  // «Descargar el paquete para el contador» (RF-89, CP-69): baja el ZIP con fetch (components/descarga/BotonDescarga),
  // pasa a «Descargando…» y a «✓ Descargado». Si falla, avisa la pantalla.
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
  rotulo="Descargar el paquete para el contador"
  nombrePorDefecto="paquete-contador.zip"
  clase="inline-flex h-8.5 shrink-0 cursor-pointer items-center rounded-control border px-3 text-control font-semibold whitespace-nowrap border-azul bg-azul text-white enabled:hover:bg-azul-encima disabled:cursor-default disabled:opacity-45"
  claseHecho="border-listo-borde! bg-listo-fondo! text-listo!"
  testid="boton-paquete"
  {deshabilitado}
  avisarFallo={false}
  {alEmpezar}
  {alFallar}
/>
