<script lang="ts">
  // «No es venta» cuando el cobro hace esperar a un pago y quien opera no es el Dueño verificado (ADR 0084): el backend
  // contesta `pin_requerido` y el PIN se pide en la misma ventana que las otras acciones de cobros (RN-21).
  import type { CobroRecibido } from '../../lib/cobrosRecibidos'
  import { detalleCobro } from '../../lib/cobrosRecibidosVista'
  import { formatearPantalla } from '../../lib/dinero'
  import ResumenCobro from './ResumenCobro.svelte'
  import VentanaConPin from './VentanaConPin.svelte'

  interface Props {
    cobro: CobroRecibido
    /** La frase del backend. */
    motivo: string
    accion: (pin: string) => Promise<unknown>
    onEnviando?: (v: boolean) => void
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
  }
  let { cobro, motivo, accion, onEnviando, alTerminar }: Props = $props()
</script>

<VentanaConPin
  titulo="No es una venta"
  verbo="Marcar que no es venta"
  icono="listo"
  {motivo}
  tamano="max-w-105"
  testid="modal-no-es-venta-pin"
  testidVolver="modal-no-es-venta-pin-volver"
  testidAceptar="modal-no-es-venta-pin-confirmar"
  {accion}
  {onEnviando}
  {alTerminar}
>
  <ResumenCobro filas={[['Cobro', detalleCobro(cobro)], ['Importe', formatearPantalla(cobro.montoCentavos)]]} />
</VentanaConPin>
